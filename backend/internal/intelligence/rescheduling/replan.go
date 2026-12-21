package rescheduling

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrInvalidReplanInput = errors.New(
	"invalid rescheduling input",
)

type ReplanStrategy string

const (
	StrategyPriority      ReplanStrategy = "priority-v1"
	StrategyDeadlineFirst ReplanStrategy = "deadline-first-v1"
	StrategyAffectedFirst ReplanStrategy = "affected-first-v1"
)

// ReplanInput is one caller-supplied current planning view.
//
// Work must include every current graph Task,
// including excluded Tasks.
//
// Estimates are remaining work, not original total effort.
// Nil means unknown.
//
// The missed Task's estimate is replaced by the
// explicit observation.
//
// All incoming dependencies whose predecessors are absent
// from the Project graph must be supplied in
// ExternalDependencies; unverified external gates block
// allocation.
//
// Working and Free are current capacity clipped to
// Horizon, not saved capacity.
//
// Neither the completeness nor freshness of caller
// evidence is proven here.
type ReplanInput struct {
	Current     *readmodel.Snapshot
	Observation MissedWork

	Horizon scheduling.Interval

	Working []scheduling.Interval
	Free    []scheduling.Interval

	Focus scheduling.FocusPolicy

	Work []scheduling.SlotTask

	ExternalDependencies []task.TaskDependency

	Readiness graph.AnalysisInput
}

type ReplanReviewKind string

const (
	ReviewReduceScope     ReplanReviewKind = "review_reduce_scope"
	ReviewSplitWork       ReplanReviewKind = "review_split_work"
	ReviewDeadline        ReplanReviewKind = "review_deadline_with_owner"
	ReviewDeferWork       ReplanReviewKind = "review_defer_work"
	ReviewCancelWork      ReplanReviewKind = "review_cancel_with_reason"
	ReviewMissingEstimate ReplanReviewKind = "review_missing_remaining_estimate"
)

// ReplanReview is a question for the user,
// not an executed or simulated edit.
type ReplanReview struct {
	TaskID id.UUID
	Kind   ReplanReviewKind
}

type ReplanAlternative struct {
	Strategy        ReplanStrategy
	PreferenceOrder []id.UUID

	Snapshot scheduling.ScheduleSnapshot

	MissedTaskScheduled bool

	// Excludes completed, cancelled, and on-hold Tasks,
	// consistent with the feasibility report.
	//
	// Unknown work is counted separately, never as zero.
	KnownRemainingWork    time.Duration
	KnownUnscheduledWork  time.Duration
	UnknownRemainingTasks int

	Reviews []ReplanReview
}

type ReplanResult struct {
	Impact       MissedWorkImpact
	Alternatives []ReplanAlternative
}

// BuildReplanAlternatives allocates the current remainder
// of the same local plan date.
//
// It never moves a commitment, changes a deadline
// or persists a version.
//
// All strategies share the same allocator and constraints.
// They differ only in preference ordering;
// identical outcomes are possible.
func BuildReplanAlternatives(
	ctx context.Context,
	baseline scheduling.SchedulePlanVersion,
	in ReplanInput,
) (ReplanResult, error) {
	var zero ReplanResult

	if ctx == nil || in.Current == nil {
		return zero, ErrInvalidReplanInput
	}

	if err := ctx.Err(); err != nil {
		return zero, err
	}

	current := in.Current

	impact, err := AnalyzeMissedWork(
		baseline,
		GraphSource{
			ProjectID: current.ProjectID,
			Revision:  current.GraphRevision,
			Graph:     current.Graph,
		},
		in.Observation,
	)
	if err != nil {
		return zero, err
	}

	key := baseline.Key()

	loc, err := time.LoadLocation(key.TimeZone)
	if err != nil {
		return zero, err
	}

	h := in.Horizon

	if h.Start.IsZero() ||
		h.End.IsZero() ||
		!h.Start.Before(h.End) ||
		h.Start.Before(impact.Observation.ObservedAt) ||
		h.Start.In(loc).Format("2006-01-02") != key.PlanDate ||
		h.End.Add(-time.Nanosecond).In(loc).Format("2006-01-02") != key.PlanDate {
		return zero, fmt.Errorf(
			"%w: horizon must be future remaining time on the baseline local date",
			ErrInvalidReplanInput,
		)
	}

	if err := in.Focus.Validate(); err != nil {
		return zero, err
	}

	if len(in.Work) != len(current.Graph.Nodes()) ||
		len(current.Tasks) != len(in.Work) {
		return zero, fmt.Errorf(
			"%w: incomplete Project work set",
			ErrInvalidReplanInput,
		)
	}

	metadata := make(
		map[id.UUID]readmodel.TaskNode,
		len(current.Tasks),
	)

	for _, m := range current.Tasks {
		n, ok := current.Graph.Node(m.ID)

		if !ok ||
			n.State != m.GraphState ||
			m.Revision < 1 {
			return zero, ErrInvalidReplanInput
		}

		if _, duplicate := metadata[m.ID]; duplicate {
			return zero, ErrInvalidReplanInput
		}

		metadata[m.ID] = m
	}

	analysis, err := current.Graph.Analyze(
		in.Readiness,
	)
	if err != nil {
		return zero, err
	}

	ready := make(
		map[id.UUID]bool,
		len(analysis.Nodes),
	)

	for _, n := range analysis.Nodes {
		ready[n.TaskID] = n.RequirementsReady
	}

	work := append(
		[]scheduling.SlotTask(nil),
		in.Work...,
	)

	candidates := make(
		[]scheduling.PriorityCandidate,
		0,
		len(work),
	)

	byID := make(
		map[id.UUID]scheduling.SlotTask,
		len(work),
	)

	for i := range work {
		item := &work[i]

		t := item.Candidate.Task

		if t == nil {
			return zero, ErrInvalidReplanInput
		}

		project := t.ProjectID()

		m, ok := metadata[t.ID()]

		if !ok ||
			project == nil ||
			*project != key.ProjectID ||
			t.IsArchived() ||
			m.Revision != t.Revision() ||
			m.Title != t.Title() ||
			m.GraphState != replanTaskState(t.Status()) {
			return zero, fmt.Errorf(
				"%w: inconsistent Task %s",
				ErrInvalidReplanInput,
				t.ID(),
			)
		}

		if _, duplicate := byID[t.ID()]; duplicate {
			return zero, ErrInvalidReplanInput
		}

		// Caller exclusions can add a block but cannot
		// disguise unfinished work as a completed,
		// cancelled or on-hold Task.
		switch item.Exclusion {
		case "task_completed",
			"task_cancelled",
			"task_on_hold":

			return zero, fmt.Errorf(
				"%w: terminal exclusions are derived from Task state",
				ErrInvalidReplanInput,
			)
		}

		switch t.Status() {
		case task.TaskStatusCompleted:
			item.Exclusion = "task_completed"
			item.Estimate = nil

		case task.TaskStatusCancelled:
			item.Exclusion = "task_cancelled"
			item.Estimate = nil

		case task.TaskStatusOnHold:
			item.Exclusion = "task_on_hold"
			item.Estimate = nil

		default:
			if t.ID() == impact.Observation.TaskID {
				item.Estimate, err =
					task.NewLikelyDurationEstimate(
						int(
							impact.Observation.RemainingWork /
								time.Minute,
						),
					)

				if err != nil {
					return zero, err
				}
			}

			if item.Exclusion == "" &&
				!ready[t.ID()] {
				item.Exclusion =
					"required_preparation_pending"
			}

			if item.Exclusion == "" &&
				t.Status() == task.TaskStatusInProgress &&
				item.Estimate == nil {

				item.Exclusion =
					"remaining_effort_unknown"
			}
		}

		// A supplied arbitrary reason must never
		// imply successful allocation.
		if item.Exclusion ==
			string(scheduling.PlacementScheduled) ||
			item.Exclusion ==
				string(scheduling.PlacementZeroDuration) {

			return zero, ErrInvalidReplanInput
		}

		if err := item.Estimate.Validate(); err != nil {
			return zero, err
		}

		if err := validateReplanDeadline(
			t.Deadline(),
			item.Deadline,
			loc,
			item.Exclusion != "",
		); err != nil {
			return zero, fmt.Errorf(
				"Task %s: %w",
				t.ID(),
				err,
			)
		}

		byID[t.ID()] = *item

		candidates = append(
			candidates,
			item.Candidate,
		)
	}

	edges := current.Graph.Dependencies()

	external := make(
		map[[2]id.UUID]bool,
	)

	for _, e := range in.ExternalDependencies {
		a := e.PredecessorTaskID()
		b := e.SuccessorTaskID()

		_, internal := byID[a]
		_, successor := byID[b]

		pair := [2]id.UUID{
			a,
			b,
		}

		if !e.IsValid() ||
			internal ||
			!successor ||
			external[pair] {
			return zero, fmt.Errorf(
				"%w: invalid external incoming dependency",
				ErrInvalidReplanInput,
			)
		}

		external[pair] = true

		edges = append(
			edges,
			e,
		)
	}

	ranked, err := scheduling.RankEligibleTasks(
		candidates,
	)
	if err != nil {
		return zero, err
	}

	affected := map[id.UUID]bool{
		impact.Observation.TaskID: true,
	}

	for _, d := range impact.Dependents {
		affected[d.TaskID] = true
	}

	result := ReplanResult{
		Impact: impact,

		Alternatives: make(
			[]ReplanAlternative,
			0,
			3,
		),
	}

	for _, strategy := range []ReplanStrategy{
		StrategyPriority,
		StrategyDeadlineFirst,
		StrategyAffectedFirst,
	} {
		order := make(
			[]id.UUID,
			0,
			len(ranked),
		)

		for _, r := range ranked {
			order = append(
				order,
				r.TaskID,
			)
		}

		switch strategy {
		case StrategyDeadlineFirst:
			// Earlier effective deadlines first.
			// Preserve ordinary priority order for ties
			// and for Tasks without deadlines.
			sort.SliceStable(
				order,
				func(i, j int) bool {
					a := byID[order[i]].Deadline
					b := byID[order[j]].Deadline

					return a != nil &&
						(b == nil || a.Before(*b))
				},
			)

		case StrategyAffectedFirst:
			// Missed work and structurally affected
			// dependents first.
			//
			// Dependency gates are still enforced
			// by the shared allocator.
			sort.SliceStable(
				order,
				func(i, j int) bool {
					return affected[order[i]] &&
						!affected[order[j]]
				},
			)
		}

		decisions, err := scheduling.PlanSlotsWithOrder(
			ctx,
			h,
			in.Free,
			work,
			edges,
			in.Focus,
			order,
		)
		if err != nil {
			return zero, err
		}

		report, err := scheduling.BuildFeasibilityReport(
			in.Working,
			in.Free,
			work,
			edges,
			decisions,
			in.Focus,
		)
		if err != nil {
			return zero, err
		}

		snapshot, err := scheduling.BuildScheduleSnapshot(
			key,
			current.GraphRevision,
			h,
			in.Focus,
			in.Working,
			in.Free,
			work,
			decisions,
			report,
		)
		if err != nil {
			return zero, err
		}

		if strategy != StrategyPriority {
			snapshot.PriorityVersion +=
				"+" + string(strategy)
		}

		alternative := ReplanAlternative{
			Strategy:        strategy,
			PreferenceOrder: order,
			Snapshot:        snapshot,

			Reviews: make(
				[]ReplanReview,
				0,
			),
		}

		if err := summarizeReplan(
			&alternative,
			byID,
			impact.Observation.TaskID,
		); err != nil {
			return zero, err
		}

		result.Alternatives = append(
			result.Alternatives,
			alternative,
		)
	}

	return result, nil
}

func replanTaskState(
	s task.TaskStatus,
) graph.NodeState {
	switch s {
	case task.TaskStatusReady:
		return graph.NodePending

	case task.TaskStatusInProgress:
		return graph.NodeInProgress

	case task.TaskStatusCompleted:
		return graph.NodeCompleted

	case task.TaskStatusCancelled:
		return graph.NodeUnavailable

	case task.TaskStatusOnHold:
		return graph.NodeOnHold

	default:
		return ""
	}
}

// Check the supplied effective boundary without
// independently implementing date conversion.
//
// A date-only deadline is the exclusive local-day end.
func validateReplanDeadline(
	d *task.Deadline,
	effective *time.Time,
	loc *time.Location,
	excluded bool,
) error {
	if d == nil {
		if effective != nil {
			return ErrInvalidReplanInput
		}

		return nil
	}

	if effective == nil {
		if excluded {
			return nil
		}

		return ErrInvalidReplanInput
	}

	if !validRiskTime(*effective) {
		return ErrInvalidReplanInput
	}

	instant := d.DueAt

	if d.Kind == task.DeadlineFlexible &&
		d.FlexibleUntil != nil {

		instant = d.FlexibleUntil
	}

	if instant != nil {
		if !effective.Equal(*instant) {
			return ErrInvalidReplanInput
		}

		return nil
	}

	if d.DueDate == nil ||
		effective.Add(-time.Nanosecond).In(loc).Format(
			"2006-01-02",
		) != *d.DueDate ||
		effective.In(loc).Format(
			"2006-01-02",
		) <= *d.DueDate {

		return ErrInvalidReplanInput
	}

	return nil
}

func summarizeReplan(
	a *ReplanAlternative,
	work map[id.UUID]scheduling.SlotTask,
	missed id.UUID,
) error {
	for _, d := range a.Snapshot.Decisions {
		if d.TaskID == missed {
			a.MissedTaskScheduled =
				d.Block != nil
		}

		switch d.Reason {
		case "task_completed",
			"task_cancelled",
			"task_on_hold":

			continue
		}

		item := work[d.TaskID]

		review := func(k ReplanReviewKind) {
			a.Reviews = append(
				a.Reviews,
				ReplanReview{
					TaskID: d.TaskID,
					Kind:   k,
				},
			)
		}

		if item.Estimate == nil ||
			item.Estimate.LikelyMinutes == nil {

			a.UnknownRemainingTasks++

			review(ReviewMissingEstimate)

		} else {
			n := int64(
				*item.Estimate.LikelyMinutes,
			)

			if n < 0 ||
				n > math.MaxInt64/int64(time.Minute) {
				return ErrInvalidReplanInput
			}

			duration := time.Duration(n) *
				time.Minute

			if duration >
				time.Duration(math.MaxInt64)-
					a.KnownRemainingWork {
				return ErrInvalidReplanInput
			}

			a.KnownRemainingWork += duration

			if d.Block == nil &&
				d.Reason != string(
					scheduling.PlacementZeroDuration,
				) {

				a.KnownUnscheduledWork += duration

				if n > 0 {
					review(ReviewReduceScope)
					review(ReviewSplitWork)
				}
			}
		}

		if d.Block == nil &&
			d.Reason != string(
				scheduling.PlacementZeroDuration,
			) {

			if item.Deadline != nil {
				review(ReviewDeadline)
			}

			review(ReviewDeferWork)
			review(ReviewCancelWork)
		}
	}

	return nil
}
