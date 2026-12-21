package dashboard

import (
	"context"
	"reflect"
	"testing"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestPhase8BHealthRules(t *testing.T) {
	ctx := context.Background()

	now := time.Date(
		2026, 12, 21, 9, 0, 0, 0, time.UTC,
	)

	target := "2026-12-21"

	a, b, c, other, p :=
		id.UUID{1}, id.UUID{2}, id.UUID{3}, id.UUID{4}, id.UUID{9}

	estimate := int64(40)
	overdue := now.Add(-time.Minute).UnixMilli()

	makeTask := func(
		key id.UUID,
		title string,
		priority int,
	) readmodel.DashboardTask {
		return readmodel.DashboardTask{
			TaskNode: readmodel.TaskNode{
				ID:              key,
				Title:           title,
				Status:          "ready",
				GraphState:      graph.NodePending,
				TaskType:        "task",
				Priority:        priority,
				EstimateMinutes: &estimate,
				Revision:        1,
			},
		}
	}

	ta := makeTask(a, "Prepare", 5)
	tb := makeTask(b, "Build", 3)
	tc := makeTask(c, "Deadline", 1)
	td := makeTask(other, "Independent", 1)

	tc.DeadlineKind = "hard"
	tc.DueAtMillis = &overdue

	rule, err := availability.ReconstituteAvailabilityRule(
		availability.Snapshot{
			ID:            id.UUID{20},
			Weekday:       time.Monday,
			StartTime:     "09:00",
			EndTime:       "10:00",
			TimeZone:      "UTC",
			EffectiveFrom: "2026-12-01",
			CreatedAt:     now,
			UpdatedAt:     now,
			Revision:      1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	source := readmodel.DashboardSource{
		AsOf:            now,
		LookbackStart:   now.Add(-30 * 24 * time.Hour),
		CapacityThrough: now.Add(24 * time.Hour),
		TotalProjects:   1,
		Rules:           []*availability.AvailabilityRule{rule},

		Reserved: []scheduling.Interval{
			{
				Start: now,
				End:   now.Add(30 * time.Minute),
			},
		},

		Projects: []readmodel.DashboardProject{
			{
				Project: readmodel.ProjectNode{
					ID:         p,
					Title:      "Objective",
					Status:     "active",
					Priority:   3,
					Timezone:   "UTC",
					TargetDate: &target,
					Revision:   1,
				},

				GraphRevision: 4,

				Tasks: []readmodel.DashboardTask{
					ta, tb, tc, td,
				},

				Dependencies: []readmodel.DependencyEdge{
					{
						PredecessorTaskID: a,
						SuccessorTaskID:   b,
						Type:              "finish_to_start",
					},
					{
						PredecessorTaskID: b,
						SuccessorTaskID:   c,
						Type:              "finish_to_start",
					},
				},
			},
		},
	}

	report, err := Build(ctx, source)
	if err != nil {
		t.Fatal(err)
	}

	h := report.Projects[0]

	if h.State != "attention" ||
		h.Open != 4 ||
		h.KnownLeafMinutes != 160 ||
		h.GraphEligible != 2 ||
		h.StartBlocked != 2 ||
		!h.WorkloadComplete ||
		h.TargetAssessment != "estimated_capacity_shortfall" ||
		h.RemainingCriticalPathMinutes == nil ||
		*h.RemainingCriticalPathMinutes != 120 ||
		h.CalendarFreeBeforeTarget == nil ||
		*h.CalendarFreeBeforeTarget != 60 ||
		h.UnreservedBeforeTarget == nil ||
		*h.UnreservedBeforeTarget != 30 ||
		h.NextAction == nil ||
		h.NextAction.TaskID != a ||
		h.NextAction.DirectlyBlockedDependents != 1 ||
		h.NextAction.DeadlineInfluence == nil ||
		h.NextAction.DeadlineInfluence.UnixMilli() != overdue {
		t.Fatalf("health: %+v", h)
	}

	again, err := Build(ctx, source)
	if err != nil || !reflect.DeepEqual(report, again) {
		t.Fatalf("determinism: %v", err)
	}

	// Missing remaining effort is unknown, not zero duration.
	source.Projects[0].Tasks[0].HadExecution = true
	source.Projects[0].Tasks[0].Status = "in_progress"
	source.Projects[0].Tasks[0].GraphState = graph.NodeInProgress

	// External start dependency cannot be assumed ready.
	source.Projects[0].Dependencies = append(
		source.Projects[0].Dependencies,
		readmodel.DependencyEdge{
			PredecessorTaskID: id.UUID{99},
			SuccessorTaskID:   other,
			Type:              "finish_to_start",
		},
	)

	unknown, err := Build(ctx, source)
	if err != nil {
		t.Fatal(err)
	}

	h = unknown.Projects[0]

	if h.WorkloadComplete ||
		h.UnknownEffortTasks != 1 ||
		h.KnownLeafMinutes != 120 ||
		h.RemainingCriticalPathMinutes != nil ||
		h.GraphEligible != 1 ||
		h.TimingUnverified != 1 ||
		h.NextAction == nil ||
		h.NextAction.TaskID != a ||
		h.NextAction.RemainingMinutes != nil {
		t.Fatalf("unknown evidence: %+v", h)
	}

	// Explicit zero remaining work is known, but does not complete a task.
	zero := int64(0)
	source.Projects[0].Tasks[0].RemainingMinutes = &zero

	confirmed, err := Build(ctx, source)
	if err != nil {
		t.Fatal(err)
	}

	h = confirmed.Projects[0]

	if h.UnknownEffortTasks != 0 ||
		h.Open != 4 ||
		h.NextAction == nil ||
		h.NextAction.RemainingMinutes == nil ||
		*h.NextAction.RemainingMinutes != 0 {
		t.Fatalf("confirmed zero: %+v", h)
	}

	// Missing availability configuration is not known zero capacity.
	source.Rules = nil

	noCapacity, err := Build(ctx, source)

	if err != nil ||
		noCapacity.SharedCapacity.Configured ||
		noCapacity.SharedCapacity.CalendarFreeMinutes != nil {
		t.Fatalf("availability: %+v %v", noCapacity, err)
	}

	t.Log("PHASE8B_GRAPH_DEADLINE_INFLUENCE_CAPACITY_UNKNOWN_VALUES=PASS")
}
