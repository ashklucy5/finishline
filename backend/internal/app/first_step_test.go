package app

import (
	"context"
	"strings"
	"testing"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
)

func TestFirstStepRecognizesActionAndWorkProduct(t *testing.T) {
	tests := []struct {
		title string
		code  string
	}{
		{"Draft the decision slide", "decision_slide_state_decision"},
		{"  PREPARE a decision-slide for Monday ", "decision_slide_state_decision"},
		{"Write our presentation outline", "presentation_outline_takeaway"},
		{"Compare my options for commuting", "compare_options_choose_criterion"},
		{"Compare alternatives", "compare_options_choose_criterion"},
		{"Print the decision slide", ""},
		{"Delete the presentation outline", ""},
		{"Email the client about a decision slide", ""},
		{"Draft the decision slideshow", ""},
		{"Draft a", ""},
		{"", ""},
		{"Buy groceries", ""},
	}
	for _, tc := range tests {
		t.Run(tc.title, func(t *testing.T) {
			got := firstStepForTitle(tc.title)
			if tc.code == "" {
				if got != nil {
					t.Fatalf("unexpected tip: %+v", got)
				}
				return
			}
			if got == nil || got.Code != tc.code || got.Action == "" || got.Why == "" {
				t.Fatalf("got %+v, want complete tip %q", got, tc.code)
			}
		})
	}
}

func TestFirstStepRespectsUserCriteriaAndTaskState(t *testing.T) {
	tests := []struct {
		name  string
		state graph.NodeState
		count int
		want  bool
	}{
		{"pending without criteria", graph.NodePending, 0, true},
		{"pending with existing criterion", graph.NodePending, 1, false},
		{"already in progress", graph.NodeInProgress, 0, false},
		{"on hold", graph.NodeOnHold, 0, false},
		{"completed", graph.NodeCompleted, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			action := &SuggestedAction{
				Title:       "Draft the decision slide",
				Instruction: "Existing recommendation",
			}
			attachFirstStep(action, tc.state, tc.count)
			if (action.FirstStep != nil) != tc.want {
				t.Fatalf("unexpected tip: %+v", action.FirstStep)
			}
			if action.Instruction != "Existing recommendation" || action.CriterionID != nil {
				t.Fatal("tip changed the existing instruction or became a criterion")
			}
		})
	}
}

func TestFirstStepProjectNextActionIntegration(t *testing.T) {
	application, repo, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	snapshot := repo.snapshot
	node := &snapshot.Tasks[0]
	node.Title = "Draft the decision slide"

	task, err := taskdomain.NewTask(node.ID, taskdomain.TaskCreateParams{
		Title:     node.Title,
		ProjectID: &snapshot.ProjectID,
		Priority:  taskdomain.TaskPriority(node.Priority),
	}, time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	application.taskService = nextActionTaskReader{task: task}
	application.taskRelationships = nextActionRelationships{}
	application.taskDefinition = nextActionDefinition{}

	got, err := application.SuggestProjectNextAction(
		context.Background(), snapshot.ProjectID, NextActionOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Suggestion == nil || got.Suggestion.FirstStep == nil {
		t.Fatalf("missing first-step advice: %+v", got.Suggestion)
	}
	tip := got.Suggestion.FirstStep
	if tip.Code != "decision_slide_state_decision" ||
		!strings.Contains(tip.Action, "one sentence") {
		t.Fatalf("unexpected advice: %+v", tip)
	}
	if got.Suggestion.CriterionID != nil {
		t.Fatal("generated advice was presented as a stored criterion")
	}
}
