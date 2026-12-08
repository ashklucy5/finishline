package roadmap

import (
	"errors"
	"reflect"
	"testing"
	"time"

	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func roadmapTestID(t *testing.T, minute int) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(
		time.Date(
			2026,
			12,
			8,
			12,
			minute,
			0,
			0,
			time.UTC,
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func roadmapSnapshot(
	t *testing.T,
	milestones []readmodel.MilestoneNode,
	tasks []readmodel.TaskNode,
	dependencies []readmodel.DependencyEdge,
) *readmodel.Snapshot {
	t.Helper()

	projectID := roadmapTestID(t, 100)

	// Keep only unique Task IDs when constructing the dependency graph.
	// The original Task slice remains unchanged so roadmap projection
	// can independently validate duplicate Task records.
	nodes := make([]graph.Node, 0, len(tasks))
	seen := make(map[id.UUID]struct{}, len(tasks))

	for _, task := range tasks {
		if _, exists := seen[task.ID]; exists {
			continue
		}

		seen[task.ID] = struct{}{}

		nodes = append(nodes, graph.Node{
			ID:    task.ID,
			State: task.GraphState,
		})
	}

	taskGraph, err := graph.NewGraph(nodes, nil)
	if err != nil {
		t.Fatalf("NewGraph(): %v", err)
	}

	return &readmodel.Snapshot{
		ReadModelVersion: readmodel.ReadModelVersion,
		ProjectID:        projectID,
		GraphRevision:    1,

		Project: readmodel.ProjectNode{
			ID:       projectID,
			Title:    "Roadmap test project",
			Status:   "active",
			Revision: 1,
		},

		Milestones:   milestones,
		Tasks:        tasks,
		Dependencies: dependencies,
		Graph:        taskGraph,
	}
}
func roadmapMilestone(
	id id.UUID,
	title string,
	sequence int,
	status string,
	target *time.Time,
) readmodel.MilestoneNode {
	var targetMS *int64

	if target != nil {
		value := target.UnixMilli()
		targetMS = &value
	}

	return readmodel.MilestoneNode{
		ID:          id,
		Title:       title,
		Description: "Test milestone",
		TargetAtMS:  targetMS,
		Sequence:    sequence,
		Status:      status,
		Revision:    1,
	}
}

func roadmapTask(
	taskID id.UUID,
	title string,
	state graph.NodeState,
	milestoneID *id.UUID,
) readmodel.TaskNode {
	var copiedMilestone *id.UUID

	if milestoneID != nil {
		value := *milestoneID
		copiedMilestone = &value
	}

	return readmodel.TaskNode{
		ID:          taskID,
		Title:       title,
		Status:      string(state),
		GraphState:  state,
		TaskType:    "task",
		Priority:    3,
		MilestoneID: copiedMilestone,
		Revision:    1,
	}
}

func TestBuildProjectRoadmapCalculatesMilestoneProgress(t *testing.T) {
	milestoneA := roadmapTestID(t, 1)
	milestoneB := roadmapTestID(t, 2)

	taskA := roadmapTestID(t, 3)
	taskB := roadmapTestID(t, 4)
	taskC := roadmapTestID(t, 5)
	taskD := roadmapTestID(t, 6)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(
				milestoneA,
				"Research",
				0,
				string(projectdomain.MilestoneStatusInProgress),
				nil,
			),
			roadmapMilestone(
				milestoneB,
				"Delivery",
				1,
				string(projectdomain.MilestoneStatusPlanned),
				nil,
			),
		},
		[]readmodel.TaskNode{
			roadmapTask(taskA, "Research 1", graph.NodeCompleted, &milestoneA),
			roadmapTask(taskB, "Research 2", graph.NodeCompleted, &milestoneA),
			roadmapTask(taskC, "Research 3", graph.NodeInProgress, &milestoneA),
			roadmapTask(taskD, "Delivery 1", graph.NodePending, &milestoneB),
		},
		nil,
	)

	result, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatalf("BuildProjectRoadmap(): %v", err)
	}

	research := findMilestoneProjection(t, result, milestoneA)

	if research.Progress.Total != 3 ||
		research.Progress.Completed != 2 ||
		research.Progress.InProgress != 1 ||
		research.Progress.CompletionPercent != 66.67 {
		t.Fatalf("unexpected Research progress: %#v", research.Progress)
	}

	delivery := findMilestoneProjection(t, result, milestoneB)

	if delivery.Progress.Total != 1 ||
		delivery.Progress.Pending != 1 ||
		delivery.Progress.CompletionPercent != 0 {
		t.Fatalf("unexpected Delivery progress: %#v", delivery.Progress)
	}

	if result.ProjectProgress.Total != 4 ||
		result.ProjectProgress.Completed != 2 ||
		result.ProjectProgress.InProgress != 1 ||
		result.ProjectProgress.Pending != 1 ||
		result.ProjectProgress.CompletionPercent != 50 {
		t.Fatalf("unexpected Project progress: %#v", result.ProjectProgress)
	}
}

func TestBuildProjectRoadmapClassifiesMilestoneScheduleSignals(t *testing.T) {
	asOf := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	overdueTarget := asOf.Add(-time.Hour)
	atRiskTarget := asOf.Add(48 * time.Hour)
	onTrackTarget := asOf.Add(10 * 24 * time.Hour)

	ids := []id.UUID{
		roadmapTestID(t, 1),
		roadmapTestID(t, 2),
		roadmapTestID(t, 3),
		roadmapTestID(t, 4),
		roadmapTestID(t, 5),
	}

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(ids[0], "Overdue", 0, "in_progress", &overdueTarget),
			roadmapMilestone(ids[1], "At risk", 1, "planned", &atRiskTarget),
			roadmapMilestone(ids[2], "On track", 2, "planned", &onTrackTarget),
			roadmapMilestone(ids[3], "Completed", 3, "completed", &overdueTarget),
			roadmapMilestone(ids[4], "No target", 4, "planned", nil),
		},
		nil,
		nil,
	)

	result, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf:         asOf,
			AtRiskWindow: 72 * time.Hour,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		id     id.UUID
		signal ScheduleSignal
	}{
		{ids[0], ScheduleOverdue},
		{ids[1], ScheduleAtRisk},
		{ids[2], ScheduleOnTrack},
		{ids[3], ScheduleCompleted},
		{ids[4], ScheduleNoTarget},
	}

	for _, test := range tests {
		item := findMilestoneProjection(t, result, test.id)

		if item.ScheduleSignal != test.signal {
			t.Errorf(
				"Milestone %s signal = %s, want %s",
				item.Title,
				item.ScheduleSignal,
				test.signal,
			)
		}
	}

	if result.OverdueMilestoneCount != 1 ||
		result.AtRiskMilestoneCount != 1 ||
		result.CompletedMilestoneCount != 1 ||
		result.TotalMilestoneCount != 5 {
		t.Fatalf("unexpected roadmap schedule counts: %#v", result)
	}
}

func TestBuildProjectRoadmapAggregatesMilestoneDependencies(t *testing.T) {
	milestoneA := roadmapTestID(t, 1)
	milestoneB := roadmapTestID(t, 2)

	taskA := roadmapTestID(t, 3)
	taskB := roadmapTestID(t, 4)
	taskC := roadmapTestID(t, 5)
	taskD := roadmapTestID(t, 6)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestoneA, "Planning", 0, "in_progress", nil),
			roadmapMilestone(milestoneB, "Delivery", 1, "planned", nil),
		},
		[]readmodel.TaskNode{
			roadmapTask(taskA, "Planning A", graph.NodePending, &milestoneA),
			roadmapTask(taskB, "Delivery A", graph.NodePending, &milestoneB),
			roadmapTask(taskC, "Planning B", graph.NodePending, &milestoneA),
			roadmapTask(taskD, "Unassigned", graph.NodePending, nil),
		},
		[]readmodel.DependencyEdge{
			{
				PredecessorTaskID: taskA,
				SuccessorTaskID:   taskB,
				Type:              "finish_to_start",
				LagMinutes:        0,
			},
			{
				PredecessorTaskID: taskC,
				SuccessorTaskID:   taskB,
				Type:              "start_to_start",
				LagMinutes:        5,
			},
			{
				PredecessorTaskID: taskA,
				SuccessorTaskID:   taskC,
				Type:              "finish_to_finish",
				LagMinutes:        0,
			},
			{
				PredecessorTaskID: taskD,
				SuccessorTaskID:   taskB,
				Type:              "finish_to_start",
				LagMinutes:        0,
			},
			{
				PredecessorTaskID: taskB,
				SuccessorTaskID:   taskD,
				Type:              "start_to_finish",
				LagMinutes:        0,
			},
		},
	)

	result, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Dependencies) != 1 {
		t.Fatalf("milestone dependencies = %d, want 1", len(result.Dependencies))
	}

	dependency := result.Dependencies[0]

	if dependency.FromMilestoneID != milestoneA ||
		dependency.ToMilestoneID != milestoneB ||
		dependency.TaskDependencyCount != 2 {
		t.Fatalf("unexpected milestone dependency: %#v", dependency)
	}

	if len(dependency.Types) != 2 ||
		dependency.Types[0].Type != "finish_to_start" ||
		dependency.Types[0].Count != 1 ||
		dependency.Types[1].Type != "start_to_start" ||
		dependency.Types[1].Count != 1 {
		t.Fatalf("unexpected dependency type aggregation: %#v", dependency.Types)
	}

	planning := findMilestoneProjection(t, result, milestoneA)
	delivery := findMilestoneProjection(t, result, milestoneB)

	if planning.InternalDependencyCount != 1 {
		t.Fatalf("internal dependencies = %d, want 1", planning.InternalDependencyCount)
	}

	if planning.OutgoingMilestoneDependencyCount != 2 {
		t.Fatalf("outgoing dependencies = %d, want 2", planning.OutgoingMilestoneDependencyCount)
	}

	if delivery.IncomingMilestoneDependencyCount != 2 {
		t.Fatalf("incoming dependencies = %d, want 2", delivery.IncomingMilestoneDependencyCount)
	}

	if delivery.UnassignedIncomingDependencyCount != 1 {
		t.Fatalf(
			"unassigned incoming dependencies = %d, want 1",
			delivery.UnassignedIncomingDependencyCount,
		)
	}

	if delivery.UnassignedOutgoingDependencyCount != 1 {
		t.Fatalf(
			"unassigned outgoing dependencies = %d, want 1",
			delivery.UnassignedOutgoingDependencyCount,
		)
	}
}

func TestBuildProjectRoadmapCountsUnassignedTasks(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	archivedMilestone := roadmapTestID(t, 2)

	taskA := roadmapTestID(t, 3)
	taskB := roadmapTestID(t, 4)
	taskC := roadmapTestID(t, 5)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Active milestone", 0, "planned", nil),
		},
		[]readmodel.TaskNode{
			roadmapTask(taskA, "Assigned", graph.NodePending, &milestone),
			roadmapTask(taskB, "Unassigned", graph.NodePending, nil),
			roadmapTask(taskC, "Archived milestone task", graph.NodeCompleted, &archivedMilestone),
		},
		nil,
	)

	result, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.UnassignedTaskCount != 2 {
		t.Fatalf("unassigned Tasks = %d, want 2", result.UnassignedTaskCount)
	}

	if result.ProjectProgress.Total != 3 ||
		result.ProjectProgress.Completed != 1 {
		t.Fatalf("Project progress omitted unassigned Tasks: %#v", result.ProjectProgress)
	}

	item := findMilestoneProjection(t, result, milestone)

	if item.Progress.Total != 1 {
		t.Fatalf("Milestone progress = %#v, want one assigned Task", item.Progress)
	}
}

func TestBuildProjectRoadmapDetectsCompletionStatusMismatch(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	taskA := roadmapTestID(t, 2)
	taskB := roadmapTestID(t, 3)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Completed milestone", 0, "completed", nil),
		},
		[]readmodel.TaskNode{
			roadmapTask(taskA, "Completed Task", graph.NodeCompleted, &milestone),
			roadmapTask(taskB, "Pending Task", graph.NodePending, &milestone),
		},
		nil,
	)

	result, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	item := findMilestoneProjection(t, result, milestone)

	if !item.CompletionStatusMismatch {
		t.Fatal("completed Milestone with unfinished Tasks should expose a mismatch")
	}

	if item.ScheduleSignal != ScheduleCompleted {
		t.Fatal("projection must preserve the explicitly stored Milestone status")
	}
}

func TestBuildProjectRoadmapSortsMilestonesDeterministically(t *testing.T) {
	first := roadmapTestID(t, 1)
	second := roadmapTestID(t, 2)
	third := roadmapTestID(t, 3)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(second, "Second", 1, "planned", nil),
			roadmapMilestone(third, "Third", 2, "planned", nil),
			roadmapMilestone(first, "First", 0, "planned", nil),
		},
		nil,
		nil,
	)

	result, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	want := []id.UUID{first, second, third}

	got := make([]id.UUID, 0, len(result.Milestones))

	for _, item := range result.Milestones {
		got = append(got, item.ID)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Milestone order = %v, want %v", got, want)
	}
}

func TestBuildProjectRoadmapRejectsInvalidInput(t *testing.T) {
	asOf := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	validSnapshot := roadmapSnapshot(
		t,
		nil,
		nil,
		nil,
	)

	tests := []struct {
		name     string
		snapshot *readmodel.Snapshot
		options  ProjectionOptions
		target   error
	}{
		{
			name:     "nil snapshot",
			snapshot: nil,
			options:  ProjectionOptions{AsOf: asOf},
			target:   ErrInvalidProjectionInput,
		},
		{
			name:     "missing timestamp",
			snapshot: validSnapshot,
			options:  ProjectionOptions{},
			target:   ErrInvalidProjectionTime,
		},
		{
			name:     "negative risk window",
			snapshot: validSnapshot,
			options: ProjectionOptions{
				AsOf:         asOf,
				AtRiskWindow: -time.Hour,
			},
			target: ErrInvalidRiskWindow,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := BuildProjectRoadmap(
				test.snapshot,
				test.options,
			)

			if !errors.Is(err, test.target) {
				t.Fatalf("error = %v, want %v", err, test.target)
			}
		})
	}
}

func TestBuildProjectRoadmapRejectsDuplicateTasks(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	task := roadmapTestID(t, 2)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Milestone", 0, "planned", nil),
		},
		[]readmodel.TaskNode{
			roadmapTask(task, "Task A", graph.NodePending, &milestone),
			roadmapTask(task, "Task B", graph.NodePending, &milestone),
		},
		nil,
	)

	_, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)

	if !errors.Is(err, ErrDuplicateTask) {
		t.Fatalf("error = %v, want ErrDuplicateTask", err)
	}
}

func TestBuildProjectRoadmapRejectsUnknownDependencyTask(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	taskA := roadmapTestID(t, 2)
	unknown := roadmapTestID(t, 3)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Milestone", 0, "planned", nil),
		},
		[]readmodel.TaskNode{
			roadmapTask(taskA, "Task", graph.NodePending, &milestone),
		},
		[]readmodel.DependencyEdge{
			{
				PredecessorTaskID: unknown,
				SuccessorTaskID:   taskA,
				Type:              "finish_to_start",
			},
		},
	)

	_, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)

	if !errors.Is(err, ErrUnknownDependencyTask) {
		t.Fatalf("error = %v, want ErrUnknownDependencyTask", err)
	}
}

func TestBuildProjectRoadmapDoesNotMutateSnapshot(t *testing.T) {
	milestone := roadmapTestID(t, 1)
	task := roadmapTestID(t, 2)

	snapshot := roadmapSnapshot(
		t,
		[]readmodel.MilestoneNode{
			roadmapMilestone(milestone, "Milestone", 0, "planned", nil),
		},
		[]readmodel.TaskNode{
			roadmapTask(task, "Task", graph.NodePending, &milestone),
		},
		nil,
	)

	originalTitle := snapshot.Tasks[0].Title
	originalStatus := snapshot.Milestones[0].Status

	_, err := BuildProjectRoadmap(
		snapshot,
		ProjectionOptions{
			AsOf: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if snapshot.Tasks[0].Title != originalTitle ||
		snapshot.Milestones[0].Status != originalStatus {
		t.Fatal("roadmap projection mutated canonical read-model data")
	}
}

func findMilestoneProjection(
	t *testing.T,
	result *ProjectRoadmap,
	milestoneID id.UUID,
) MilestoneProjection {
	t.Helper()

	for _, milestone := range result.Milestones {
		if milestone.ID == milestoneID {
			return milestone
		}
	}

	t.Fatalf("Milestone %s not found", milestoneID.String())
	return MilestoneProjection{}
}
