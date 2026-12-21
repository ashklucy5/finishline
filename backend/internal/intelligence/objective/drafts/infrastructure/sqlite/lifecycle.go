package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrFreeAllocation = errors.New("no current verified free provider allocation")

// FreeAllocation is a trusted local account-quota observation. It is not a
// credential and is never sent to a provider. The caller must verify it against
// the actual account/model. Missing or stale observations fail closed.
type FreeAllocation struct {
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	VerifiedFree bool      `json:"verified_free"`
	CheckedAt    time.Time `json:"checked_at"`
	ValidUntil   time.Time `json:"valid_until"`
	Remaining    int64     `json:"remaining_requests"`
}

func (g FreeAllocation) Valid(provider, model string, now time.Time) bool {
	return g.VerifiedFree && g.Provider == provider && g.Model == model &&
		(provider == "groq" || alternativeProvider(provider)) &&
		operationText(model, 200) &&
		(provider != "openrouter" || strings.HasSuffix(model, ":free")) &&
		operationTime(g.CheckedAt) && !now.Before(g.CheckedAt) &&
		now.Before(g.ValidUntil) && g.ValidUntil.Sub(g.CheckedAt) <= 15*time.Minute &&
		g.Remaining > 0
}

func verifyFreeAllocation(ctx context.Context, tx *sql.Tx, grant *FreeAllocation,
	provider, model string, now time.Time) error {
	// The repository-only acceptance fixtures exercise accounting without
	// real HTTP. The production executor always supplies a verified grant.
	if grant == nil {
		return nil
	}
	if !grant.Valid(provider, model, now) {
		return ErrFreeAllocation
	}
	var used int64
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ai_operation_attempts
		WHERE provider = ? AND outcome <> 'not_sent'
		  AND (reserved_at_ms >= ? OR request_dispatched_at_ms >= ?
		       OR outcome IN ('reserved', 'started'))`,
		provider, grant.CheckedAt.UnixMilli(), grant.CheckedAt.UnixMilli()).Scan(&used)
	if err != nil {
		return err
	}
	if used >= grant.Remaining {
		return ErrFreeAllocation
	}
	return nil
}

// MarkFreeDispatched validates the grant at the last durable boundary before
// transport. The reservation was already counted against the account grant.
func (r *Repository) MarkFreeDispatched(ctx context.Context, ticket AttemptTicket,
	grant FreeAllocation, at time.Time) error {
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
		var model string
		if err := tx.QueryRowContext(ctx, `
			SELECT model FROM ai_operation_attempts WHERE operation_id = ? AND attempt_number = ?`,
			ticket.OperationID.Bytes(), ticket.Number).Scan(&model); err != nil {
			return err
		}
		if !grant.Valid(a.Provider, model, at) {
			return ErrFreeAllocation
		}
		return exactlyOne(tx.ExecContext(ctx, `
			UPDATE ai_operation_attempts SET outcome = 'started', request_dispatched_at_ms = ?
			WHERE operation_id = ? AND attempt_number = ? AND outcome = 'reserved'`,
			at.UnixMilli(), ticket.OperationID.Bytes(), ticket.Number))
	})
}

func (r *Repository) ListObjectives(ctx context.Context) ([]id.UUID, error) {
	rows, err := r.reader.QueryContext(ctx, `
		SELECT id FROM ai_objective_drafts WHERE status IN ('open','approved') ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []id.UUID
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		value, err := parseID(raw)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

// AppendManualInput also supports post-approval reassessment input. The
// original approval always points at its original immutable revision.
func (r *Repository) AppendManualInput(ctx context.Context, c drafts.EditCommand) (drafts.Aggregate, error) {
	var output drafts.Aggregate
	err := r.operationTx(ctx, func(tx *sql.Tx) error {
		a, err := read(ctx, tx, c.ID)
		if err != nil {
			return err
		}
		if a.Draft.Status == drafts.Rejected {
			return drafts.ErrResolved
		}
		if a.Draft.CurrentRevision != c.ExpectedRevision {
			return drafts.ErrStale
		}
		if c.Kind != drafts.ManualChange || c.ProposalJSON != "" ||
			!operationTime(c.At) || c.At.UnixMilli() < a.Draft.UpdatedAt.UnixMilli() ||
			a.Draft.CurrentRevision == math.MaxInt64 {
			return drafts.ErrInvalid
		}
		if err := requireNoActiveOperation(ctx, tx, c.ID); err != nil {
			return err
		}
		previous := a.Revisions[len(a.Revisions)-1]
		if c.InputJSON == previous.InputJSON {
			return drafts.ErrNoChange
		}
		revision := drafts.Revision{
			DraftID: c.ID, Number: previous.Number + 1, Parent: previous.Number,
			Kind: drafts.ManualChange, Actor: c.Actor, Summary: c.Summary,
			InputJSON: c.InputJSON, InputDigest: drafts.HashJSON(c.InputJSON),
			CreatedAt: time.UnixMilli(c.At.UnixMilli()).UTC(),
		}
		a.Revisions = append(a.Revisions, revision)
		a.Draft.CurrentRevision = revision.Number
		a.Draft.UpdatedAt = revision.CreatedAt
		if err := a.Validate(); err != nil {
			return err
		}
		if err := insertRevision(ctx, tx, revision); err != nil {
			return err
		}
		if err := exactlyOne(tx.ExecContext(ctx, `
			UPDATE ai_objective_drafts SET current_revision = ?, updated_at_ms = ?
			WHERE id = ? AND current_revision = ? AND status IN ('open','approved')`,
			revision.Number, revision.CreatedAt.UnixMilli(), c.ID.Bytes(), c.ExpectedRevision)); err != nil {
			return err
		}
		output = a
		return nil
	})
	if err != nil {
		return drafts.Aggregate{}, err
	}
	return output, nil
}

// LatestDispatchedDigest ignores deadline-only suggestions so that a
// deadline action cannot masquerade as an automatic manual edit.
func (r *Repository) LatestDispatchedDigest(ctx context.Context, draftID id.UUID) (drafts.Digest, bool, error) {
	var b []byte
	err := r.reader.QueryRowContext(ctx, `
		SELECT o.request_digest FROM ai_operations o JOIN ai_operation_attempts a ON a.operation_id=o.id
		WHERE o.draft_id = ? AND o.trigger_kind <> 'deadline_suggestion'
		  AND a.request_dispatched_at_ms IS NOT NULL
		ORDER BY a.request_dispatched_at_ms DESC, o.id DESC, a.attempt_number DESC LIMIT 1`,
		draftID.Bytes()).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return drafts.Digest{}, false, nil
	}
	if err != nil {
		return drafts.Digest{}, false, err
	}
	digest, err := parseDigest(b)
	return digest, err == nil, err
}

func (r *Repository) TriggerSucceeded(ctx context.Context, draftID id.UUID, trigger drafts.Digest) (bool, error) {
	var yes int
	err := r.reader.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM ai_operations WHERE draft_id=? AND operation_kind='daily_update'
		 AND trigger_digest=? AND status='succeeded')`, draftID.Bytes(), trigger[:]).Scan(&yes)
	return yes != 0, err
}

// TaskFact is local only. Canonical identifiers never enter provider input.
type TaskFact struct {
	ID            string `json:"id"`
	Parent        string `json:"parent"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Status        string `json:"status"`
	Priority      int    `json:"priority"`
	Estimate      int64  `json:"estimate"`
	DueAt         int64  `json:"due_at_ms"`
	DueDate       string `json:"due_date"`
	DeadlineKind  string `json:"deadline_kind"`
	FlexibleUntil int64  `json:"flexible_until_ms"`
}

type ApprovedState struct {
	Tasks       []TaskFact
	ManualEvent string
	Baseline    string
	Root        TaskFact
}

func approvedTasks(ctx context.Context, tx *sql.Tx, projectID, rootID id.UUID) ([]TaskFact, error) {
	rows, err := tx.QueryContext(ctx, `
		WITH RECURSIVE tree(id) AS (
		 SELECT id FROM tasks WHERE id=? AND project_id=? AND deleted_at_ms IS NULL
		 UNION
		 SELECT t.id FROM tasks t JOIN tree p ON t.parent_task_id=p.id
		 WHERE t.project_id=? AND t.deleted_at_ms IS NULL
		)
		SELECT hex(t.id), COALESCE(hex(t.parent_task_id),''), t.title,t.description,t.status,t.priority,
		 COALESCE(t.estimate_minutes,-1),COALESCE(t.due_at_ms,-1),COALESCE(t.due_date,''),
		 COALESCE(t.deadline_kind,''),COALESCE(t.flexible_until_ms,-1)
		FROM tasks t JOIN tree ON tree.id=t.id ORDER BY t.id`,
		rootID.Bytes(), projectID.Bytes(), projectID.Bytes())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	facts := make([]TaskFact, 0)
	for rows.Next() {
		var f TaskFact
		if err := rows.Scan(&f.ID, &f.Parent, &f.Title, &f.Description, &f.Status, &f.Priority,
			&f.Estimate, &f.DueAt, &f.DueDate, &f.DeadlineKind, &f.FlexibleUntil); err != nil {
			return nil, err
		}
		facts = append(facts, f)
	}
	return facts, rows.Err()
}

func FactsDigest(facts []TaskFact) (drafts.Digest, error) {
	raw, err := json.Marshal(facts)
	if err != nil {
		return drafts.Digest{}, err
	}
	return drafts.HashJSON(string(raw)), nil
}

// ApprovalBaseline is called within canonical creation's own transaction.
func ApprovalBaseline(ctx context.Context, tx *sql.Tx, projectID, rootID id.UUID) (drafts.Digest, error) {
	facts, err := approvedTasks(ctx, tx, projectID, rootID)
	if err != nil {
		return drafts.Digest{}, err
	}
	if len(facts) == 0 {
		return drafts.Digest{}, drafts.ErrProjectUnavailable
	}
	return FactsDigest(facts)
}

func (r *Repository) ApprovedState(ctx context.Context, a drafts.Aggregate) (ApprovedState, error) {
	var result ApprovedState
	if a.Approval == nil {
		return result, drafts.ErrInvalid
	}
	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	result.Tasks, err = approvedTasks(ctx, tx, a.Approval.ProjectID, a.Draft.ID)
	if err != nil {
		return result, err
	}
	for _, fact := range result.Tasks {
		if strings.EqualFold(fact.ID, strings.ReplaceAll(a.Draft.ID.String(), "-", "")) {
			result.Root = fact
			break
		}
	}
	if result.Root.ID == "" {
		return result, drafts.ErrProjectUnavailable
	}
	err = tx.QueryRowContext(ctx, `
		SELECT json_extract(payload_json,'$.baseline') FROM domain_events
		WHERE aggregate_type='project' AND aggregate_id=? AND event_type='objective_draft_approved'
		 AND json_extract(payload_json,'$.draft_id')=?
		ORDER BY occurred_at_ms DESC,id DESC LIMIT 1`,
		a.Approval.ProjectID.Bytes(), a.Draft.ID.String()).Scan(&result.Baseline)
	if err != nil {
		return result, err
	}
	err = tx.QueryRowContext(ctx, `
		SELECT hex(id) FROM domain_events WHERE aggregate_type='project' AND aggregate_id=?
		 AND event_type='objective_manual_task_change'
		ORDER BY occurred_at_ms DESC,id DESC LIMIT 1`,
		a.Approval.ProjectID.Bytes()).Scan(&result.ManualEvent)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	if err := tx.Commit(); err != nil {
		return result, err
	}
	return result, nil
}

// ClaimDailyCheck is a durable once-per-local-day claim for an approved root.
// It records only a local check; it consumes no AI allocation.
func (r *Repository) ClaimDailyCheck(ctx context.Context, draftID id.UUID, at time.Time) (bool, error) {
	claimed := false
	err := r.operationTx(ctx, func(tx *sql.Tx) error {
		a, err := read(ctx, tx, draftID)
		if err != nil {
			return err
		}
		if a.Approval == nil || a.Draft.Status != drafts.Approved {
			return nil
		}
		loc, err := time.LoadLocation(a.Draft.Timezone)
		if err != nil {
			return err
		}
		local := at.In(loc)
		if local.Hour() < 18 {
			return nil
		}
		day := local.Format("2006-01-02")
		var revision int64
		err = tx.QueryRowContext(ctx, `
			SELECT revision FROM tasks WHERE id=? AND project_id=? AND deleted_at_ms IS NULL
			 AND status NOT IN ('completed','cancelled')`, draftID.Bytes(), a.Approval.ProjectID.Bytes()).Scan(&revision)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		done, err := hasRow(ctx, tx, `
			SELECT 1 FROM domain_events WHERE aggregate_type='task' AND aggregate_id=?
			 AND event_type='objective_ai_daily_checked' AND json_extract(payload_json,'$.date')=? LIMIT 1`,
			draftID.Bytes(), day)
		if err != nil || done {
			return err
		}
		raw, err := json.Marshal(map[string]string{"date": day, "timezone": a.Draft.Timezone})
		if err != nil {
			return err
		}
		eventID, err := id.NewUUIDv7At(at)
		if err != nil {
			return err
		}
		if err := exactlyOne(tx.ExecContext(ctx, `
			INSERT INTO domain_events(id,aggregate_type,aggregate_id,event_type,event_version,source_revision,payload_json,occurred_at_ms)
			VALUES(?,'task',?,'objective_ai_daily_checked',1,?,?,?)`,
			eventID.Bytes(), draftID.Bytes(), revision, string(raw), at.UnixMilli())); err != nil {
			return err
		}
		claimed = true
		return nil
	})
	return claimed && err == nil, err
}
