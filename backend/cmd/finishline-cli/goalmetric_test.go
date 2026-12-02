package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
)

const validGoalMetricTestID = "01a2332e-d810-7294-acfa-92d95cfbb6df"

func TestExecuteGoalMetricHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeGoalMetric([]string{"help"}, cliOptions{}, &stdout, &stderr); err != nil {
		t.Fatalf("execute goal metric help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Goal Metric Commands",
		"goal-metric create",
		"goal-metric list",
		"goal-metric show ID",
		"goal-metric update ID",
		"goal-metric measure ID",
		"increase, decrease, maintain",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("goal metric help missing %q", expected)
		}
	}
}

func TestExecuteRootHelpIncludesGoalMetrics(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO([]string{"help"}, &stdout, &stderr); err != nil {
		t.Fatalf("execute root help: %v", err)
	}

	if !strings.Contains(stdout.String(), "goal-metric <command>") {
		t.Fatal("root help does not include goal-metric command")
	}
}

func TestExecuteGoalMetricCreateValidatesRequiredFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "goal ID required",
			args: []string{"create", "--name", "Credits", "--target", "60", "--direction", "increase"},
			want: "--goal-id is required",
		},
		{
			name: "name required",
			args: []string{"create", "--goal-id", validGoalMetricTestID, "--target", "60", "--direction", "increase"},
			want: "--name is required",
		},
		{
			name: "target required",
			args: []string{"create", "--goal-id", validGoalMetricTestID, "--name", "Credits", "--direction", "increase"},
			want: "--target is required",
		},
		{
			name: "direction required",
			args: []string{"create", "--goal-id", validGoalMetricTestID, "--name", "Credits", "--target", "60"},
			want: "--direction is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeGoalMetric(test.args, cliOptions{}, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func TestExecuteGoalMetricListRequiresGoalID(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeGoalMetric([]string{"list"}, cliOptions{}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "--goal-id is required") {
		t.Fatalf("got %v, want missing goal ID error", err)
	}
}

func TestExecuteGoalMetricUpdateRequiresRevisionAndChanges(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "revision required",
			args: []string{"update", validGoalMetricTestID, "--name", "New name"},
			want: "--revision must be positive",
		},
		{
			name: "at least one field required",
			args: []string{"update", validGoalMetricTestID, "--revision", "1"},
			want: "provide at least one metric definition field",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeGoalMetric(test.args, cliOptions{}, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func TestExecuteGoalMetricMeasureRequiresRevisionAndValue(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "revision required",
			args: []string{"measure", validGoalMetricTestID, "--value", "36"},
			want: "--revision must be positive",
		},
		{
			name: "value required",
			args: []string{"measure", validGoalMetricTestID, "--revision", "1"},
			want: "--value is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeGoalMetric(test.args, cliOptions{}, &stdout, &stderr)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func TestParseGoalMetricDirection(t *testing.T) {
	for _, direction := range []domain.Direction{
		domain.DirectionIncrease,
		domain.DirectionDecrease,
		domain.DirectionMaintain,
	} {
		got, err := parseGoalMetricDirection(string(direction))
		if err != nil {
			t.Errorf("direction %q should be valid: %v", direction, err)
		}
		if got != direction {
			t.Errorf("got %q, want %q", got, direction)
		}
	}

	if _, err := parseGoalMetricDirection("sideways"); err == nil {
		t.Fatal("expected invalid direction error")
	}
}

func TestExecuteGoalMetricRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeGoalMetric([]string{"unknown"}, cliOptions{}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected unknown command error")
	}
}
