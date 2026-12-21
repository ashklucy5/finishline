package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecuteAvailabilityHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"availability"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatalf("execute availability help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Availability Commands",
		"availability create",
		"availability list",
		"availability show RULE_ID",
		"availability update RULE_ID",
		"availability archive RULE_ID --revision N",
		"availability restore RULE_ID --revision N",
		"Asia/Tokyo",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("availability help missing %q", expected)
		}
	}
}

func TestExecuteRootHelpIncludesAvailability(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"help"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatalf("execute root help: %v", err)
	}

	if !strings.Contains(stdout.String(), "availability <command>") {
		t.Fatal("root help does not include Availability")
	}
}

func TestExecuteAvailabilityCreateRequiresWeekday(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"availability", "create"},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--weekday is required") {
		t.Fatalf("got %v, want missing weekday validation", err)
	}
}

func TestExecuteAvailabilityCreateRejectsUnknownWeekday(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"availability", "create",
			"--weekday", "funday",
			"--start-time", "09:00",
			"--end-time", "17:00",
			"--time-zone", "Asia/Tokyo",
			"--effective-from", "2026-12-07",
		},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "invalid weekday") {
		t.Fatalf("got %v, want invalid weekday validation", err)
	}
}

func TestExecuteAvailabilityCreateRejectsInvalidDate(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"availability", "create",
			"--weekday", "mon",
			"--start-time", "09:00",
			"--end-time", "17:00",
			"--time-zone", "Asia/Tokyo",
			"--effective-from", "2026-02-30",
		},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "invalid availability effective date") {
		t.Fatalf("got %v, want invalid effective date validation", err)
	}
}

func TestExecuteAvailabilityCreateRejectsInvalidTimeZone(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"availability", "create",
			"--weekday", "mon",
			"--start-time", "09:00",
			"--end-time", "17:00",
			"--time-zone", "Mars/Olympus_Mons",
			"--effective-from", "2026-12-07",
		},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "invalid availability IANA time zone") {
		t.Fatalf("got %v, want invalid IANA time zone validation", err)
	}
}

func TestExecuteAvailabilityShowRejectsInvalidID(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"availability", "show", "invalid-id"},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "invalid availability rule ID") {
		t.Fatalf("got %v, want invalid availability rule ID validation", err)
	}
}

func TestExecuteAvailabilityUpdateRequiresRevision(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"availability", "update",
			"01a23d8f-ed61-7937-a1fe-96486a980fbd",
		},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want missing revision validation", err)
	}
}

func TestExecuteAvailabilityArchiveRequiresRevision(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"availability", "archive",
			"01a23d8f-ed61-7937-a1fe-96486a980fbd",
		},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want missing revision validation", err)
	}
}

func TestExecuteAvailabilityRestoreRequiresRevision(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"availability", "restore",
			"01a23d8f-ed61-7937-a1fe-96486a980fbd",
		},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want missing revision validation", err)
	}
}

func TestExecuteAvailabilityListRejectsInvalidPagination(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "limit too high",
			args: []string{"availability", "list", "--limit", "201"},
			want: "--limit must be between 1 and 200",
		},
		{
			name: "negative offset",
			args: []string{"availability", "list", "--offset", "-1"},
			want: "--offset cannot be negative",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeWithIO(test.args, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
}

func TestExecuteAvailabilityRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"availability", "unknown"},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "unknown availability command") {
		t.Fatalf("got %v, want unknown availability command error", err)
	}
}
