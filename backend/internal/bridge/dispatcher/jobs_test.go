package dispatcher

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
)

func startTestComputation(
	t *testing.T,
	d *Dispatcher,
	action string,
) computationResult {
	t.Helper()

	response := decodeResponse(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"start-job",
				"job.start",
				fmt.Sprintf(
					`{"action":%q,"params":{}}`,
					action,
				),
			),
		),
	)

	if !response.OK {
		t.Fatalf("start job failed: %+v", response.Error)
	}

	var result computationResult

	if err := json.Unmarshal(
		response.Result,
		&result,
	); err != nil {
		t.Fatal(err)
	}

	if result.JobID == "" {
		t.Fatal("missing computation job ID")
	}

	return result
}

func awaitComputation(
	t *testing.T,
	d *Dispatcher,
	jobID string,
) computationResult {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		response := decodeResponse(
			t,
			d.Dispatch(
				context.Background(),
				testRequest(
					"poll-job",
					"job.status",
					fmt.Sprintf(
						`{"job_id":%q}`,
						jobID,
					),
				),
			),
		)

		if !response.OK {
			t.Fatalf(
				"poll failed: %+v",
				response.Error,
			)
		}

		var result computationResult

		if err := json.Unmarshal(
			response.Result,
			&result,
		); err != nil {
			t.Fatal(err)
		}

		if result.FinishedAt != nil {
			return result
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("computation did not finish")

	return computationResult{}
}

func TestComputationCompletesAndCanBeForgotten(t *testing.T) {
	d, err := newWithComputations(
		map[string]Handler{
			"example.calculate": typed(
				func(
					ctx context.Context,
					_ struct{},
				) (int, error) {
					return 42, nil
				},
			),
		},
		[]string{
			"example.calculate",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	job := startTestComputation(
		t,
		d,
		"example.calculate",
	)

	result := awaitComputation(
		t,
		d,
		job.JobID,
	)

	if result.State != "completed" ||
		string(result.Result) != "42" {
		t.Fatalf("unexpected job result: %+v", result)
	}

	params := fmt.Sprintf(
		`{"job_id":%q}`,
		job.JobID,
	)

	forgotten := decodeResponse(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"forget-job",
				"job.forget",
				params,
			),
		),
	)

	if !forgotten.OK {
		t.Fatal("completed job could not be forgotten")
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"missing-job",
				"job.status",
				params,
			),
		),
		protocol.CodeNotFound,
	)

	t.Log("COMPUTATION_RESULT_LIFECYCLE=PASS")
}

func TestComputationRejectsMutatingActions(t *testing.T) {
	d, err := newWithComputations(
		map[string]Handler{
			"example.write": typed(
				func(
					ctx context.Context,
					_ struct{},
				) (bool, error) {
					t.Error(
						"mutating handler was executed",
					)

					return true, nil
				},
			),
		},
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"write-job",
				"job.start",
				`{"action":"example.write","params":{}}`,
			),
		),
		protocol.CodeFailedPrecondition,
	)

	t.Log("COMPUTATION_MUTATION_PROTECTION=PASS")
}

func TestComputationCancellation(t *testing.T) {
	started := make(chan struct{})

	d, err := newWithComputations(
		map[string]Handler{
			"example.wait": typed(
				func(
					ctx context.Context,
					_ struct{},
				) (bool, error) {
					close(started)

					<-ctx.Done()

					return false, ctx.Err()
				},
			),
		},
		[]string{
			"example.wait",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	job := startTestComputation(
		t,
		d,
		"example.wait",
	)

	select {
	case <-started:

	case <-time.After(5 * time.Second):
		t.Fatal("job did not start")
	}

	response := decodeResponse(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"cancel-job",
				"job.cancel",
				fmt.Sprintf(
					`{"job_id":%q}`,
					job.JobID,
				),
			),
		),
	)

	if !response.OK {
		t.Fatal("job cancellation failed")
	}

	result := awaitComputation(t, d, job.JobID)

	if result.State != "canceled" ||
		result.Error == nil ||
		result.Error.Code != protocol.CodeCanceled {
		t.Fatalf(
			"unexpected cancellation result: %+v",
			result,
		)
	}

	t.Log("COMPUTATION_CANCELLATION=PASS")
}

func TestComputationShutdownDrainsWork(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan struct{})

	d, err := newWithComputations(
		map[string]Handler{
			"example.wait": typed(
				func(
					ctx context.Context,
					_ struct{},
				) (bool, error) {
					close(started)
					defer close(finished)

					<-ctx.Done()

					return false, ctx.Err()
				},
			),
		},
		[]string{
			"example.wait",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	startTestComputation(
		t,
		d,
		"example.wait",
	)

	select {
	case <-started:

	case <-time.After(5 * time.Second):
		t.Fatal("job did not start")
	}

	closed := make(chan struct{})

	go func() {
		d.Close()
		close(closed)
	}()

	select {
	case <-closed:

	case <-time.After(5 * time.Second):
		t.Fatal("dispatcher shutdown timed out")
	}

	select {
	case <-finished:

	default:
		t.Fatal(
			"dispatcher closed before computation finished",
		)
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest(
				"closed",
				"job.describe",
				`{}`,
			),
		),
		protocol.CodeClosed,
	)

	t.Log("COMPUTATION_SHUTDOWN_DRAIN=PASS")
}
