package main

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/app"
)

func TestNextActionHelpAndValidation(t *testing.T) {
	for _, args := range [][]string{
		{"help"},
		{"next-action", "--help"},
	} {
		var out bytes.Buffer
		if err := executeWithIO(args, &out, io.Discard); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if !strings.Contains(out.String(), "next-action PROJECT_ID") {
			t.Fatalf("%v: missing usage in %q", args, out.String())
		}
	}

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"next-action"}, "usage:"},
		{[]string{"next-action", "bad-id"}, "invalid Project ID"},
		{[]string{"next-action", "00000000-0000-0000-0000-000000000000"}, "nonzero"},
		{[]string{"next-action", "first", "second"}, "usage:"},
	} {
		err := executeWithIO(tc.args, io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%v: got %v, want error containing %q", tc.args, err, tc.want)
		}
	}
}

func TestNextActionDisplaysFinishGate(t *testing.T) {
	var out bytes.Buffer
	err := printNextAction(&out, &app.ProjectNextAction{
		Suggestion: &app.SuggestedAction{
			Instruction:   `Continue "Draft slides".`,
			FinishPending: true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `Continue "Draft slides".`) ||
		!strings.Contains(out.String(), "finish dependency is still pending") {
		t.Fatalf("missing continuation or finish gate:\n%s", out.String())
	}
}

func TestNextActionWindowsWorkflow(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "next-action-data")

	projectOutput := runCLIWorkflow(t, dataDir,
		"project", "create", "--title", "Presentation preparation")
	projectID := extractCLIValue(t, projectOutput, "ID:")

	empty := runCLIWorkflow(t, dataDir, "next-action", projectID)
	if !strings.Contains(empty, "No Tasks are available to evaluate") {
		t.Fatalf("unexpected empty Project output:\n%s", empty)
	}

	taskOutput := runCLIWorkflow(t, dataDir,
		"task", "create",
		"--project-id", projectID,
		"--title", "Prepare client presentation",
		"--priority", "2")
	taskID := extractCLIValue(t, taskOutput, "ID:")

	runCLIWorkflow(t, dataDir,
		"task", "definition", "create",
		"--task-id", taskID,
		"--title", "Draft the decision slide",
		"--position", "1")

	first := runCLIWorkflow(t, dataDir, "next-action", projectID)
	for _, want := range []string{
		`Start "Prepare client presentation".`,
		`Work toward "Draft the decision slide".`,
		taskID,
		"Why this Task:",
		"Stored Task priority P2",
	} {
		if !strings.Contains(first, want) {
			t.Fatalf("missing %q:\n%s", want, first)
		}
	}

	again := runCLIWorkflow(t, dataDir, "next-action", projectID)
	if again != first {
		t.Fatalf("unchanged Project produced different advice:\n%s\n%s", first, again)
	}

	// Read the live revision rather than assuming criterion creation leaves
	// the parent Task at a specific revision.
	shown := runCLIWorkflow(t, dataDir, "task", "show", taskID)
	revision := extractCLIValue(t, shown, "Revision:")
	runCLIWorkflow(t, dataDir,
		"task", "status", taskID,
		"--revision", revision,
		"--to", "on_hold")

	held := runCLIWorkflow(t, dataDir, "next-action", projectID)
	if !strings.Contains(held, "No eligible next action.") ||
		!strings.Contains(held, "Prepare client presentation") ||
		!strings.Contains(held, "on hold") ||
		strings.Contains(held, `Start "Prepare client presentation".`) {
		t.Fatalf("held Task was not explained correctly:\n%s", held)
	}
}
