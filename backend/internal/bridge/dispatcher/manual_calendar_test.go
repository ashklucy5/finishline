package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/execution/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type manualCalendarBridgeFake struct {
	ports.Repository

	manualCalls   int
	reviewedCalls int
	postponeCalls int

	manualErr   error
	reviewedErr error
	postponeErr error

	lastCreate   execution.CommitCommand
	lastPostpone execution.PostponeCommand
}

func (r *manualCalendarBridgeFake) CreateCommitment(
	_ context.Context,
	cmd execution.CommitCommand,
) (execution.Commitment, error) {
	r.reviewedCalls++
	r.lastCreate = cmd

	if r.reviewedErr != nil {
		return execution.Commitment{}, r.reviewedErr
	}

	return execution.Commitment{
		ID:       id.UUID{1},
		TaskID:   cmd.TaskID,
		Plan:     cmd.Plan,
		Zone:     cmd.Zone,
		Start:    cmd.Start,
		End:      cmd.End,
		Status:   "committed",
		Revision: 1,
	}, nil
}

func (r *manualCalendarBridgeFake) CreateCalendarCommitment(
	_ context.Context,
	cmd execution.CommitCommand,
) (execution.Commitment, error) {
	r.manualCalls++
	r.lastCreate = cmd

	if r.manualErr != nil {
		return execution.Commitment{}, r.manualErr
	}

	return execution.Commitment{
		ID:       id.UUID{2},
		TaskID:   cmd.TaskID,
		Zone:     cmd.Zone,
		Start:    cmd.Start,
		End:      cmd.End,
		Status:   "committed",
		Revision: 1,
	}, nil
}

func (r *manualCalendarBridgeFake) PostponeCalendarCommitment(
	_ context.Context,
	cmd execution.PostponeCommand,
) (execution.Commitment, error) {
	r.postponeCalls++
	r.lastPostpone = cmd

	if r.postponeErr != nil {
		return execution.Commitment{}, r.postponeErr
	}

	return execution.Commitment{
		ID:         id.UUID{3},
		TaskID:     id.UUID{4},
		Supersedes: &cmd.ID,
		Zone:       cmd.Zone,
		Start:      cmd.Start,
		End:        cmd.End,
		Status:     "committed",
		Revision:   1,
	}, nil
}

func manualCalendarBridgeFixture(
	t *testing.T,
) (*manualCalendarBridgeFake, map[string]Handler) {
	t.Helper()

	t.Setenv("FINISHLINE_EXECUTION_TIME_ZONE", "UTC")

	repo := &manualCalendarBridgeFake{}

	application := &app.Application{}

	if err := application.SetExecution(repo); err != nil {
		t.Fatal(err)
	}

	handlers := make(map[string]Handler)

	registerManualCalendar(handlers, application)

	if handlers["commitment.create"] == nil {
		t.Fatal("missing commitment.create handler")
	}

	if handlers["commitment.postpone"] == nil {
		t.Fatal("missing commitment.postpone handler")
	}

	return repo, handlers
}

func manualCalendarBridgeInput(
	t *testing.T,
	reviewed bool,
	confirmed bool,
) json.RawMessage {
	t.Helper()

	start := time.Date(
		2030, time.January, 10,
		9, 0, 0, 0, time.UTC,
	)

	input := map[string]any{
		"task_id":       "019b1234-5678-7000-8000-000000000001",
		"task_revision": 1,
		"timezone":      "UTC",
		"start":         start,
		"end":           start.Add(2 * time.Hour),
		"confirmed":     confirmed,
	}

	if reviewed {
		input["plan"] = map[string]any{
			"project_id": "019b1234-5678-7000-8000-000000000002",
			"date":       "2030-01-10",
			"timezone":   "UTC",
			"version":    3,
		}
	}

	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}

	return raw
}

func TestManualCalendarBridgeManualRoute(t *testing.T) {
	repo, handlers := manualCalendarBridgeFixture(t)

	result, err := handlers["commitment.create"](
		context.Background(),
		manualCalendarBridgeInput(t, false, true),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result == nil {
		t.Fatal("missing manual commitment")
	}

	if repo.manualCalls != 1 || repo.reviewedCalls != 0 {
		t.Fatalf(
			"incorrect routing: manual=%d reviewed=%d",
			repo.manualCalls,
			repo.reviewedCalls,
		)
	}

	if repo.lastCreate.Plan != nil {
		t.Fatal("unexpected reviewed plan")
	}

	t.Log("MANUAL_CALENDAR_BRIDGE_ROUTE=PASS")
}

func TestManualCalendarBridgeReviewedRoute(t *testing.T) {
	repo, handlers := manualCalendarBridgeFixture(t)

	result, err := handlers["commitment.create"](
		context.Background(),
		manualCalendarBridgeInput(t, true, true),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result == nil {
		t.Fatal("missing reviewed commitment")
	}

	if repo.reviewedCalls != 1 || repo.manualCalls != 0 {
		t.Fatal("reviewed schedule bypassed its validation")
	}

	if repo.lastCreate.Plan == nil ||
		repo.lastCreate.Plan.Version != 3 ||
		repo.lastCreate.Plan.Date != "2030-01-10" {
		t.Fatal("reviewed plan identity changed")
	}

	t.Log("REVIEWED_CALENDAR_BRIDGE_ROUTE=PASS")
}

func TestManualCalendarBridgeReviewedErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"conflict", execution.ErrConflict},
		{"stale", execution.ErrStale},
		{"invalid", execution.ErrInvalid},
		{"state", execution.ErrState},
		{"storage", errors.New("storage failure")},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			repo, handlers := manualCalendarBridgeFixture(t)

			repo.reviewedErr = test.err

			_, err := handlers["commitment.create"](
				context.Background(),
				manualCalendarBridgeInput(t, true, true),
			)

			if !errors.Is(err, test.err) {
				t.Fatalf(
					"reviewed error lost: expected %v, received %v",
					test.err,
					err,
				)
			}

			if repo.manualCalls != 0 {
				t.Fatal("reviewed failure retried as manual")
			}
		})
	}

	t.Log("REVIEWED_SCHEDULE_ERRORS_PROPAGATED=PASS")
}

func TestManualCalendarBridgeManualErrors(t *testing.T) {
	repo, handlers := manualCalendarBridgeFixture(t)

	repo.manualErr = execution.ErrConflict

	_, err := handlers["commitment.create"](
		context.Background(),
		manualCalendarBridgeInput(t, false, true),
	)

	if !errors.Is(err, execution.ErrConflict) {
		t.Fatalf("manual error lost: %v", err)
	}

	t.Log("MANUAL_CALENDAR_ERRORS_PROPAGATED=PASS")
}

func TestManualCalendarBridgeRequiresConfirmation(t *testing.T) {
	repo, handlers := manualCalendarBridgeFixture(t)

	for _, reviewed := range []bool{false, true} {
		_, err := handlers["commitment.create"](
			context.Background(),
			manualCalendarBridgeInput(t, reviewed, false),
		)

		if err == nil {
			t.Fatal("unconfirmed commitment accepted")
		}
	}

	if repo.manualCalls != 0 || repo.reviewedCalls != 0 {
		t.Fatal("repository called without confirmation")
	}

	t.Log("CALENDAR_CONFIRMATION_PRESERVED=PASS")
}

func TestManualCalendarBridgePostponeErrors(t *testing.T) {
	repo, handlers := manualCalendarBridgeFixture(t)

	repo.postponeErr = execution.ErrStale

	input, err := json.Marshal(map[string]any{
		"id":            "019b1234-5678-7000-8000-000000000003",
		"revision":      1,
		"task_revision": 1,
		"timezone":      "UTC",
		"start":         "2030-01-12T09:00:00Z",
		"end":           "2030-01-12T11:00:00Z",
		"reason":        "Schedule adjustment",
		"confirmed":     true,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = handlers["commitment.postpone"](
		context.Background(),
		input,
	)

	if !errors.Is(err, execution.ErrStale) {
		t.Fatalf("postponement error lost: %v", err)
	}

	if repo.postponeCalls != 1 {
		t.Fatal("unexpected postponement call count")
	}

	if repo.lastPostpone.TaskRevision != 1 {
		t.Fatal("task revision changed")
	}

	t.Log("CALENDAR_POSTPONE_ERRORS_PROPAGATED=PASS")
}
