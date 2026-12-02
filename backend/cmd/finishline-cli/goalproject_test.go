package main

import (
	"bytes"
	"strings"
	"testing"
)

const validGoalProjectTestID = "01a2332e-d810-7294-acfa-92d95cfbb6df"

func TestExecuteGoalProjectHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeGoalProject(
		[]string{"help"},
		cliOptions{},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatalf("execute goal-project help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Goal-Project Association Commands",
		"goal-project link",
		"goal-project unlink",
		"goal-project set-weight",
		"goal-project list-by-goal",
		"goal-project list-by-project",
		"Default: 1.0",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("help output missing %q", expected)
		}
	}
}

func TestExecuteRootHelpIncludesGoalProject(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"help"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatalf("execute root help: %v", err)
	}

	if !strings.Contains(stdout.String(), "goal-project <command>") {
		t.Fatal("root help does not include goal-project command")
	}
}

func TestExecuteGoalProjectLinkValidatesRequiredFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "goal ID required",
			args: []string{"link", "--project-id", validGoalProjectTestID},
			want: "--goal-id is required",
		},
		{
			name: "project ID required",
			args: []string{"link", "--goal-id", validGoalProjectTestID},
			want: "--project-id is required",
		},
		{
			name: "invalid goal ID",
			args: []string{"link", "--goal-id", "invalid", "--project-id", validGoalProjectTestID},
			want: "invalid goal ID",
		},
		{
			name: "invalid project ID",
			args: []string{"link", "--goal-id", validGoalProjectTestID, "--project-id", "invalid"},
			want: "invalid project ID",
		},
		{
			name: "positional arguments rejected",
			args: []string{"link", "--goal-id", validGoalProjectTestID, "--project-id", validGoalProjectTestID, "extra"},
			want: "does not accept positional arguments",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeGoalProject(
				test.args,
				cliOptions{},
				&stdout,
				&stderr,
			)

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func TestExecuteGoalProjectUnlinkRequiresIDs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "goal ID required",
			args: []string{"unlink", "--project-id", validGoalProjectTestID},
			want: "--goal-id is required",
		},
		{
			name: "project ID required",
			args: []string{"unlink", "--goal-id", validGoalProjectTestID},
			want: "--project-id is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeGoalProject(
				test.args,
				cliOptions{},
				&stdout,
				&stderr,
			)

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func TestExecuteGoalProjectSetWeightValidatesRequiredFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "goal ID required",
			args: []string{"set-weight", "--project-id", validGoalProjectTestID, "--expected-weight", "1", "--weight", "2"},
			want: "--goal-id is required",
		},
		{
			name: "project ID required",
			args: []string{"set-weight", "--goal-id", validGoalProjectTestID, "--expected-weight", "1", "--weight", "2"},
			want: "--project-id is required",
		},
		{
			name: "expected weight required",
			args: []string{"set-weight", "--goal-id", validGoalProjectTestID, "--project-id", validGoalProjectTestID, "--weight", "2"},
			want: "--expected-weight is required",
		},
		{
			name: "new weight required",
			args: []string{"set-weight", "--goal-id", validGoalProjectTestID, "--project-id", validGoalProjectTestID, "--expected-weight", "1"},
			want: "--weight is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeGoalProject(
				test.args,
				cliOptions{},
				&stdout,
				&stderr,
			)

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func TestExecuteGoalProjectListsRequireParentID(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "goal ID required",
			args: []string{"list-by-goal"},
			want: "--goal-id is required",
		},
		{
			name: "project ID required",
			args: []string{"list-by-project"},
			want: "--project-id is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeGoalProject(
				test.args,
				cliOptions{},
				&stdout,
				&stderr,
			)

			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func TestExecuteGoalProjectRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeGoalProject(
		[]string{"unknown"},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected unknown command error")
	}
}
