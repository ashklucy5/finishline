package scheduling

import (
	"testing"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func slotTime(hour, minute int) time.Time {
	return time.Date(2026, 12, 9, hour, minute, 0, 0, time.UTC)
}

func slotWindow(h1, m1, h2, m2 int) Interval {
	return Interval{Start: slotTime(h1, m1), End: slotTime(h2, m2)}
}

func slotRequest(t *testing.T, minutes int) PlacementRequest {
	t.Helper()
	estimate, err := taskdomain.NewLikelyDurationEstimate(minutes)
	if err != nil {
		t.Fatal(err)
	}
	return PlacementRequest{TaskID: id.UUID{15: 1}, Estimate: estimate}
}

func checkSlotWindows(t *testing.T, got, want []Interval) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got intervals %v, want %v", got, want)
	}
	for i := range want {
		if !got[i].Start.Equal(want[i].Start) || !got[i].End.Equal(want[i].End) {
			t.Fatalf("interval %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestSlotAllocationRespectsAppointmentAndDeadline(t *testing.T) {
	free := []Interval{
		slotWindow(9, 0, 9, 30),
		slotWindow(10, 0, 11, 0),
	}
	request := slotRequest(t, 20)
	earliest := slotTime(9, 15)
	request.EarliestStart = &earliest

	// Finishing exactly at the deadline succeeds.
	deadline := slotTime(10, 20)
	request.Deadline = &deadline
	got, err := AllocateFirstSlot(request, free)
	if err != nil {
		t.Fatal(err)
	}
	if got.Reason != PlacementScheduled || got.Block == nil {
		t.Fatalf("expected placement, got %+v", got)
	}
	checkSlotWindows(t, []Interval{*got.Block}, []Interval{slotWindow(10, 0, 10, 20)})
	checkSlotWindows(t, got.Remaining, []Interval{
		slotWindow(9, 0, 9, 30),
		slotWindow(10, 20, 11, 0),
	})

	// The same Task still fits the day, but misses this earlier deadline.
	deadline = slotTime(10, 15)
	got, err = AllocateFirstSlot(request, free)
	if err != nil {
		t.Fatal(err)
	}
	if got.Reason != PlacementDeadline || got.Block != nil {
		t.Fatalf("expected deadline explanation, got %+v", got)
	}
	checkSlotWindows(t, got.Remaining, free)
}

func TestSlotAllocationFinishGateAndRemainingCapacity(t *testing.T) {
	free := []Interval{slotWindow(9, 0, 11, 0)}
	first := slotRequest(t, 30)
	finishGate := slotTime(10, 0)
	first.EarliestFinish = &finishGate

	got, err := AllocateFirstSlot(first, free)
	if err != nil || got.Block == nil {
		t.Fatalf("first placement: %+v, %v", got, err)
	}
	checkSlotWindows(t, []Interval{*got.Block}, []Interval{slotWindow(9, 30, 10, 0)})
	checkSlotWindows(t, got.Remaining, []Interval{
		slotWindow(9, 0, 9, 30),
		slotWindow(10, 0, 11, 0),
	})

	// The second Task needs 40 minutes. It cannot consume the first Task's
	// reservation or join the two free intervals across it.
	second := slotRequest(t, 40)
	second.TaskID = id.UUID{15: 2}
	next, err := AllocateFirstSlot(second, got.Remaining)
	if err != nil || next.Block == nil {
		t.Fatalf("second placement: %+v, %v", next, err)
	}
	checkSlotWindows(t, []Interval{*next.Block}, []Interval{slotWindow(10, 0, 10, 40)})
	checkSlotWindows(t, free, []Interval{slotWindow(9, 0, 11, 0)})
}

func TestSlotAllocationDistinguishesUnplacedWork(t *testing.T) {
	free := []Interval{slotWindow(9, 0, 9, 10)}
	tests := []struct {
		name    string
		request PlacementRequest
		want    PlacementReason
	}{
		{"missing", PlacementRequest{TaskID: id.UUID{15: 1}}, PlacementMissingEstimate},
		{"explicit zero", slotRequest(t, 0), PlacementZeroDuration},
		{"too long", slotRequest(t, 11), PlacementNoCapacity},
		{"blocked", PlacementRequest{
			TaskID: id.UUID{15: 1}, DependencyBlocked: true,
		}, PlacementDependencyBlocked},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AllocateFirstSlot(tc.request, free)
			if err != nil || got.Reason != tc.want || got.Block != nil {
				t.Fatalf("got %+v, %v; want %s", got, err, tc.want)
			}
			checkSlotWindows(t, got.Remaining, free)
			got.Remaining[0].End = slotTime(9, 1)
			if !free[0].End.Equal(slotTime(9, 10)) {
				t.Fatal("returned capacity shares mutable storage with the caller")
			}
		})
	}
}

func TestSlotAllocationTouchingWindowsAndRangeEstimate(t *testing.T) {
	request := slotRequest(t, 1)
	estimate, err := taskdomain.NewDurationEstimate(10, 20, 35)
	if err != nil {
		t.Fatal(err)
	}
	request.Estimate = estimate
	got, err := AllocateFirstSlot(request, []Interval{
		slotWindow(9, 0, 9, 10),
		slotWindow(9, 10, 9, 20),
	})
	if err != nil || got.Block == nil || got.Reason != PlacementScheduled {
		t.Fatalf("expected adjacent capacity to fit likely duration: %+v, %v", got, err)
	}
	checkSlotWindows(t, []Interval{*got.Block}, []Interval{slotWindow(9, 0, 9, 20)})
	if len(got.Remaining) != 0 {
		t.Fatalf("expected exact fit, got remaining capacity %v", got.Remaining)
	}
	if *estimate.MinimumMinutes != 10 || *estimate.MaximumMinutes != 35 {
		t.Fatal("allocation changed the canonical estimate bounds")
	}
}

func TestSlotAllocationRejectsMalformedCapacity(t *testing.T) {
	request := slotRequest(t, 5)
	for _, free := range [][]Interval{
		{{}},
		{slotWindow(10, 0, 9, 0)},
		{slotWindow(9, 0, 10, 0), slotWindow(9, 59, 11, 0)},
		{slotWindow(10, 0, 11, 0), slotWindow(8, 0, 9, 0)},
	} {
		if _, err := AllocateFirstSlot(request, free); err == nil {
			t.Fatalf("accepted malformed capacity %v", free)
		}
	}

	zero := time.Time{}
	request.Deadline = &zero
	if _, err := AllocateFirstSlot(request, nil); err == nil {
		t.Fatal("accepted a supplied zero deadline")
	}
}

func TestSlotAllocationUsesElapsedTimeThroughDSTFallback(t *testing.T) {
	// New York's two 01:30 readings are one real hour apart.
	start, err := time.Parse(time.RFC3339, "2026-11-01T01:30:00-04:00")
	if err != nil {
		t.Fatal(err)
	}
	end, err := time.Parse(time.RFC3339, "2026-11-01T01:30:00-05:00")
	if err != nil {
		t.Fatal(err)
	}

	got, err := AllocateFirstSlot(slotRequest(t, 60), []Interval{{Start: start, End: end}})
	if err != nil || got.Block == nil {
		t.Fatalf("expected one hour of elapsed capacity: %+v, %v", got, err)
	}
	if got.Block.Start.Location() != time.UTC || got.Block.End.Location() != time.UTC ||
		got.Block.End.Sub(got.Block.Start) != time.Hour {
		t.Fatalf("unexpected UTC block: %+v", got.Block)
	}
}
