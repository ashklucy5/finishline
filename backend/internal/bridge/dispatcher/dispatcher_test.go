package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
)

func testRequest(requestID, action, params string) []byte {
	return []byte(fmt.Sprintf(
		`{"version":1,"request_id":%q,"action":%q,"params":%s}`,
		requestID,
		action,
		params,
	))
}

func decodeResponse(t *testing.T, raw []byte) protocol.Response {
	t.Helper()

	var response protocol.Response

	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Version != protocol.Version {
		t.Fatalf("unexpected protocol version: %d", response.Version)
	}

	return response
}

func requireErrorCode(
	t *testing.T,
	raw []byte,
	code string,
) {
	t.Helper()

	response := decodeResponse(t, raw)

	if response.OK ||
		response.Error == nil ||
		response.Error.Code != code {
		t.Fatalf(
			"wanted error %q, got %s",
			code,
			string(raw),
		)
	}
}

func receiveResponse(
	t *testing.T,
	responses <-chan []byte,
) []byte {
	t.Helper()

	select {
	case response := <-responses:
		return response

	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for response")
		return nil
	}
}

func TestDispatcherRoutesTypedParameters(t *testing.T) {
	type input struct {
		Value int `json:"value"`
	}

	d, err := New(map[string]Handler{
		"math.double": typed(
			func(ctx context.Context, value input) (int, error) {
				return value.Value * 2, nil
			},
		),
	})

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	raw := d.Dispatch(
		context.Background(),
		testRequest("request-001", "math.double", `{"value":21}`),
	)

	response := decodeResponse(t, raw)

	if !response.OK ||
		response.RequestID != "request-001" ||
		string(response.Result) != "42" {
		t.Fatalf("unexpected response: %s", raw)
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest("request-002", "math.double", `{"unknown":5}`),
		),
		protocol.CodeInvalidArgument,
	)

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest("request-003", "missing.action", `{}`),
		),
		protocol.CodeUnknownAction,
	)
}

func TestDispatcherDescription(t *testing.T) {
	d, err := New(map[string]Handler{
		"example.read": typed(
			func(ctx context.Context, _ struct{}) (bool, error) {
				return true, nil
			},
		),
	})

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	response := decodeResponse(
		t,
		d.Dispatch(
			context.Background(),
			testRequest("describe", "api.describe", `{}`),
		),
	)

	if !response.OK {
		t.Fatalf("description failed: %+v", response.Error)
	}

	var description Description

	if err := json.Unmarshal(response.Result, &description); err != nil {
		t.Fatal(err)
	}

	if len(description.Actions) != 2 ||
		description.Actions[0] != "api.describe" ||
		description.Actions[1] != "example.read" {
		t.Fatalf("unexpected actions: %v", description.Actions)
	}

	if description.ProtocolVersion != protocol.Version ||
		description.MaxConcurrentRequests != MaxConcurrentRequests {
		t.Fatalf("unexpected description: %+v", description)
	}
}

func TestDispatcherCancellationAndDuplicateRequest(t *testing.T) {
	started := make(chan struct{})
	result := make(chan []byte, 1)

	d, err := New(map[string]Handler{
		"operation.wait": typed(
			func(ctx context.Context, _ struct{}) (bool, error) {
				close(started)
				<-ctx.Done()

				return false, ctx.Err()
			},
		),
	})

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	go func() {
		result <- d.Dispatch(
			context.Background(),
			testRequest("active-request", "operation.wait", `{}`),
		)
	}()

	select {
	case <-started:

	case <-time.After(5 * time.Second):
		t.Fatal("operation did not start")
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest("active-request", "operation.wait", `{}`),
		),
		protocol.CodeConflict,
	)

	if !d.Cancel("active-request") {
		t.Fatal("active request was not found")
	}

	requireErrorCode(
		t,
		receiveResponse(t, result),
		protocol.CodeCanceled,
	)

	if d.Cancel("active-request") {
		t.Fatal("finished request remained active")
	}
}

func TestDispatcherTimeout(t *testing.T) {
	d, err := New(map[string]Handler{
		"operation.wait": typed(
			func(ctx context.Context, _ struct{}) (bool, error) {
				<-ctx.Done()
				return false, ctx.Err()
			},
		),
	})

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	raw := d.Dispatch(
		context.Background(),
		[]byte(`{
			"version":1,
			"request_id":"timeout",
			"action":"operation.wait",
			"timeout_ms":20,
			"params":{}
		}`),
	)

	requireErrorCode(t, raw, protocol.CodeDeadlineExceeded)
}

func TestDispatcherConcurrencyLimitAndShutdown(t *testing.T) {
	started := make(chan struct{}, MaxConcurrentRequests)
	results := make(chan []byte, MaxConcurrentRequests)

	d, err := New(map[string]Handler{
		"operation.wait": typed(
			func(ctx context.Context, _ struct{}) (bool, error) {
				started <- struct{}{}
				<-ctx.Done()

				return false, ctx.Err()
			},
		),
	})

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	for i := 0; i < MaxConcurrentRequests; i++ {
		requestID := fmt.Sprintf("request-%d", i)

		go func() {
			results <- d.Dispatch(
				context.Background(),
				testRequest(requestID, "operation.wait", `{}`),
			)
		}()
	}

	for i := 0; i < MaxConcurrentRequests; i++ {
		select {
		case <-started:

		case <-time.After(5 * time.Second):
			t.Fatal("concurrent request did not start")
		}
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest("overflow", "operation.wait", `{}`),
		),
		protocol.CodeBusy,
	)

	closed := make(chan struct{})

	go func() {
		d.Close()
		close(closed)
	}()

	for i := 0; i < MaxConcurrentRequests; i++ {
		requireErrorCode(
			t,
			receiveResponse(t, results),
			protocol.CodeCanceled,
		)
	}

	select {
	case <-closed:

	case <-time.After(5 * time.Second):
		t.Fatal("dispatcher failed to shut down")
	}

	requireErrorCode(
		t,
		d.Dispatch(
			context.Background(),
			testRequest("after-close", "api.describe", `{}`),
		),
		protocol.CodeClosed,
	)
}

func TestDispatcherDoesNotExposeInternalFailures(t *testing.T) {
	d, err := New(map[string]Handler{
		"operation.error": typed(
			func(ctx context.Context, _ struct{}) (bool, error) {
				return false, errors.New(
					"private filesystem path and database details",
				)
			},
		),

		"operation.panic": typed(
			func(ctx context.Context, _ struct{}) (bool, error) {
				panic("private internal panic")
			},
		),
	})

	if err != nil {
		t.Fatal(err)
	}

	defer d.Close()

	for _, action := range []string{
		"operation.error",
		"operation.panic",
	} {
		raw := d.Dispatch(
			context.Background(),
			testRequest("request-001", action, `{}`),
		)

		requireErrorCode(t, raw, protocol.CodeInternal)

		if strings.Contains(string(raw), "private") {
			t.Fatalf("internal information leaked: %s", raw)
		}
	}

	response := decodeResponse(
		t,
		d.Dispatch(
			context.Background(),
			testRequest("after-failure", "api.describe", `{}`),
		),
	)

	if !response.OK {
		t.Fatal("dispatcher unavailable after handled failure")
	}
}
