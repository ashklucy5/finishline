package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestScheduleVersionWindowsWorkflow(t *testing.T) {
	dir := filepath.Join(
		t.TempDir(),
		"schedule-version-workflow",
	)

	project := runCLIWorkflow(
		t,
		dir,
		"project",
		"create",
		"--title",
		"Schedule Version E2E",
	)

	projectID := extractCLIValue(
		t,
		project,
		"ID:",
	)

	runCLIWorkflow(
		t,
		dir,
		"task",
		"create",
		"--project-id", projectID,
		"--title", "Prepare presentation",
		"--estimate-minutes", "20",
	)

	runCLIWorkflow(
		t,
		dir,
		"availability",
		"create",
		"--weekday", "mon",
		"--start-time", "09:00",
		"--end-time", "11:00",
		"--time-zone", "Asia/Tokyo",
		"--effective-from", "2026-12-07",
	)

	// Build a fresh argument slice for each command.
	versionArgs := func(
		command string,
		extra ...string,
	) []string {
		args := []string{
			"schedule-version",
			command,
			projectID,
			"--date", "2026-12-14",
			"--zone", "Asia/Tokyo",
		}

		return append(args, extra...)
	}

	horizon := []string{
		"--plan-from", "2026-12-14T09:00:00+09:00",
		"--plan-to", "2026-12-14T11:00:00+09:00",
	}

	assertContains := func(
		output string,
		expected ...string,
	) {
		t.Helper()

		for _, want := range expected {
			if !strings.Contains(output, want) {
				t.Fatalf(
					"missing %q:\n%s",
					want,
					output,
				)
			}
		}
	}

	// Ordinary previews must not persist versions.
	previewArgs := append(
		[]string{
			"next-action",
			projectID,
			"--zone",
			"Asia/Tokyo",
		},
		horizon...,
	)

	runCLIWorkflow(
		t,
		dir,
		previewArgs...,
	)

	empty := runCLIWorkflow(
		t,
		dir,
		versionArgs("list")...,
	)

	assertContains(
		empty,
		"No saved schedule versions.",
	)

	// Save the initial schedule.
	first := runCLIWorkflow(
		t,
		dir,
		versionArgs(
			"create",
			horizon...,
		)...,
	)

	assertContains(
		first,
		"Schedule version: 1",
		"Prepare presentation",
		"2026-12-14T09:00:00+09:00 to 2026-12-14T09:20:00+09:00",
		"Historical preview; not an approved commitment.",
	)

	// Change the calendar after saving version 1.
	runCLIWorkflow(
		t,
		dir,
		"calendar",
		"create",
		"--title", "External appointment",
		"--type", "external_commitment",
		"--start-at", "2026-12-14T09:00:00+09:00",
		"--end-at", "2026-12-14T09:40:00+09:00",
		"--time-zone", "Asia/Tokyo",
	)

	// Save the revised preview as version 2.
	second := runCLIWorkflow(
		t,
		dir,
		versionArgs(
			"create",
			horizon...,
		)...,
	)

	assertContains(
		second,
		"Schedule version: 2",
		"2026-12-14T09:40:00+09:00 to 2026-12-14T10:00:00+09:00",
	)

	// Version 1 must remain unchanged.
	old := runCLIWorkflow(
		t,
		dir,
		versionArgs(
			"show",
			"--version", "1",
		)...,
	)

	if old != first {
		t.Fatalf(
			"historical version changed:\nOriginal:\n%s\nRetrieved:\n%s",
			first,
			old,
		)
	}

	// Latest must return version 2.
	latest := runCLIWorkflow(
		t,
		dir,
		versionArgs("latest")...,
	)

	if latest != second {
		t.Fatalf(
			"latest version differs:\n%s\n%s",
			second,
			latest,
		)
	}

	// Verify newest-first ordering and cursor pagination.
	page := runCLIWorkflow(
		t,
		dir,
		versionArgs(
			"list",
			"--limit", "1",
		)...,
	)

	assertContains(
		page,
		"Version 2 |",
		"--before-version 2",
	)

	older := runCLIWorkflow(
		t,
		dir,
		versionArgs(
			"list",
			"--before-version", "2",
			"--limit", "1",
		)...,
	)

	assertContains(
		older,
		"Version 1 |",
	)

	if strings.Contains(
		older,
		"Version 2 |",
	) {
		t.Fatal(
			"pagination returned a version outside its cursor",
		)
	}

	// Compare historical schedules without recalculating them.
	compared := runCLIWorkflow(
		t,
		dir,
		versionArgs(
			"compare",
			"--baseline", "1",
			"--target", "2",
		)...,
	)

	assertContains(
		compared,
		"version 1 -> version 2",
		"free capacity",
		"Available: -40 min",
		"Changed tasks: 1",
		"start_changed",
		"finish_changed",
		"Start delta: 40 min",
		"Finish delta: 40 min",
	)

	// Invalid historical references must fail.
	runCLIWorkflowExpectError(
		t,
		dir,
		versionArgs(
			"show",
			"--version", "99",
		)...,
	)

	// Reads, comparisons and failed lookups must not
	// create additional versions.
	final := runCLIWorkflow(
		t,
		dir,
		versionArgs("list")...,
	)

	if strings.Count(final, " | graph revision ") != 2 {
		t.Fatalf(
			"expected exactly two saved versions:\n%s",
			final,
		)
	}
}
