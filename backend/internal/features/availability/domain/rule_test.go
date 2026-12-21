package domain

import (
	"errors"
	"testing"
	"time"
)

func availabilityRule(
	t *testing.T,
	params AvailabilityRuleParams,
) *AvailabilityRule {
	t.Helper()

	rule, err := NewAvailabilityRule(params)
	if err != nil {
		t.Fatalf("NewAvailabilityRule: %v", err)
	}

	return rule
}

func TestNewAvailabilityRuleAndAppliesOnInclusiveEffectiveDates(
	t *testing.T,
) {
	until := "2026-12-31"

	rule := availabilityRule(t, AvailabilityRuleParams{
		Weekday:        time.Monday,
		StartTime:      "09:00",
		EndTime:        "17:00",
		TimeZone:       "America/New_York",
		EffectiveFrom:  "2026-01-01",
		EffectiveUntil: &until,
	})

	cases := []struct {
		date string
		want bool
	}{
		{date: "2026-01-05", want: true},
		{date: "2026-12-28", want: true},
		{date: "2026-01-06", want: false},
		{date: "2025-12-29", want: false},
		{date: "2027-01-04", want: false},
	}

	for _, test := range cases {
		got, err := rule.AppliesOn(test.date)

		if err != nil {
			t.Fatalf("AppliesOn(%q): %v", test.date, err)
		}

		if got != test.want {
			t.Fatalf(
				"AppliesOn(%q) = %t, want %t",
				test.date,
				got,
				test.want,
			)
		}
	}
}

func TestNewAvailabilityRuleRejectsInvalidFields(t *testing.T) {
	valid := AvailabilityRuleParams{
		Weekday:       time.Monday,
		StartTime:     "09:00",
		EndTime:       "17:00",
		TimeZone:      "UTC",
		EffectiveFrom: "2026-01-01",
	}

	cases := []struct {
		name string
		edit func(*AvailabilityRuleParams)
		want error
	}{
		{
			name: "weekday",
			edit: func(p *AvailabilityRuleParams) {
				p.Weekday = time.Weekday(7)
			},
			want: ErrInvalidAvailabilityWeekday,
		},
		{
			name: "invalid start time",
			edit: func(p *AvailabilityRuleParams) {
				p.StartTime = "9:00"
			},
			want: ErrInvalidAvailabilityTime,
		},
		{
			name: "invalid end time",
			edit: func(p *AvailabilityRuleParams) {
				p.EndTime = "17:60"
			},
			want: ErrInvalidAvailabilityTime,
		},
		{
			name: "same start and end",
			edit: func(p *AvailabilityRuleParams) {
				p.EndTime = "09:00"
			},
			want: ErrInvalidAvailabilityWindow,
		},
		{
			name: "reversed same-day window",
			edit: func(p *AvailabilityRuleParams) {
				p.StartTime, p.EndTime = "18:00", "09:00"
			},
			want: ErrInvalidAvailabilityWindow,
		},
		{
			name: "machine local zone",
			edit: func(p *AvailabilityRuleParams) {
				p.TimeZone = "Local"
			},
			want: ErrInvalidAvailabilityTimeZone,
		},
		{
			name: "unknown zone",
			edit: func(p *AvailabilityRuleParams) {
				p.TimeZone = "Mars/Olympus_Mons"
			},
			want: ErrInvalidAvailabilityTimeZone,
		},
		{
			name: "invalid effective from",
			edit: func(p *AvailabilityRuleParams) {
				p.EffectiveFrom = "2026-02-30"
			},
			want: ErrInvalidAvailabilityDate,
		},
		{
			name: "invalid effective until",
			edit: func(p *AvailabilityRuleParams) {
				value := "2026/12/31"
				p.EffectiveUntil = &value
			},
			want: ErrInvalidAvailabilityDate,
		},
		{
			name: "reversed effective range",
			edit: func(p *AvailabilityRuleParams) {
				value := "2025-12-31"
				p.EffectiveUntil = &value
			},
			want: ErrInvalidAvailabilityDateRange,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			params := valid
			test.edit(&params)

			_, err := NewAvailabilityRule(params)

			if !errors.Is(err, test.want) {
				t.Fatalf(
					"error = %v, want %v",
					err,
					test.want,
				)
			}
		})
	}
}

func TestAvailabilityRuleRejectsInvalidLocalCalendarDate(
	t *testing.T,
) {
	rule := availabilityRule(t, AvailabilityRuleParams{
		Weekday:       time.Monday,
		StartTime:     "09:00",
		EndTime:       "17:00",
		TimeZone:      "UTC",
		EffectiveFrom: "2026-01-01",
	})

	if _, err := rule.AppliesOn("2026-02-30"); !errors.Is(
		err,
		ErrInvalidAvailabilityDate,
	) {
		t.Fatalf("AppliesOn invalid date error = %v", err)
	}
}

func TestAvailabilityRuleCloneDoesNotShareEffectiveUntil(
	t *testing.T,
) {
	until := "2026-12-31"

	rule := availabilityRule(t, AvailabilityRuleParams{
		Weekday:        time.Monday,
		StartTime:      "09:00",
		EndTime:        "17:00",
		TimeZone:       "UTC",
		EffectiveFrom:  "2026-01-01",
		EffectiveUntil: &until,
	})

	cloned := rule.Clone()
	clonedUntil := cloned.EffectiveUntil()

	*clonedUntil = "2026-06-30"

	if got := *rule.EffectiveUntil(); got != "2026-12-31" {
		t.Fatalf(
			"original effective-until = %q, want unchanged value",
			got,
		)
	}
}
