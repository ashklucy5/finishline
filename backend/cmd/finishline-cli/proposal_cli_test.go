package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecuteProposalTemplates(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO([]string{"proposal", "templates"}, &stdout, &stderr); err != nil {
		t.Fatalf("proposal templates: %v", err)
	}

	for _, expected := range []string{
		"thesis-project",
		"software-project",
		"job-search",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("template list missing %q:\n%s", expected, stdout.String())
		}
	}
}

func TestProposalPreviewFromBuiltInPlaybook(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"proposal", "run",
			"--template", "thesis-project",
			"--title", "Prepare an environmental research thesis",
			"--action", "preview",
			"--edit-title", "Prepare an environmental philosophy thesis",
		},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("proposal preview: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}

	for _, expected := range []string{
		"Prepare an environmental philosophy thesis",
		"thesis-project",
		"research-direction",
		"review_started",
		"proposal_edited",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("proposal preview missing %q:\n%s", expected, stdout.String())
		}
	}
}

func TestCustomOutlineMissingRequiredFactProducesFocusedQuestion(t *testing.T) {
	outline := `{
  "fact_requirements": [
    {
      "key": "event.target_date",
      "value_type": "date",
      "required_for_instantiation": true,
      "prompt": "When should the community event take place?",
      "description": "A target date is needed to instantiate the event plan."
    }
  ],
  "work_items": [
    {
      "id": "venue",
      "kind": "milestone",
      "title": "Venue preparation",
      "position": 0
    },
    {
      "id": "confirm-venue",
      "kind": "task",
      "title": "Confirm the venue",
      "parent_id": "venue",
      "position": 0,
      "activity_level": "recommended_support"
    }
  ]
}`

	path := filepath.Join(t.TempDir(), "community-event.json")
	if err := os.WriteFile(path, []byte(outline), 0600); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"proposal", "run",
			"--outline-file", path,
			"--title", "Organize a community event",
			"--action", "preview",
		},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("custom outline preview: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}

	for _, expected := range []string{
		"Clarification needed:",
		"When should the community event take place?",
		"event.target_date",
		"Instantiating this proposal",
		"required_for_instantiation",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("missing required clarification %q:\n%s", expected, stdout.String())
		}
	}
}

func TestProposalApprovalDoesNotProceedWithRequiredGap(t *testing.T) {
	outline := `{
  "fact_requirements": [
    {
      "key": "event.target_date",
      "value_type": "date",
      "required_for_instantiation": true,
      "prompt": "What is the event date?",
      "description": "The date is needed for this event setup action."
    }
  ],
  "work_items": []
}`

	path := filepath.Join(t.TempDir(), "required-date.json")
	if err := os.WriteFile(path, []byte(outline), 0600); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"proposal", "run",
			"--outline-file", path,
			"--title", "Plan a community event",
			"--action", "approve",
		},
		&stdout,
		&stderr,
	)
	if err == nil {
		t.Fatal("expected approval to request clarification")
	}

	if !strings.Contains(stdout.String(), "What is the event date?") {
		t.Fatalf("focused question was not printed:\n%s", stdout.String())
	}
}

func TestProposalRejectWorkflowDoesNotCreateCanonicalRecords(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"proposal", "run",
			"--template", "job-search",
			"--title", "Explore a new engineering role",
			"--action", "reject",
			"--reason", "I have decided to focus on my current project.",
		},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("proposal rejection: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}

	for _, expected := range []string{
		"Proposal rejected.",
		"proposal_rejected",
		"I have decided to focus on my current project.",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("rejection output missing %q:\n%s", expected, stdout.String())
		}
	}
}

func TestProposalRunRejectsInvalidSourceSelection(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{
			"proposal", "run",
			"--template", "thesis-project",
			"--outline-file", "custom.json",
			"--title", "A title",
		},
		&stdout,
		&stderr,
	)
	if err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("error = %v, want exactly-one-source validation", err)
	}
}
