package sqlite

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func initialCommand(n byte, key string, at time.Time) ReserveCommand {
	return ReserveCommand{
		OperationID:       id.UUID{n},
		DraftID:           draftID,
		ExpectedRevision:  1,
		Kind:              InitialEvaluation,
		Trigger:           "creation",
		Actor:             "user",
		IdempotencyKey:    key,
		RequestDigest:     drafts.HashJSON(`{"request":"initial"}`),
		RequestedProvider: "auto",
		Provider:          "groq",
		Model:             "test-model",
		At:                at,
	}
}

func dailyCommand(
	n byte,
	key string,
	revision int64,
	at time.Time,
) ReserveCommand {
	trigger := drafts.HashJSON(key)

	c := initialCommand(n, key, at)
	c.ExpectedRevision = revision
	c.Kind = DailyUpdate
	c.Trigger = "deadline_suggestion"
	c.TriggerDigest = &trigger
	c.Provider = "openrouter"

	return c
}

func reserve(
	t *testing.T,
	f *fixture,
	c ReserveCommand,
) AttemptTicket {
	t.Helper()

	ticket, err := f.repo.ReserveRequest(
		context.Background(),
		c,
	)
	if err != nil {
		t.Fatal(err)
	}

	return ticket
}

func mark(
	t *testing.T,
	f *fixture,
	ticket AttemptTicket,
	at time.Time,
) {
	t.Helper()

	if err := f.repo.MarkDispatched(
		context.Background(),
		ticket,
		at,
	); err != nil {
		t.Fatal(err)
	}
}

func finish(
	t *testing.T,
	f *fixture,
	ticket AttemptTicket,
	c Completion,
) {
	t.Helper()

	if err := f.repo.FinishRequest(
		context.Background(),
		ticket,
		c,
	); err != nil {
		t.Fatal(err)
	}
}

func assertOperation(
	t *testing.T,
	f *fixture,
	ticket AttemptTicket,
	status, outcome string,
) {
	t.Helper()

	var gotStatus, gotOutcome string

	err := f.db.Reader().QueryRowContext(
		context.Background(),
		`
		SELECT o.status, a.outcome
		FROM ai_operations o
		JOIN ai_operation_attempts a
			ON a.operation_id = o.id
		WHERE o.id = ?
		  AND a.attempt_number = ?`,
		ticket.OperationID.Bytes(),
		ticket.Number,
	).Scan(&gotStatus, &gotOutcome)

	if err != nil {
		t.Fatal(err)
	}

	if gotStatus != status || gotOutcome != outcome {
		t.Fatalf(
			"operation=%s attempt=%s, expected %s/%s",
			gotStatus,
			gotOutcome,
			status,
			outcome,
		)
	}
}

func TestInitialOperationBudgetAndAtomicResult(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.create(t)

	c := initialCommand(10, "creation", testTime)
	ticket := reserve(t, f, c)

	duplicate := c
	duplicate.OperationID = id.UUID{11}

	if _, err := f.repo.ReserveRequest(
		ctx,
		duplicate,
	); !errors.Is(err, ErrOperationExists) {
		t.Fatalf("duplicate operation accepted: %v", err)
	}

	if _, err := f.repo.ReserveFallback(
		ctx,
		c.OperationID,
		"openrouter",
		"test-model",
		testTime,
	); !errors.Is(err, ErrProviderPolicy) {
		t.Fatalf("fallback without failure accepted: %v", err)
	}

	mark(t, f, ticket, testTime)

	if err := f.repo.MarkDispatched(
		ctx,
		ticket,
		testTime,
	); !errors.Is(err, ErrOperationState) {
		t.Fatalf("duplicate dispatch allowed: %v", err)
	}

	if err := f.repo.ReleaseUnsent(
		ctx,
		ticket,
		testTime,
	); !errors.Is(err, ErrOperationState) {
		t.Fatalf("dispatched allocation released: %v", err)
	}

	if err := f.repo.FinishRequest(
		ctx,
		ticket,
		Completion{
			Outcome:      "rejected",
			HTTPStatus:   500,
			FallbackSafe: true,
			At:           testTime,
		},
	); !errors.Is(err, ErrProviderPolicy) {
		t.Fatalf("unsafe fallback granted: %v", err)
	}

	finish(t, f, ticket, Completion{
		Outcome:      "rate_limited",
		HTTPStatus:   429,
		FallbackSafe: true,
		At:           testTime,
	})

	if _, err := f.repo.ReserveFallback(
		ctx,
		c.OperationID,
		"groq",
		"test-model",
		testTime,
	); !errors.Is(err, ErrProviderPolicy) {
		t.Fatalf("second Groq allocation accepted: %v", err)
	}

	second, err := f.repo.ReserveFallback(
		ctx,
		c.OperationID,
		"openrouter",
		"test-model",
		testTime,
	)
	if err != nil || second.Number != 2 {
		t.Fatalf("fallback failed: %v", err)
	}

	if _, err := f.repo.ReserveFallback(
		ctx,
		c.OperationID,
		"huggingface",
		"test-model",
		testTime,
	); !errors.Is(err, ErrOperationState) {
		t.Fatalf("third allocation accepted: %v", err)
	}

	mark(t, f, second, testTime)

	result := Completion{
		Outcome:      "success",
		HTTPStatus:   200,
		At:           testTime,
		ProposalJSON: `{"plan":"Validated proposal"}`,
	}

	if err := f.repo.FinishRequest(
		ctx,
		second,
		result,
	); !errors.Is(err, ErrRequestDigest) {
		t.Fatalf("mismatched response accepted: %v", err)
	}

	assertOperation(t, f, second, "in_progress", "started")

	before, err := f.repo.Load(ctx, draftID)
	if err != nil || before.Draft.CurrentRevision != 1 {
		t.Fatalf("failed completion mutated revision: %v", err)
	}

	result.RequestDigest = c.RequestDigest
	finish(t, f, second, result)

	f.restart(t)

	assertOperation(t, f, ticket, "succeeded", "rate_limited")
	assertOperation(t, f, second, "succeeded", "success")

	a, err := f.repo.Load(ctx, draftID)

	if err != nil ||
		a.Draft.CurrentRevision != 2 ||
		a.Draft.Status != drafts.Open ||
		a.Approval != nil ||
		a.Revisions[1].Kind != drafts.InitialAIEvaluated ||
		a.Revisions[1].ProposalJSON != result.ProposalJSON ||
		f.projectCount(t) != 0 {
		t.Fatalf(
			"result not atomically preserved as draft: %v",
			err,
		)
	}

	c = initialCommand(12, "another-creation", testTime)
	c.ExpectedRevision = 2

	if _, err := f.repo.ReserveRequest(
		ctx,
		c,
	); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("creation budget reset: %v", err)
	}

	var n int

	err = f.db.Reader().QueryRowContext(ctx, `
		SELECT count(*)
		FROM ai_operation_attempts
		WHERE draft_id = ?
		  AND outcome <> 'not_sent'`,
		draftID.Bytes(),
	).Scan(&n)

	if err != nil || n != 2 {
		t.Fatalf("consumed=%d error=%v", n, err)
	}

	t.Log("INITIAL_TWO_REQUEST_CAP_AND_ATOMIC_RESULT=PASS")
}

func TestUncertainOperationNeverRetries(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.create(t)

	ticket := reserve(
		t,
		f,
		initialCommand(10, "initial", testTime),
	)

	mark(t, f, ticket, testTime)

	if err := f.repo.FinishRequest(
		ctx,
		ticket,
		Completion{
			Outcome:      "timeout_or_uncertain",
			FallbackSafe: true,
			At:           testTime,
		},
	); !errors.Is(err, ErrProviderPolicy) {
		t.Fatalf("timeout classified as fallback safe: %v", err)
	}

	finish(t, f, ticket, Completion{
		Outcome: "timeout_or_uncertain",
		At:      testTime,
	})

	assertOperation(
		t,
		f,
		ticket,
		"uncertain",
		"timeout_or_uncertain",
	)

	if _, err := f.repo.ReserveFallback(
		ctx,
		ticket.OperationID,
		"openrouter",
		"test-model",
		testTime,
	); !errors.Is(err, ErrOperationState) {
		t.Fatalf("uncertain operation retried: %v", err)
	}

	if _, err := f.repo.ReserveRequest(
		ctx,
		initialCommand(11, "retry", testTime),
	); !errors.Is(err, drafts.ErrOperationActive) {
		t.Fatalf("uncertain allocation reset: %v", err)
	}

	t.Log("UNCERTAIN_DISPATCH_NEVER_RETRIED=PASS")
}

func TestDailyBudgetUsesObjectiveLocalDate(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.create(t)

	// Asia/Tokyo: 23:59 on day one.
	at := time.Date(
		2026, 12, 20, 14, 59, 0, 0,
		time.UTC,
	)

	c := dailyCommand(10, "day-one", 1, at)
	c.Provider = "groq"

	if _, err := f.repo.ReserveRequest(
		ctx,
		c,
	); !errors.Is(err, ErrProviderPolicy) {
		t.Fatalf("daily Groq allowed: %v", err)
	}

	c.Provider = "openrouter"
	ticket := reserve(t, f, c)

	nextDay := at.Add(2 * time.Minute)

	if err := f.repo.MarkDispatched(
		ctx,
		ticket,
		nextDay,
	); !errors.Is(err, ErrBudgetDayChanged) {
		t.Fatalf("midnight budget bypass: %v", err)
	}

	if err := f.repo.ReleaseUnsent(
		ctx,
		ticket,
		nextDay,
	); err != nil {
		t.Fatal(err)
	}

	assertOperation(t, f, ticket, "cancelled", "not_sent")

	c = dailyCommand(11, "day-two", 1, nextDay)
	ticket = reserve(t, f, c)

	mark(t, f, ticket, nextDay)

	finish(t, f, ticket, Completion{
		Outcome:    "rate_limited",
		HTTPStatus: 429,
		At:         nextDay,
	})

	c = dailyCommand(
		12,
		"same-day-retry",
		1,
		nextDay.Add(time.Hour),
	)

	if _, err := f.repo.ReserveRequest(
		ctx,
		c,
	); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("failed request did not consume budget: %v", err)
	}

	nextDay = nextDay.Add(24 * time.Hour)

	c = dailyCommand(13, "day-three", 1, nextDay)
	ticket = reserve(t, f, c)

	mark(t, f, ticket, nextDay)

	finish(t, f, ticket, Completion{
		Outcome:       "success",
		At:            nextDay,
		RequestDigest: c.RequestDigest,
		ProposalJSON:  `{"suggestion":"Review deadline"}`,
	})

	a, err := f.repo.Load(ctx, draftID)

	if err != nil ||
		a.Draft.CurrentRevision != 2 ||
		a.Revisions[1].Kind != drafts.DeadlineSuggestion {
		t.Fatalf("daily result missing: %v", err)
	}

	repeated := dailyCommand(
		14,
		"day-four",
		2,
		nextDay.Add(24*time.Hour),
	)
	repeated.TriggerDigest = c.TriggerDigest

	if _, err := f.repo.ReserveRequest(
		ctx,
		repeated,
	); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("successful deadline trigger replayed: %v", err)
	}

	t.Log("DAILY_NON_GROQ_LOCAL_DATE_BUDGET=PASS")
}

func TestRecoverInterruptedOperations(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.create(t)

	other := id.UUID{4}

	if _, err := f.repo.Create(
		ctx,
		drafts.CreateCommand{
			ID:        other,
			Timezone:  "Asia/Tokyo",
			Actor:     "user",
			InputJSON: `{"objective":"Other"}`,
			At:        testTime,
		},
	); err != nil {
		t.Fatal(err)
	}

	started := reserve(
		t,
		f,
		initialCommand(10, "started", testTime),
	)
	mark(t, f, started, testTime)

	c := initialCommand(11, "unsent", testTime)
	c.DraftID = other

	unsent := reserve(t, f, c)

	if n, err := f.repo.RecoverExpired(
		ctx,
		testTime,
	); err != nil || n != 0 {
		t.Fatalf("active leases recovered prematurely: %d %v", n, err)
	}

	f.restart(t)

	if n, err := f.repo.RecoverInterrupted(
		ctx,
		testTime.Add(time.Second),
	); err != nil || n != 2 {
		t.Fatalf("recovery count=%d error=%v", n, err)
	}

	assertOperation(
		t,
		f,
		started,
		"uncertain",
		"timeout_or_uncertain",
	)

	assertOperation(t, f, unsent, "cancelled", "not_sent")

	if n, err := f.repo.RecoverInterrupted(
		ctx,
		testTime.Add(2*time.Second),
	); err != nil || n != 0 {
		t.Fatalf("recovery is not idempotent: %d %v", n, err)
	}

	c.OperationID = id.UUID{12}
	c.IdempotencyKey = "new-unsent-allocation"
	c.At = testTime.Add(2 * time.Second)

	replacement := reserve(t, f, c)
	expired := c.At.Add(OperationLease)

	if err := f.repo.MarkDispatched(
		ctx,
		replacement,
		expired,
	); !errors.Is(err, ErrLeaseExpired) {
		t.Fatalf("expired lease dispatched: %v", err)
	}

	if n, err := f.repo.RecoverExpired(
		ctx,
		expired,
	); err != nil || n != 1 {
		t.Fatalf("lease recovery count=%d error=%v", n, err)
	}

	assertOperation(
		t,
		f,
		replacement,
		"cancelled",
		"not_sent",
	)

	if err := f.repo.MarkDispatched(
		ctx,
		started,
		expired,
	); !errors.Is(err, ErrOperationState) {
		t.Fatalf("recovered dispatch replayed: %v", err)
	}

	t.Log("RESTART_AND_LEASE_RECOVERY=PASS")
}

func TestConcurrentRequestAndDispatch(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.create(t)

	type result struct {
		ticket AttemptTicket
		err    error
	}

	results := make(chan result, 2)

	var wg sync.WaitGroup

	for _, c := range []ReserveCommand{
		initialCommand(10, "one", testTime),
		initialCommand(11, "two", testTime),
	} {
		wg.Add(1)

		go func(c ReserveCommand) {
			defer wg.Done()

			ticket, err := f.repo.ReserveRequest(ctx, c)
			results <- result{ticket, err}
		}(c)
	}

	wg.Wait()
	close(results)

	var ticket AttemptTicket
	var won, blocked int

	for v := range results {
		switch {
		case v.err == nil:
			ticket = v.ticket
			won++

		case errors.Is(v.err, drafts.ErrOperationActive):
			blocked++

		default:
			t.Fatal(v.err)
		}
	}

	if won != 1 || blocked != 1 {
		t.Fatalf("won=%d blocked=%d", won, blocked)
	}

	dispatches := make(chan error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			dispatches <- f.repo.MarkDispatched(
				ctx,
				ticket,
				testTime,
			)
		}()
	}

	wg.Wait()
	close(dispatches)

	won, blocked = 0, 0

	for err := range dispatches {
		switch {
		case err == nil:
			won++

		case errors.Is(err, ErrOperationState):
			blocked++

		default:
			t.Fatal(err)
		}
	}

	if won != 1 || blocked != 1 {
		t.Fatalf("dispatch won=%d blocked=%d", won, blocked)
	}

	t.Log("CONCURRENT_RESERVATION_AND_SINGLE_DISPATCH=PASS")
}

func TestGroqUnavailableAndUnsentReservation(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.create(t)

	c := initialCommand(10, "initial", testTime)
	c.Provider = "openrouter"

	if _, err := f.repo.ReserveRequest(
		ctx,
		c,
	); !errors.Is(err, ErrProviderPolicy) {
		t.Fatalf("primary provider bypassed: %v", err)
	}

	c.Provider = "groq"
	ticket := reserve(t, f, c)

	if err := f.repo.ReleaseUnsent(
		ctx,
		ticket,
		testTime,
	); err != nil {
		t.Fatal(err)
	}

	c = initialCommand(11, "alternative", testTime)
	c.GroqUnavailable = true
	c.Provider = "huggingface"

	ticket = reserve(t, f, c)
	mark(t, f, ticket, testTime)

	finish(t, f, ticket, Completion{
		Outcome:    "rate_limited",
		HTTPStatus: 429,
		At:         testTime,
	})

	if _, err := f.repo.ReserveFallback(
		ctx,
		ticket.OperationID,
		"openrouter",
		"test-model",
		testTime,
	); !errors.Is(err, ErrOperationState) {
		t.Fatalf("second alternative accepted: %v", err)
	}

	t.Log("GROQ_PRIORITY_AND_UNSENT_RELEASE=PASS")
}
