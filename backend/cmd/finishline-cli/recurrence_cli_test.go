package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecuteRecurrenceHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"recurrence"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute recurrence help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Recurrence Commands",
		"recurrence create",
		"recurrence list",
		"recurrence show SERIES_ID",
		"recurrence pause",
		"recurrence resume",
		"recurrence stop",
		"recurrence generate",
		"recurrence occurrences",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("recurrence help missing %q", expected)
		}
	}
}

func TestExecuteRecurrenceCreateRequiresTemplateTaskID(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"recurrence", "create"},
		&stdout,
		&stderr,
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--template-task-id is required") {
		t.Fatalf("got %v, want missing template Task ID validation", err)
	}
}

func TestExecuteRecurrenceCreateRejectsUnknownWeekday(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"recurrence", "create",
			"--template-task-id", "01a23d8f-ed61-7937-a1fe-96486a980fbd",
			"--frequency", "weekly",
			"--weekdays", "funday",
			"--start-date", "2026-12-05",
			"--local-time", "09:00",
			"--time-zone", "UTC",
		},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "invalid weekday") {
		t.Fatalf("got %v, want invalid weekday validation", err)
	}
}

func TestExecuteRecurrenceShowRejectsInvalidID(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"recurrence", "show", "invalid-id"},
		&stdout,
		&stderr,
	)

	if err == nil ||
		!strings.Contains(err.Error(), "invalid recurrence series ID") {
		t.Fatalf("got %v, want invalid series ID validation", err)
	}
}

func TestExecuteRecurrenceGenerateRequiresSeriesID(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"recurrence", "generate"},
		&stdout,
		&stderr,
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--series-id is required") {
		t.Fatalf("got %v, want missing series ID validation", err)
	}
}

func TestExecuteRecurrenceGenerateRequiresRevision(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"recurrence", "generate",
			"--series-id", "01a23d8f-ed61-7937-a1fe-96486a980fbd",
		},
		&stdout,
		&stderr,
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want missing revision validation", err)
	}
}

func TestExecuteRecurrenceRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"recurrence", "unknown"},
		&stdout,
		&stderr,
	)

	if err == nil ||
		!strings.Contains(err.Error(), "unknown recurrence command") {
		t.Fatalf("got %v, want unknown recurrence command error", err)
	}
}
