package scheduling

import (
	"reflect"
	"testing"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func priorityTestTask(
	t *testing.T,
	key byte,
	priority taskdomain.TaskPriority,
) *taskdomain.Task {
	t.Helper()
	task, err := taskdomain.NewTask(
		id.UUID{15: key},
		taskdomain.TaskCreateParams{
			Title:    "Prepare presentation",
			Type:     taskdomain.TaskTypeTask,
			Priority: priority,
		},
		time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func priorityRankOne(t *testing.T, candidate PriorityCandidate) RankedTask {
	t.Helper()
	got, err := RankEligibleTasks([]PriorityCandidate{candidate})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d ranked Tasks, want 1", len(got))
	}
	return got[0]
}

func TestPriorityScoreExplainsEveryPoint(t *testing.T) {
	task := priorityTestTask(t, 1, taskdomain.TaskPriority2)
	got := priorityRankOne(t, PriorityCandidate{
		Task:             task,
		Importance:       &LevelEvidence{3, "Required presentation for the review"},
		Urgency:          &LevelEvidence{1, "Reviewer requested an early outline"},
		DeadlineSlack:    &SlackEvidence{30, "90 available working minutes minus 60 required"},
		GoalContribution: &LevelEvidence{2, "Direct contribution to the review deliverable"},
		DelayRisk:        &LevelEvidence{3, "Delaying this work blocks two dependent Tasks"},
		EnergyFit:        &FitEvidence{1, "User prefers focused writing in this period"},
		ContextFit:       &FitEvidence{-1, "Current work is in a different context"},
	})

	if got.TaskID != task.ID() || got.PolicyVersion != PriorityPolicyVersion {
		t.Fatalf("unexpected identity or version: %+v", got)
	}
	want := map[string]int{
		"task_priority":     12,
		"importance":        12,
		"urgency":           3,
		"deadline_slack":    8,
		"goal_contribution": 6,
		"delay_risk":        9,
		"energy_fit":        4,
		"context_fit":       -3,
	}

	if len(got.Reasons) != len(want) {
		t.Fatalf("got %d reasons, want %d", len(got.Reasons), len(want))
	}
	sum := 0
	for _, reason := range got.Reasons {
		points, exists := want[reason.Factor]
		if !exists || reason.Points != points || !reason.Known ||
			reason.Code == "" || reason.Evidence == "" {
			t.Fatalf("unexpected reason: %+v", reason)
		}
		delete(want, reason.Factor)
		sum += reason.Points
	}
	if sum != 51 || got.Score != sum {
		t.Fatalf("reason sum = %d, score = %d, want 51", sum, got.Score)
	}
}

func TestPriorityUnknownAndKnownNeutralRemainDistinct(t *testing.T) {
	task := priorityTestTask(t, 1, taskdomain.TaskPriority3)
	got := priorityRankOne(t, PriorityCandidate{
		Task:       task,
		Importance: &LevelEvidence{0, "User explicitly marked this as low importance"},
		ContextFit: &FitEvidence{0, "No switch cost between these activities"},
	})

	if got.Score != 8 || len(got.Reasons) != 8 {
		t.Fatalf("unexpected neutral result: %+v", got)
	}
	known := map[string]bool{
		"task_priority": true,
		"importance":    true,
		"context_fit":   true,
	}
	for _, reason := range got.Reasons {
		if reason.Known != known[reason.Factor] {
			t.Fatalf("unexpected evidence state: %+v", reason)
		}
		if !reason.Known && (reason.Points != 0 ||
			reason.Code != reason.Factor+"_unknown" || reason.Evidence != "") {
			t.Fatalf("unknown evidence contributed to ranking: %+v", reason)
		}
	}
}

func TestPriorityDeadlineSlackBoundaries(t *testing.T) {
	task := priorityTestTask(t, 1, taskdomain.TaskPriority5)
	tests := []struct {
		minutes int64
		points  int
		code    string
	}{
		{-1, 16, "deadline_capacity_shortfall"},
		{0, 12, "deadline_no_slack"},
		{1, 8, "deadline_slack_within_hour"},
		{60, 8, "deadline_slack_within_hour"},
		{61, 4, "deadline_slack_within_four_hours"},
		{240, 4, "deadline_slack_within_four_hours"},
		{241, 0, "deadline_slack_above_four_hours"},
	}

	for _, tc := range tests {
		got := priorityRankOne(t, PriorityCandidate{
			Task:          task,
			DeadlineSlack: &SlackEvidence{tc.minutes, "Working capacity minus remaining effort"},
		})
		if got.Score != tc.points {
			t.Fatalf("slack %d: got %d points, want %d", tc.minutes, got.Score, tc.points)
		}
		found := false
		for _, reason := range got.Reasons {
			if reason.Factor == "deadline_slack" {
				found = true
				if reason.Code != tc.code || reason.Value != tc.minutes || !reason.Known {
					t.Fatalf("slack %d: unexpected reason %+v", tc.minutes, reason)
				}
			}
		}
		if !found {
			t.Fatal("missing deadline slack reason")
		}
	}
}

func TestPriorityOrderAndDeterministicTies(t *testing.T) {
	// A scores 12 from P2. B and C each score 12 from P3 plus energy.
	// D scores 16 and outranks all three. UUID breaks the B/C tie.
	a := PriorityCandidate{Task: priorityTestTask(t, 9, taskdomain.TaskPriority2)}
	b := PriorityCandidate{
		Task:      priorityTestTask(t, 2, taskdomain.TaskPriority3),
		EnergyFit: &FitEvidence{1, "Matches current energy"},
	}
	c := PriorityCandidate{
		Task:      priorityTestTask(t, 3, taskdomain.TaskPriority3),
		EnergyFit: &FitEvidence{1, "Matches current energy"},
	}
	d := PriorityCandidate{Task: priorityTestTask(t, 8, taskdomain.TaskPriority1)}

	input := []PriorityCandidate{c, a, b, d}
	got, err := RankEligibleTasks(input)
	if err != nil {
		t.Fatal(err)
	}
	if input[0].Task.ID() != c.Task.ID() {
		t.Fatal("ranking reordered the caller's input")
	}

	wantIDs := []id.UUID{d.Task.ID(), a.Task.ID(), b.Task.ID(), c.Task.ID()}
	for i, want := range wantIDs {
		if got[i].TaskID != want {
			t.Fatalf("rank %d: got %s, want %s", i, got[i].TaskID, want)
		}
	}

	again, err := RankEligibleTasks([]PriorityCandidate{d, b, a, c})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, again) {
		t.Fatal("changing input order changed the ranking or its explanations")
	}
}

func TestPriorityInvalidEvidenceAndDuplicateTasks(t *testing.T) {
	task := priorityTestTask(t, 1, taskdomain.TaskPriority3)
	tests := []struct {
		name  string
		input []PriorityCandidate
	}{
		{"missing Task", []PriorityCandidate{{}}},
		{"duplicate Task", []PriorityCandidate{{Task: task}, {Task: task}}},
		{"negative level", []PriorityCandidate{{Task: task, DelayRisk: &LevelEvidence{-1, "risk"}}}},
		{"level too large", []PriorityCandidate{{Task: task, Importance: &LevelEvidence{4, "importance"}}}},
		{"level lacks evidence", []PriorityCandidate{{Task: task, Urgency: &LevelEvidence{1, "  "}}}},
		{"invalid fit", []PriorityCandidate{{Task: task, EnergyFit: &FitEvidence{2, "energy"}}}},
		{"fit lacks evidence", []PriorityCandidate{{Task: task, ContextFit: &FitEvidence{-1, ""}}}},
		{"slack lacks evidence", []PriorityCandidate{{Task: task, DeadlineSlack: &SlackEvidence{-1, ""}}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RankEligibleTasks(tc.input)
			if err == nil || len(got) != 0 {
				t.Fatalf("got %v, %v; want an error and no partial ranking", got, err)
			}
		})
	}

	got, err := RankEligibleTasks(nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty candidate set: got %v, %v", got, err)
	}
}
