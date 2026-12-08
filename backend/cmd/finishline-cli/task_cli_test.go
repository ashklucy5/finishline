package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecuteTaskHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"task"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute Task help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Task Commands",
		"task create",
		"task list",
		"task show ID",
		"task update ID",
		"task status ID",
		"task archive ID",
		"task restore ID",
		"task relationships ID",
		"task definition",
		"task completion",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("Task help output missing %q", expected)
		}
	}
}

func TestExecuteTaskSubcommandHelp(t *testing.T) {
	cases := []struct {
		args     []string
		expected string
	}{
		{[]string{"task", "goal"}, "Task-Goal commands"},
		{[]string{"task", "deliverable"}, "Task-Deliverable commands"},
		{[]string{"task", "dependency"}, "Task dependency commands"},
		{[]string{"task", "definition"}, "Definition of Done commands"},
		{[]string{"task", "completion"}, "Task completion commands"},
	}

	for _, testCase := range cases {
		t.Run(strings.Join(testCase.args, "_"), func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			if err := executeWithIO(
				testCase.args,
				&stdout,
				&stderr,
			); err != nil {
				t.Fatalf("execute %v: %v", testCase.args, err)
			}

			if !strings.Contains(stdout.String(), testCase.expected) {
				t.Fatalf("output missing %q: %s", testCase.expected, stdout.String())
			}
		})
	}
}

func TestExecuteTaskRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"task", "unknown"},
		&stdout,
		&stderr,
	); err == nil {
		t.Fatal("expected unknown Task command error")
	}
}

func TestTaskCreateValidatesRequiredTitleBeforeBootstrap(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"task", "create"},
		&stdout,
		&stderr,
	); err == nil || !strings.Contains(err.Error(), "--title is required") {
		t.Fatalf("got %v, want missing title validation", err)
	}
}

func TestTaskStatusRequiresRevisionAndTargetStatus(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	taskID := "01935f2c-6b7a-7000-8000-000000000001"

	if err := executeWithIO(
		[]string{"task", "status", taskID},
		&stdout,
		&stderr,
	); err == nil || !strings.Contains(err.Error(), "--revision is required") {
		t.Fatalf("got %v, want revision validation", err)
	}
}
