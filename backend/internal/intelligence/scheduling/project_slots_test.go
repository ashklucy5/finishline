package scheduling

import (
	"context"
	"testing"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

func TestProjectSlotsFourDependencyGates(t *testing.T) {
	for _, tc := range []struct {
		kind task.DependencyType
		want Interval
	}{
		{task.DependencyFinishToStart, slotWindow(10, 30, 10, 40)},
		{task.DependencyStartToStart, slotWindow(10, 0, 10, 10)},
		{task.DependencyFinishToFinish, slotWindow(10, 20, 10, 30)},
		{task.DependencyStartToFinish, slotWindow(9, 50, 10, 0)},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			pre := priorityTestTask(t, 1, task.TaskPriority5)
			post := priorityTestTask(t, 2, task.TaskPriority1)
			edge, err := task.NewTaskDependency(pre.ID(), post.ID(), tc.kind, 60)
			if err != nil {
				t.Fatal(err)
			}
			h := slotWindow(9, 0, 12, 0)
			rows, err := PlanSlots(context.Background(), h, []Interval{h}, []SlotTask{
				{Candidate: PriorityCandidate{Task: post}, Estimate: slotRequest(t, 10).Estimate},
				{Candidate: PriorityCandidate{Task: pre}, Estimate: slotRequest(t, 30).Estimate},
			}, []task.TaskDependency{*edge})
			if err != nil || len(rows) != 2 {
				t.Fatalf("rows %v, error %v", rows, err)
			}
			if rows[0].TaskID != pre.ID() || rows[1].Block == nil {
				t.Fatalf("unexpected order or placement: %+v", rows)
			}
			checkSlotWindows(t, []Interval{*rows[1].Block}, []Interval{tc.want})
		})
	}
}

func TestProjectSlotsMissingEstimateBlocksOnlyItsDependents(t *testing.T) {
	pre := priorityTestTask(t, 1, task.TaskPriority1)
	post := priorityTestTask(t, 2, task.TaskPriority2)
	other := priorityTestTask(t, 3, task.TaskPriority3)
	edge, err := task.NewTaskDependency(pre.ID(), post.ID(), task.DependencyFinishToStart, 0)
	if err != nil {
		t.Fatal(err)
	}
	h := slotWindow(9, 0, 10, 0)
	rows, err := PlanSlots(context.Background(), h, []Interval{h}, []SlotTask{
		{Candidate: PriorityCandidate{Task: other}, Estimate: slotRequest(t, 15).Estimate},
		{Candidate: PriorityCandidate{Task: post}, Estimate: slotRequest(t, 20).Estimate},
		{Candidate: PriorityCandidate{Task: pre}},
	}, []task.TaskDependency{*edge})
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	if rows[0].Reason != string(PlacementMissingEstimate) ||
		rows[1].Reason != "predecessor_unplaced" || rows[2].Block == nil {
		t.Fatalf("unexpected outcomes: %+v", rows)
	}
	checkSlotWindows(t, []Interval{*rows[2].Block}, []Interval{slotWindow(9, 0, 9, 15)})
}

func TestProjectSlotsDSTWorkingWindow(t *testing.T) {
	date := "2026-11-01"
	rule, err := availability.NewAvailabilityRule(availability.AvailabilityRuleParams{
		Weekday: time.Sunday, StartTime: "01:30", EndTime: "01:45",
		TimeZone: "America/New_York", EffectiveFrom: date, EffectiveUntil: &date,
	})
	if err != nil {
		t.Fatal(err)
	}
	at := func(hour, minute int) time.Time {
		return time.Date(2026, 11, 1, hour, minute, 0, 0, time.UTC)
	}
	got, err := FreeIntervals(Interval{Start: at(4, 0), End: at(8, 0)},
		[]*availability.AvailabilityRule{rule}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkSlotWindows(t, got, []Interval{
		{Start: at(5, 30), End: at(5, 45)},
		{Start: at(6, 30), End: at(6, 45)},
	})
}
