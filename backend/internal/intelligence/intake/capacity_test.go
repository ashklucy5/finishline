package intake

import (
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

func TestCaptureCapacitySubtractsOverlappingCommitments(t *testing.T) {
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	through := at.Add(3 * time.Hour)
	target := at.Add(150 * time.Minute)
	free := []scheduling.Interval{{Start: at, End: through}}
	reserved := []scheduling.Interval{
		{Start: at.Add(30 * time.Minute), End: at.Add(90 * time.Minute)},
		{Start: at.Add(60 * time.Minute), End: at.Add(120 * time.Minute)},
	}
	estimate := 100
	got := AssessCapacity(at, through, target, true, free, reserved, &estimate)
	if got.Assessment != "estimated_capacity_shortfall" || got.CalendarFreeMinutes == nil ||
		*got.CalendarFreeMinutes != 150 || got.UnreservedMinutes == nil ||
		*got.UnreservedMinutes != 60 || got.ShortfallMinutes == nil || *got.ShortfallMinutes != 40 {
		t.Fatalf("incorrect shared capacity: %+v", got)
	}
	if !free[0].End.Equal(through) || *got.RemainingEstimateMinutes != estimate {
		t.Fatal("mutated shared capacity input")
	}
	estimate = 40
	if *got.RemainingEstimateMinutes != 100 {
		t.Fatal("report aliases mutable estimate")
	}
	fits := AssessCapacity(at, through, target, true, free, reserved, &estimate)
	if fits.Assessment != "within_shared_capacity_only" || fits.ShortfallMinutes != nil {
		t.Fatalf("incorrect fit assessment: %+v", fits)
	}
}

func TestCaptureCapacityUnknownAndPartial(t *testing.T) {
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	through := at.Add(3 * time.Hour)
	estimate := 60
	cases := []struct {
		name       string
		target     time.Time
		configured bool
		effort     *int
		want       string
	}{
		{"elapsed", at, true, &estimate, "deadline_elapsed"},
		{"unconfigured", through, false, &estimate, "availability_unknown"},
		{"partial", through.Add(time.Hour), true, &estimate, "partial_horizon"},
		{"unknown", through, true, nil, "remaining_effort_unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := AssessCapacity(at, through, tc.target, tc.configured, nil, nil, tc.effort)
			if got.Assessment != tc.want || got.ShortfallMinutes != nil {
				t.Fatalf("misrepresented unavailable evidence: %+v", got)
			}
		})
	}
}
