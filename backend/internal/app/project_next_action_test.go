package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type nextActionTaskReader struct {
	taskmodule.Service
	task *taskmodule.Task
}

func (r nextActionTaskReader) GetTask(_ context.Context, key id.UUID) (*taskmodule.Task, error) {
	if r.task == nil || r.task.ID() != key {
		return nil, errors.New("unexpected Task read")
	}
	return r.task, nil
}

type nextActionRelationships struct {
	taskmodule.RelationshipService
	links []*taskmodule.TaskGoalLink
}

func (r nextActionRelationships) ListTaskGoals(
	context.Context, id.UUID,
) ([]*taskmodule.TaskGoalLink, error) {
	return r.links, nil
}

func (r nextActionRelationships) ListTaskDependencies(
	context.Context, id.UUID,
) ([]*taskmodule.TaskDependency, error) {
	return nil, nil
}

type nextActionDefinition struct {
	taskmodule.DefinitionOfDoneService
	items []*taskmodule.DefinitionOfDoneItem
}

func (r nextActionDefinition) ListItems(
	context.Context, id.UUID,
) ([]*taskmodule.DefinitionOfDoneItem, error) {
	return r.items, nil
}

func TestProjectNextActionUsesStoredTaskGoalAndCriterion(t *testing.T) {
	application, repo, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	snapshot := repo.snapshot
	node := snapshot.Tasks[0]
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	task, err := taskdomain.NewTask(node.ID, taskdomain.TaskCreateParams{
		ProjectID: &snapshot.ProjectID,
		Title:     node.Title,
		Priority:  taskdomain.TaskPriority(node.Priority),
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	link, err := taskdomain.NewTaskGoalLink(node.ID, applicationGraphTestID(t, 9))
	if err != nil {
		t.Fatal(err)
	}

	makeItem := func(minute, position int, title string, required bool) *taskdomain.DefinitionOfDoneItem {
		t.Helper()
		item, err := taskdomain.NewDefinitionOfDoneItem(
			applicationGraphTestID(t, minute),
			taskdomain.DefinitionItemCreateParams{
				TaskID: node.ID, Title: title, Position: position, Required: required,
			},
			now,
		)
		if err != nil {
			t.Fatal(err)
		}
		return item
	}

	first := makeItem(11, 1, "Draft the decision slide", true)
	later := makeItem(12, 2, "Rehearse the presentation", true)
	optional := makeItem(13, 0, "Choose an accent color", false)

	application.taskService = nextActionTaskReader{task: task}
	application.taskRelationships = nextActionRelationships{
		links: []*taskmodule.TaskGoalLink{link},
	}
	application.taskDefinition = nextActionDefinition{
		items: []*taskmodule.DefinitionOfDoneItem{later, optional, first},
	}

	got, err := application.SuggestProjectNextAction(
		context.Background(), snapshot.ProjectID, NextActionOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Suggestion == nil || got.Suggestion.TaskID != node.ID ||
		got.Suggestion.CriterionID == nil || *got.Suggestion.CriterionID != first.ID() {
		t.Fatalf("unexpected suggestion: %+v", got.Suggestion)
	}
	if !strings.Contains(got.Suggestion.Instruction, "Draft the decision slide") ||
		strings.Contains(got.Suggestion.Instruction, "accent color") {
		t.Fatalf("unexpected instruction: %s", got.Suggestion.Instruction)
	}
	// P3 = 8 and one direct Goal link = 3 under the accepted v1 policy.
	if len(got.Ranked) != 1 || got.Ranked[0].Score != 11 || len(got.Excluded) != 0 {
		t.Fatalf("unexpected ranking: %+v", got)
	}
	if len(got.Suggestion.Reasons) != 2 ||
		!strings.Contains(got.Suggestion.Reasons[1], "Goal") {
		t.Fatalf("missing Goal evidence: %v", got.Suggestion.Reasons)
	}
}

func TestProjectNextActionReadinessGates(t *testing.T) {
	tests := []struct {
		name     string
		node     graph.NodeEvaluation
		wantCode string
	}{
		{
			name: "ready to start while finish gate is pending",
			node: graph.NodeEvaluation{
				State: graph.NodePending, ReadyToStart: true, FinishPermitted: false,
			},
		},
		{
			name: "continue work already in progress",
			node: graph.NodeEvaluation{
				State: graph.NodeInProgress, StartPermitted: true,
			},
		},
		{
			name: "dependency blocks starting",
			node: graph.NodeEvaluation{
				State: graph.NodePending, ReasonCodes: []string{"dependency_start_pending"},
			},
			wantCode: "dependency_start_pending",
		},
		{
			name: "held Task",
			node: graph.NodeEvaluation{
				State: graph.NodeOnHold, ReasonCodes: []string{"task_on_hold"},
			},
			wantCode: "task_on_hold",
		},
		{
			name:     "finished Task",
			node:     graph.NodeEvaluation{State: graph.NodeCompleted},
			wantCode: "task_completed",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := nextActionExclusionCodes(tc.node)
			if tc.wantCode == "" {
				if len(got) != 0 {
					t.Fatalf("eligible Task excluded: %v", got)
				}
				return
			}
			if len(got) != 1 || got[0] != tc.wantCode {
				t.Fatalf("exclusion = %v, want %s", got, tc.wantCode)
			}
		})
	}
}

func TestProjectNextActionContinueAndShowStrongestEvidence(t *testing.T) {
	taskID := applicationGraphTestID(t, 3)
	got := describeNextAction(
		graphreadmodel.TaskNode{ID: taskID, Title: "Write outline"},
		graph.NodeEvaluation{State: graph.NodeInProgress, FinishPermitted: false},
		scheduling.RankedTask{
			TaskID: taskID, TaskPriority: taskdomain.TaskPriority3,
			Reasons: []scheduling.PriorityReason{
				{Known: true, Points: 8, Evidence: "Stored Task priority P3"},
				{Known: false, Code: "energy_fit_unknown"},
				{Known: true, Points: 16, Evidence: "Available working time is short by 20 minutes."},
				{Known: true, Points: -3, Evidence: "Requires a context switch."},
			},
		},
		nil,
	)
	if !strings.HasPrefix(got.Instruction, "Continue ") || !got.FinishPending {
		t.Fatalf("unexpected continuation: %+v", got)
	}
	if len(got.Reasons) != 2 || !strings.Contains(got.Reasons[0], "20 minutes") {
		t.Fatalf("unexpected explanation order: %v", got.Reasons)
	}
	if got.CriterionID != nil {
		t.Fatal("suggested a criterion without any stored items")
	}
}

func TestProjectNextActionRejectsCanceledContext(t *testing.T) {
	application, repo, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := application.SuggestProjectNextAction(ctx, repo.snapshot.ProjectID, NextActionOptions{})
	if !errors.Is(err, context.Canceled) || got != nil {
		t.Fatalf("got result %v, error %v", got, err)
	}
}
