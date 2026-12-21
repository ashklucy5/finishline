package rescheduling

import (
	"errors"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/roadmap"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func riskMinutes(n int64) *int64 {
	return &n
}

func deadlineRiskFixture(
	t *testing.T,
) (
	scheduling.SchedulePlanVersion,
	*readmodel.Snapshot,
	MissedWork,
	map[id.UUID]RemainingTaskInput,
) {
	t.Helper()

	v, source, o := missedFixture(t)

	milestone := id.UUID{10}

	target := o.ObservedAt.Add(
		45 * time.Minute,
	).UnixMilli()

	deadline := o.ObservedAt.Add(
		30 * time.Minute,
	)

	current := &readmodel.Snapshot{
		ReadModelVersion: readmodel.ReadModelVersion,
		ProjectID:        source.ProjectID,
		GraphRevision:    source.Revision,

		Project: readmodel.ProjectNode{
			ID: source.ProjectID,
		},

		Graph: source.Graph,

		Milestones: []readmodel.MilestoneNode{
			{
				ID:         milestone,
				Title:      "Delivery",
				Status:     "planned",
				Revision:   1,
				TargetAtMS: &target,
			},
			{
				ID:       id.UUID{11},
				Title:    "Empty",
				Status:   "planned",
				Revision: 1,
			},
		},
	}

	for _, n := range source.Graph.Nodes() {
		entry := readmodel.TaskNode{
			ID:         n.ID,
			Title:      n.ID.String(),
			GraphState: n.State,
			Revision:   1,
		}

		if n.ID == (id.UUID{2}) ||
			n.ID == (id.UUID{3}) ||
			n.ID == (id.UUID{5}) {
			entry.MilestoneID = &milestone
		}

		if n.ID == (id.UUID{3}) {
			entry.DeadlineKind = string(
				task.DeadlineHard,
			)

			entry.DueAtMillis = riskMinutes(
				deadline.UnixMilli(),
			)
		}

		current.Tasks = append(
			current.Tasks,
			entry,
		)
	}

	for _, e := range source.Graph.Dependencies() {
		current.Dependencies = append(
			current.Dependencies,
			readmodel.DependencyEdge{
				PredecessorTaskID: e.PredecessorTaskID(),
				SuccessorTaskID:   e.SuccessorTaskID(),
				Type:              string(e.Type()),
				LagMinutes:        e.LagMinutes(),
			},
		)
	}

	return v, current, o, map[id.UUID]RemainingTaskInput{
		{2}: {},
		{3}: {
			RemainingMinutes:  riskMinutes(20),
			EffectiveDeadline: &deadline,
		},
		{5}: {
			RemainingMinutes: riskMinutes(10),
		},
		{6}: {
			RemainingMinutes: riskMinutes(5),
		},
	}
}

func TestAnalyzeDeadlineRisk(t *testing.T) {
	v, current, o, inputs := deadlineRiskFixture(t)

	got, err := AnalyzeDeadlineRisk(
		v,
		current,
		o,
		inputs,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Tasks) != 4 ||
		len(got.RelaxedEdges) != 2 ||
		got.CriticalPath.ProjectDurationMinutes != 50 ||
		!got.Impact.GraphRevisionChanged {
		t.Fatalf(
			"unexpected scenario: %+v",
			got,
		)
	}

	review := got.Tasks[1]
	independent := got.Tasks[3]

	if review.TaskID != (id.UUID{3}) ||
		!review.Affected ||
		review.Margin.Status != RiskNegativeSlack ||
		*review.Margin.Slack != -10*time.Minute ||
		!review.Margin.ScenarioFinish.Equal(
			o.ObservedAt.Add(40*time.Minute),
		) {
		t.Fatalf(
			"unexpected review: %+v",
			review,
		)
	}

	if independent.TaskID != (id.UUID{6}) ||
		independent.Affected ||
		independent.Margin.Status != RiskNoTarget ||
		independent.Margin.Slack != nil {
		t.Fatalf(
			"unexpected independent: %+v",
			independent,
		)
	}

	m := got.Milestones[0]

	if m.MilestoneID != (id.UUID{10}) ||
		!m.Affected ||
		m.RemainingTaskCount != 3 ||
		*m.Margin.Slack != -5*time.Minute ||
		got.Milestones[1].Margin.Status != RiskNoRemainingTasks {
		t.Fatalf(
			"unexpected milestones: %+v",
			got.Milestones,
		)
	}

	// Results do not share caller or persisted
	// deadline pointers.
	*review.Margin.Target = time.Time{}
	*m.Margin.Target = time.Time{}

	again, err := AnalyzeDeadlineRisk(
		v,
		current,
		o,
		inputs,
	)

	if err != nil ||
		*again.Tasks[1].Margin.Slack != -10*time.Minute ||
		*again.Milestones[0].Margin.Slack != -5*time.Minute {
		t.Fatal(
			"mutation leaked",
			err,
		)
	}
}

func TestDeadlineRiskBoundariesAndMissingEvidence(
	t *testing.T,
) {
	v, current, o, inputs := deadlineRiskFixture(t)

	reviewID := id.UUID{3}

	for _, tc := range []struct {
		minutes int64
		want    DeadlineRiskStatus
	}{
		{40, RiskZeroSlack},
		{41, RiskPositiveSlack},
		{39, RiskNegativeSlack},
	} {
		deadline := o.ObservedAt.Add(
			time.Duration(tc.minutes) * time.Minute,
		)

		current.Tasks[1].DueAtMillis = riskMinutes(
			deadline.UnixMilli(),
		)

		input := inputs[reviewID]
		input.EffectiveDeadline = &deadline
		inputs[reviewID] = input

		got, err := AnalyzeDeadlineRisk(
			v,
			current,
			o,
			inputs,
		)

		if err != nil ||
			got.Tasks[1].Margin.Status != tc.want {
			t.Fatal(
				tc,
				err,
			)
		}
	}

	original := inputs[reviewID]

	// Missing duration must not be silently
	// interpreted as zero remaining work.
	inputs[reviewID] = RemainingTaskInput{
		EffectiveDeadline: original.EffectiveDeadline,
	}

	if _, err := AnalyzeDeadlineRisk(
		v,
		current,
		o,
		inputs,
	); !errors.Is(
		err,
		roadmap.ErrMissingDurationEstimate,
	) {
		t.Fatal(err)
	}

	inputs[reviewID] = original

	// The observed remaining effort is authoritative
	// for the missed Task.
	inputs[id.UUID{2}] = RemainingTaskInput{
		RemainingMinutes: riskMinutes(21),
	}

	if _, err := AnalyzeDeadlineRisk(
		v,
		current,
		o,
		inputs,
	); !errors.Is(
		err,
		ErrInvalidDeadlineRiskInput,
	) {
		t.Fatal(err)
	}

	inputs[id.UUID{2}] = RemainingTaskInput{}

	// Completed Tasks must not receive remaining-work
	// scenario inputs.
	inputs[id.UUID{4}] = RemainingTaskInput{
		RemainingMinutes: riskMinutes(0),
	}

	if _, err := AnalyzeDeadlineRisk(
		v,
		current,
		o,
		inputs,
	); !errors.Is(
		err,
		ErrInvalidDeadlineRiskInput,
	) {
		t.Fatal(err)
	}

	delete(
		inputs,
		id.UUID{4},
	)

	// A known current deadline must not disappear
	// from the scenario evidence.
	original.EffectiveDeadline = nil
	inputs[reviewID] = original

	if _, err := AnalyzeDeadlineRisk(
		v,
		current,
		o,
		inputs,
	); !errors.Is(
		err,
		ErrInvalidDeadlineRiskInput,
	) {
		t.Fatal(err)
	}
}

func TestDeadlineRiskDependencyTypes(t *testing.T) {
	v, current, o, inputs := deadlineRiskFixture(t)

	a := id.UUID{2}
	b := id.UUID{3}

	for _, tc := range []struct {
		kind   task.DependencyType
		finish int64
	}{
		{
			task.DependencyFinishToStart,
			45,
		},
		{
			task.DependencyStartToStart,
			25,
		},
		{
			task.DependencyFinishToFinish,
			25,
		},
		{
			task.DependencyStartToFinish,
			20,
		},
	} {
		edge, err := task.NewTaskDependency(
			a,
			b,
			tc.kind,
			5,
		)
		if err != nil {
			t.Fatal(err)
		}

		current.Graph, err = graph.NewGraph(
			current.Graph.Nodes(),
			[]task.TaskDependency{
				*edge,
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		current.Dependencies = []readmodel.DependencyEdge{
			{
				PredecessorTaskID: a,
				SuccessorTaskID:   b,
				Type:              string(tc.kind),
				LagMinutes:        5,
			},
		}

		got, err := AnalyzeDeadlineRisk(
			v,
			current,
			o,
			inputs,
		)

		if err != nil ||
			got.Tasks[1].CPM.EarliestFinishMinutes != tc.finish {
			t.Fatalf(
				"%s: %+v %v",
				tc.kind,
				got,
				err,
			)
		}
	}

	// A predecessor's real start may have occurred
	// before the observation.
	//
	// Do not treat restarting remaining work as
	// a new dependency start event.
	nodes := current.Graph.Nodes()

	nodes[0].State = graph.NodeInProgress
	current.Tasks[0].GraphState = graph.NodeInProgress

	edge, err := task.NewTaskDependency(
		a,
		b,
		task.DependencyStartToStart,
		30,
	)
	if err != nil {
		t.Fatal(err)
	}

	current.Graph, err = graph.NewGraph(
		nodes,
		[]task.TaskDependency{
			*edge,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	current.Dependencies = []readmodel.DependencyEdge{
		{
			PredecessorTaskID: a,
			SuccessorTaskID:   b,
			Type:              string(edge.Type()),
			LagMinutes:        30,
		},
	}

	got, err := AnalyzeDeadlineRisk(
		v,
		current,
		o,
		inputs,
	)

	if err != nil ||
		len(got.RelaxedEdges) != 1 ||
		got.Tasks[1].CPM.EarliestFinishMinutes != 20 {
		t.Fatal(
			"incorrect start-event relaxation",
			err,
		)
	}
}
