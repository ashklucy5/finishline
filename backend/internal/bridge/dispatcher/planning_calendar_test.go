package dispatcher

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

func TestPlanningCalendarDayBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		zone     string
		date     string
		expected time.Duration
	}{
		{
			name:     "ordinary day",
			zone:     "Asia/Tokyo",
			date:     "2026-12-22",
			expected: 24 * time.Hour,
		},
		{
			name:     "spring daylight saving",
			zone:     "America/New_York",
			date:     "2026-03-08",
			expected: 23 * time.Hour,
		},
		{
			name:     "autumn daylight saving",
			zone:     "America/New_York",
			date:     "2026-11-01",
			expected: 25 * time.Hour,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loc, err := planningLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}

			window, err := planningDay(tc.date, loc)
			if err != nil {
				t.Fatal(err)
			}

			if elapsed := window.End.Sub(window.Start); elapsed != tc.expected {
				t.Fatalf(
					"day duration = %v, want %v",
					elapsed,
					tc.expected,
				)
			}

			if got := window.Start.In(loc).Format(planningDateFormat); got != tc.date {
				t.Fatalf("wrong local date: %s", got)
			}
		})
	}
}

func TestPlanningCalendarWallTime(t *testing.T) {
	loc, err := planningLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	for _, value := range []string{
		"2026-03-08 02:30",
		"2026-11-01 01:30",
		"2026-11-01T01:30:00+09:00",
		"invalid",
	} {
		if _, err := planningWall(value, loc); err == nil {
			t.Fatalf("accepted invalid or ambiguous time: %s", value)
		}
	}

	first, err := planningWall("2026-11-01T01:30:00-04:00", loc)
	if err != nil {
		t.Fatal(err)
	}

	second, err := planningWall("2026-11-01T01:30:00-05:00", loc)
	if err != nil {
		t.Fatal(err)
	}

	if second.Sub(first) != time.Hour {
		t.Fatal("repeated local hour was not distinguished")
	}
}

func TestPlanningCapacityDoesNotDoubleSubtract(t *testing.T) {
	start := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)

	free := []scheduling.Interval{
		{
			Start: start,
			End:   start.Add(8 * time.Hour),
		},
	}

	free = planningSubtract(
		free,
		start.Add(time.Hour),
		start.Add(3*time.Hour),
	)

	free = planningSubtract(
		free,
		start.Add(2*time.Hour),
		start.Add(4*time.Hour),
	)

	if got := planningMilliseconds(free); got != (5 * time.Hour).Milliseconds() {
		t.Fatalf("remaining capacity = %d", got)
	}

	if len(free) != 2 {
		t.Fatalf("unexpected free intervals: %#v", free)
	}

	remaining := planningFutureMilliseconds(
		free,
		start.Add(5*time.Hour),
	)

	if remaining != (3 * time.Hour).Milliseconds() {
		t.Fatalf("future capacity = %d", remaining)
	}
}

func TestPlanningConfirmationRequired(t *testing.T) {
	handlers := make(map[string]Handler)

	registerPlanningWorkspace(handlers, nil)

	for _, action := range []string{
		"planning.availability.write",
		"planning.calendar.write",
		"planning.proposal.create",
		"planning.proposal.approve",
	} {
		t.Run(action, func(t *testing.T) {
			_, err := handlers[action](
				context.Background(),
				json.RawMessage(`{"confirmed":false}`),
			)

			if err == nil {
				t.Fatal("mutation did not require confirmation")
			}

			if code := errorCode(err); code != protocol.CodeFailedPrecondition {
				t.Fatalf("unexpected error code: %s", code)
			}
		})
	}
}
