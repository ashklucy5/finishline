package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFocusPolicyWindowsPreview(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "focus-policy")
	project := runCLIWorkflow(t, dir, "project", "create", "--title", "Focus test")
	projectID := extractCLIValue(t, project, "ID:")

	runCLIWorkflow(t, dir, "task", "create",
		"--project-id", projectID, "--title", "Draft the decision slide",
		"--estimate-minutes", "20")
	runCLIWorkflow(t, dir, "availability", "create",
		"--weekday", "mon", "--start-time", "09:00", "--end-time", "10:00",
		"--time-zone", "Asia/Tokyo", "--effective-from", "2026-12-07")

	base := []string{"next-action", projectID,
		"--plan-from", "2026-12-14T09:00:00+09:00",
		"--plan-to", "2026-12-14T10:00:00+09:00", "--zone", "Asia/Tokyo"}

	original := runCLIWorkflow(t, dir, base...)
	args := append([]string(nil), base...)
	args = append(args, "--focus-max", "45", "--buffer-before", "5", "--break-after", "10")
	got := runCLIWorkflow(t, dir, args...)

	for _, want := range []string{
		"09:00:00+09:00 to 2026-12-14T09:05:00+09:00  Preparation for Draft the decision slide",
		"09:05:00+09:00 to 2026-12-14T09:25:00+09:00  Draft the decision slide",
		"09:25:00+09:00 to 2026-12-14T09:35:00+09:00  Recovery after Draft the decision slide",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q:\n%s", want, got)
		}
	}
	if after := runCLIWorkflow(t, dir, base...); after != original {
		t.Fatalf("policy preview changed ordinary preview:\nbefore:\n%s\nafter:\n%s", original, after)
	}

	limited := append([]string(nil), base...)
	limited = append(limited, "--focus-max", "19")
	got = runCLIWorkflow(t, dir, limited...)
	if !strings.Contains(got, "exceeds the focus limit") ||
		strings.Contains(got, "Recovery after") {
		t.Fatalf("unexpected focus-limit result:\n%s", got)
	}
}
