package dispatcher

import (
	"context"
	"fmt"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
)

type workspaceMapWorkflowNode struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Revision int64  `json:"revision"`
	Layer    int    `json:"layer"`
}

type workspaceMapWorkflowResult struct {
	ProjectID string                     `json:"project_id"`
	Title     string                     `json:"title"`
	Nodes     []workspaceMapWorkflowNode `json:"nodes"`
}

func TestProjectMapWorkflow(t *testing.T) {
	application, err := bootstrap.NewWithOptions(
		context.Background(),
		config.Options{
			DataDir:  t.TempDir(),
			LogLevel: "error",
		},
	)
	if err != nil {
		t.Fatalf("initialize isolated application: %v", err)
	}

	t.Cleanup(func() {
		if err := application.Close(); err != nil {
			t.Errorf("close isolated application: %v", err)
		}
	})

	d, err := NewApplication(application)
	if err != nil {
		t.Fatalf("initialize dispatcher: %v", err)
	}

	t.Cleanup(d.Close)

	project := executeApplicationRequest[projectResult](
		t,
		d,
		"workflow-project-create",
		"project.create",
		`{
			"title":"Product launch",
			"description":"Workspace regression project",
			"priority":2,
			"timezone":"Asia/Shanghai"
		}`,
	)

	if project.ID == "" {
		t.Fatal("created project has no identity")
	}

	if project.Revision < 1 {
		t.Fatal("created project has invalid revision")
	}

	task := executeApplicationRequest[taskResult](
		t,
		d,
		"workflow-task-create",
		"task.create",
		fmt.Sprintf(
			`{
				"project_id":%q,
				"title":"Visual design",
				"type":"task",
				"priority":2,
				"estimate":{
					"minimum_minutes":30,
					"likely_minutes":45,
					"maximum_minutes":60
				}
			}`,
			project.ID,
		),
	)

	if task.ID == "" {
		t.Fatal("created task has no identity")
	}

	if task.ProjectID == nil {
		t.Fatal("created task has no assigned project")
	}

	if *task.ProjectID != project.ID {
		t.Fatal("created task belongs to an unexpected project")
	}

	list := executeApplicationRequest[[]taskResult](
		t,
		d,
		"workflow-task-list",
		"task.list",
		fmt.Sprintf(
			`{
				"project_id":%q,
				"limit":20
			}`,
			project.ID,
		),
	)

	found := false

	for _, item := range list {
		if item.ID == task.ID {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("assigned task missing from project task list")
	}

	graph := executeApplicationRequest[workspaceMapWorkflowResult](
		t,
		d,
		"workflow-graph-map",
		"graph.map",
		fmt.Sprintf(
			`{"project_id":%q}`,
			project.ID,
		),
	)

	if graph.ProjectID != project.ID {
		t.Fatal("graph returned an unexpected project")
	}

	if graph.Title != "Product launch" {
		t.Fatalf("unexpected graph title: %q", graph.Title)
	}

	found = false

	for _, node := range graph.Nodes {
		if node.ID != task.ID {
			continue
		}

		found = true

		if node.Title != "Visual design" {
			t.Fatalf("unexpected graph node title: %q", node.Title)
		}

		if node.Revision != task.Revision {
			t.Fatalf(
				"graph revision mismatch: got %d, want %d",
				node.Revision,
				task.Revision,
			)
		}

		if node.Layer < 0 {
			t.Fatalf("invalid graph layer: %d", node.Layer)
		}
	}

	if !found {
		t.Fatal("assigned task missing from project map")
	}

	otherProject := executeApplicationRequest[projectResult](
		t,
		d,
		"workflow-other-project-create",
		"project.create",
		`{
			"title":"Independent project",
			"description":"Project isolation regression",
			"priority":2,
			"timezone":"Asia/Shanghai"
		}`,
	)

	otherGraph := executeApplicationRequest[workspaceMapWorkflowResult](
		t,
		d,
		"workflow-other-graph-map",
		"graph.map",
		fmt.Sprintf(
			`{"project_id":%q}`,
			otherProject.ID,
		),
	)

	if otherGraph.ProjectID != otherProject.ID {
		t.Fatal("second graph returned an unexpected project")
	}

	for _, node := range otherGraph.Nodes {
		if node.ID == task.ID {
			t.Fatal("task leaked into an unrelated project graph")
		}
	}

	t.Log("PROJECT_CREATION=PASS")
	t.Log("TASK_CREATION=PASS")
	t.Log("TASK_PROJECT_ASSIGNMENT=PASS")
	t.Log("PROJECT_TASK_LIST=PASS")
	t.Log("PROJECT_MAP_VISIBILITY=PASS")
	t.Log("PROJECT_MAP_ISOLATION=PASS")
}
