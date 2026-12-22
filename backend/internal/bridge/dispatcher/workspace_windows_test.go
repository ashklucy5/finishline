package dispatcher

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/config"
)

func TestWorkspaceDispatcher(t *testing.T) {
	application, err := bootstrap.NewWithOptions(
		context.Background(),
		config.Options{
			DataDir:  t.TempDir(),
			LogLevel: "error",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := application.Close(); err != nil {
			t.Errorf("close application: %v", err)
		}
	})

	dispatcher, err := NewApplication(application)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(dispatcher.Close)

	execute := func(
		requestID string,
		action string,
		params object,
	) object {
		t.Helper()

		raw, err := json.Marshal(params)
		if err != nil {
			t.Fatal(err)
		}

		return executeApplicationRequest[object](
			t,
			dispatcher,
			requestID,
			action,
			string(raw),
		)
	}

	area := execute(
		"create-area",
		"life_area.create",
		object{
			"name":        "Research",
			"description": "Research activities",
			"sort_order":  1,
		},
	)

	areaID := area["id"]

	if areaID == nil || area["revision"] != float64(1) {
		t.Fatalf("unexpected area: %+v", area)
	}

	execute(
		"update-area",
		"life_area.update",
		object{
			"id":          areaID,
			"revision":    1,
			"name":        "Research and development",
			"description": "Updated description",
			"sort_order":  1,
		},
	)

	stale, err := json.Marshal(object{
		"id":       areaID,
		"revision": 1,
		"name":     "Stale update",
	})
	if err != nil {
		t.Fatal(err)
	}

	requireErrorCode(
		t,
		dispatcher.Dispatch(
			context.Background(),
			testRequest(
				"stale-area",
				"life_area.update",
				string(stale),
			),
		),
		protocol.CodeConflict,
	)

	goal := execute(
		"create-goal",
		"goal.create",
		object{
			"area_id":          areaID,
			"title":            "Complete research",
			"outcome":          "Finish the research report",
			"success_criteria": "Ten reviewed sections",
			"priority":         2,
		},
	)

	metric := execute(
		"create-metric",
		"goal_metric.create",
		object{
			"goal_id":        goal["id"],
			"name":           "Reviewed sections",
			"target_value":   10,
			"current_value":  1,
			"baseline_value": 0,
			"direction":      "increase",
			"unit":           "sections",
		},
	)

	updated := execute(
		"record-measurement",
		"goal_metric.measure",
		object{
			"id":       metric["id"],
			"revision": metric["revision"],
			"value":    5,
		},
	)

	if updated["current_value"] != float64(5) {
		t.Fatalf("measurement not stored: %+v", updated)
	}

	if updated["progress_percentage"] != float64(50) {
		t.Fatalf("unexpected native progress: %+v", updated)
	}

	project := execute(
		"create-project",
		"project.create",
		object{
			"title":    "Research project",
			"timezone": "UTC",
			"priority": 2,
		},
	)

	first := execute(
		"create-first-task",
		"task.create",
		object{
			"project_id": project["id"],
			"title":      "Review references",
			"type":       "task",
			"priority":   2,
		},
	)

	second := execute(
		"create-second-task",
		"task.create",
		object{
			"project_id": project["id"],
			"title":      "Draft report",
			"type":       "task",
			"priority":   2,
		},
	)

	execute(
		"create-dependency",
		"dependency.add",
		object{
			"predecessor_task_id": first["id"],
			"successor_task_id":   second["id"],
			"type":                "finish_to_start",
			"lag_minutes":         0,
		},
	)

	cycle, err := json.Marshal(object{
		"predecessor_task_id": second["id"],
		"successor_task_id":   first["id"],
		"type":                "finish_to_start",
	})
	if err != nil {
		t.Fatal(err)
	}

	requireErrorCode(
		t,
		dispatcher.Dispatch(
			context.Background(),
			testRequest(
				"reject-cycle",
				"dependency.add",
				string(cycle),
			),
		),
		protocol.CodeConflict,
	)

	tag := execute(
		"create-tag",
		"tag.create",
		object{
			"name": "Research",
		},
	)

	execute(
		"link-tag",
		"tag.link",
		object{
			"task_id": first["id"],
			"tag_id":  tag["id"],
		},
	)

	t.Log("WORKSPACE_NATIVE_SERVICES=PASS")
	t.Log("WORKSPACE_REVISION_PROTECTION=PASS")
	t.Log("WORKSPACE_DEPENDENCY_CYCLE_PROTECTION=PASS")
	t.Log("WORKSPACE_GOAL_MEASUREMENT=PASS")
}

func TestWorkspaceCommandRejectsUnknownFields(t *testing.T) {
	handler := workspaceCommand(
		func(_ context.Context, input struct {
			Name string
		}) (string, error) {
			return input.Name, nil
		},
		func(value string) string {
			return value
		},
		field("name", "Name"),
	)

	_, err := handler(
		context.Background(),
		json.RawMessage(`{"name":"Example","unexpected":true}`),
	)

	if err == nil {
		t.Fatal("unknown command field was accepted")
	}
}
