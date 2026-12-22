package workingtime

import (
	"testing"
	"time"
)

func TestFreeIntervalsOverlappingRules(t *testing.T) {
	start := time.Date(
		2026, 12, 22, 9, 0, 0, 0, time.UTC,
	)

	horizon := Interval{
		Start: start,
		End:   start.Add(8 * time.Hour),
	}

	rules := []Rule{
		{
			Weekday:       time.Tuesday,
			StartTime:     "09:00",
			EndTime:       "13:00",
			TimeZone:      "UTC",
			EffectiveFrom: "2026-01-01",
		},
		{
			Weekday:       time.Tuesday,
			StartTime:     "12:00",
			EndTime:       "17:00",
			TimeZone:      "UTC",
			EffectiveFrom: "2026-01-01",
		},
	}

	busy := []Interval{
		{
			Start: start.Add(time.Hour),
			End:   start.Add(3 * time.Hour),
		},
		{
			Start: start.Add(2 * time.Hour),
			End:   start.Add(4 * time.Hour),
		},
	}

	free, err := FreeIntervals(horizon, rules, busy)
	if err != nil {
		t.Fatal(err)
	}

	if len(free) != 2 {
		t.Fatalf("unexpected intervals: %#v", free)
	}

	var total time.Duration

	for _, window := range free {
		total += window.End.Sub(window.Start)
	}

	if total != 5*time.Hour {
		t.Fatalf("unexpected free capacity: %v", total)
	}
}

func TestFreeIntervalsDaylightSaving(t *testing.T) {
	cases := []struct {
		name     string
		start    time.Time
		end      time.Time
		from     string
		to       string
		expected time.Duration
	}{
		{
			name: "spring transition",
			start: time.Date(
				2026, 3, 8, 5, 0, 0, 0, time.UTC,
			),
			end: time.Date(
				2026, 3, 9, 4, 0, 0, 0, time.UTC,
			),
			from:     "01:00",
			to:       "04:00",
			expected: 2 * time.Hour,
		},
		{
			name: "autumn transition",
			start: time.Date(
				2026, 11, 1, 4, 0, 0, 0, time.UTC,
			),
			end: time.Date(
				2026, 11, 2, 5, 0, 0, 0, time.UTC,
			),
			from:     "01:00",
			to:       "02:00",
			expected: 2 * time.Hour,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			free, err := FreeIntervals(
				Interval{
					Start: tc.start,
					End:   tc.end,
				},
				[]Rule{
					{
						Weekday:       time.Sunday,
						StartTime:     tc.from,
						EndTime:       tc.to,
						TimeZone:      "America/New_York",
						EffectiveFrom: "2026-01-01",
					},
				},
				nil,
			)
			if err != nil {
				t.Fatal(err)
			}

			var total time.Duration

			for _, window := range free {
				total += window.End.Sub(window.Start)
			}

			if total != tc.expected {
				t.Fatalf(
					"capacity = %v, want %v",
					total,
					tc.expected,
				)
			}
		})
	}
}

func TestFreeIntervalsWithoutAvailability(t *testing.T) {
	start := time.Date(
		2026, 12, 22, 9, 0, 0, 0, time.UTC,
	)

	free, err := FreeIntervals(
		Interval{
			Start: start,
			End:   start.Add(time.Hour),
		},
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(free) != 0 {
		t.Fatal("capacity was invented without availability")
	}
}
