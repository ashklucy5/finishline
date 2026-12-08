package roadmap

import (
	"errors"
	"reflect"
	"testing"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func impactEstimate(value int64) *int64 {
	return &value
}

func impactTestSnapshot(
	t *testing.T,
	milestones []readmodel.MilestoneNode,
	tasks []readmodel.TaskNode,
	edges []readmodel.DependencyEdge,
) *readmodel.Snapshot {
	t.Helper()

	projectID := roadmapTestID(t, 100)

	nodes := make([]graph.Node, 0, len(tasks))

	for _, task := range tasks {
		nodes = append(nodes, graph.Node{
			ID:    task.ID,
			State: task.GraphState,
		})
	}

	dependencies := make(
		[]taskdomain.TaskDependency,
		0,
		len(edges),
	)

	for _, edge := range edges {
		dependency, err := taskdomain.NewTaskDependency(
			edge.PredecessorTaskID,
			edge.SuccessorTaskID,
			taskdomain.DependencyType(edge.Type),
			edge.LagMinutes,
		)
		if err != nil {
			t.Fatalf("NewTaskDependency(): %v", err)
		}

		dependencies = append(dependencies, *dependency)
	}

	taskGraph, err := graph.NewGraph(nodes, dependencies)
	if err != nil {
		t.Fatalf("NewGraph(): %v", err)
	}

	return &readmodel.Snapshot{
		ReadModelVersion: readmodel.ReadModelVersion,
		ProjectID:        projectID,
		GraphRevision:    1,

		Project: readmodel.ProjectNode{
			ID:       projectID,
			Title:    "Impact test project",
			Status:   "active",
			Revision: 1,
		},

		Milestones:   milestones,
		Tasks:        tasks,
		Dependencies: edges,
		Graph:        taskGraph,
	}
}

func TestAnalyzeRoadmapImpactPropagatesMilestoneDelay(t *testing.T) {
	milestoneA := roadmapTestID(t, 1)
	milestoneB := roadmapTestID(t, 2)

	taskA := roadmapTestID(t, 3)
	taskB := roadmapTestID(t, 4)

	snapshot := impactTestSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestoneA, "Research", 0, "in_progress", nil),
			roadmapMilestone(milestoneB, "Delivery", 1, "planned", nil),
		},
		[]readmodel.TaskNode{
			{
				ID:              taskA,
				Title:           "Complete research",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneA,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
			{
				ID:              taskB,
				Title:           "Deliver results",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneB,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
		},
		[]readmodel.DependencyEdge{
			{
				PredecessorTaskID: taskA,
				SuccessorTaskID:   taskB,
				Type:              "finish_to_start",
				LagMinutes:        0,
			},
		},
	)

	result, err := AnalyzeRoadmapImpact(
		snapshot,
		RoadmapImpactInput{
			DurationIncreases: map[id.UUID]int64{
				taskA: 30,
			},
		},
	)
	if err != nil {
		t.Fatalf("AnalyzeRoadmapImpact(): %v", err)
	}

	if result.BaselineProjectDurationMinutes != 120 ||
		result.AdjustedProjectDurationMinutes != 150 ||
		result.ProjectDelayMinutes != 30 ||
		!result.ProjectCompletionDelayed {
		t.Fatalf("unexpected Project impact: %#v", result)
	}

	if !reflect.DeepEqual(
		result.DirectlyAffectedTaskIDs,
		[]id.UUID{taskA},
	) {
		t.Fatalf(
			"directly affected Tasks = %v, want %v",
			result.DirectlyAffectedTaskIDs,
			[]id.UUID{taskA},
		)
	}

	if !reflect.DeepEqual(
		result.ImpactedTaskIDs,
		[]id.UUID{taskA, taskB},
	) {
		t.Fatalf(
			"impacted Tasks = %v, want %v",
			result.ImpactedTaskIDs,
			[]id.UUID{taskA, taskB},
		)
	}

	research := findMilestoneImpact(t, result, milestoneA)
	delivery := findMilestoneImpact(t, result, milestoneB)

	if !research.DirectlyAffected ||
		research.ImpactedTaskCount != 1 ||
		research.MaximumFinishDelayMinutes != 30 {
		t.Fatalf("unexpected Research impact: %#v", research)
	}

	if delivery.DirectlyAffected ||
		!delivery.Impacted ||
		delivery.MaximumStartDelayMinutes != 30 ||
		delivery.MaximumFinishDelayMinutes != 30 {
		t.Fatalf("unexpected downstream Delivery impact: %#v", delivery)
	}
}

func TestAnalyzeRoadmapImpactCanPreserveProjectCompletion(t *testing.T) {
	milestoneA := roadmapTestID(t, 1)
	milestoneB := roadmapTestID(t, 2)

	a := roadmapTestID(t, 3)
	b := roadmapTestID(t, 4)
	c := roadmapTestID(t, 5)
	d := roadmapTestID(t, 6)

	snapshot := impactTestSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestoneA, "Short route", 0, "in_progress", nil),
			roadmapMilestone(milestoneB, "Long route", 1, "in_progress", nil),
		},
		[]readmodel.TaskNode{
			{
				ID: a, Title: "Short preparation",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneA,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
			{
				ID: b, Title: "Long preparation",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneB,
				EstimateMinutes: impactEstimate(80),
				Revision:        1,
			},
			{
				ID: c, Title: "Short completion",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneA,
				EstimateMinutes: impactEstimate(30),
				Revision:        1,
			},
			{
				ID: d, Title: "Long completion",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneB,
				EstimateMinutes: impactEstimate(30),
				Revision:        1,
			},
		},
		[]readmodel.DependencyEdge{
			{
				PredecessorTaskID: a,
				SuccessorTaskID:   c,
				Type:              "finish_to_start",
			},
			{
				PredecessorTaskID: b,
				SuccessorTaskID:   d,
				Type:              "finish_to_start",
			},
		},
	)

	result, err := AnalyzeRoadmapImpact(
		snapshot,
		RoadmapImpactInput{
			DurationIncreases: map[id.UUID]int64{
				a: 10,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.BaselineProjectDurationMinutes != 110 ||
		result.AdjustedProjectDurationMinutes != 110 ||
		result.ProjectDelayMinutes != 0 ||
		result.ProjectCompletionDelayed {
		t.Fatalf("Project completion should be preserved: %#v", result)
	}

	if !reflect.DeepEqual(
		result.ImpactedTaskIDs,
		[]id.UUID{a, c},
	) {
		t.Fatalf(
			"impacted Tasks = %v, want [%s %s]",
			result.ImpactedTaskIDs,
			a.String(),
			c.String(),
		)
	}

	if !containsReason(
		result.ReasonCodes,
		"project_completion_preserved",
	) {
		t.Fatal("missing project_completion_preserved explanation")
	}
}

func TestAnalyzeRoadmapImpactIdentifiesCriticalPathChanges(t *testing.T) {
	milestoneA := roadmapTestID(t, 1)
	milestoneB := roadmapTestID(t, 2)

	a := roadmapTestID(t, 3)
	b := roadmapTestID(t, 4)
	c := roadmapTestID(t, 5)
	d := roadmapTestID(t, 6)

	snapshot := impactTestSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestoneA, "Route A", 0, "in_progress", nil),
			roadmapMilestone(milestoneB, "Route B", 1, "in_progress", nil),
		},
		[]readmodel.TaskNode{
			{
				ID: a, Title: "A preparation",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneA,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
			{
				ID: b, Title: "B preparation",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneB,
				EstimateMinutes: impactEstimate(80),
				Revision:        1,
			},
			{
				ID: c, Title: "A completion",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneA,
				EstimateMinutes: impactEstimate(30),
				Revision:        1,
			},
			{
				ID: d, Title: "B completion",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestoneB,
				EstimateMinutes: impactEstimate(30),
				Revision:        1,
			},
		},
		[]readmodel.DependencyEdge{
			{PredecessorTaskID: a, SuccessorTaskID: c, Type: "finish_to_start"},
			{PredecessorTaskID: b, SuccessorTaskID: d, Type: "finish_to_start"},
		},
	)

	result, err := AnalyzeRoadmapImpact(
		snapshot,
		RoadmapImpactInput{
			DurationIncreases: map[id.UUID]int64{
				a: 30,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ProjectDelayMinutes != 10 {
		t.Fatalf("Project delay = %d, want 10", result.ProjectDelayMinutes)
	}

	if !reflect.DeepEqual(
		result.BaselineCriticalTaskIDs,
		[]id.UUID{b, d},
	) {
		t.Fatalf("baseline critical Tasks = %v", result.BaselineCriticalTaskIDs)
	}

	if !reflect.DeepEqual(
		result.AdjustedCriticalTaskIDs,
		[]id.UUID{a, c},
	) {
		t.Fatalf("adjusted critical Tasks = %v", result.AdjustedCriticalTaskIDs)
	}

	routeA := findMilestoneImpact(t, result, milestoneA)
	routeB := findMilestoneImpact(t, result, milestoneB)

	if !routeA.CriticalityChanged {
		t.Fatal("Route A criticality change was not identified")
	}

	if !routeB.CriticalityChanged {
		t.Fatal("Route B criticality change was not identified")
	}
}

func TestAnalyzeRoadmapImpactRejectsMissingDurationEstimates(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	a := roadmapTestID(t, 2)
	b := roadmapTestID(t, 3)

	snapshot := impactTestSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Research", 0, "planned", nil),
		},
		[]readmodel.TaskNode{
			{
				ID: a, Title: "Task with estimate",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestone,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
			{
				ID: b, Title: "Task without estimate",
				GraphState:  graph.NodePending,
				MilestoneID: &milestone,
				Revision:    1,
			},
		},
		nil,
	)

	_, err := AnalyzeRoadmapImpact(
		snapshot,
		RoadmapImpactInput{},
	)

	if !errors.Is(err, ErrMissingDurationEstimate) {
		t.Fatalf("error = %v, want ErrMissingDurationEstimate", err)
	}

	var missing *MissingDurationEstimatesError

	if !errors.As(err, &missing) {
		t.Fatalf("error does not expose missing estimate details: %v", err)
	}

	if len(missing.Tasks) != 1 ||
		missing.Tasks[0].TaskID != b ||
		missing.Tasks[0].Title != "Task without estimate" {
		t.Fatalf("unexpected missing estimate details: %#v", missing.Tasks)
	}
}

func TestAnalyzeRoadmapImpactAcceptsExplicitDurationOverrides(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	a := roadmapTestID(t, 2)
	b := roadmapTestID(t, 3)

	snapshot := impactTestSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Research", 0, "planned", nil),
		},
		[]readmodel.TaskNode{
			{
				ID: a, Title: "Task A",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestone,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
			{
				ID: b, Title: "Task B",
				GraphState:  graph.NodePending,
				MilestoneID: &milestone,
				Revision:    1,
			},
		},
		[]readmodel.DependencyEdge{
			{
				PredecessorTaskID: a,
				SuccessorTaskID:   b,
				Type:              "finish_to_start",
			},
		},
	)

	result, err := AnalyzeRoadmapImpact(
		snapshot,
		RoadmapImpactInput{
			DurationOverrides: map[id.UUID]int64{
				b: 30,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.BaselineProjectDurationMinutes != 90 ||
		result.AdjustedProjectDurationMinutes != 90 {
		t.Fatalf("unexpected override calculation: %#v", result)
	}
}

func TestAnalyzeRoadmapImpactRejectsInvalidOverrides(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	task := roadmapTestID(t, 2)

	snapshot := impactTestSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Research", 0, "planned", nil),
		},
		[]readmodel.TaskNode{
			{
				ID:              task,
				Title:           "Task",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestone,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
		},
		nil,
	)

	tests := []struct {
		name  string
		input RoadmapImpactInput
		want  error
	}{
		{
			name: "negative override",
			input: RoadmapImpactInput{
				DurationOverrides: map[id.UUID]int64{
					task: -10,
				},
			},
			want: ErrNegativeDurationOverride,
		},
		{
			name: "negative increase",
			input: RoadmapImpactInput{
				DurationIncreases: map[id.UUID]int64{
					task: -10,
				},
			},
			want: ErrNegativeDurationIncrease,
		},
		{
			name: "unknown override",
			input: RoadmapImpactInput{
				DurationOverrides: map[id.UUID]int64{
					roadmapTestID(t, 3): 10,
				},
			},
			want: ErrUnknownImpactTask,
		},
		{
			name: "unknown increase",
			input: RoadmapImpactInput{
				DurationIncreases: map[id.UUID]int64{
					roadmapTestID(t, 4): 10,
				},
			},
			want: ErrUnknownImpactTask,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := AnalyzeRoadmapImpact(snapshot, test.input)

			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestAnalyzeRoadmapImpactPreservesCanonicalSnapshot(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	task := roadmapTestID(t, 2)

	snapshot := impactTestSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Research", 0, "in_progress", nil),
		},
		[]readmodel.TaskNode{
			{
				ID:              task,
				Title:           "Original Task",
				Status:          "ready",
				GraphState:      graph.NodePending,
				MilestoneID:     &milestone,
				EstimateMinutes: impactEstimate(60),
				Revision:        1,
			},
		},
		nil,
	)

	result, err := AnalyzeRoadmapImpact(
		snapshot,
		RoadmapImpactInput{
			DurationIncreases: map[id.UUID]int64{
				task: 30,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	result.Milestones[0].Title = "Tampered"

	if snapshot.Tasks[0].Title != "Original Task" ||
		snapshot.Tasks[0].Status != "ready" ||
		snapshot.Milestones[0].Status != "in_progress" {
		t.Fatal("impact analysis modified canonical read-model data")
	}

	if result.GraphRevision != snapshot.GraphRevision {
		t.Fatal("impact analysis changed the graph revision")
	}
}

func TestAnalyzeRoadmapImpactRejectsInvalidSnapshot(t *testing.T) {
	_, err := AnalyzeRoadmapImpact(
		nil,
		RoadmapImpactInput{},
	)

	if !errors.Is(err, ErrInvalidImpactInput) {
		t.Fatalf("error = %v, want ErrInvalidImpactInput", err)
	}
}

func findMilestoneImpact(
	t *testing.T,
	result *RoadmapImpactResult,
	milestoneID id.UUID,
) MilestoneImpact {
	t.Helper()

	for _, milestone := range result.Milestones {
		if milestone.MilestoneID == milestoneID {
			return milestone
		}
	}

	t.Fatalf("Milestone impact %s not found", milestoneID.String())
	return MilestoneImpact{}
}

func containsReason(
	reasons []string,
	target string,
) bool {
	for _, reason := range reasons {
		if reason == target {
			return true
		}
	}

	return false
}

var _ = time.UTC
