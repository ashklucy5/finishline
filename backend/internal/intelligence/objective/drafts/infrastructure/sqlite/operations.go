package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	InitialEvaluation = "initial_evaluation"
	DailyUpdate       = "daily_update"
	OperationLease    = 5 * time.Minute
)

var (
	ErrBudgetExhausted  = errors.New("AI request allocation exhausted")
	ErrOperationExists  = errors.New("AI operation idempotency key already used")
	ErrOperationState   = errors.New("AI operation or attempt is not in the required state")
	ErrProviderPolicy   = errors.New("AI provider selection violates allocation policy")
	ErrLeaseExpired     = errors.New("AI operation lease expired")
	ErrBudgetDayChanged = errors.New("AI allocation local date changed before dispatch")
	ErrRequestDigest    = errors.New("AI response request digest mismatch")
)

// ReserveCommand is internal to the trusted application layer.
// The router must establish provider eligibility, free-tier availability,
// and trigger legitimacy before reserving. No HTTP occurs in this repository.
type ReserveCommand struct {
	OperationID       id.UUID
	DraftID           id.UUID
	ExpectedRevision  int64
	Kind              string
	Trigger           string
	Actor             string
	IdempotencyKey    string
	RequestDigest     drafts.Digest
	TriggerDigest     *drafts.Digest
	RequestedProvider string
	Provider          string
	Model             string
	GroqUnavailable   bool
	At                time.Time
	Grant             *FreeAllocation
}

type AttemptTicket struct {
	OperationID id.UUID
	Number      int64
}

// Completion is supplied only by the trusted single-request executor.
// Success requires an already semantically validated proposal.
type Completion struct {
	Outcome         string
	At              time.Time
	HTTPStatus      int // zero = not available
	FallbackSafe    bool
	RequestDigest   drafts.Digest
	ProposalJSON    string
	ResultInputJSON string
}

type operationRecord struct {
	ID       id.UUID
	DraftID  id.UUID
	Revision int64
	Kind     string
	Trigger  string
	Actor    string
	Day      string
	Zone     string
	Status   string
	Digest   drafts.Digest
	Created  int64
	Started  sql.NullInt64
	Lease    sql.NullInt64
}

type attemptRecord struct {
	Provider     string
	Slot         int64
	Outcome      string
	FallbackSafe bool
	Reserved     int64
	Dispatched   sql.NullInt64
}

func operationText(value string, max int) bool {
	return strings.TrimSpace(value) != "" &&
		utf8.ValidString(value) && utf8.RuneCountInString(value) <= max &&
		!strings.ContainsAny(value, "\x00\r\n")
}

func operationTime(at time.Time) bool {
	return !at.IsZero() && at.UnixMilli() >= 0
}

func alternativeProvider(provider string) bool {
	return provider == "openrouter" || provider == "deepseek" || provider == "huggingface"
}

func localDay(at time.Time, zone string) (string, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return "", err
	}
	return at.In(loc).Format("2006-01-02"), nil
}

func (r *Repository) operationTx(ctx context.Context, fn func(*sql.Tx) error) error {
	if err := validContext(ctx); err != nil {
		return err
	}
	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func hasRow(ctx context.Context, tx *sql.Tx, query string, args ...any) (bool, error) {
	var yes int
	err := tx.QueryRowContext(ctx, query, args...).Scan(&yes)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func readOperation(ctx context.Context, tx *sql.Tx, operationID id.UUID) (operationRecord, error) {
	var o operationRecord
	var rawID, digest []byte
	var day, zone sql.NullString
	o.ID = operationID
	err := tx.QueryRowContext(ctx, `
		SELECT draft_id, draft_revision, operation_kind, trigger_kind, actor,
		       budget_local_date, budget_timezone, status, request_digest,
		       created_at_ms, started_at_ms, lease_expires_at_ms
		FROM ai_operations WHERE id = ?`, operationID.Bytes()).Scan(
		&rawID, &o.Revision, &o.Kind, &o.Trigger, &o.Actor,
		&day, &zone, &o.Status, &digest, &o.Created, &o.Started, &o.Lease)
	if errors.Is(err, sql.ErrNoRows) {
		return o, drafts.ErrNotFound
	}
	if err != nil {
		return o, err
	}
	o.DraftID, err = parseID(rawID)
	if err != nil {
		return o, err
	}
	o.Digest, err = parseDigest(digest)
	o.Day, o.Zone = day.String, zone.String
	return o, err
}

func readAttempt(ctx context.Context, tx *sql.Tx, ticket AttemptTicket) (attemptRecord, error) {
	var a attemptRecord
	err := tx.QueryRowContext(ctx, `
		SELECT provider, budget_slot, outcome, fallback_safe, reserved_at_ms,
		       request_dispatched_at_ms
		FROM ai_operation_attempts
		WHERE operation_id = ? AND attempt_number = ?`,
		ticket.OperationID.Bytes(), ticket.Number).Scan(
		&a.Provider, &a.Slot, &a.Outcome, &a.FallbackSafe, &a.Reserved, &a.Dispatched)
	if errors.Is(err, sql.ErrNoRows) {
		return a, drafts.ErrNotFound
	}
	return a, err
}

func activeOperation(o operationRecord) error {
	if o.Status != "in_progress" || !o.Started.Valid || !o.Lease.Valid {
		return ErrOperationState
	}
	return nil
}

func withinLease(o operationRecord, at time.Time) error {
	if err := activeOperation(o); err != nil {
		return err
	}
	if !operationTime(at) || at.UnixMilli() < o.Started.Int64 {
		return drafts.ErrInvalid
	}
	if at.UnixMilli() >= o.Lease.Int64 {
		return ErrLeaseExpired
	}
	if o.Kind == DailyUpdate {
		day, err := localDay(at, o.Zone)
		if err != nil {
			return err
		}
		if day != o.Day {
			return ErrBudgetDayChanged
		}
	}
	return nil
}

func insertAttempt(ctx context.Context, tx *sql.Tx, o operationRecord,
	number, slot int64, provider, model string, at int64) error {
	return exactlyOne(tx.ExecContext(ctx, `
		INSERT INTO ai_operation_attempts
		(operation_id, attempt_number, draft_id, operation_kind, budget_slot,
		 budget_local_date, budget_timezone, provider, model, outcome, reserved_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'reserved', ?)`,
		o.ID.Bytes(), number, o.DraftID.Bytes(), o.Kind, slot,
		optionalText(o.Day), optionalText(o.Zone), provider, model, at))
}

// ReserveRequest atomically acquires both a logical operation and its first
// physical request slot. A repeated idempotency key never grants another ticket.
func (r *Repository) ReserveRequest(ctx context.Context, c ReserveCommand) (AttemptTicket, error) {
	if c.OperationID.IsZero() || c.DraftID.IsZero() ||
		c.ExpectedRevision < 1 || !operationTime(c.At) ||
		!operationText(c.Actor, 128) || !operationText(c.IdempotencyKey, 128) ||
		!operationText(c.Model, 200) || c.RequestDigest == (drafts.Digest{}) {
		return AttemptTicket{}, drafts.ErrInvalid
	}
	switch c.Kind {
	case InitialEvaluation:
		if c.Trigger != "creation" || c.TriggerDigest != nil ||
			(c.RequestedProvider != "auto" && c.RequestedProvider != "groq") {
			return AttemptTicket{}, drafts.ErrInvalid
		}
		if (!c.GroqUnavailable && c.Provider != "groq") ||
			(c.GroqUnavailable && !alternativeProvider(c.Provider)) {
			return AttemptTicket{}, ErrProviderPolicy
		}
	case DailyUpdate:
		if c.TriggerDigest == nil || *c.TriggerDigest == (drafts.Digest{}) ||
			(c.Trigger != "manual_change" && c.Trigger != "deadline_suggestion" &&
				c.Trigger != "combined_update") {
			return AttemptTicket{}, drafts.ErrInvalid
		}
		if !alternativeProvider(c.Provider) || c.GroqUnavailable ||
			(c.RequestedProvider != "auto" && c.RequestedProvider != c.Provider) {
			return AttemptTicket{}, ErrProviderPolicy
		}
	default:
		return AttemptTicket{}, drafts.ErrInvalid
	}

	err := r.operationTx(ctx, func(tx *sql.Tx) error {
		exists, err := hasRow(ctx, tx, `
			SELECT 1 FROM ai_operations
			WHERE id = ? OR (draft_id = ? AND idempotency_key = ?) LIMIT 1`,
			c.OperationID.Bytes(), c.DraftID.Bytes(), c.IdempotencyKey)
		if err != nil {
			return err
		}
		if exists {
			return ErrOperationExists
		}

		a, err := read(ctx, tx, c.DraftID)
		if err != nil {
			return err
		}
		if a.Draft.Status == drafts.Rejected ||
			(c.Kind == InitialEvaluation && a.Draft.Status != drafts.Open) {
			return drafts.ErrResolved
		}
		if a.Draft.CurrentRevision != c.ExpectedRevision {
			return drafts.ErrStale
		}
		if c.At.UnixMilli() < a.Draft.UpdatedAt.UnixMilli() {
			return drafts.ErrInvalid
		}

		exists, err = hasRow(ctx, tx, `
			SELECT 1 FROM ai_operations WHERE draft_id = ?
			AND (status IN ('reserved', 'in_progress') OR
				(operation_kind = 'initial_evaluation' AND status = 'uncertain'))
			LIMIT 1`, c.DraftID.Bytes())
		if err != nil {
			return err
		}
		if exists {
			return drafts.ErrOperationActive
		}

		o := operationRecord{ID: c.OperationID, DraftID: c.DraftID, Kind: c.Kind}
		if c.Kind == DailyUpdate {
			o.Zone = a.Draft.Timezone
			o.Day, err = localDay(c.At, o.Zone)
			if err != nil {
				return err
			}
		}

		// Creation may restart only if every earlier reservation was proven
		// not sent. A slot-2 fallback belongs to the original active operation.
		exists, err = hasRow(ctx, tx, `
			SELECT 1 FROM ai_operation_attempts
			WHERE draft_id = ? AND operation_kind = ? AND outcome <> 'not_sent'
			  AND (operation_kind = 'initial_evaluation' OR budget_local_date = ?)
			LIMIT 1`, c.DraftID.Bytes(), c.Kind, o.Day)
		if err != nil {
			return err
		}
		if exists {
			return ErrBudgetExhausted
		}

		exists, err = hasRow(ctx, tx, `
			SELECT 1 FROM ai_operations WHERE draft_id = ? AND operation_kind = ?
			  AND (status = 'succeeded' AND
				(operation_kind = 'initial_evaluation' OR trigger_digest = ?)
				OR (operation_kind = 'daily_update' AND status = 'uncertain'
					AND budget_local_date = ?))
			LIMIT 1`, c.DraftID.Bytes(), c.Kind, optionalDigest(c.TriggerDigest), o.Day)
		if err != nil {
			return err
		}
		if exists {
			return ErrBudgetExhausted
		}

		at := c.At.UnixMilli()
		if err := exactlyOne(tx.ExecContext(ctx, `
			INSERT INTO ai_operations
			(id, draft_id, draft_revision, operation_kind, trigger_kind, actor,
			 idempotency_key, request_digest, trigger_digest,
			 budget_local_date, budget_timezone, status, requested_provider,
			 created_at_ms, started_at_ms, lease_expires_at_ms)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'in_progress', ?, ?, ?, ?)`,
			c.OperationID.Bytes(), c.DraftID.Bytes(), c.ExpectedRevision, c.Kind,
			c.Trigger, c.Actor, c.IdempotencyKey, c.RequestDigest[:],
			optionalDigest(c.TriggerDigest), optionalText(o.Day), optionalText(o.Zone),
			c.RequestedProvider, at, at, c.At.Add(OperationLease).UnixMilli())); err != nil {
			return err
		}
		if err := verifyFreeAllocation(ctx, tx, c.Grant, c.Provider, c.Model, c.At); err != nil {
			return err
		}
		return insertAttempt(ctx, tx, o, 1, 1, c.Provider, c.Model, at)
	})
	if err != nil {
		return AttemptTicket{}, err
	}
	return AttemptTicket{OperationID: c.OperationID, Number: 1}, nil
}

// MarkDispatched is the durable, single-use authorization immediately before
// the physical HTTP call. A crash after this commit permanently consumes a slot.
func (r *Repository) MarkDispatched(ctx context.Context, ticket AttemptTicket, at time.Time) error {
	return r.operationTx(ctx, func(tx *sql.Tx) error {
		o, err := readOperation(ctx, tx, ticket.OperationID)
		if err != nil {
			return err
		}
		if err := withinLease(o, at); err != nil {
			return err
		}
		a, err := readAttempt(ctx, tx, ticket)
		if err != nil {
			return err
		}
		if a.Outcome != "reserved" || at.UnixMilli() < a.Reserved {
			return ErrOperationState
		}
		return exactlyOne(tx.ExecContext(ctx, `
			UPDATE ai_operation_attempts
			SET outcome = 'started', request_dispatched_at_ms = ?
			WHERE operation_id = ? AND attempt_number = ? AND outcome = 'reserved'`,
			at.UnixMilli(), ticket.OperationID.Bytes(), ticket.Number))
	})
}

func safeFallback(o operationRecord, a attemptRecord, c Completion) bool {
	if o.Kind != InitialEvaluation || a.Slot != 1 || a.Provider != "groq" {
		return false
	}
	switch c.Outcome {
	case "transport", "access_denied", "credits_exhausted", "rate_limited":
		return true
	case "rejected":
		return c.HTTPStatus == 400 || c.HTTPStatus == 404 || c.HTTPStatus == 422
	default:
		return false
	}
}

func validOutcome(outcome string) bool {
	switch outcome {
	case "success", "transport", "access_denied", "credits_exhausted",
		"rate_limited", "refused", "truncated", "redirect", "rejected",
		"invalid_response", "digest_mismatch", "unsupported_evidence",
		"timeout_or_uncertain", "cancelled", "evaluation_failed":
		return true
	default:
		return false
	}
}

// ReserveFallback cannot reserve a daily request or repeat a provider.
// It requires the persisted primary outcome to explicitly permit fallback.
func (r *Repository) ReserveFallback(ctx context.Context, operationID id.UUID,
	provider, model string, at time.Time) (AttemptTicket, error) {
	return r.reserveFallback(ctx, operationID, provider, model, at, nil)
}

func (r *Repository) ReserveFreeFallback(ctx context.Context, operationID id.UUID,
	provider, model string, at time.Time, grant FreeAllocation) (AttemptTicket, error) {
	return r.reserveFallback(ctx, operationID, provider, model, at, &grant)
}

func (r *Repository) reserveFallback(ctx context.Context, operationID id.UUID,
	provider, model string, at time.Time, grant *FreeAllocation) (AttemptTicket, error) {
	if !alternativeProvider(provider) || !operationText(model, 200) {
		return AttemptTicket{}, ErrProviderPolicy
	}
	err := r.operationTx(ctx, func(tx *sql.Tx) error {
		o, err := readOperation(ctx, tx, operationID)
		if err != nil {
			return err
		}
		if err := withinLease(o, at); err != nil {
			return err
		}
		primary, err := readAttempt(ctx, tx, AttemptTicket{operationID, 1})
		if err != nil {
			return err
		}
		if o.Kind != InitialEvaluation || primary.Provider != "groq" ||
			primary.Slot != 1 || !primary.FallbackSafe {
			return ErrProviderPolicy
		}
		exists, err := hasRow(ctx, tx, `
			SELECT 1 FROM ai_operation_attempts WHERE operation_id = ?
			AND (attempt_number > 1 OR completed_at_ms > ?) LIMIT 1`,
			operationID.Bytes(), at.UnixMilli())
		if err != nil {
			return err
		}
		if exists {
			return ErrOperationState
		}
		if err := verifyFreeAllocation(ctx, tx, grant, provider, model, at); err != nil {
			return err
		}
		return insertAttempt(ctx, tx, o, 2, 2, provider, model, at.UnixMilli())
	})
	if err != nil {
		return AttemptTicket{}, err
	}
	return AttemptTicket{operationID, 2}, nil
}

func finishOperation(ctx context.Context, tx *sql.Tx, operationID id.UUID,
	status, code string, at int64) error {
	return exactlyOne(tx.ExecContext(ctx, `
		UPDATE ai_operations SET status = ?, failure_code = ?,
			lease_expires_at_ms = NULL, completed_at_ms = ?
		WHERE id = ? AND status IN ('reserved', 'in_progress')`,
		status, code, at, operationID.Bytes()))
}

func appendAIResult(ctx context.Context, tx *sql.Tx, o operationRecord,
	a attemptRecord, c Completion) error {
	if c.RequestDigest != o.Digest {
		return ErrRequestDigest
	}
	current, err := read(ctx, tx, o.DraftID)
	if err != nil {
		return err
	}
	if current.Draft.Status == drafts.Rejected ||
		(o.Kind == InitialEvaluation && current.Draft.Status != drafts.Open) {
		return drafts.ErrResolved
	}
	if current.Draft.CurrentRevision != o.Revision {
		return drafts.ErrStale
	}
	if o.Revision == math.MaxInt64 || c.ProposalJSON == "" ||
		c.At.UnixMilli() < current.Draft.UpdatedAt.UnixMilli() {
		return drafts.ErrInvalid
	}
	kind := drafts.InitialAIEvaluated
	if o.Kind == DailyUpdate {
		switch o.Trigger {
		case "manual_change":
			kind = drafts.DailyAIUpdated
		case "deadline_suggestion":
			kind = drafts.DeadlineSuggestion
		case "combined_update":
			kind = drafts.CombinedUpdate
		default:
			return drafts.ErrInvalid
		}
	}
	previous := current.Revisions[len(current.Revisions)-1]
	inputJSON := previous.InputJSON
	if c.ResultInputJSON != "" {
		inputJSON = c.ResultInputJSON
	}
	digest := drafts.HashJSON(c.ProposalJSON)
	revision := drafts.Revision{
		DraftID: o.DraftID, Number: o.Revision + 1, Parent: o.Revision,
		Kind: kind, Actor: o.Actor, InputJSON: inputJSON,
		InputDigest: drafts.HashJSON(inputJSON), ProposalJSON: c.ProposalJSON,
		ProposalDigest: &digest, CreatedAt: time.UnixMilli(c.At.UnixMilli()).UTC(),
	}
	current.Draft.CurrentRevision = revision.Number
	current.Draft.UpdatedAt = revision.CreatedAt
	current.Revisions = append(current.Revisions, revision)
	if err := current.Validate(); err != nil {
		return err
	}
	if err := insertRevision(ctx, tx, revision); err != nil {
		return err
	}
	if err := exactlyOne(tx.ExecContext(ctx, `
		UPDATE ai_objective_drafts SET current_revision = ?, updated_at_ms = ?
		WHERE id = ? AND current_revision = ? AND status IN ('open','approved')`,
		revision.Number, c.At.UnixMilli(), o.DraftID.Bytes(), o.Revision)); err != nil {
		return err
	}
	return exactlyOne(tx.ExecContext(ctx, `
		UPDATE ai_operations SET status = 'succeeded', used_provider = ?,
			response_digest = ?, result_revision = ?, completed_at_ms = ?,
			lease_expires_at_ms = NULL
		WHERE id = ? AND status = 'in_progress'`,
		a.Provider, digest[:], revision.Number, c.At.UnixMilli(), o.ID.Bytes()))
}

// FinishRequest atomically records the dispatched outcome. A success also
// appends its exact proposal revision without approving or creating a task.
func (r *Repository) FinishRequest(ctx context.Context, ticket AttemptTicket, c Completion) error {
	if !operationTime(c.At) || !validOutcome(c.Outcome) ||
		(c.HTTPStatus != 0 && (c.HTTPStatus < 100 || c.HTTPStatus > 599)) ||
		(c.Outcome != "success" && (c.ProposalJSON != "" || c.ResultInputJSON != "")) ||
		(c.Outcome == "success" && c.HTTPStatus != 0 &&
			(c.HTTPStatus < 200 || c.HTTPStatus >= 300)) {
		return drafts.ErrInvalid
	}
	return r.operationTx(ctx, func(tx *sql.Tx) error {
		o, err := readOperation(ctx, tx, ticket.OperationID)
		if err != nil {
			return err
		}
		if err := activeOperation(o); err != nil {
			return err
		}
		a, err := readAttempt(ctx, tx, ticket)
		if err != nil {
			return err
		}
		if a.Outcome != "started" || !a.Dispatched.Valid ||
			c.At.UnixMilli() < a.Dispatched.Int64 {
			return ErrOperationState
		}
		if c.FallbackSafe && !safeFallback(o, a, c) {
			return ErrProviderPolicy
		}
		var httpStatus any
		if c.HTTPStatus != 0 {
			httpStatus = c.HTTPStatus
		}

		if err := exactlyOne(tx.ExecContext(ctx, `
			UPDATE ai_operation_attempts
			SET outcome = ?, fallback_safe = ?, http_status = ?, completed_at_ms = ?
			WHERE operation_id = ? AND attempt_number = ? AND outcome = 'started'`,
			c.Outcome, c.FallbackSafe, httpStatus, c.At.UnixMilli(),
			ticket.OperationID.Bytes(), ticket.Number)); err != nil {
			return err
		}
		if c.Outcome == "success" {
			return appendAIResult(ctx, tx, o, a, c)
		}
		if c.FallbackSafe {
			return nil
		}

		status := "failed"
		if c.Outcome == "timeout_or_uncertain" || c.Outcome == "cancelled" ||
			c.Outcome == "transport" {
			status = "uncertain"
		}
		return finishOperation(ctx, tx, o.ID, status, c.Outcome, c.At.UnixMilli())
	})
}

// ReleaseUnsent releases only a reservation never marked as dispatched.
func (r *Repository) ReleaseUnsent(ctx context.Context, ticket AttemptTicket, at time.Time) error {
	if !operationTime(at) {
		return drafts.ErrInvalid
	}
	return r.operationTx(ctx, func(tx *sql.Tx) error {
		o, err := readOperation(ctx, tx, ticket.OperationID)
		if err != nil {
			return err
		}
		if err := activeOperation(o); err != nil {
			return err
		}
		a, err := readAttempt(ctx, tx, ticket)
		if err != nil {
			return err
		}
		if a.Outcome != "reserved" || at.UnixMilli() < a.Reserved {
			return ErrOperationState
		}
		if err := exactlyOne(tx.ExecContext(ctx, `
			UPDATE ai_operation_attempts SET outcome = 'not_sent', completed_at_ms = ?
			WHERE operation_id = ? AND attempt_number = ? AND outcome = 'reserved'`,
			at.UnixMilli(), ticket.OperationID.Bytes(), ticket.Number)); err != nil {
			return err
		}
		return finishOperation(ctx, tx, o.ID, "cancelled", "not_sent", at.UnixMilli())
	})
}

// CloseWithoutFallback settles an eligible primary failure without dispatching
// another provider (for example, when no free alternative is available).
func (r *Repository) CloseWithoutFallback(ctx context.Context, operationID id.UUID, at time.Time) error {
	if !operationTime(at) {
		return drafts.ErrInvalid
	}
	return r.operationTx(ctx, func(tx *sql.Tx) error {
		o, err := readOperation(ctx, tx, operationID)
		if err != nil {
			return err
		}
		if err := activeOperation(o); err != nil {
			return err
		}
		primary, err := readAttempt(ctx, tx, AttemptTicket{operationID, 1})
		if err != nil {
			return err
		}
		if !primary.FallbackSafe {
			return ErrOperationState
		}
		exists, err := hasRow(ctx, tx, `
			SELECT 1 FROM ai_operation_attempts WHERE operation_id = ?
			AND (attempt_number > 1 OR completed_at_ms > ?) LIMIT 1`,
			operationID.Bytes(), at.UnixMilli())
		if err != nil {
			return err
		}
		if exists {
			return ErrOperationState
		}
		return finishOperation(ctx, tx, operationID, "failed", primary.Outcome, at.UnixMilli())
	})
}

// RecoverInterrupted must run exclusively during startup, before any worker
// can reserve or dispatch AI requests. No provider is contacted during recovery.
func (r *Repository) RecoverInterrupted(ctx context.Context, at time.Time) (int, error) {
	return r.recoverOperations(ctx, at, true)
}

// RecoverExpired settles leases that can no longer authorize a dispatch.
func (r *Repository) RecoverExpired(ctx context.Context, at time.Time) (int, error) {
	return r.recoverOperations(ctx, at, false)
}

func (r *Repository) recoverOperations(ctx context.Context, at time.Time, startup bool) (int, error) {
	if !operationTime(at) {
		return 0, drafts.ErrInvalid
	}
	count := 0
	err := r.operationTx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT id FROM ai_operations WHERE status IN ('reserved', 'in_progress')
			AND (? OR (status = 'in_progress' AND lease_expires_at_ms <= ?)
			       OR (status = 'reserved' AND created_at_ms <= ?))`,
			startup, at.UnixMilli(), at.Add(-OperationLease).UnixMilli())
		if err != nil {
			return err
		}
		defer rows.Close()
		var ids []id.UUID
		for rows.Next() {
			var raw []byte
			if err := rows.Scan(&raw); err != nil {
				return err
			}
			value, err := parseID(raw)
			if err != nil {
				return err
			}
			ids = append(ids, value)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}

		for _, operationID := range ids {
			o, err := readOperation(ctx, tx, operationID)
			if err != nil {
				return err
			}
			var dispatched, outstanding int
			var latest int64
			err = tx.QueryRowContext(ctx, `
				SELECT
					COALESCE(MAX(CASE WHEN request_dispatched_at_ms IS NOT NULL THEN 1 ELSE 0 END),0),
					COALESCE(MAX(CASE WHEN outcome = 'started' THEN 1 ELSE 0 END),0),
					COALESCE(MAX(MAX(reserved_at_ms,
						COALESCE(request_dispatched_at_ms,0),COALESCE(completed_at_ms,0))),0)
				FROM ai_operation_attempts WHERE operation_id = ?`,
				operationID.Bytes()).Scan(&dispatched, &outstanding, &latest)
			if err != nil {
				return err
			}
			// Preserve timestamp ordering even if the wall clock moved backward.
			finished := max(at.UnixMilli(), o.Created, o.Started.Int64, latest)
			if _, err := tx.ExecContext(ctx, `
				UPDATE ai_operation_attempts SET outcome = 'not_sent', completed_at_ms = ?
				WHERE operation_id = ? AND outcome = 'reserved'`, finished, operationID.Bytes()); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE ai_operation_attempts SET outcome = 'timeout_or_uncertain', completed_at_ms = ?
				WHERE operation_id = ? AND outcome = 'started'`, finished, operationID.Bytes()); err != nil {
				return err
			}
			status, code := "cancelled", "interrupted_not_sent"
			if outstanding != 0 {
				status, code = "uncertain", "interrupted_dispatched"
			} else if dispatched != 0 {
				status, code = "failed", "interrupted_after_dispatch"
			}
			if err := finishOperation(ctx, tx, operationID, status, code, finished); err != nil {
				return err
			}
			count++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}
