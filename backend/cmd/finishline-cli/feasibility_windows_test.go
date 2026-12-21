package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFeasibilityWindowsPreview(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "feasibility")
	project := runCLIWorkflow(t, dir, "project", "create", "--title", "Review preparation")
	projectID := extractCLIValue(t, project, "ID:")

	runCLIWorkflow(t, dir, "task", "create", "--project-id", projectID,
		"--title", "Draft the decision slide", "--estimate-minutes", "20")
	runCLIWorkflow(t, dir, "availability", "create", "--weekday", "mon",
		"--start-time", "09:00", "--end-time", "17:00", "--time-zone", "Asia/Tokyo",
		"--effective-from", "2026-12-09")

	preview := func(date string) string {
		t.Helper()
		return runCLIWorkflow(t, dir, "next-action", projectID,
			"--plan-from", date+"T09:00:00+09:00",
			"--plan-to", date+"T17:00:00+09:00",
			"--zone", "Asia/Tokyo", "--focus-max", "45",
			"--buffer-before", "5", "--break-after", "10")
	}

	monday := preview("2026-12-14")
	for _, want := range []string{
		"Feasibility: All eligible work scheduled",
		"Tasks: 1 scheduled, 0 unscheduled",
		"Working time: 480 min | Calendar blocks: 0 min | Available: 480 min",
		"Work: 20 min | Preparation: 5 min | Recovery: 10 min | Remaining: 445 min",
	} {
		if !strings.Contains(monday, want) {
			t.Fatalf("Monday missing %q:\n%s", want, monday)
		}
	}

	thursday := preview("2026-12-10")
	for _, want := range []string{
		"Feasibility: Work remains unscheduled",
		"Tasks: 0 scheduled, 1 unscheduled",
		"No working window applies",
		"Option: Choose a date covered by an availability rule",
	} {
		if !strings.Contains(thursday, want) {
			t.Fatalf("Thursday missing %q:\n%s", want, thursday)
		}
	}
	if again := preview("2026-12-14"); again != monday {
		t.Fatalf("read-only previews changed Monday's result:\n%s\n%s", monday, again)
	}
}
