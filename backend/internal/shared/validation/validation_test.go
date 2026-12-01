package validation

import (
	"errors"
	"testing"
	"time"
)

func requireViolation(
	t *testing.T,
	err error,
	field string,
	rule string,
) {
	t.Helper()

	if err == nil {
		t.Fatal("expected validation error")
	}

	var validationError *Error

	if !errors.As(err, &validationError) {
		t.Fatalf(
			"error type = %T, want *validation.Error",
			err,
		)
	}

	violations := validationError.Violations()

	if len(violations) != 1 {
		t.Fatalf("got %d violations, want 1", len(violations))
	}

	if violations[0].Field != field ||
		violations[0].Rule != rule {
		t.Fatalf(
			"unexpected violation: %#v",
			violations[0],
		)
	}
}

func TestRequired(t *testing.T) {
	if err := Required("title", "FINISHLINE"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err := Required("title", "  \t\n ")

	requireViolation(
		t,
		err,
		"title",
		"is required",
	)
}

func TestMaxRunesCountsUnicodeCharacters(t *testing.T) {
	if err := MaxRunes("title", "東京", 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err := MaxRunes("title", "東京駅", 2)

	requireViolation(
		t,
		err,
		"title",
		"must contain at most 2 characters",
	)
}

func TestMaxRunesRejectsNegativeLimit(t *testing.T) {
	if err := MaxRunes("title", "x", -1); err == nil {
		t.Fatal("negative maximum should be rejected")
	}
}

func TestOneOf(t *testing.T) {
	if err := OneOf(
		"status",
		"active",
		"planning",
		"active",
		"completed",
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err := OneOf(
		"status",
		"unknown",
		"planning",
		"active",
	)

	requireViolation(
		t,
		err,
		"status",
		"must be one of: planning, active",
	)
}

func TestPositiveInt64(t *testing.T) {
	if err := PositiveInt64("revision", 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, value := range []int64{0, -1} {
		if err := PositiveInt64("revision", value); err == nil {
			t.Fatalf("value %d should be rejected", value)
		}
	}
}

func TestDateRange(t *testing.T) {
	start := time.Date(
		2026, time.November, 30,
		0, 0, 0, 0, time.UTC,
	)

	end := start.Add(24 * time.Hour)

	if err := DateRange(
		"start_date",
		&start,
		"target_date",
		&end,
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	equal := start

	if err := DateRange(
		"start_date",
		&start,
		"target_date",
		&equal,
	); err != nil {
		t.Fatalf("equal dates should be accepted: %v", err)
	}

	err := DateRange(
		"start_date",
		&end,
		"target_date",
		&start,
	)

	requireViolation(
		t,
		err,
		"target_date",
		"must not be earlier than start_date",
	)
}

func TestDateRangeAllowsOptionalEndpoint(t *testing.T) {
	start := time.Now().UTC()

	if err := DateRange(
		"start_date",
		&start,
		"target_date",
		nil,
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestViolationsReturnsCopy(t *testing.T) {
	validationError := New(
		Violation{
			Field: "title",
			Rule:  "is required",
		},
	)

	violations := validationError.Violations()
	violations[0].Field = "changed"

	if got := validationError.Violations()[0].Field; got != "title" {
		t.Fatalf("internal violation was mutated: %q", got)
	}
}
