package scheduling

import (
	"context"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

func TestFocusPolicyFitsExactWindowAndKeepsWorkDeadline(t *testing.T) {
	request := slotRequest(t, 20)
	deadline := slotTime(9, 25)
	request.Deadline = &deadline
	free := []Interval{slotWindow(9, 0, 9, 35)}
	policy := FocusPolicy{MaxFocusMinutes: 20, BufferBeforeMinutes: 5, BreakAfterMinutes: 10}

	got, err := allocateFocusSlot(request, free, policy)
	if err != nil || got.Reason != PlacementScheduled ||
		got.Preparation == nil || got.Block == nil || got.Recovery == nil {
		t.Fatalf("unexpected placement: %+v, %v", got, err)
	}
	checkSlotWindows(t, []Interval{*got.Preparation, *got.Block, *got.Recovery}, []Interval{
		slotWindow(9, 0, 9, 5), slotWindow(9, 5, 9, 25), slotWindow(9, 25, 9, 35),
	})
	if len(got.Remaining) != 0 {
		t.Fatalf("unexpected remaining capacity: %v", got.Remaining)
	}
	checkSlotWindows(t, free, []Interval{slotWindow(9, 0, 9, 35)})

	deadline = deadline.Add(-time.Nanosecond)
	got, err = allocateFocusSlot(request, free, policy)
	if err != nil || got.Reason != PlacementDeadline || got.Block != nil {
		t.Fatalf("expected deadline rejection: %+v, %v", got, err)
	}
}

func TestFocusPolicyAvoidsCrossingAppointment(t *testing.T) {
	request := slotRequest(t, 20)
	free := []Interval{slotWindow(9, 0, 9, 25), slotWindow(10, 0, 11, 0)}
	got, err := allocateFocusSlot(request, free, FocusPolicy{BreakAfterMinutes: 10})
	if err != nil || got.Block == nil || got.Recovery == nil {
		t.Fatalf("unexpected placement: %+v, %v", got, err)
	}
	checkSlotWindows(t, []Interval{*got.Block, *got.Recovery}, []Interval{
		slotWindow(10, 0, 10, 20), slotWindow(10, 20, 10, 30),
	})
	checkSlotWindows(t, got.Remaining, []Interval{
		slotWindow(9, 0, 9, 25), slotWindow(10, 30, 11, 0),
	})
}

func TestFocusPolicyUnplacedAndZeroWork(t *testing.T) {
	window := []Interval{slotWindow(9, 0, 9, 30)}
	tests := []struct {
		name   string
		req    PlacementRequest
		policy FocusPolicy
		want   PlacementReason
	}{
		{"over maximum", slotRequest(t, 21), FocusPolicy{MaxFocusMinutes: 20}, PlacementFocusLimit},
		{"insufficient recovery", slotRequest(t, 20), FocusPolicy{BreakAfterMinutes: 11}, PlacementRestSpace},
		{"zero work", slotRequest(t, 0), FocusPolicy{BreakAfterMinutes: 10}, PlacementZeroDuration},
		{"missing estimate", PlacementRequest{TaskID: slotRequest(t, 1).TaskID},
			FocusPolicy{BufferBeforeMinutes: 5}, PlacementMissingEstimate},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := allocateFocusSlot(tc.req, window, tc.policy)
			if err != nil || got.Reason != tc.want || got.Block != nil ||
				got.Preparation != nil || got.Recovery != nil {
				t.Fatalf("unexpected result: %+v, %v", got, err)
			}
			checkSlotWindows(t, got.Remaining, window)
		})
	}
}

func TestFocusPolicyNegativeSettings(t *testing.T) {
	for _, p := range []FocusPolicy{
		{MaxFocusMinutes: -1},
		{BufferBeforeMinutes: -1},
		{BreakAfterMinutes: -1},
	} {
		if err := p.Validate(); err == nil {
			t.Fatalf("accepted invalid policy %+v", p)
		}
	}
}

func TestFocusPolicyDependencyLagUsesWorkFinish(t *testing.T) {
	pre := priorityTestTask(t, 1, task.TaskPriority3)
	post := priorityTestTask(t, 2, task.TaskPriority1)
	edge, err := task.NewTaskDependency(pre.ID(), post.ID(), task.DependencyFinishToStart, 15)
	if err != nil {
		t.Fatal(err)
	}
	h := slotWindow(9, 0, 11, 0)
	rows, err := PlanSlotsWithPolicy(context.Background(), h, []Interval{h}, []SlotTask{
		{Candidate: PriorityCandidate{Task: pre}, Estimate: slotRequest(t, 20).Estimate},
		{Candidate: PriorityCandidate{Task: post}, Estimate: slotRequest(t, 10).Estimate},
	}, []task.TaskDependency{*edge}, FocusPolicy{BreakAfterMinutes: 10})
	if err != nil || len(rows) != 2 || rows[0].Recovery == nil || rows[1].Block == nil {
		t.Fatalf("unexpected plan: %+v, %v", rows, err)
	}

	// Predecessor works to 09:20 and rests to 09:30.
	// Its 15-minute dependency lag expires at 09:35.
	checkSlotWindows(t, []Interval{*rows[0].Recovery, *rows[1].Block}, []Interval{
		slotWindow(9, 20, 9, 30), slotWindow(9, 35, 9, 45),
	})
}

func TestFocusPolicyBackfillPreservesEarlierReservation(t *testing.T) {
	free := []Interval{slotWindow(9, 0, 11, 0)}
	p := FocusPolicy{BufferBeforeMinutes: 5, BreakAfterMinutes: 10}
	first := slotRequest(t, 20)
	start := slotTime(10, 0)
	first.EarliestStart = &start
	a, err := allocateFocusSlot(first, free, p)
	if err != nil || a.Block == nil {
		t.Fatalf("first: %+v, %v", a, err)
	}

	// A lower-ranked Task can use the earlier gap, including an exact
	// boundary against the preparation already reserved at 09:55.
	b, err := allocateFocusSlot(slotRequest(t, 40), a.Remaining, p)
	if err != nil || b.Preparation == nil || b.Block == nil || b.Recovery == nil {
		t.Fatalf("backfill: %+v, %v", b, err)
	}
	checkSlotWindows(t, []Interval{*b.Preparation, *b.Block, *b.Recovery}, []Interval{
		slotWindow(9, 0, 9, 5), slotWindow(9, 5, 9, 45), slotWindow(9, 45, 9, 55),
	})
	checkSlotWindows(t, b.Remaining, []Interval{slotWindow(10, 30, 11, 0)})
}
