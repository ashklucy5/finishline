package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIProposalApprovalWorkflowEndToEnd(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "finishline-proposal-approval")

	output := runCLIWorkflow(
		t,
		dataDir,
		"proposal", "run",
		"--template", "thesis-project",
		"--title", "Complete an environmental research thesis",
		"--action", "approve",
		"--edit-title", "Complete an environmental philosophy thesis",
	)

	if !strings.Contains(output, "Proposal approved and committed successfully.") {
		t.Fatalf("proposal approval was not reported:\n%s", output)
	}
	if !strings.Contains(output, "Project ID:") {
		t.Fatalf("approval did not return a canonical Project ID:\n%s", output)
	}

	projects := runCLIWorkflow(t, dataDir, "project", "list")
	if !strings.Contains(projects, "Complete an environmental philosophy thesis") {
		t.Fatalf("approved proposal Project was not persisted:\n%s", projects)
	}
}

func TestCLIProposalRejectionLeavesCanonicalStoreUnchanged(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "finishline-proposal-rejection")

	output := runCLIWorkflow(
		t,
		dataDir,
		"proposal", "run",
		"--template", "job-search",
		"--title", "Explore a new engineering role",
		"--action", "reject",
		"--reason", "The objective has changed.",
	)

	if !strings.Contains(output, "Proposal rejected.") {
		t.Fatalf("proposal rejection was not reported:\n%s", output)
	}

	projects := runCLIWorkflow(t, dataDir, "project", "list")
	if strings.Contains(projects, "Explore a new engineering role") {
		t.Fatalf("rejected proposal unexpectedly created a Project:\n%s", projects)
	}
}
