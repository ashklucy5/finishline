//go:build windows

package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRescheduleWindowsProposalApprovalWorkflow(t *testing.T) {
	location, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().In(location).Truncate(time.Second)
	dayStart := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0,
		0,
		0,
		0,
		location,
	)
	dayEnd := dayStart.AddDate(0, 0, 1)

	// The baseline block is intentionally placed at the start of today.
	// Keep enough time after the observation for a new 30-minute slot.
	if now.Before(dayStart.Add(65*time.Minute)) ||
		now.After(dayEnd.Add(-45*time.Minute)) {
		t.Skip("run this workflow after 01:05 and at least 45 minutes before local midnight")
	}

	dataDir := filepath.Join(
		t.TempDir(),
		"reschedule-workflow",
	)

	projectOutput := runCLIWorkflow(
		t,
		dataDir,
		"project",
		"create",
		"--title",
		"Rescheduling acceptance",
	)
	projectID := extractCLIValue(
		t,
		projectOutput,
		"ID:",
	)

	taskOutput := runCLIWorkflow(
		t,
		dataDir,
		"task",
		"create",
		"--project-id",
		projectID,
		"--title",
		"Prepare the report",
		"--estimate-minutes",
		"60",
	)
	taskID := extractCLIValue(
		t,
		taskOutput,
		"ID:",
	)

	weekday := strings.ToLower(now.Weekday().String()[:3])
	planDate := now.Format("2006-01-02")

	runCLIWorkflow(
		t,
		dataDir,
		"availability",
		"create",
		"--weekday",
		weekday,
		"--start-time",
		"00:00",
		"--end-time",
		"23:59",
		"--time-zone",
		location.String(),
		"--effective-from",
		planDate,
	)

	baseline := runCLIWorkflow(
		t,
		dataDir,
		"schedule-version",
		"create",
		projectID,
		"--date",
		planDate,
		"--zone",
		location.String(),
		"--plan-from",
		dayStart.Format(time.RFC3339),
		"--plan-to",
		dayStart.Add(time.Hour).Format(time.RFC3339),
	)
	if !strings.Contains(baseline, "Schedule version: 1") {
		t.Fatalf("baseline version was not created:\n%s", baseline)
	}

	taskBefore := runCLIWorkflow(
		t,
		dataDir,
		"task",
		"show",
		taskID,
	)

	observedAt := now.Add(-time.Minute)
	planFrom := now.Add(5 * time.Minute)

	proposalOutput := runCLIWorkflow(
		t,
		dataDir,
		"reschedule",
		"propose",
		projectID,
		"--date",
		planDate,
		"--zone",
		location.String(),
		"--task-id",
		taskID,
		"--remaining-minutes",
		"30",
		"--observed-at",
		observedAt.Format(time.RFC3339Nano),
		"--plan-from",
		planFrom.Format(time.RFC3339),
		"--plan-to",
		dayEnd.Format(time.RFC3339),
		"--json",
	)

	var proposal struct {
		ProposalID string `json:"proposal_id"`
		Digest     string `json:"digest"`
	}
	if err := json.Unmarshal(
		[]byte(proposalOutput),
		&proposal,
	); err != nil {
		t.Fatalf(
			"decode proposal response: %v\n%s",
			err,
			proposalOutput,
		)
	}
	if proposal.ProposalID == "" ||
		len(proposal.Digest) != 64 {
		t.Fatalf(
			"proposal identity or digest missing: %+v",
			proposal,
		)
	}

	review := runCLIWorkflow(
		t,
		dataDir,
		"reschedule",
		"show",
		proposal.ProposalID,
	)
	for _, expected := range []string{
		proposal.ProposalID,
		proposal.Digest,
		"priority-v1",
		"deadline-first-v1",
		"affected-first-v1",
		"none is approved yet",
	} {
		if !strings.Contains(review, expected) {
			t.Fatalf(
				"review missing %q:\n%s",
				expected,
				review,
			)
		}
	}

	approved := runCLIWorkflow(
		t,
		dataDir,
		"reschedule",
		"approve",
		proposal.ProposalID,
		"--digest",
		proposal.Digest,
		"--strategy",
		"deadline-first-v1",
		"--actor",
		"windows-e2e",
		"--reason",
		"verify reviewed rescheduling workflow",
	)
	if !strings.Contains(approved, "approved successfully") ||
		!strings.Contains(approved, "Accepted schedule version: 2") {
		t.Fatalf("proposal approval failed:\n%s", approved)
	}

	// Retrying the same approval must return the original version.
	retry := runCLIWorkflow(
		t,
		dataDir,
		"reschedule",
		"approve",
		proposal.ProposalID,
		"--digest",
		proposal.Digest,
		"--strategy",
		"deadline-first-v1",
		"--actor",
		"windows-e2e",
		"--reason",
		"verify reviewed rescheduling workflow",
	)
	if !strings.Contains(retry, "already approved") ||
		!strings.Contains(retry, "Accepted schedule version: 2") {
		t.Fatalf("approval retry was not idempotent:\n%s", retry)
	}

	latest := runCLIWorkflow(
		t,
		dataDir,
		"schedule-version",
		"latest",
		projectID,
		"--date",
		planDate,
		"--zone",
		location.String(),
	)
	if !strings.Contains(latest, "Schedule version: 2") {
		t.Fatalf("accepted schedule version was not persisted:\n%s", latest)
	}

	taskAfter := runCLIWorkflow(
		t,
		dataDir,
		"task",
		"show",
		taskID,
	)
	if taskAfter != taskBefore {
		t.Fatalf(
			"rescheduling approval mutated the live Task:\nBefore:\n%s\nAfter:\n%s",
			taskBefore,
			taskAfter,
		)
	}
}
