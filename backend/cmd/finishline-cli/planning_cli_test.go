package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

const planningTestID = "01a2332e-d810-7294-acfa-92d95cfbb6df"

func TestMilestoneCLIHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeMilestone(
		[]string{"help"},
		cliOptions{},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		"FINISHLINE Milestone Commands",
		"milestone create",
		"milestone list",
		"milestone show",
		"milestone update",
		"milestone status",
		"milestone archive",
		"milestone restore",
		"planned",
		"in_progress",
		"completed",
		"missed",
		"cancelled",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("milestone help missing %q", expected)
		}
	}
}

func TestDeliverableCLIHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeDeliverable(
		[]string{"help"},
		cliOptions{},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		"FINISHLINE Deliverable Commands",
		"deliverable create",
		"deliverable list",
		"deliverable show",
		"deliverable update",
		"deliverable status",
		"deliverable archive",
		"deliverable restore",
		"accepted",
		"rejected",
		"--acceptance-criteria",
		"--clear-milestone",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("deliverable help missing %q", expected)
		}
	}
}

func TestRootHelpIncludesPlanningCommands(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"help"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		"milestone <command>",
		"deliverable <command>",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("root help missing %q", expected)
		}
	}
}

func TestMilestoneCreateValidatesRequiredFields(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeMilestone(
		[]string{"create"},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--project-id is required") {
		t.Fatalf("got %v, want project ID validation error", err)
	}
}

func TestMilestoneCreateRequiresSequence(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeMilestone(
		[]string{
			"create",
			"--project-id", planningTestID,
			"--title", "Test milestone",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--sequence is required") {
		t.Fatalf("got %v, want sequence validation error", err)
	}
}

func TestMilestoneUpdateRequiresRevision(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeMilestone(
		[]string{
			"update",
			planningTestID,
			"--title", "Updated milestone",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want revision validation error", err)
	}
}

func TestMilestoneStatusRequiresTargetStatus(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeMilestone(
		[]string{
			"status",
			planningTestID,
			"--revision", "1",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--to is required") {
		t.Fatalf("got %v, want target status validation error", err)
	}
}

func TestMilestoneUpdateRejectsConflictingDateFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeMilestone(
		[]string{
			"update",
			planningTestID,
			"--revision", "1",
			"--target-at", "2027-01-15",
			"--clear-target-at",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "cannot be used together") {
		t.Fatalf("got %v, want conflicting date flags error", err)
	}
}

func TestDeliverableCreateRequiresProject(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeDeliverable(
		[]string{
			"create",
			"--title", "Test deliverable",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--project-id is required") {
		t.Fatalf("got %v, want project ID validation error", err)
	}
}

func TestDeliverableListRequiresExactlyOneParent(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "no parent",
			args: []string{"list"},
		},
		{
			name: "both parents",
			args: []string{
				"list",
				"--project-id", planningTestID,
				"--milestone-id", planningTestID,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeDeliverable(
				test.args,
				cliOptions{},
				&stdout,
				&stderr,
			)

			if err == nil || !strings.Contains(err.Error(), "exactly one") {
				t.Fatalf("got %v, want exactly-one-parent validation error", err)
			}
		})
	}
}

func TestDeliverableUpdateRequiresRevision(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeDeliverable(
		[]string{
			"update",
			planningTestID,
			"--title", "Updated deliverable",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want revision validation error", err)
	}
}

func TestDeliverableStatusRequiresTargetStatus(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeDeliverable(
		[]string{
			"status",
			planningTestID,
			"--revision", "1",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--to is required") {
		t.Fatalf("got %v, want target status validation error", err)
	}
}

func TestDeliverableUpdateRejectsConflictingMilestoneFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeDeliverable(
		[]string{
			"update",
			planningTestID,
			"--revision", "1",
			"--milestone-id", planningTestID,
			"--clear-milestone",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "cannot be used together") {
		t.Fatalf("got %v, want conflicting milestone flags error", err)
	}
}

func TestParsePlanningDate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
	}{
		{
			name:  "date only",
			input: "2027-01-15",
			want:  time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "RFC3339 UTC",
			input: "2027-01-15T18:30:00Z",
			want:  time.Date(2027, 1, 15, 18, 30, 0, 0, time.UTC),
		},
		{
			name:  "RFC3339 with offset",
			input: "2027-01-16T00:30:00+06:00",
			want:  time.Date(2027, 1, 15, 18, 30, 0, 0, time.UTC),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parsePlanningDate(test.input)
			if err != nil {
				t.Fatal(err)
			}

			if got == nil || !got.Equal(test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestParsePlanningDateAcceptsEmptyValue(t *testing.T) {
	got, err := parsePlanningDate("")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected nil date for empty input")
	}
}

func TestParsePlanningDateRejectsInvalidValue(t *testing.T) {
	_, err := parsePlanningDate("not-a-date")
	if err == nil {
		t.Fatal("expected invalid date error")
	}
}

func TestPlanningEntityFlagsRequireID(t *testing.T) {
	fs := newPlanningFlagSet("milestone show", &bytes.Buffer{})

	_, parsed, err := parsePlanningEntityFlags(fs, nil)

	if err == nil || parsed {
		t.Fatalf("got parsed=%t, err=%v; expected missing ID error", parsed, err)
	}
}

func TestPlanningEntityFlagsParseIDBeforeRevision(t *testing.T) {
	fs := newPlanningFlagSet("milestone update", &bytes.Buffer{})
	revision := fs.Int64("revision", 0, "Expected revision")

	entityID, parsed, err := parsePlanningEntityFlags(
		fs,
		[]string{
			planningTestID,
			"--revision", "3",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed {
		t.Fatal("expected flags to be parsed")
	}
	if entityID.String() != planningTestID {
		t.Fatalf("entity ID = %s", entityID.String())
	}
	if *revision != 3 {
		t.Fatalf("revision = %d, want 3", *revision)
	}
}
