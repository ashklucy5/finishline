package parsing

import (
	"errors"
	"testing"
	"time"

	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

func testContext() Context {
	location := time.FixedZone("UTC+9", 9*60*60)

	return Context{
		ReferenceTime: time.Date(
			2026, time.December, 8,
			18, 30, 0, 0,
			location,
		),
		Location: location,
	}
}

func TestParseAbsoluteCalendarDate(t *testing.T) {
	result, err := ParseDateTime("2026-12-12", Context{})
	if err != nil {
		t.Fatal(err)
	}

	if result.Kind() != TemporalDate ||
		result.ValueType() != facts.ValueTypeDate {
		t.Fatal("expected date-only result")
	}

	date, ok := result.CalendarDate()

	if !ok || date.String() != "2026-12-12" {
		t.Fatalf("date = %q, valid = %v", date.String(), ok)
	}

	if _, ok := result.Timestamp(); ok {
		t.Fatal("date-only value must not expose a timestamp")
	}
}

func TestParseRFC3339Timestamp(t *testing.T) {
	result, err := ParseDateTime(
		"2026-12-12T09:30:00+09:00",
		Context{},
	)
	if err != nil {
		t.Fatal(err)
	}

	timestamp, ok := result.Timestamp()
	if !ok {
		t.Fatal("expected timestamp result")
	}

	expected := time.Date(
		2026, time.December, 12,
		0, 30, 0, 0,
		time.UTC,
	)

	if !timestamp.Equal(expected) {
		t.Fatalf("timestamp = %v, want %v", timestamp, expected)
	}

	if timestamp.Location() != time.UTC {
		t.Fatal("timestamp was not normalized to UTC")
	}
}

func TestParseLocalDateTime(t *testing.T) {
	context := testContext()

	result, err := ParseDateTime(
		"2026-12-12 09:30",
		context,
	)
	if err != nil {
		t.Fatal(err)
	}

	timestamp, ok := result.Timestamp()
	if !ok {
		t.Fatal("expected timestamp result")
	}

	local := timestamp.In(context.Location)

	if local.Year() != 2026 ||
		local.Month() != time.December ||
		local.Day() != 12 ||
		local.Hour() != 9 ||
		local.Minute() != 30 {
		t.Fatalf("local timestamp = %v", local)
	}
}

func TestParseRelativeDates(t *testing.T) {
	context := testContext()

	tests := []struct {
		input string
		want  string
	}{
		{"today", "2026-12-08"},
		{"tomorrow", "2026-12-09"},
		{"yesterday", "2026-12-07"},
		{"in 2 days", "2026-12-10"},
		{"in 2 weeks", "2026-12-22"},
		{"next monday", "2026-12-14"},
		{"next tuesday", "2026-12-15"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result, err := ParseDateTime(test.input, context)
			if err != nil {
				t.Fatal(err)
			}

			date, ok := result.CalendarDate()
			if !ok {
				t.Fatal("expected date-only result")
			}

			if date.String() != test.want {
				t.Fatalf("date = %s, want %s", date.String(), test.want)
			}
		})
	}
}

func TestNextWeekdayMeansNextOccurrence(t *testing.T) {
	context := testContext()

	result, err := ParseDateTime("next tuesday", context)
	if err != nil {
		t.Fatal(err)
	}

	date, ok := result.CalendarDate()
	if !ok {
		t.Fatal("expected date")
	}

	if date.String() != "2026-12-15" {
		t.Fatalf("date = %s, want 2026-12-15", date.String())
	}
}

func TestParseRelativeElapsedTime(t *testing.T) {
	context := testContext()

	tests := []struct {
		input string
		want  time.Time
	}{
		{
			"in 2 hours",
			context.ReferenceTime.Add(2 * time.Hour),
		},
		{
			"in 30 minutes",
			context.ReferenceTime.Add(30 * time.Minute),
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result, err := ParseDateTime(test.input, context)
			if err != nil {
				t.Fatal(err)
			}

			timestamp, ok := result.Timestamp()
			if !ok || !timestamp.Equal(test.want) {
				t.Fatalf("timestamp = %v, want %v", timestamp, test.want)
			}
		})
	}
}

func TestParseRelativeDateWithClockTime(t *testing.T) {
	context := testContext()

	tests := []struct {
		input string
		day   int
		hour  int
	}{
		{"tomorrow at 3pm", 9, 15},
		{"today at 09:30", 8, 9},
		{"next monday at 10:15am", 14, 10},
		{"2026-12-12 at 18:45", 12, 18},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result, err := ParseDateTime(test.input, context)
			if err != nil {
				t.Fatal(err)
			}

			timestamp, ok := result.Timestamp()
			if !ok {
				t.Fatal("expected timestamp")
			}

			local := timestamp.In(context.Location)

			if local.Day() != test.day ||
				local.Hour() != test.hour {
				t.Fatalf("local timestamp = %v", local)
			}
		})
	}
}

func TestParseNowUsesReferenceTime(t *testing.T) {
	context := testContext()

	result, err := ParseDateTime("now", context)
	if err != nil {
		t.Fatal(err)
	}

	timestamp, ok := result.Timestamp()

	if !ok || !timestamp.Equal(context.ReferenceTime) {
		t.Fatal("now did not preserve the supplied reference time")
	}
}

func TestRelativeExpressionsRequireExplicitContext(t *testing.T) {
	if _, err := ParseDateTime("tomorrow", Context{}); !errors.Is(err, ErrReferenceTimeRequired) {
		t.Fatalf("error = %v", err)
	}

	if _, err := ParseDateTime(
		"tomorrow",
		Context{ReferenceTime: time.Now()},
	); !errors.Is(err, ErrLocationRequired) {
		t.Fatalf("error = %v", err)
	}

	if _, err := ParseDateTime(
		"2026-12-12 09:30",
		Context{},
	); !errors.Is(err, ErrLocationRequired) {
		t.Fatalf("error = %v", err)
	}
}

func TestParseDateTimeRejectsInvalidAndUnsupportedExpressions(t *testing.T) {
	tests := []struct {
		input string
		want  error
	}{
		{"", ErrEmptyInput},
		{"2026-02-29", ErrInvalidDateTime},
		{"2026-12-12T99:30:00+09:00", ErrInvalidDateTime},
		{"2026-12-12 25:00", ErrInvalidLocalTime},
		{"next month", ErrUnsupportedDateTimeGrammar},
		{"sometime next week", ErrUnsupportedDateTimeGrammar},
		{"December 12", ErrUnsupportedDateTimeGrammar},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			_, err := ParseDateTime(test.input, testContext())

			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestParseDurationMinutes(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"90m", 90},
		{"90 minutes", 90},
		{"1h", 60},
		{"1 hour", 60},
		{"1h 30m", 90},
		{"1h30m", 90},
		{"1 hour 30 minutes", 90},
		{"1 hour and 30 minutes", 90},
		{"0m", 0},
		{"0 hours", 0},
		{"2h 15m", 135},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result, err := ParseDurationMinutes(test.input)
			if err != nil {
				t.Fatal(err)
			}

			if result != test.want {
				t.Fatalf("duration = %d, want %d", result, test.want)
			}
		})
	}
}

func TestParseDurationRejectsUnsupportedGrammar(t *testing.T) {
	tests := []string{
		"",
		"90",
		"-30m",
		"1.5h",
		"2 days",
		"1h 90m",
		"30m 1h",
		"1h 30m 15m",
		"1h garbage",
		"one hour",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := ParseDurationMinutes(input); err == nil {
				t.Fatalf("expected rejection for %q", input)
			}
		})
	}
}

func TestParseDurationEstimate(t *testing.T) {
	likely, err := ParseDurationEstimate("90 minutes")
	if err != nil {
		t.Fatal(err)
	}

	if likely.MinimumMinutes != nil ||
		likely.LikelyMinutes == nil ||
		*likely.LikelyMinutes != 90 ||
		likely.MaximumMinutes != nil {
		t.Fatal("likely-only estimate was not preserved")
	}

	rangeEstimate, err := ParseDurationEstimate(
		"30m / 45m / 60m",
	)
	if err != nil {
		t.Fatal(err)
	}

	if rangeEstimate.MinimumMinutes == nil ||
		rangeEstimate.LikelyMinutes == nil ||
		rangeEstimate.MaximumMinutes == nil {
		t.Fatal("three-point estimate is incomplete")
	}

	if *rangeEstimate.MinimumMinutes != 30 ||
		*rangeEstimate.LikelyMinutes != 45 ||
		*rangeEstimate.MaximumMinutes != 60 {
		t.Fatal("three-point estimate values are incorrect")
	}
}

func TestParseDurationEstimateRejectsIncompleteAndInvalidRanges(t *testing.T) {
	tests := []string{
		"30m / 60m",
		"60m / 30m / 90m",
		"30m / 90m / 60m",
		"30m / 45m / 60m / 90m",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDurationEstimate(input)
			if err == nil {
				t.Fatalf("expected rejection for %q", input)
			}
		})
	}
}

func TestParsePriority(t *testing.T) {
	tests := []struct {
		input string
		want  Priority
	}{
		{"1", 1},
		{"2", 2},
		{"3", 3},
		{"4", 4},
		{"5", 5},
		{"P1", 1},
		{"p3", 3},
		{"priority 4", 4},
		{"PRIORITY 5", 5},
		{"priority p2", 2},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			result, err := ParsePriority(test.input)
			if err != nil {
				t.Fatal(err)
			}

			if result != test.want {
				t.Fatalf("priority = %d, want %d", result, test.want)
			}
		})
	}
}

func TestParsePriorityRejectsUnknownLabels(t *testing.T) {
	tests := []string{
		"",
		"0",
		"6",
		"P0",
		"P6",
		"high",
		"medium",
		"low",
		"urgent",
		"priority high",
		"3.5",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := ParsePriority(input); !errors.Is(err, ErrInvalidPriority) &&
				!errors.Is(err, ErrEmptyInput) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestParsePriorityReturnsExistingDomainTypes(t *testing.T) {
	taskPriority, err := ParseTaskPriority("P3")
	if err != nil {
		t.Fatal(err)
	}

	if taskPriority != taskdomain.TaskPriority3 ||
		!taskPriority.IsValid() {
		t.Fatal("invalid Task domain priority")
	}

	projectPriority, err := ParseProjectPriority("P4")
	if err != nil {
		t.Fatal(err)
	}

	if projectPriority != projectdomain.PriorityP4 ||
		!projectPriority.IsValid() {
		t.Fatal("invalid Project domain priority")
	}
}

func TestParseDeadlineKind(t *testing.T) {
	hard, err := ParseDeadlineKind("hard")
	if err != nil {
		t.Fatal(err)
	}

	if hard != taskdomain.DeadlineHard {
		t.Fatal("hard deadline was not preserved")
	}

	flexible, err := ParseDeadlineKind("FLEXIBLE")
	if err != nil {
		t.Fatal(err)
	}

	if flexible != taskdomain.DeadlineFlexible {
		t.Fatal("flexible deadline was not preserved")
	}

	if _, err := ParseDeadlineKind("probably hard"); !errors.Is(err, ErrInvalidDeadlineKind) {
		t.Fatalf("unexpected deadline classification error: %v", err)
	}
}

func TestParseDurationRejectsIntegerOverflow(t *testing.T) {
	tests := []string{
		"18446744073709551615h",
		"18446744073709551615m",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDurationMinutes(input)

			if !errors.Is(err, ErrDurationOverflow) {
				t.Fatalf(
					"error = %v, want ErrDurationOverflow",
					err,
				)
			}
		})
	}
}
