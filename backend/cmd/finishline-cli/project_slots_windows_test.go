package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectSlotsWindowsPreview(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "slot-preview")
	project := runCLIWorkflow(t, dir, "project", "create", "--title", "Review preparation")
	projectID := extractCLIValue(t, project, "ID:")

	runCLIWorkflow(t, dir, "task", "create", "--project-id", projectID,
		"--title", "Draft review slide", "--estimate-minutes", "20")
	runCLIWorkflow(t, dir, "availability", "create", "--weekday", "mon",
		"--start-time", "09:00", "--end-time", "11:00", "--time-zone", "Asia/Tokyo",
		"--effective-from", "2026-12-07")
	runCLIWorkflow(t, dir, "calendar", "create", "--title", "Appointment",
		"--type", "external_commitment", "--start-at", "2026-12-14T09:00:00+09:00",
		"--end-at", "2026-12-14T09:40:00+09:00", "--time-zone", "Asia/Tokyo")

	args := []string{"next-action", projectID,
		"--plan-from", "2026-12-14T09:00:00+09:00",
		"--plan-to", "2026-12-14T11:00:00+09:00", "--zone", "Asia/Tokyo"}
	first := runCLIWorkflow(t, dir, args...)
	for _, want := range []string{"Draft schedule", "Draft review slide",
		"2026-12-14T09:40:00+09:00 to 2026-12-14T10:00:00+09:00"} {
		if !strings.Contains(first, want) {
			t.Fatalf("missing %q:\n%s", want, first)
		}
	}
	if again := runCLIWorkflow(t, dir, args...); again != first {
		t.Fatalf("repeat preview changed:\n%s\n%s", first, again)
	}
}
