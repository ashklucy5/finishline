package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func executeCalendarTest(args ...string) error {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	return executeWithIO(
		args,
		&stdout,
		&stderr,
	)
}

func TestExecuteCalendarHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"calendar"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatalf("calendar help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Calendar Commands",
		"calendar create",
		"calendar list",
		"calendar show BLOCK_ID",
		"calendar update BLOCK_ID",
		"calendar archive BLOCK_ID",
		"calendar restore BLOCK_ID",
		"external_commitment",
		"protected_time",
		"Asia/Tokyo",
		"RFC3339",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("calendar help missing %q", expected)
		}
	}
}

func TestRootHelpIncludesCalendar(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"help"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(stdout.String(), "calendar <command>") {
		t.Fatal("root help does not include Calendar")
	}
}

func TestCalendarCreateRequiresFields(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "missing title",
			args: []string{
				"calendar", "create",
				"--type", "external_commitment",
				"--start-at", "2026-12-10T09:00:00+09:00",
				"--end-at", "2026-12-10T10:00:00+09:00",
				"--time-zone", "Asia/Tokyo",
			},
			want: "--title is required",
		},
		{
			name: "missing type",
			args: []string{
				"calendar", "create",
				"--title", "Appointment",
				"--start-at", "2026-12-10T09:00:00+09:00",
				"--end-at", "2026-12-10T10:00:00+09:00",
				"--time-zone", "Asia/Tokyo",
			},
			want: "--type is required",
		},
		{
			name: "missing start",
			args: []string{
				"calendar", "create",
				"--title", "Appointment",
				"--type", "external_commitment",
				"--end-at", "2026-12-10T10:00:00+09:00",
				"--time-zone", "Asia/Tokyo",
			},
			want: "--start-at is required",
		},
		{
			name: "missing end",
			args: []string{
				"calendar", "create",
				"--title", "Appointment",
				"--type", "external_commitment",
				"--start-at", "2026-12-10T09:00:00+09:00",
				"--time-zone", "Asia/Tokyo",
			},
			want: "--end-at is required",
		},
		{
			name: "missing timezone",
			args: []string{
				"calendar", "create",
				"--title", "Appointment",
				"--type", "external_commitment",
				"--start-at", "2026-12-10T09:00:00+09:00",
				"--end-at", "2026-12-10T10:00:00+09:00",
			},
			want: "--time-zone is required",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			err := executeCalendarTest(test.args...)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
}

func TestCalendarCreateRejectsUnknownType(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "create",
		"--title", "Appointment",
		"--type", "meeting",
		"--start-at", "2026-12-10T09:00:00+09:00",
		"--end-at", "2026-12-10T10:00:00+09:00",
		"--time-zone", "Asia/Tokyo",
	)

	if err == nil || !strings.Contains(err.Error(), "invalid calendar block type") {
		t.Fatalf("got %v, want invalid block type", err)
	}
}

func TestCalendarCreateRequiresExplicitTimestampOffset(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "create",
		"--title", "Appointment",
		"--type", "external_commitment",
		"--start-at", "2026-12-10T09:00:00",
		"--end-at", "2026-12-10T10:00:00+09:00",
		"--time-zone", "Asia/Tokyo",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "explicit UTC offset") {
		t.Fatalf("got %v, want explicit UTC offset validation", err)
	}
}

func TestCalendarCreateRejectsInvalidTimeZone(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "create",
		"--title", "Appointment",
		"--type", "external_commitment",
		"--start-at", "2026-12-10T09:00:00+09:00",
		"--end-at", "2026-12-10T10:00:00+09:00",
		"--time-zone", "Mars/Olympus_Mons",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "invalid calendar block IANA time zone") {
		t.Fatalf("got %v, want invalid IANA timezone", err)
	}
}

func TestCalendarCreateRejectsReversedInterval(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "create",
		"--title", "Appointment",
		"--type", "external_commitment",
		"--start-at", "2026-12-10T10:00:00+09:00",
		"--end-at", "2026-12-10T09:00:00+09:00",
		"--time-zone", "Asia/Tokyo",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "calendar block end must be after its start") {
		t.Fatalf("got %v, want invalid interval", err)
	}
}

func TestCalendarShowRejectsInvalidID(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "show", "invalid-id",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "invalid calendar block ID") {
		t.Fatalf("got %v, want invalid ID error", err)
	}
}

func TestCalendarUpdateRequiresRevision(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "update",
		"01a23d8f-ed61-7937-a1fe-96486a980fbd",
		"--title", "Updated appointment",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want missing revision error", err)
	}
}

func TestCalendarUpdateRequiresMutableField(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "update",
		"01a23d8f-ed61-7937-a1fe-96486a980fbd",
		"--revision", "1",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "at least one mutable field") {
		t.Fatalf("got %v, want missing update fields error", err)
	}
}

func TestCalendarArchiveRequiresRevision(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "archive",
		"01a23d8f-ed61-7937-a1fe-96486a980fbd",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want missing revision error", err)
	}
}

func TestCalendarRestoreRequiresRevision(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "restore",
		"01a23d8f-ed61-7937-a1fe-96486a980fbd",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want missing revision error", err)
	}
}

func TestCalendarListRequiresCompleteWindow(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "list",
		"--from", "2026-12-10T09:00:00+09:00",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--from and --to must be supplied together") {
		t.Fatalf("got %v, want complete window validation", err)
	}
}

func TestCalendarListRejectsReversedWindow(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "list",
		"--from", "2026-12-10T10:00:00+09:00",
		"--to", "2026-12-10T09:00:00+09:00",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "--to must be after --from") {
		t.Fatalf("got %v, want reversed window validation", err)
	}
}

func TestCalendarListRejectsInvalidPagination(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "limit too high",
			args: []string{"calendar", "list", "--limit", "201"},
			want: "--limit must be between 1 and 200",
		},
		{
			name: "negative offset",
			args: []string{"calendar", "list", "--offset", "-1"},
			want: "--offset cannot be negative",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			err := executeCalendarTest(test.args...)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
}

func TestCalendarRejectsUnknownCommand(t *testing.T) {
	err := executeCalendarTest(
		"calendar", "unknown",
	)

	if err == nil ||
		!strings.Contains(err.Error(), "unknown calendar command") {
		t.Fatalf("got %v, want unknown calendar command", err)
	}
}

func TestParseCalendarTimestampNormalizesUTC(t *testing.T) {
	value, err := parseCalendarTimestamp(
		"2026-12-10T09:00:00+09:00",
	)
	if err != nil {
		t.Fatal(err)
	}

	if value.Location() != time.UTC {
		t.Fatal("parsed calendar timestamp must be normalized to UTC")
	}

	expected := time.Date(
		2026,
		time.December,
		10,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	if !value.Equal(expected) {
		t.Fatalf("timestamp = %s, want %s", value, expected)
	}
}
