package rescheduling

import (
	"errors"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func missedFixture(
	t *testing.T,
) (
	scheduling.SchedulePlanVersion,
	GraphSource,
	MissedWork,
) {
	t.Helper()

	project := id.UUID{1}
	a := id.UUID{2}
	b := id.UUID{3}
	c := id.UUID{4}
	d := id.UUID{5}
	e := id.UUID{6}

	start := time.Date(
		2026,
		time.December,
		14,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	at := func(m int) time.Time {
		return start.Add(
			time.Duration(m) * time.Minute,
		)
	}

	window := func(a, b int) scheduling.Interval {
		return scheduling.Interval{
			Start: at(a),
			End:   at(b),
		}
	}

	first := window(0, 20)
	second := window(20, 40)

	deadline := at(45)

	estimate, err := task.NewLikelyDurationEstimate(20)
	if err != nil {
		t.Fatal(err)
	}

	key := scheduling.SchedulePlanKey{
		ProjectID: project,
		PlanDate:  "2026-12-14",
		TimeZone:  "Asia/Tokyo",
	}

	s := scheduling.ScheduleSnapshot{
		ProjectID:        project,
		GraphRevision:    3,
		AlgorithmVersion: scheduling.ScheduleAlgorithmVersion,
		PriorityVersion:  scheduling.PriorityPolicyVersion,

		Horizon: window(0, 120),

		Working: []scheduling.Interval{
			window(0, 120),
		},

		Free: []scheduling.Interval{
			window(0, 60),
			window(90, 120),
		},

		Tasks: []scheduling.ScheduleTaskInput{
			{
				TaskID:   a,
				Revision: 1,
				Title:    "Draft",
				Estimate: estimate,

				Deadline: &task.Deadline{
					Kind:  task.DeadlineHard,
					DueAt: &deadline,
				},

				EffectiveDeadline: &deadline,
			},
			{
				TaskID:   b,
				Revision: 1,
				Title:    "Review",
				Estimate: estimate,
			},
		},

		Decisions: []scheduling.SlotDecision{
			{
				TaskID: a,
				Title:  "Draft",
				Reason: string(
					scheduling.PlacementScheduled,
				),
				Block: &first,
			},
			{
				TaskID: b,
				Title:  "Review",
				Reason: string(
					scheduling.PlacementScheduled,
				),
				Block: &second,
			},
		},

		Feasibility: scheduling.FeasibilityReport{
			Working:      120 * time.Minute,
			Available:    90 * time.Minute,
			CalendarBusy: 30 * time.Minute,
			Work:         40 * time.Minute,
			Remaining:    50 * time.Minute,
			Scheduled:    2,
		},
	}

	v, err := scheduling.NewSchedulePlanVersion(
		key,
		1,
		start,
		s,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Dependency graph:
	//
	// A -> B -> D
	// A -> C -> D
	//
	// E is independent.
	//
	// C is completed and must remain distinguishable
	// from unfinished dependents.
	var edges []task.TaskDependency

	for _, pair := range [][2]id.UUID{
		{a, b},
		{a, c},
		{b, d},
		{c, d},
	} {
		edge, err := task.NewTaskDependency(
			pair[0],
			pair[1],
			task.DependencyFinishToStart,
			0,
		)
		if err != nil {
			t.Fatal(err)
		}

		edges = append(
			edges,
			*edge,
		)
	}

	g, err := graph.NewGraph(
		[]graph.Node{
			{ID: a},
			{ID: b},
			{
				ID:    c,
				State: graph.NodeCompleted,
			},
			{ID: d},
			{ID: e},
		},
		edges,
	)
	if err != nil {
		t.Fatal(err)
	}

	return v, GraphSource{
		ProjectID: project,
		Revision:  4,
		Graph:     g,
	}, MissedWork{
		TaskID:        a,
		ObservedAt:    at(30),
		RemainingWork: 20 * time.Minute,
	}
}

func TestAnalyzeMissedWork(t *testing.T) {
	v, source, observation := missedFixture(t)

	got, err := AnalyzeMissedWork(
		v,
		source,
		observation,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.BaselineVersion != 1 ||
		got.BaselineGraphRevision != 3 ||
		got.SourceGraphRevision != 4 ||
		!got.GraphRevisionChanged ||
		!got.HistoricalDeadlineImpossible ||
		!got.EarliestFinishIgnoringConstraints.Equal(
			observation.ObservedAt.Add(
				observation.RemainingWork,
			),
		) ||
		got.HistoricalFreeAfterObservation != 60*time.Minute ||
		got.RemainingWorkExceedsHistoricalCapacity {
		t.Fatalf(
			"incorrect impact: %+v",
			got,
		)
	}

	if len(got.Dependents) != 3 {
		t.Fatalf(
			"incorrect dependency closure: %+v",
			got.Dependents,
		)
	}

	b := got.Dependents[0]
	c := got.Dependents[1]
	d := got.Dependents[2]

	if b.TaskID != (id.UUID{3}) ||
		!b.Direct ||
		!b.InBaseline ||
		b.PlannedBlock == nil ||

		c.TaskID != (id.UUID{4}) ||
		!c.Direct ||
		c.State != graph.NodeCompleted ||
		c.InBaseline ||

		d.TaskID != (id.UUID{5}) ||
		d.Direct ||
		d.InBaseline ||
		d.PlannedBlock != nil {
		t.Fatalf(
			"incorrect dependent evidence: %+v",
			got.Dependents,
		)
	}

	// Returned pointers cannot change the persisted version.
	got.Dependents[0].PlannedBlock.Start = time.Time{}

	*got.HistoricalEffectiveDeadline = time.Time{}

	again, err := AnalyzeMissedWork(
		v,
		source,
		observation,
	)

	if err != nil ||
		again.Dependents[0].PlannedBlock.Start.IsZero() ||
		again.HistoricalEffectiveDeadline.IsZero() {
		t.Fatal(
			"historical mutation leaked",
			err,
		)
	}
}

func TestMissedWorkBoundaries(t *testing.T) {
	v, source, o := missedFixture(t)

	s, err := v.Snapshot()
	if err != nil {
		t.Fatal(err)
	}

	source.Revision = s.GraphRevision

	o.ObservedAt = s.Decisions[0].Block.End

	o.RemainingWork = 25 * time.Minute

	got, err := AnalyzeMissedWork(
		v,
		source,
		o,
	)

	if err != nil ||
		got.GraphRevisionChanged ||
		got.HistoricalDeadlineImpossible {
		t.Fatal(
			"exact deadline should not be impossible",
			err,
		)
	}

	// No historical capacity remains when the
	// saved planning horizon has ended.
	o.ObservedAt = s.Horizon.End

	got, err = AnalyzeMissedWork(
		v,
		source,
		o,
	)

	if err != nil ||
		got.HistoricalFreeAfterObservation != 0 ||
		!got.RemainingWorkExceedsHistoricalCapacity {
		t.Fatal(
			"expired horizon",
			err,
		)
	}

	// Invalid missed-work observations.
	for _, bad := range []MissedWork{
		{
			TaskID: o.TaskID,
			ObservedAt: s.Decisions[0].Block.End.Add(
				-time.Nanosecond,
			),
			RemainingWork: time.Minute,
		},
		{
			TaskID:        o.TaskID,
			ObservedAt:    o.ObservedAt,
			RemainingWork: 0,
		},
		{
			TaskID:        o.TaskID,
			ObservedAt:    o.ObservedAt,
			RemainingWork: time.Second,
		},
		{
			TaskID:        id.UUID{6},
			ObservedAt:    o.ObservedAt,
			RemainingWork: time.Minute,
		},
		{
			TaskID:        id.UUID{4},
			ObservedAt:    o.ObservedAt,
			RemainingWork: time.Minute,
		},
	} {
		if _, err := AnalyzeMissedWork(
			v,
			source,
			bad,
		); !errors.Is(
			err,
			ErrInvalidMissedWork,
		) {
			t.Fatalf(
				"accepted invalid observation: %+v %v",
				bad,
				err,
			)
		}
	}

	// Invalid graph identity and revision evidence.
	for _, bad := range []GraphSource{
		{
			ProjectID: id.UUID{99},
			Revision:  1,
			Graph:     source.Graph,
		},
		{
			ProjectID: source.ProjectID,
			Revision:  0,
			Graph:     source.Graph,
		},
		{
			ProjectID: source.ProjectID,
			Revision:  1,
		},
	} {
		if _, err := AnalyzeMissedWork(
			v,
			bad,
			o,
		); !errors.Is(
			err,
			ErrInvalidImpactGraph,
		) {
			t.Fatal(err)
		}
	}

	if _, err := AnalyzeMissedWork(
		scheduling.SchedulePlanVersion{},
		source,
		o,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleVersion,
	) {
		t.Fatal(err)
	}
}
