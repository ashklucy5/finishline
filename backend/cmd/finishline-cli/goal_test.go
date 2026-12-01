package main

import (
	"bytes"
	"testing"
	"time"

	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
)

func TestParseGoalDate(t *testing.T) {
	got, err := parseGoalDate("2027-01-15")
	if err != nil {
		t.Fatalf("parse goal date: %v", err)
	}

	if got == nil {
		t.Fatal("expected parsed date")
	}

	expected := time.Date(
		2027,
		time.January,
		15,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	if !got.Equal(expected) {
		t.Fatalf("got %v, want %v", got, expected)
	}
}

func TestParseGoalDateAllowsEmptyValue(t *testing.T) {
	got, err := parseGoalDate("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != nil {
		t.Fatal("expected nil date")
	}
}

func TestParseGoalDateRejectsInvalidFormat(t *testing.T) {
	invalid := []string{
		"15-01-2027",
		"2027/01/15",
		"2027-02-30",
		"not-a-date",
	}

	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := parseGoalDate(value); err == nil {
				t.Fatalf("expected error for %q", value)
			}
		})
	}
}

func TestParseGoalPriority(t *testing.T) {
	for value := 1; value <= 5; value++ {
		if _, err := parseGoalPriority(value); err != nil {
			t.Errorf(
				"priority %d should be valid: %v",
				value,
				err,
			)
		}
	}
}

func TestParseGoalPriorityRejectsInvalidValues(t *testing.T) {
	for _, value := range []int{-1, 0, 6, 100} {
		if _, err := parseGoalPriority(value); err == nil {
			t.Errorf(
				"priority %d should be rejected",
				value,
			)
		}
	}
}

func TestFormatGoalDate(t *testing.T) {
	if got := formatGoalDate(nil); got != "-" {
		t.Fatalf("got %q, want %q", got, "-")
	}

	value := time.Date(
		2027,
		time.January,
		15,
		12,
		30,
		0,
		0,
		time.UTC,
	)

	if got := formatGoalDate(&value); got != "2027-01-15" {
		t.Fatalf("unexpected date: %q", got)
	}
}

func TestGoalFlagWasSet(t *testing.T) {
	var output bytes.Buffer

	fs := newGoalFlagSet(
		"goal test",
		&output,
	)

	title := fs.String("title", "", "Goal title")

	if err := fs.Parse([]string{"--title", "Complete degree"}); err != nil {
		t.Fatal(err)
	}

	if !goalFlagWasSet(fs, "title") {
		t.Fatal("title flag should be detected")
	}

	if *title != "Complete degree" {
		t.Fatalf("unexpected title: %q", *title)
	}

	if goalFlagWasSet(fs, "outcome") {
		t.Fatal("unset outcome flag should not be detected")
	}
}

func TestGoalStatusValues(t *testing.T) {
	valid := []goalsmodule.GoalStatus{
		"draft",
		"active",
		"paused",
		"completed",
		"cancelled",
	}

	for _, status := range valid {
		if !status.IsValid() {
			t.Errorf("status %q should be valid", status)
		}
	}

	if goalsmodule.GoalStatus("invalid").IsValid() {
		t.Fatal("invalid goal status should be rejected")
	}
}

func TestGoalCreateRequiresLifeArea(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeGoalCreate(
		[]string{"--title", "Complete degree"},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected missing life area error")
	}
}

func TestGoalUpdateRequiresRevision(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeGoalUpdate(
		[]string{
			"01a2332e-d810-7294-acfa-92d95cfbb6df",
			"--title",
			"Updated title",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected missing revision error")
	}
}

func TestGoalUpdateRejectsConflictingTargetDateFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeGoalUpdate(
		[]string{
			"01a2332e-d810-7294-acfa-92d95cfbb6df",
			"--revision",
			"1",
			"--target-date",
			"2027-01-15",
			"--clear-target-date",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected conflicting target date flags error")
	}
}
