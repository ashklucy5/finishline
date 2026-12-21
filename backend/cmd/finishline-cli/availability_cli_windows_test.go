package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIAvailabilityWorkflowEndToEnd(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "finishline-availability-data")

	// Create a rule with an inclusive effective date range.
	created := runCLIWorkflow(
		t,
		dataDir,
		"availability", "create",
		"--weekday", "mon",
		"--start-time", "09:00",
		"--end-time", "17:00",
		"--time-zone", "Asia/Tokyo",
		"--effective-from", "2026-12-07",
		"--effective-until", "2027-12-31",
	)

	if !strings.Contains(created, "Availability rule created successfully.") {
		t.Fatalf("availability create failed:\n%s", created)
	}
	if !strings.Contains(created, "Revision:         1") {
		t.Fatalf("new availability rule should start at revision 1:\n%s", created)
	}

	ruleID := extractCLIValue(t, created, "ID:")

	// List and show must return the persisted rule.
	listed := runCLIWorkflow(t, dataDir, "availability", "list", "--weekday", "mon")
	if !strings.Contains(listed, ruleID) ||
		!strings.Contains(listed, "Asia/Tokyo") {
		t.Fatalf("availability list did not return the created rule:\n%s", listed)
	}

	shown := runCLIWorkflow(t, dataDir, "availability", "show", ruleID)
	if !strings.Contains(shown, "Local window:     09:00-17:00") {
		t.Fatalf("availability show returned unexpected rule:\n%s", shown)
	}

	// Update the window. Omitting --effective-until must preserve its value.
	updated := runCLIWorkflow(
		t,
		dataDir,
		"availability", "update", ruleID,
		"--revision", "1",
		"--weekday", "mon",
		"--start-time", "10:00",
		"--end-time", "18:00",
		"--time-zone", "Asia/Tokyo",
		"--effective-from", "2026-12-07",
	)

	if !strings.Contains(updated, "Availability rule updated successfully.") ||
		!strings.Contains(updated, "Local window:     10:00-18:00") ||
		!strings.Contains(updated, "Effective until:  2027-12-31") ||
		!strings.Contains(updated, "Revision:         2") {
		t.Fatalf("availability update failed or lost optional date:\n%s", updated)
	}

	// Archive is a revision-checked soft delete.
	archived := runCLIWorkflow(
		t,
		dataDir,
		"availability", "archive", ruleID,
		"--revision", "2",
	)

	if !strings.Contains(archived, "Availability rule archived successfully.") ||
		!strings.Contains(archived, "Status:           archived") ||
		!strings.Contains(archived, "Revision:         3") {
		t.Fatalf("availability archive failed:\n%s", archived)
	}

	activeList := runCLIWorkflow(t, dataDir, "availability", "list")
	if !strings.Contains(activeList, "No availability rules found.") {
		t.Fatalf("archived rule appeared in active list:\n%s", activeList)
	}

	archivedList := runCLIWorkflow(
		t,
		dataDir,
		"availability", "list",
		"--include-archived",
	)
	if !strings.Contains(archivedList, ruleID) ||
		!strings.Contains(archivedList, "archived") {
		t.Fatalf("archived rule missing from include-archived list:\n%s", archivedList)
	}

	// Restore the same record and verify its next revision.
	restored := runCLIWorkflow(
		t,
		dataDir,
		"availability", "restore", ruleID,
		"--revision", "3",
	)

	if !strings.Contains(restored, "Availability rule restored successfully.") ||
		!strings.Contains(restored, "Status:           active") ||
		!strings.Contains(restored, "Revision:         4") {
		t.Fatalf("availability restore failed:\n%s", restored)
	}

	finalList := runCLIWorkflow(t, dataDir, "availability", "list")
	if !strings.Contains(finalList, ruleID) ||
		!strings.Contains(finalList, "10:00-18:00") {
		t.Fatalf("restored availability rule missing from active list:\n%s", finalList)
	}
}
