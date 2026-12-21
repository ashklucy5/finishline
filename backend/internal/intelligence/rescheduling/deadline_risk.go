package rescheduling

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/roadmap"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrInvalidDeadlineRiskInput = errors.New(
	"invalid rescheduling deadline risk input",
)

// RemainingTaskInput describes current work, not the
// historical estimate.
//
// A nil RemainingMinutes means unknown, not zero.
//
// EffectiveDeadline is the current resolved placement
// boundary. A nil value means no deadline.
//
// The caller resolves date-only and flexible deadlines
// using the planning timezone.
type RemainingTaskInput struct {
	RemainingMinutes  *int64
	EffectiveDeadline *time.Time
}

type DeadlineRiskStatus string

const (
	RiskNoTarget         DeadlineRiskStatus = "no_target"
	RiskNegativeSlack    DeadlineRiskStatus = "negative_scenario_slack"
	RiskZeroSlack        DeadlineRiskStatus = "zero_scenario_slack"
	RiskPositiveSlack    DeadlineRiskStatus = "positive_scenario_slack"
	RiskNoRemainingTasks DeadlineRiskStatus = "no_remaining_tasks"
	RiskClosedMilestone  DeadlineRiskStatus = "closed_milestone"
)

// DeadlineMargin is conditional on the uninterrupted,
// parallel CPM scenario.
//
// Positive slack does not establish calendar feasibility
// or deadline safety.
type DeadlineMargin struct {
	Target         *time.Time
	ScenarioFinish *time.Time
	Slack          *time.Duration
	Status         DeadlineRiskStatus
}

type TaskDeadlineRisk struct {
	TaskID           id.UUID
	Title            string
	State            graph.NodeState
	Affected         bool
	RemainingMinutes int64
	CPM              graph.TaskCriticality
	Margin           DeadlineMargin
}

type MilestoneDeadlineRisk struct {
	MilestoneID              id.UUID
	Title                    string
	Status                   string
	Affected                 bool
	RemainingTaskCount       int
	CompletionStatusMismatch bool
	Margin                   DeadlineMargin
}

type DeadlineRiskReport struct {
	Impact       MissedWorkImpact
	CriticalPath graph.CriticalPathResult

	// RelaxedEdges lists dependencies omitted because an
	// endpoint is no longer pending or its relevant event
	// may already have occurred.
	//
	// Actual event times and unsatisfied gates must be
	// checked before allocation or approval.
	RelaxedEdges []task.TaskDependencySnapshot

	Tasks      []TaskDeadlineRisk
	Milestones []MilestoneDeadlineRisk
}

// AnalyzeDeadlineRisk uses one current read model and
// explicit remaining-work evidence.
//
// It does not convert historical delay into extra
// work duration.
//
// The CPM scenario starts at the observation time,
// assumes parallel execution, ignores availability,
// commitments and readiness, and relaxes uncertain gates.
func AnalyzeDeadlineRisk(
	baseline scheduling.SchedulePlanVersion,
	current *readmodel.Snapshot,
	observation MissedWork,
	inputs map[id.UUID]RemainingTaskInput,
) (DeadlineRiskReport, error) {
	var zero DeadlineRiskReport

	if current == nil {
		return zero, ErrInvalidDeadlineRiskInput
	}

	impact, err := AnalyzeMissedWork(
		baseline,
		GraphSource{
			ProjectID: current.ProjectID,
			Revision:  current.GraphRevision,
			Graph:     current.Graph,
		},
		observation,
	)
	if err != nil {
		return zero, err
	}

	projection, err := roadmap.BuildProjectRoadmap(
		current,
		roadmap.ProjectionOptions{
			AsOf: impact.Observation.ObservedAt,
		},
	)
	if err != nil {
		return zero, err
	}

	if len(current.Tasks) != len(current.Graph.Nodes()) {
		return zero, ErrInvalidDeadlineRiskInput
	}

	metadata := make(
		map[id.UUID]readmodel.TaskNode,
		len(current.Tasks),
	)

	for _, n := range current.Tasks {
		g, ok := current.Graph.Node(n.ID)

		if !ok || g.State != n.GraphState {
			return zero, ErrInvalidDeadlineRiskInput
		}

		metadata[n.ID] = n
	}

	affected := map[id.UUID]bool{
		observation.TaskID: true,
	}

	for _, d := range impact.Dependents {
		affected[d.TaskID] = true
	}

	nodes := make([]graph.Node, 0)

	active := make(
		map[id.UUID]graph.NodeState,
	)

	durations := make(
		map[id.UUID]int64,
	)

	missing := make(
		[]roadmap.MissingDurationEstimate,
		0,
	)

	for _, n := range current.Graph.Nodes() {
		if n.State == graph.NodeCompleted ||
			n.State == graph.NodeSkipped {
			continue
		}

		nodes = append(nodes, n)
		active[n.ID] = n.State

		in, ok := inputs[n.ID]

		if n.ID == observation.TaskID {
			minutes := int64(
				observation.RemainingWork / time.Minute,
			)

			if !ok ||
				(in.RemainingMinutes != nil &&
					*in.RemainingMinutes != minutes) {
				return zero, fmt.Errorf(
					"%w: missed Task evidence missing or inconsistent",
					ErrInvalidDeadlineRiskInput,
				)
			}

			durations[n.ID] = minutes

		} else if !ok || in.RemainingMinutes == nil {
			missing = append(
				missing,
				roadmap.MissingDurationEstimate{
					TaskID: n.ID,
					Title:  metadata[n.ID].Title,
				},
			)

		} else {
			durations[n.ID] = *in.RemainingMinutes
		}

		if d := durations[n.ID]; d < 0 ||
			d > math.MaxInt64/int64(time.Minute) {
			return zero, ErrInvalidDeadlineRiskInput
		}

		m := metadata[n.ID]

		hasDeadline := m.DueAtMillis != nil ||
			m.DueDate != nil ||
			m.FlexibleUntilMS != nil

		if ok &&
			((in.EffectiveDeadline != nil) != hasDeadline ||
				(in.EffectiveDeadline != nil &&
					!validRiskTime(*in.EffectiveDeadline))) {
			return zero, fmt.Errorf(
				"%w: invalid effective deadline for %s",
				ErrInvalidDeadlineRiskInput,
				n.ID,
			)
		}

		if ok && in.EffectiveDeadline != nil {
			// Instant deadlines can be checked against the
			// read model directly.
			//
			// Date-only boundaries are resolved by the caller
			// using the same timezone semantics as the
			// scheduling preview.

			instant := m.DueAtMillis

			if m.DeadlineKind == string(task.DeadlineFlexible) &&
				m.FlexibleUntilMS != nil {
				instant = m.FlexibleUntilMS
			}

			if instant != nil &&
				!in.EffectiveDeadline.Equal(
					time.UnixMilli(*instant),
				) {
				return zero, fmt.Errorf(
					"%w: deadline differs from current Task %s",
					ErrInvalidDeadlineRiskInput,
					n.ID,
				)
			}
		}
	}

	for key := range inputs {
		if _, ok := active[key]; !ok {
			return zero, ErrInvalidDeadlineRiskInput
		}
	}

	if len(missing) > 0 {
		return zero, &roadmap.MissingDurationEstimatesError{
			Tasks: missing,
		}
	}

	var edges []task.TaskDependency

	result := DeadlineRiskReport{
		Impact: impact,

		RelaxedEdges: make(
			[]task.TaskDependencySnapshot,
			0,
		),

		Tasks: make(
			[]TaskDeadlineRisk,
			0,
		),

		Milestones: make(
			[]MilestoneDeadlineRisk,
			0,
		),
	}

	for _, edge := range current.Graph.Dependencies() {
		a, aok := active[edge.PredecessorTaskID()]
		b, bok := active[edge.SuccessorTaskID()]

		kind := edge.Type()

		predecessorStart :=
			kind == task.DependencyStartToStart ||
				kind == task.DependencyStartToFinish

		successorStart :=
			kind == task.DependencyFinishToStart ||
				kind == task.DependencyStartToStart

		if !aok ||
			!bok ||
			(predecessorStart && a != graph.NodePending) ||
			(successorStart && b != graph.NodePending) {

			result.RelaxedEdges = append(
				result.RelaxedEdges,
				edge.Snapshot(),
			)

			continue
		}

		edges = append(
			edges,
			edge,
		)
	}

	remainingGraph, err := graph.NewGraph(
		nodes,
		edges,
	)
	if err != nil {
		return zero, err
	}

	result.CriticalPath, err = remainingGraph.AnalyzeCriticalPath(
		graph.CriticalPathInput{
			Durations: durations,
		},
	)
	if err != nil {
		return zero, err
	}

	type aggregate struct {
		count    int
		affected bool
		finish   time.Time
	}

	byMilestone := make(
		map[id.UUID]aggregate,
	)

	for _, c := range result.CriticalPath.Tasks {
		if c.EarliestFinishMinutes < 0 ||
			c.EarliestFinishMinutes >
				math.MaxInt64/int64(time.Minute) {
			return zero, graph.ErrDurationOverflow
		}

		finish := impact.Observation.ObservedAt.Add(
			time.Duration(c.EarliestFinishMinutes) *
				time.Minute,
		)

		if !validRiskTime(finish) {
			return zero, graph.ErrDurationOverflow
		}

		m := metadata[c.TaskID]

		margin, err := riskMargin(
			inputs[c.TaskID].EffectiveDeadline,
			&finish,
		)
		if err != nil {
			return zero, err
		}

		result.Tasks = append(
			result.Tasks,
			TaskDeadlineRisk{
				TaskID:           c.TaskID,
				Title:            m.Title,
				State:            m.GraphState,
				Affected:         affected[c.TaskID],
				RemainingMinutes: durations[c.TaskID],
				CPM:              c,
				Margin:           margin,
			},
		)

		if m.MilestoneID != nil {
			key := *m.MilestoneID

			a := byMilestone[key]

			a.count++
			a.affected = a.affected || affected[c.TaskID]

			if finish.After(a.finish) {
				a.finish = finish
			}

			byMilestone[key] = a
		}
	}

	sort.Slice(
		result.Tasks,
		func(i, j int) bool {
			return result.Tasks[i].TaskID.String() <
				result.Tasks[j].TaskID.String()
		},
	)

	for _, m := range projection.Milestones {
		a := byMilestone[m.ID]

		r := MilestoneDeadlineRisk{
			MilestoneID:              m.ID,
			Title:                    m.Title,
			Status:                   m.Status,
			Affected:                 a.affected,
			RemainingTaskCount:       a.count,
			CompletionStatusMismatch: m.CompletionStatusMismatch,
		}

		if m.TargetAt != nil &&
			!validRiskTime(*m.TargetAt) {
			return zero, ErrInvalidDeadlineRiskInput
		}

		switch {
		case m.ScheduleSignal == roadmap.ScheduleCompleted ||
			m.ScheduleSignal == roadmap.ScheduleCancelled:

			r.Margin = DeadlineMargin{
				Target: m.TargetAt,
				Status: RiskClosedMilestone,
			}

		case a.count == 0:
			r.Margin = DeadlineMargin{
				Target: m.TargetAt,
				Status: RiskNoRemainingTasks,
			}

		default:
			r.Margin, err = riskMargin(
				m.TargetAt,
				&a.finish,
			)
			if err != nil {
				return zero, err
			}
		}

		result.Milestones = append(
			result.Milestones,
			r,
		)
	}

	return result, nil
}

func validRiskTime(t time.Time) bool {
	return !t.IsZero() &&
		t.UTC().Year() >= 1 &&
		t.UTC().Year() <= 9999
}

func riskMargin(
	target, finish *time.Time,
) (DeadlineMargin, error) {
	f := finish.UTC()

	r := DeadlineMargin{
		ScenarioFinish: &f,
		Status:         RiskNoTarget,
	}

	if target == nil {
		return r, nil
	}

	t := target.UTC()

	if !validRiskTime(t) {
		return DeadlineMargin{},
			ErrInvalidDeadlineRiskInput
	}

	d := t.Sub(f)

	// time.Sub saturates if the difference exceeds
	// the representable duration range.
	if !f.Add(d).Equal(t) {
		return DeadlineMargin{},
			graph.ErrDurationOverflow
	}

	r.Target = &t
	r.Slack = &d

	switch {
	case d < 0:
		r.Status = RiskNegativeSlack

	case d == 0:
		r.Status = RiskZeroSlack

	default:
		r.Status = RiskPositiveSlack
	}

	return r, nil
}
