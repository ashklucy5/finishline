package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	history "github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	historysqlite "github.com/ashklucy5/finishline/backend/internal/features/history/infrastructure/sqlite"
	historyports "github.com/ashklucy5/finishline/backend/internal/features/history/ports"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	proposedEvent = "schedule.rescheduling_proposed"
	approvedEvent = "schedule.rescheduling_approved"
)

type Repository struct {
	writer *sql.DB
}

// NewRepository uses the platform's single writer pool,
// which is configured for BEGIN IMMEDIATE.
func NewRepository(
	writer *sql.DB,
) (*Repository, error) {
	if writer == nil {
		return nil, errors.New(
			"rescheduling writer is required",
		)
	}

	return &Repository{
		writer: writer,
	}, nil
}

func (r *Repository) begin(
	ctx context.Context,
) (*sql.Tx, error) {
	if ctx == nil {
		return nil, rescheduling.ErrInvalidProposal
	}

	return r.writer.BeginTx(ctx, nil)
}

func (r *Repository) CaptureSource(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
) (rescheduling.SourceStamp, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return rescheduling.SourceStamp{}, err
	}

	defer tx.Rollback()

	return captureSource(
		ctx,
		tx,
		key,
	)
}

// captureSource hashes an ordered canonical input view,
// including membership changes.
//
// Global availability and calendar records are included
// because they may change the capacity of any project.
//
// Manual input evidence such as remaining effort, focus
// settings and priority signals belongs to the trusted
// proposal-generation workflow.
func captureSource(
	ctx context.Context,
	tx *sql.Tx,
	key scheduling.SchedulePlanKey,
) (rescheduling.SourceStamp, error) {
	var zero rescheduling.SourceStamp

	if err := key.Validate(); err != nil {
		return zero, err
	}

	project := key.ProjectID.Bytes()

	s := rescheduling.SourceStamp{
		Key: key,
	}

	err := tx.QueryRowContext(
		ctx,
		`
		SELECT revision, graph_revision
		FROM projects
		WHERE id = ?
		  AND deleted_at_ms IS NULL
		`,
		project,
	).Scan(
		&s.ProjectRevision,
		&s.GraphRevision,
	)
	if err != nil {
		return zero, err
	}

	args := []any{
		project,
		key.PlanDate,
		key.TimeZone,
	}

	var raw string

	err = tx.QueryRowContext(
		ctx,
		`
		SELECT version, snapshot_json
		FROM schedule_plan_versions
		WHERE project_id = ?
		  AND plan_date = ?
		  AND time_zone = ?
		ORDER BY version DESC
		LIMIT 1
		`,
		args...,
	).Scan(
		&s.LatestVersion,
		&raw,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return zero,
			scheduling.ErrScheduleVersionNotFound
	}

	if err != nil {
		return zero, err
	}

	s.BaselineDigest =
		rescheduling.Digest(raw)

	h := sha256.New()

	encoder := json.NewEncoder(h)

	const projectTasks = `
		SELECT id
		FROM tasks
		WHERE project_id = ?
	`

	queries := []struct {
		sql  string
		args []any
	}{
		{
			`
			SELECT *
			FROM projects
			WHERE id = ?
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM milestones
			WHERE project_id = ?
			ORDER BY id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM deliverables
			WHERE project_id = ?
			ORDER BY id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM tasks
			WHERE project_id = ?
			   OR id IN (
					SELECT predecessor_task_id
					FROM task_dependencies
					WHERE successor_task_id IN (` + projectTasks + `)
			   )
			ORDER BY id
			`,
			[]any{project, project},
		},
		{
			`
			SELECT *
			FROM task_dependencies
			WHERE successor_task_id IN (` + projectTasks + `)
			ORDER BY predecessor_task_id, successor_task_id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM task_goal_links
			WHERE task_id IN (` + projectTasks + `)
			ORDER BY task_id, goal_id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM task_deliverable_links
			WHERE task_id IN (` + projectTasks + `)
			ORDER BY task_id, deliverable_id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM task_definition_items
			WHERE task_id IN (` + projectTasks + `)
			ORDER BY id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM task_completion_decisions
			WHERE task_id IN (` + projectTasks + `)
			ORDER BY id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM task_completion_decision_items
			WHERE task_id IN (` + projectTasks + `)
			ORDER BY decision_id, item_id
			`,
			[]any{project},
		},
		{
			`
			SELECT *
			FROM availability_rules
			ORDER BY id
			`,
			nil,
		},
		{
			`
			SELECT *
			FROM calendar_blocks
			ORDER BY id
			`,
			nil,
		},
		{
			`
			SELECT *
			FROM schedule_plan_versions
			WHERE project_id = ?
			  AND plan_date = ?
			  AND time_zone = ?
			  AND version = ?
			`,
			append(args, s.LatestVersion),
		},
	}

	for _, q := range queries {
		if err := encoder.Encode(q.sql); err != nil {
			return zero, err
		}

		if err := hashRows(
			ctx,
			tx,
			encoder,
			q.sql,
			q.args,
		); err != nil {
			return zero, err
		}
	}

	// Bind execution capacity and measured-effort changes to the same atomic
	// approval freshness check. Empty execution tables retain legacy hashes.
	for _, query := range []string{
		"SELECT c.*,t.status AS task_status,t.deleted_at_ms AS task_deleted FROM commitments c JOIN tasks t ON t.id=c.task_id WHERE c.status='committed' ORDER BY c.id",
		"SELECT r.*,f.status AS session_status,f.life_area_id,f.task_type,f.task_id,t.status AS task_status,t.deleted_at_ms AS task_deleted,(SELECT MAX(c.task_revision) FROM task_completion_decisions c WHERE c.task_id=t.id) AS completion_revision FROM focus_session_reviews r JOIN focus_sessions f ON f.id=r.session_id JOIN tasks t ON t.id=f.task_id ORDER BY r.session_id,r.version",
	} {
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM ("+query+")").Scan(&count); err != nil {
			return zero, err
		}
		if count == 0 {
			continue
		}
		if err := encoder.Encode(query); err != nil {
			return zero, err
		}
		if err := hashRows(ctx, tx, encoder, query, nil); err != nil {
			return zero, err
		}
	}
	s.Fingerprint =
		hex.EncodeToString(h.Sum(nil))

	return s, s.Validate()
}

func hashRows(
	ctx context.Context,
	tx *sql.Tx,
	encoder *json.Encoder,
	query string,
	args []any,
) error {
	rows, err := tx.QueryContext(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return err
	}

	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return err
	}

	if err := encoder.Encode(columns); err != nil {
		return err
	}

	values := make(
		[]any,
		len(columns),
	)

	targets := make(
		[]any,
		len(columns),
	)

	for i := range values {
		targets[i] = &values[i]
	}

	for rows.Next() {
		if err := rows.Scan(targets...); err != nil {
			return err
		}

		if err := encoder.Encode(values); err != nil {
			return err
		}
	}

	return rows.Err()
}

// SaveProposal preserves the complete immutable proposal.
//
// Saving a proposal is not approval and does not append
// a schedule version.
func (r *Repository) SaveProposal(
	ctx context.Context,
	p rescheduling.Proposal,
) error {
	d, err := p.Document()
	if err != nil {
		return err
	}

	tx, err := r.begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	existing, err := getProposal(
		ctx,
		tx,
		d.ID,
	)

	if err == nil {
		if existing.JSON() != p.JSON() {
			return rescheduling.ErrInvalidProposal
		}

		return nil
	}

	if !errors.Is(
		err,
		rescheduling.ErrProposalNotFound,
	) {
		return err
	}

	live, err := captureSource(
		ctx,
		tx,
		d.Source.Key,
	)
	if err != nil {
		return err
	}

	if live != d.Source {
		return rescheduling.ErrStaleProposal
	}

	if err := appendEvent(
		ctx,
		tx,
		d.ID,
		d.Source,
		proposedEvent,
		[]byte(p.JSON()),
		d.CreatedAt,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) GetProposal(
	ctx context.Context,
	proposalID id.UUID,
) (rescheduling.Proposal, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return rescheduling.Proposal{}, err
	}

	defer tx.Rollback()

	return getProposal(
		ctx,
		tx,
		proposalID,
	)
}

func getProposal(
	ctx context.Context,
	tx *sql.Tx,
	proposalID id.UUID,
) (rescheduling.Proposal, error) {
	var (
		raw      string
		project  []byte
		revision int64
		occurred int64
	)

	err := tx.QueryRowContext(
		ctx,
		`
		SELECT
			aggregate_id,
			source_revision,
			payload_json,
			occurred_at_ms
		FROM domain_events
		WHERE id = ?
		  AND aggregate_type = 'project'
		  AND event_type = ?
		  AND event_version = 1
		`,
		proposalID.Bytes(),
		proposedEvent,
	).Scan(
		&project,
		&revision,
		&raw,
		&occurred,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return rescheduling.Proposal{},
			rescheduling.ErrProposalNotFound
	}

	if err != nil {
		return rescheduling.Proposal{}, err
	}

	p, err := rescheduling.RestoreProposal(raw)
	if err != nil {
		return rescheduling.Proposal{}, err
	}

	d, err := p.Document()
	if err != nil {
		return rescheduling.Proposal{}, err
	}

	if d.ID != proposalID ||
		string(project) != string(d.Source.Key.ProjectID.Bytes()) ||
		revision != d.Source.ProjectRevision ||
		occurred != d.CreatedAt.UnixMilli() {

		return rescheduling.Proposal{},
			rescheduling.ErrInvalidProposal
	}

	return p, nil
}

type approvalPayload struct {
	IdempotencyKey string `json:"idempotency_key"`

	Result rescheduling.ApprovalResult `json:"result"`
}

// Approve atomically:
//
// 1. Loads the persisted proposal.
// 2. Checks previous approval.
// 3. Validates the explicit user selection.
// 4. Revalidates current source evidence.
// 5. Appends the selected schedule version.
// 6. Records approval history.
// 7. Commits the transaction.
//
// Existing Tasks and calendar commitments are not edited.
func (r *Repository) Approve(
	ctx context.Context,
	c rescheduling.ApprovalCommand,
) (rescheduling.ApprovalResult, error) {
	var zero rescheduling.ApprovalResult

	tx, err := r.begin(ctx)
	if err != nil {
		return zero, err
	}

	defer tx.Rollback()

	p, err := getProposal(
		ctx,
		tx,
		c.ProposalID,
	)
	if err != nil {
		return zero, err
	}

	d, err := p.Document()
	if err != nil {
		return zero, err
	}

	// Check idempotency before freshness and expiry.
	//
	// A completed approval remains retrievable even
	// after new work or additional time has elapsed.
	event, err := historysqlite.FindByIdempotencyKeyInTransaction(
		ctx,
		tx,
		approvedEvent,
		c.ProposalID.String(),
	)

	if err == nil {
		var payload approvalPayload

		if err := json.Unmarshal(
			event.Payload(),
			&payload,
		); err != nil {
			return zero, err
		}

		old := payload.Result

		if payload.IdempotencyKey != c.ProposalID.String() ||
			event.AggregateID() != d.Source.Key.ProjectID ||
			event.EventVersion() != 1 ||
			event.SourceRevision() != d.Source.ProjectRevision ||
			!event.OccurredAt().Equal(
				old.Command.ApprovedAt.Truncate(
					time.Millisecond,
				),
			) ||
			old.Key != d.Source.Key ||
			old.Version != d.Source.LatestVersion+1 ||
			old.Command.ProposalID != d.ID ||
			old.Command.ExpectedDigest != p.Digest() {

			return zero, rescheduling.ErrInvalidProposal
		}

		// Retry timestamps need not match.
		// Actor, consent and strategy must match.
		retry := c

		retry.ApprovedAt =
			old.Command.ApprovedAt

		if retry != old.Command {
			return zero,
				rescheduling.ErrAlreadyApproved
		}

		old.AlreadyApproved = true

		return old, nil
	}

	if !errors.Is(
		err,
		historyports.ErrHistoryNotFound,
	) {
		return zero, err
	}

	d, s, err := p.SelectForApproval(c)
	if err != nil {
		return zero, err
	}

	live, err := captureSource(
		ctx,
		tx,
		d.Source.Key,
	)
	if err != nil {
		return zero, err
	}

	if live != d.Source {
		return zero,
			rescheduling.ErrStaleProposal
	}

	v, err := scheduling.NewSchedulePlanVersion(
		d.Source.Key,
		d.Source.LatestVersion+1,
		c.ApprovedAt,
		s,
	)
	if err != nil {
		return zero, err
	}

	key := v.Key()

	_, err = tx.ExecContext(
		ctx,
		`
		INSERT INTO schedule_plan_versions (
			project_id,
			plan_date,
			time_zone,
			version,
			created_at_ms,
			snapshot_format,
			snapshot_json
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		`,
		key.ProjectID.Bytes(),
		key.PlanDate,
		key.TimeZone,
		v.Version(),
		v.CreatedAt().UnixMilli(),
		v.SnapshotFormat(),
		v.SnapshotJSON(),
	)
	if err != nil {
		return zero, fmt.Errorf(
			"append approved schedule: %w",
			err,
		)
	}

	c.ApprovedAt =
		c.ApprovedAt.UTC()

	result := rescheduling.ApprovalResult{
		Command: c,
		Key:     key,
		Version: v.Version(),
	}

	raw, err := json.Marshal(
		approvalPayload{
			IdempotencyKey: c.ProposalID.String(),
			Result:         result,
		},
	)
	if err != nil {
		return zero, err
	}

	eventID, err := id.NewUUIDv7At(
		c.ApprovedAt,
	)
	if err != nil {
		return zero, err
	}

	if err := appendEvent(
		ctx,
		tx,
		eventID,
		d.Source,
		approvedEvent,
		raw,
		c.ApprovedAt,
	); err != nil {
		return zero, err
	}

	if err := tx.Commit(); err != nil {
		return zero, err
	}

	return result, nil
}

func appendEvent(
	ctx context.Context,
	tx *sql.Tx,
	eventID id.UUID,
	source rescheduling.SourceStamp,
	eventType string,
	raw []byte,
	at time.Time,
) error {
	e, err := history.Reconstitute(
		history.Snapshot{
			ID:             eventID,
			AggregateType:  history.AggregateProject,
			AggregateID:    source.Key.ProjectID,
			EventType:      eventType,
			EventVersion:   1,
			SourceRevision: source.ProjectRevision,
			Payload:        raw,
			OccurredAt:     at,
		},
	)
	if err != nil {
		return err
	}

	return historysqlite.AppendInTransaction(
		ctx,
		tx,
		e,
	)
}

var _ rescheduling.ProposalRepository = (*Repository)(nil)
