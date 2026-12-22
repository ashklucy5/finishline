package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"sync"

	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
)

const MaxConcurrentRequests = 8

type Handler func(
	context.Context,
	json.RawMessage,
) (any, error)

type Dispatcher struct {
	mu           sync.Mutex
	handlers     map[string]Handler
	active       map[string]context.CancelFunc
	closed       bool
	running      sync.WaitGroup
	computations *computationManager
}

type Description struct {
	ProtocolVersion       int      `json:"protocol_version"`
	Actions               []string `json:"actions"`
	MaxRequestBytes       int      `json:"max_request_bytes"`
	MaxResponseBytes      int      `json:"max_response_bytes"`
	MaxConcurrentRequests int      `json:"max_concurrent_requests"`
	DefaultTimeoutMS      int      `json:"default_timeout_ms"`
	MaxTimeoutMS          int      `json:"max_timeout_ms"`
}

func New(handlers map[string]Handler) (*Dispatcher, error) {
	registry := make(map[string]Handler, len(handlers)+1)

	for action, handler := range handlers {
		if !protocol.ValidAction(action) {
			return nil, errors.New("invalid dispatcher action")
		}

		if action == "api.describe" {
			return nil, errors.New("reserved dispatcher action")
		}

		if handler == nil {
			return nil, errors.New("nil dispatcher handler")
		}

		registry[action] = handler
	}

	actions := make([]string, 0, len(registry)+1)

	for action := range registry {
		actions = append(actions, action)
	}

	actions = append(actions, "api.describe")
	sort.Strings(actions)

	description := Description{
		ProtocolVersion:       protocol.Version,
		Actions:               actions,
		MaxRequestBytes:       protocol.MaxRequestBytes,
		MaxResponseBytes:      protocol.MaxResponseBytes,
		MaxConcurrentRequests: MaxConcurrentRequests,
		DefaultTimeoutMS:      protocol.DefaultTimeoutMS,
		MaxTimeoutMS:          protocol.MaxTimeoutMS,
	}

	registry["api.describe"] = typed(
		func(ctx context.Context, _ struct{}) (Description, error) {
			return description, nil
		},
	)

	return &Dispatcher{
		handlers: registry,
		active:   make(map[string]context.CancelFunc),
	}, nil
}

// Dispatch executes one validated request and returns its JSON response.
func (d *Dispatcher) Dispatch(
	parent context.Context,
	raw []byte,
) (response []byte) {
	requestID := ""

	defer func() {
		if recover() != nil {
			response = protocol.Failure(
				requestID,
				protocol.CodeInternal,
			)
		}
	}()

	if d == nil {
		return protocol.Failure(
			requestID,
			protocol.CodeUnavailable,
		)
	}

	request, failure := protocol.DecodeRequest(raw)
	requestID = request.RequestID

	if failure != "" {
		return protocol.Failure(requestID, failure)
	}

	if parent == nil {
		return protocol.Failure(
			requestID,
			protocol.CodeInvalidArgument,
		)
	}

	ctx, cancel := context.WithTimeout(
		parent,
		request.Timeout(),
	)

	d.mu.Lock()

	if d.closed {
		d.mu.Unlock()
		cancel()

		return protocol.Failure(
			requestID,
			protocol.CodeClosed,
		)
	}

	handler, exists := d.handlers[request.Action]

	if !exists {
		d.mu.Unlock()
		cancel()

		return protocol.Failure(
			requestID,
			protocol.CodeUnknownAction,
		)
	}

	if _, exists := d.active[requestID]; exists {
		d.mu.Unlock()
		cancel()

		return protocol.Failure(
			requestID,
			protocol.CodeConflict,
		)
	}

	if len(d.active) >= MaxConcurrentRequests {
		d.mu.Unlock()
		cancel()

		return protocol.Failure(
			requestID,
			protocol.CodeBusy,
		)
	}

	d.active[requestID] = cancel
	d.running.Add(1)

	d.mu.Unlock()

	defer func() {
		cancel()

		d.mu.Lock()
		delete(d.active, requestID)
		d.mu.Unlock()

		d.running.Done()
	}()

	if err := ctx.Err(); err != nil {
		return protocol.Failure(requestID, errorCode(err))
	}

	result, err := handler(ctx, request.Params)
	if err != nil {
		return protocol.Failure(requestID, errorCode(err))
	}

	// Do not replace a successful result with cancellation if the
	// underlying application operation has already committed.
	return protocol.Success(requestID, result)
}

// Cancel requests cancellation of an active operation.
// A true return value means the request was found, not that its
// transaction was necessarily rolled back.
func (d *Dispatcher) Cancel(requestID string) bool {
	if d == nil || !protocol.ValidRequestID(requestID) {
		return false
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	cancel, exists := d.active[requestID]

	if !exists {
		return false
	}

	cancel()
	return true
}

// Close prevents new requests, cancels active requests and waits
func (d *Dispatcher) Close() {
	if d == nil {
		return
	}

	d.mu.Lock()

	d.closed = true

	for _, cancel := range d.active {
		cancel()
	}

	d.mu.Unlock()

	if d.computations != nil {
		d.computations.close()
	}

	d.running.Wait()
}

func typed[Input any, Output any](
	handler func(context.Context, Input) (Output, error),
) Handler {
	return func(
		ctx context.Context,
		raw json.RawMessage,
	) (any, error) {
		var input Input

		if err := protocol.DecodeObject(raw, &input); err != nil {
			return nil, err
		}

		return handler(ctx, input)
	}
}
