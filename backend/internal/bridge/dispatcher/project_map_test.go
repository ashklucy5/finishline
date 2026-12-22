package dispatcher

import (
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func mapFixture(t *testing.T) *readmodel.Snapshot {
	t.Helper()

	a, err := id.Parse("018f0000-0000-7000-8000-000000000001")
	if err != nil {
		t.Fatal(err)
	}

	b, err := id.Parse("018f0000-0000-7000-8000-000000000002")
	if err != nil {
		t.Fatal(err)
	}

	c, err := id.Parse("018f0000-0000-7000-8000-000000000003")
	if err != nil {
		t.Fatal(err)
	}

	projectID, err := id.Parse(
		"018f0000-0000-7000-8000-000000000010",
	)
	if err != nil {
		t.Fatal(err)
	}

	dependency, err := domain.NewTaskDependency(
		a,
		b,
		domain.DependencyFinishToStart,
		5,
	)
	if err != nil {
		t.Fatal(err)
	}

	g, err := graph.NewGraph(
		[]graph.Node{
			{ID: a, State: graph.NodePending},
			{ID: b, State: graph.NodePending},
			{ID: c, State: graph.NodePending},
		},
		[]domain.TaskDependency{*dependency},
	)
	if err != nil {
		t.Fatal(err)
	}

	first := int64(20)
	second := int64(30)
	parallel := int64(10)

	return &readmodel.Snapshot{
		ReadModelVersion: readmodel.ReadModelVersion,
		ProjectID:        projectID,
		GraphRevision:    7,
		Project: readmodel.ProjectNode{
			ID:    projectID,
			Title: "Product launch",
		},
		Graph: g,
		Tasks: []readmodel.TaskNode{
			{
				ID:              a,
				Title:           "Research",
				Status:          "ready",
				GraphState:      graph.NodePending,
				EstimateMinutes: &first,
				Revision:        1,
			},
			{
				ID:              b,
				Title:           "Design",
				Status:          "ready",
				GraphState:      graph.NodePending,
				EstimateMinutes: &second,
				Revision:        1,
			},
			{
				ID:              c,
				Title:           "Prepare assets",
				Status:          "ready",
				GraphState:      graph.NodePending,
				EstimateMinutes: &parallel,
				Revision:        1,
			},
		},
		Dependencies: []readmodel.DependencyEdge{
			{
				PredecessorTaskID: a,
				SuccessorTaskID:   b,
				Type:              "finish_to_start",
				LagMinutes:        5,
			},
		},
	}
}

func TestProjectMapNativeEvidence(t *testing.T) {
	snapshot := mapFixture(t)

	result, err := projectMapPresentation(
		snapshot,
		nil,
		true,
	)
	if err != nil {
		t.Fatal(err)
	}

	nodes := result["nodes"].([]object)
	edges := result["edges"].([]object)

	if len(nodes) != 3 || len(edges) != 1 {
		t.Fatal("stored topology was not preserved")
	}

	if nodes[0]["layer"] != 0 ||
		nodes[1]["layer"] != 1 ||
		nodes[2]["layer"] != 0 {
		t.Fatal("incorrect topological layers")
	}

	if nodes[1]["start_blocked"] != true {
		t.Fatal("native start blocker was lost")
	}

	if nodes[1]["timing_unverified"] != true {
		t.Fatal("positive dependency lag was not exposed")
	}

	if nodes[0]["critical"] != true ||
		nodes[1]["critical"] != true ||
		nodes[2]["critical"] != false {
		t.Fatal("incorrect critical task evidence")
	}

	if edges[0]["critical"] != true {
		t.Fatal("critical dependency was not exposed")
	}

	duration := result["critical_path_minutes"].(*int64)

	if duration == nil || *duration != 55 {
		t.Fatalf("unexpected critical path duration: %v", duration)
	}
}

func TestProjectMapMissingEstimate(t *testing.T) {
	snapshot := mapFixture(t)

	snapshot.Tasks[1].EstimateMinutes = nil

	result, err := projectMapPresentation(
		snapshot,
		nil,
		true,
	)
	if err != nil {
		t.Fatal(err)
	}

	duration := result["critical_path_minutes"].(*int64)

	if duration != nil {
		t.Fatal("missing effort produced a false critical path")
	}

	if result["critical_path_reason"] != "missing_estimates" {
		t.Fatal("missing estimate reason was not preserved")
	}
}

func TestProjectMapPinnedPosition(t *testing.T) {
	snapshot := mapFixture(t)

	result, err := projectMapPresentation(
		snapshot,
		[]readmodel.LayoutPosition{
			{
				NodeID:   snapshot.Tasks[0].ID,
				X:        240,
				Y:        180,
				Pinned:   true,
				Revision: 3,
			},
		},
		true,
	)
	if err != nil {
		t.Fatal(err)
	}

	nodes := result["nodes"].([]object)

	position := nodes[0]["position"].(object)

	if position["x"] != float64(240) ||
		position["y"] != float64(180) ||
		nodes[0]["layout_revision"] != int64(3) {
		t.Fatal("saved layout evidence was not preserved")
	}

	if nodes[1]["position"] != nil {
		t.Fatal("an unsaved position was fabricated")
	}
}
