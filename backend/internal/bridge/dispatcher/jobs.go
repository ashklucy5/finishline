package dispatcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	maxComputationJobs        = 16
	maxConcurrentComputations = 2
	maxComputationResultBytes = 2 * 1024 * 1024
	defaultComputationTimeout = 120000
	maxComputationTimeout     = 300000

	computationRetention = 10 * time.Minute
)

type bridgeFailure string

func (e bridgeFailure) Error() string {
	return string(e)
}

type computationStartInput struct {
	Action    string          `json:"action"`
	Params    json.RawMessage `json:"params"`
	TimeoutMS int             `json:"timeout_ms"`
}

type computationIDInput struct {
	JobID string `json:"job_id"`
}

type computationResult struct {
	JobID      string                  `json:"job_id"`
	Action     string                  `json:"action"`
	State      string                  `json:"state"`
	CreatedAt  time.Time               `json:"created_at"`
	FinishedAt *time.Time              `json:"finished_at,omitempty"`
	Result     json.RawMessage         `json:"result,omitempty"`
	Error      *protocol.ResponseError `json:"error,omitempty"`
}

type computationJob struct {
	result computationResult
	cancel context.CancelFunc
}

type computationManager struct {
	mu       sync.Mutex
	handlers map[string]Handler
	jobs     map[string]*computationJob
	active   int
	closed   bool
	running  sync.WaitGroup
}

func newWithComputations(
	handlers map[string]Handler,
	allowed []string,
) (*Dispatcher, error) {
	manager := &computationManager{
		handlers: make(map[string]Handler),
		jobs:     make(map[string]*computationJob),
	}

	for _, action := range allowed {
		handler, ok := handlers[action]

		if !ok || handler == nil {
			return nil, errors.New(
				"computation action is not registered",
			)
		}

		manager.handlers[action] = handler
	}

	handlers["job.describe"] = typed(manager.describe)
	handlers["job.start"] = typed(manager.start)
	handlers["job.status"] = typed(manager.status)
	handlers["job.cancel"] = typed(manager.cancel)
	handlers["job.forget"] = typed(manager.forget)

	d, err := New(handlers)
	if err != nil {
		return nil, err
	}

	d.computations = manager

	return d, nil
}

func (m *computationManager) describe(
	_ context.Context,
	_ struct{},
) (map[string]any, error) {
	actions := make([]string, 0, len(m.handlers))

	for action := range m.handlers {
		actions = append(actions, action)
	}

	sort.Strings(actions)

	return map[string]any{
		"actions":          actions,
		"max_jobs":         maxComputationJobs,
		"max_concurrent":   maxConcurrentComputations,
		"max_timeout_ms":   maxComputationTimeout,
		"result_max_bytes": maxComputationResultBytes,
		"retention_ms":     computationRetention.Milliseconds(),
		"persistent":       false,
		"read_only":        true,
	}, nil
}

func (m *computationManager) pruneLocked(now time.Time) {
	for key, job := range m.jobs {
		if job.result.FinishedAt != nil &&
			now.Sub(*job.result.FinishedAt) >= computationRetention {
			clear(job.result.Result)
			delete(m.jobs, key)
		}
	}
}

func (m *computationManager) start(
	ctx context.Context,
	input computationStartInput,
) (computationResult, error) {
	var zero computationResult

	if err := ctx.Err(); err != nil {
		return zero, err
	}

	handler, ok := m.handlers[input.Action]
	if !ok {
		return zero, bridgeFailure(
			protocol.CodeFailedPrecondition,
		)
	}

	params := bytes.TrimSpace(input.Params)

	if len(params) == 0 || params[0] != '{' {
		return zero, errInvalidArgument
	}

	timeout := input.TimeoutMS

	if timeout == 0 {
		timeout = defaultComputationTimeout
	}

	if timeout < 1 || timeout > maxComputationTimeout {
		return zero, errInvalidArgument
	}

	jobID, err := id.NewUUIDv7()
	if err != nil {
		return zero, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return zero, bridgeFailure(protocol.CodeClosed)
	}

	m.pruneLocked(time.Now().UTC())

	if m.active >= maxConcurrentComputations ||
		len(m.jobs) >= maxComputationJobs {
		return zero, bridgeFailure(protocol.CodeBusy)
	}

	work, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(timeout)*time.Millisecond,
	)

	job := &computationJob{
		result: computationResult{
			JobID:     jobID.String(),
			Action:    input.Action,
			State:     "running",
			CreatedAt: time.Now().UTC(),
		},
		cancel: cancel,
	}

	m.jobs[job.result.JobID] = job
	m.active++
	m.running.Add(1)

	go m.execute(
		work,
		job,
		handler,
		bytes.Clone(params),
	)

	return job.result, nil
}

func (m *computationManager) execute(
	ctx context.Context,
	job *computationJob,
	handler Handler,
	params json.RawMessage,
) {
	defer m.running.Done()
	defer clear(params)
	defer job.cancel()

	var result json.RawMessage
	var failure string

	func() {
		defer func() {
			if recover() != nil {
				failure = protocol.CodeInternal
			}
		}()

		if err := ctx.Err(); err != nil {
			failure = errorCode(err)
			return
		}

		value, err := handler(ctx, params)

		if err != nil {
			failure = errorCode(err)
			return
		}

		// Computations are explicitly read-only.
		if err := ctx.Err(); err != nil {
			failure = errorCode(err)
			return
		}

		raw, err := json.Marshal(value)
		if err != nil {
			failure = protocol.CodeInternal
			return
		}

		if len(raw) > maxComputationResultBytes {
			clear(raw)
			failure = protocol.CodeResponseTooLarge
			return
		}

		result = raw
	}()

	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC()
	job.result.FinishedAt = &now

	// A cancellation accepted before publication wins.
	if failure == "" && ctx.Err() != nil {
		failure = errorCode(ctx.Err())
	}

	switch failure {
	case "":
		job.result.State = "completed"
		job.result.Result = result

	case protocol.CodeCanceled:
		clear(result)
		job.result.State = "canceled"

	case protocol.CodeDeadlineExceeded:
		clear(result)
		job.result.State = "timed_out"

	default:
		clear(result)
		job.result.State = "failed"
	}

	if failure != "" {
		var response protocol.Response

		_ = json.Unmarshal(
			protocol.Failure("", failure),
			&response,
		)

		job.result.Error = response.Error
	}

	m.active--
}

func (m *computationManager) status(
	_ context.Context,
	input computationIDInput,
) (computationResult, error) {
	if _, err := parseID(input.JobID); err != nil {
		return computationResult{}, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.pruneLocked(time.Now().UTC())

	job, ok := m.jobs[input.JobID]
	if !ok {
		return computationResult{},
			bridgeFailure(protocol.CodeNotFound)
	}

	result := job.result
	result.Result = bytes.Clone(result.Result)

	return result, nil
}

func (m *computationManager) cancel(
	_ context.Context,
	input computationIDInput,
) (map[string]any, error) {
	if _, err := parseID(input.JobID); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.pruneLocked(time.Now().UTC())

	job, ok := m.jobs[input.JobID]
	if !ok {
		return nil, bridgeFailure(protocol.CodeNotFound)
	}

	requested := job.result.FinishedAt == nil

	if requested {
		job.cancel()
		job.result.State = "cancel_requested"
	}

	return map[string]any{
		"job_id":    input.JobID,
		"requested": requested,
		"state":     job.result.State,
	}, nil
}

func (m *computationManager) forget(
	_ context.Context,
	input computationIDInput,
) (map[string]any, error) {
	if _, err := parseID(input.JobID); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.jobs[input.JobID]
	if !ok {
		return nil, bridgeFailure(protocol.CodeNotFound)
	}

	if job.result.FinishedAt == nil {
		return nil, bridgeFailure(
			protocol.CodeFailedPrecondition,
		)
	}

	clear(job.result.Result)
	delete(m.jobs, input.JobID)

	return map[string]any{
		"job_id":    input.JobID,
		"forgotten": true,
	}, nil
}

func (m *computationManager) close() {
	m.mu.Lock()

	m.closed = true

	for _, job := range m.jobs {
		if job.result.FinishedAt == nil {
			job.cancel()
		}
	}

	m.mu.Unlock()

	m.running.Wait()

	m.mu.Lock()
	defer m.mu.Unlock()

	for key, job := range m.jobs {
		clear(job.result.Result)
		delete(m.jobs, key)
	}
}
