package dispatcher

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/config"
)

func executeApplicationRequest[Output any](
	t *testing.T,
	d *Dispatcher,
	requestID string,
	action string,
	params string,
) Output {
	t.Helper()

	raw := d.Dispatch(
		context.Background(),
		testRequest(requestID, action, params),
	)

	response := decodeResponse(t, raw)

	if !response.OK {
		t.Fatalf("action %s failed: %s", action, raw)
	}

	var output Output

	if err := json.Unmarshal(response.Result, &output); err != nil {
		t.Fatalf("decode %s result: %v", action, err)
	}

	return output
}

func TestApplicationDispatcher(t *testing.T) {
	application, err := bootstrap.NewWithOptions(
		context.Background(),
		config.Options{
			DataDir:  t.TempDir(),
			LogLevel: "error",
		},
	)

	if err != nil {
		t.Fatalf("initialize application: %v", err)
	}

	t.Cleanup(func() {
		if err := application.Close(); err != nil {
			t.Errorf("close application: %v", err)
		}
	})

	d, err := NewApplication(application)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(d.Close)

	project := executeApplicationRequest[projectResult](
		t,
		d,
		"project-create",
		"project.create",
		`{
			"title":"Research Management",
			"description":"Organize research deliverables.",
			"priority":2,
			"timezone":"Asia/Tokyo"
		}`,
	)

	if project.ID == "" ||
		project.Revision != 1 ||
		project.Title != "Research Management" {
		t.Fatalf("unexpected project: %+v", project)
	}

	projectKey := fmt.Sprintf(`{"id":%q}`, project.ID)

	loaded := executeApplicationRequest[projectResult](
		t,
		d,
		"project-get",
		"project.get",
		projectKey,
	)

	if loaded.ID != project.ID {
		t.Fatal("incorrect project returned")
	}

	projects := executeApplicationRequest[[]projectResult](
		t,
		d,
		"project-list",
		"project.list",
		`{"limit":20}`,
	)

	found := false

	for _, item := range projects {
		if item.ID == project.ID {
			found = true
		}
	}

	if !found {
		t.Fatal("created project missing from list")
	}

	updateParams := fmt.Sprintf(
		`{
			"id":%q,
			"revision":%d,
			"title":"Research and Publication",
			"description":"Organize publication deliverables.",
			"priority":2,
			"timezone":"Asia/Tokyo"
		}`,
		project.ID,
		project.Revision,
	)

	updated := executeApplicationRequest[projectResult](
		t,
		d,
		"project-update",
		"project.update",
		updateParams,
	)

	if updated.Revision <= project.Revision {
		t.Fatal("project revision did not advance")
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"project-stale-update",
				"project.update",
				updateParams,
			),
		),
		protocol.CodeConflict,
	)

	t.Log("PROJECT_SERVICE_INTEGRATION=PASS")
	t.Log("PROJECT_REVISION_PROTECTION=PASS")

	task := executeApplicationRequest[taskResult](
		t,
		d,
		"task-create",
		"task.create",
		fmt.Sprintf(
			`{
				"project_id":%q,
				"title":"Review source material",
				"type":"task",
				"priority":2,
				"estimate":{
					"minimum_minutes":15,
					"likely_minutes":30,
					"maximum_minutes":60
				}
			}`,
			project.ID,
		),
	)

	if task.ID == "" ||
		task.ProjectID == nil ||
		*task.ProjectID != project.ID ||
		task.Estimate == nil ||
		task.Estimate.LikelyMinutes == nil ||
		*task.Estimate.LikelyMinutes != 30 {
		t.Fatalf("unexpected task: %+v", task)
	}

	items := executeApplicationRequest[[]taskResult](
		t,
		d,
		"task-list",
		"task.list",
		fmt.Sprintf(
			`{"project_id":%q,"limit":20}`,
			project.ID,
		),
	)

	found = false

	for _, item := range items {
		if item.ID == task.ID {
			found = true
		}
	}

	if !found {
		t.Fatal("created task missing from project task list")
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"task-completion-bypass",
				"task.change_status",
				fmt.Sprintf(
					`{"id":%q,"revision":%d,"status":"completed"}`,
					task.ID,
					task.Revision,
				),
			),
		),
		protocol.CodeFailedPrecondition,
	)

	t.Log("TASK_SERVICE_INTEGRATION=PASS")
	t.Log("TASK_COMPLETION_REVIEW_PROTECTION=PASS")

	const originalCapture = "Develop a publication plan in 30 days."

	captureItem := executeApplicationRequest[captureResult](
		t,
		d,
		"capture-create",
		"capture.create",
		fmt.Sprintf(
			`{"raw_text":%q,"source":"manual"}`,
			originalCapture,
		),
	)

	if captureItem.ID == "" ||
		captureItem.RawText != originalCapture {
		t.Fatalf("unexpected capture: %+v", captureItem)
	}

	loadedCapture := executeApplicationRequest[captureResult](
		t,
		d,
		"capture-get",
		"capture.get",
		fmt.Sprintf(`{"id":%q}`, captureItem.ID),
	)

	if loadedCapture.RawText != originalCapture {
		t.Fatal("original capture text was modified")
	}

	t.Log("CAPTURE_SERVICE_INTEGRATION=PASS")
	t.Log("ORIGINAL_CAPTURE_PRESERVED=PASS")

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"invalid-project-id",
				"project.get",
				`{"id":"not-a-uuid"}`,
			),
		),
		protocol.CodeInvalidArgument,
	)

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"invalid-pagination",
				"task.list",
				`{"limit":10000}`,
			),
		),
		protocol.CodeInvalidArgument,
	)

	t.Log("APPLICATION_DISPATCHER_INTEGRATION=PASS")
}
func TestApplicationIntelligenceDispatcher(t *testing.T) {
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

	d, err := NewApplication(application)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(d.Close)

	captureItem := executeApplicationRequest[captureResult](
		t,
		d,
		"capture-create",
		"capture.create",
		`{
			"raw_text":"Develop a software project in 30 days.",
			"source":"manual"
		}`,
	)

	analysis := executeApplicationRequest[map[string]json.RawMessage](
		t,
		d,
		"capture-analyze",
		"capture.analyze",
		fmt.Sprintf(
			`{"id":%q,"timezone":"Asia/Tokyo"}`,
			captureItem.ID,
		),
	)

	if len(analysis["preview"]) == 0 {
		t.Fatal("capture analysis preview missing")
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"capture-unapproved",
				"capture.approve",
				`{"confirmed":false}`,
			),
		),
		protocol.CodeFailedPrecondition,
	)

	t.Log("NATIVE_CAPTURE_INTELLIGENCE=PASS")
	t.Log("NATIVE_CAPTURE_APPROVAL_PROTECTION=PASS")

	project := executeApplicationRequest[projectResult](
		t,
		d,
		"project-create",
		"project.create",
		`{
			"title":"Native intelligence integration",
			"priority":2,
			"timezone":"Asia/Tokyo"
		}`,
	)

	task := executeApplicationRequest[taskResult](
		t,
		d,
		"task-create",
		"task.create",
		fmt.Sprintf(
			`{
				"project_id":%q,
				"title":"Draft the decision slide",
				"type":"task",
				"priority":2,
				"estimate":{"likely_minutes":30}
			}`,
			project.ID,
		),
	)

	graph := executeApplicationRequest[map[string]json.RawMessage](
		t,
		d,
		"project-graph",
		"graph.get",
		fmt.Sprintf(
			`{"project_id":%q}`,
			project.ID,
		),
	)

	var graphTasks []struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal(
		graph["tasks"],
		&graphTasks,
	); err != nil {
		t.Fatal(err)
	}

	if len(graphTasks) != 1 ||
		graphTasks[0].ID != task.ID {
		t.Fatal("graph task identity mismatch")
	}

	t.Log("NATIVE_GRAPH_UUID_CONTRACT=PASS")

	recommendation := executeApplicationRequest[map[string]json.RawMessage](
		t,
		d,
		"next-action",
		"project.next_action",
		fmt.Sprintf(
			`{"project_id":%q}`,
			project.ID,
		),
	)

	if len(recommendation["suggestion"]) == 0 {
		t.Fatal("next-action contract missing")
	}

	dashboard := executeApplicationRequest[map[string]json.RawMessage](
		t,
		d,
		"dashboard",
		"dashboard.get",
		`{"horizon_days":14,"lookback_days":30}`,
	)

	if len(dashboard["projects"]) == 0 {
		t.Fatal("dashboard project results missing")
	}

	t.Log("NATIVE_RECOMMENDATION_ENGINE=PASS")
	t.Log("NATIVE_DASHBOARD=PASS")

	executeApplicationRequest[map[string]json.RawMessage](
		t,
		d,
		"definition-create",
		"definition.create",
		fmt.Sprintf(
			`{
				"task_id":%q,
				"title":"Verify decision statement",
				"required":true,
				"position":1
			}`,
			task.ID,
		),
	)

	review := executeApplicationRequest[map[string]json.RawMessage](
		t,
		d,
		"task-review",
		"task.completion_review",
		fmt.Sprintf(
			`{"id":%q}`,
			task.ID,
		),
	)

	if string(
		review["can_complete_normally"],
	) != "false" {
		t.Fatal("outstanding required criterion ignored")
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"task-unapproved",
				"task.complete",
				fmt.Sprintf(
					`{"id":%q,"revision":%d,"confirmed":false}`,
					task.ID,
					task.Revision,
				),
			),
		),
		protocol.CodeFailedPrecondition,
	)

	t.Log("NATIVE_DEFINITION_OF_DONE=PASS")
	t.Log("NATIVE_TASK_APPROVAL_PROTECTION=PASS")

	job := startTestComputation(
		t,
		d,
		"dashboard.get",
	)

	result := awaitComputation(
		t,
		d,
		job.JobID,
	)

	if result.State != "completed" {
		t.Fatalf(
			"dashboard computation failed: %+v",
			result,
		)
	}

	t.Log("NATIVE_INTELLIGENCE_COMPUTATION=PASS")
}
