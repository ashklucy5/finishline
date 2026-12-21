package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	writer *sql.DB
	reader *sql.DB
}

// Materializer must perform canonical creation exclusively through the
// supplied transaction. No network calls or separate database writes.
type Materializer func(
	context.Context,
	*sql.Tx,
	drafts.Revision,
) (id.UUID, error)

func NewRepository(writer, reader *sql.DB) (*Repository, error) {
	if writer == nil || reader == nil {
		return nil, drafts.ErrInvalid
	}

	return &Repository{
		writer: writer,
		reader: reader,
	}, nil
}

func validContext(ctx context.Context) error {
	if ctx == nil {
		return drafts.ErrInvalid
	}
	return ctx.Err()
}

func optionalText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func optionalParent(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}

func optionalDigest(value *drafts.Digest) any {
	if value == nil {
		return nil
	}
	return value[:]
}

func parseDigest(raw []byte) (drafts.Digest, error) {
	var result drafts.Digest

	if len(raw) != len(result) {
		return result, drafts.ErrInvalid
	}

	copy(result[:], raw)
	return result, nil
}

func parseID(raw []byte) (id.UUID, error) {
	var result id.UUID

	if len(raw) != len(result) {
		return result, drafts.ErrInvalid
	}

	copy(result[:], raw)

	if result.IsZero() {
		return id.UUID{}, drafts.ErrInvalid
	}

	return result, nil
}

func exactlyOne(result sql.Result, err error) error {
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n != 1 {
		return drafts.ErrStale
	}

	return nil
}

func insertRevision(
	ctx context.Context,
	tx *sql.Tx,
	revision drafts.Revision,
) error {
	return exactlyOne(tx.ExecContext(ctx, `
		INSERT INTO ai_objective_draft_revisions (
			draft_id,
			revision,
			parent_revision,
			change_kind,
			actor,
			change_summary,
			input_json,
			input_digest,
			proposal_json,
			proposal_digest,
			created_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		revision.DraftID.Bytes(),
		revision.Number,
		optionalParent(revision.Parent),
		string(revision.Kind),
		revision.Actor,
		optionalText(revision.Summary),
		revision.InputJSON,
		revision.InputDigest[:],
		optionalText(revision.ProposalJSON),
		optionalDigest(revision.ProposalDigest),
		revision.CreatedAt.UnixMilli(),
	))
}

func (r *Repository) Create(
	ctx context.Context,
	command drafts.CreateCommand,
) (drafts.Aggregate, error) {
	if err := validContext(ctx); err != nil {
		return drafts.Aggregate{}, err
	}

	a, err := drafts.New(command)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	defer tx.Rollback()

	d := a.Draft

	if err := exactlyOne(tx.ExecContext(ctx, `
		INSERT INTO ai_objective_drafts (
			id,
			current_revision,
			status,
			timezone,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?)`,
		d.ID.Bytes(),
		d.CurrentRevision,
		string(d.Status),
		d.Timezone,
		d.CreatedAt.UnixMilli(),
		d.UpdatedAt.UnixMilli(),
	)); err != nil {
		return drafts.Aggregate{},
			fmt.Errorf("create planning draft: %w", err)
	}

	if err := insertRevision(ctx, tx, a.Revisions[0]); err != nil {
		return drafts.Aggregate{},
			fmt.Errorf("create planning draft revision: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return drafts.Aggregate{}, err
	}

	return a, nil
}

// read observes one transaction snapshot and rejects corrupt history.
func read(
	ctx context.Context,
	tx *sql.Tx,
	draftID id.UUID,
) (drafts.Aggregate, error) {
	if draftID.IsZero() {
		return drafts.Aggregate{}, drafts.ErrInvalid
	}

	var a drafts.Aggregate
	a.Draft.ID = draftID

	var status string
	var created, updated int64
	var resolved sql.NullInt64
	var actor, reason sql.NullString

	err := tx.QueryRowContext(ctx, `
		SELECT
			current_revision,
			status,
			timezone,
			created_at_ms,
			updated_at_ms,
			resolved_at_ms,
			resolved_by,
			resolution_reason
		FROM ai_objective_drafts
		WHERE id = ?`,
		draftID.Bytes(),
	).Scan(
		&a.Draft.CurrentRevision,
		&status,
		&a.Draft.Timezone,
		&created,
		&updated,
		&resolved,
		&actor,
		&reason,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return drafts.Aggregate{}, drafts.ErrNotFound
	}
	if err != nil {
		return drafts.Aggregate{}, err
	}

	a.Draft.Status = drafts.Status(status)
	a.Draft.CreatedAt = time.UnixMilli(created).UTC()
	a.Draft.UpdatedAt = time.UnixMilli(updated).UTC()

	if resolved.Valid {
		a.Draft.ResolvedAt = time.UnixMilli(resolved.Int64).UTC()
	}

	a.Draft.ResolvedBy = actor.String
	a.Draft.ResolutionReason = reason.String

	rows, err := tx.QueryContext(ctx, `
		SELECT
			revision,
			parent_revision,
			change_kind,
			actor,
			change_summary,
			input_json,
			input_digest,
			proposal_json,
			proposal_digest,
			created_at_ms
		FROM ai_objective_draft_revisions
		WHERE draft_id = ?
		ORDER BY revision`,
		draftID.Bytes(),
	)

	if err != nil {
		return drafts.Aggregate{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var v drafts.Revision
		v.DraftID = draftID

		var parent sql.NullInt64
		var kind string
		var summary, proposal sql.NullString
		var inputDigest, proposalDigest []byte
		var at int64

		if err := rows.Scan(
			&v.Number,
			&parent,
			&kind,
			&v.Actor,
			&summary,
			&v.InputJSON,
			&inputDigest,
			&proposal,
			&proposalDigest,
			&at,
		); err != nil {
			return drafts.Aggregate{}, err
		}

		v.Parent = parent.Int64
		v.Kind = drafts.ChangeKind(kind)
		v.Summary = summary.String

		if v.InputDigest, err = parseDigest(inputDigest); err != nil {
			return drafts.Aggregate{}, err
		}

		if proposal.Valid {
			digest, err := parseDigest(proposalDigest)
			if err != nil {
				return drafts.Aggregate{}, err
			}

			v.ProposalJSON = proposal.String
			v.ProposalDigest = &digest
		} else if proposalDigest != nil {
			return drafts.Aggregate{}, drafts.ErrInvalid
		}

		v.CreatedAt = time.UnixMilli(at).UTC()
		a.Revisions = append(a.Revisions, v)
	}

	if err := rows.Err(); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := rows.Close(); err != nil {
		return drafts.Aggregate{}, err
	}

	p := drafts.Approval{DraftID: draftID}

	var project, digest []byte
	var at int64

	err = tx.QueryRowContext(ctx, `
		SELECT
			approved_revision,
			approved_proposal_digest,
			project_id,
			approved_by,
			approved_at_ms
		FROM ai_objective_draft_approvals
		WHERE draft_id = ?`,
		draftID.Bytes(),
	).Scan(
		&p.ApprovedRevision,
		&digest,
		&project,
		&p.Actor,
		&at,
	)

	switch {
	case errors.Is(err, sql.ErrNoRows):

	case err != nil:
		return drafts.Aggregate{}, err

	default:
		if p.ProjectID, err = parseID(project); err != nil {
			return drafts.Aggregate{}, err
		}

		if p.ProposalDigest, err = parseDigest(digest); err != nil {
			return drafts.Aggregate{}, err
		}

		p.At = time.UnixMilli(at).UTC()
		a.Approval = &p
	}

	if err := a.Validate(); err != nil {
		return drafts.Aggregate{}, err
	}

	return a, nil
}

func (r *Repository) Load(
	ctx context.Context,
	draftID id.UUID,
) (drafts.Aggregate, error) {
	if err := validContext(ctx); err != nil {
		return drafts.Aggregate{}, err
	}

	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	defer tx.Rollback()

	a, err := read(ctx, tx, draftID)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	if err := tx.Commit(); err != nil {
		return drafts.Aggregate{}, err
	}

	return a, nil
}

func requireNoActiveOperation(
	ctx context.Context,
	tx *sql.Tx,
	draftID id.UUID,
) error {
	var one int

	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM ai_operations
		WHERE draft_id = ?
		  AND status IN ('reserved', 'in_progress')
		LIMIT 1`,
		draftID.Bytes(),
	).Scan(&one)

	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	return drafts.ErrOperationActive
}

func (r *Repository) AppendManual(
	ctx context.Context,
	command drafts.EditCommand,
) (drafts.Aggregate, error) {
	if err := validContext(ctx); err != nil {
		return drafts.Aggregate{}, err
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	defer tx.Rollback()

	current, err := read(ctx, tx, command.ID)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	next, err := current.AppendManual(command)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	if err := requireNoActiveOperation(ctx, tx, command.ID); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := insertRevision(
		ctx,
		tx,
		next.Revisions[len(next.Revisions)-1],
	); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := exactlyOne(tx.ExecContext(ctx, `
		UPDATE ai_objective_drafts
		SET
			current_revision = ?,
			updated_at_ms = ?
		WHERE id = ?
		  AND current_revision = ?
		  AND status = 'open'`,
		next.Draft.CurrentRevision,
		next.Draft.UpdatedAt.UnixMilli(),
		command.ID.Bytes(),
		command.ExpectedRevision,
	)); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := tx.Commit(); err != nil {
		return drafts.Aggregate{}, err
	}

	return next, nil
}

func updateResolution(
	ctx context.Context,
	tx *sql.Tx,
	next drafts.Aggregate,
) error {
	d := next.Draft

	return exactlyOne(tx.ExecContext(ctx, `
		UPDATE ai_objective_drafts
		SET
			status = ?,
			updated_at_ms = ?,
			resolved_at_ms = ?,
			resolved_by = ?,
			resolution_reason = ?
		WHERE id = ?
		  AND current_revision = ?
		  AND status = 'open'`,
		string(d.Status),
		d.UpdatedAt.UnixMilli(),
		d.ResolvedAt.UnixMilli(),
		d.ResolvedBy,
		optionalText(d.ResolutionReason),
		d.ID.Bytes(),
		d.CurrentRevision,
	))
}

func (r *Repository) Reject(
	ctx context.Context,
	command drafts.ResolveCommand,
) (drafts.Aggregate, error) {
	if err := validContext(ctx); err != nil {
		return drafts.Aggregate{}, err
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	defer tx.Rollback()

	current, err := read(ctx, tx, command.ID)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	next, err := current.Reject(command)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	if err := requireNoActiveOperation(ctx, tx, command.ID); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := updateResolution(ctx, tx, next); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := tx.Commit(); err != nil {
		return drafts.Aggregate{}, err
	}

	return next, nil
}

// Approve binds the exact proposal to canonical materialization and
// the approval record in one transaction.
func (r *Repository) Approve(
	ctx context.Context,
	command drafts.ApprovalCommand,
	materialize Materializer,
) (drafts.Aggregate, error) {
	if err := validContext(ctx); err != nil {
		return drafts.Aggregate{}, err
	}

	if materialize == nil {
		return drafts.Aggregate{}, drafts.ErrInvalid
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return drafts.Aggregate{}, err
	}
	defer tx.Rollback()

	current, err := read(ctx, tx, command.ID)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	revision, err := current.CheckApproval(command)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	if err := requireNoActiveOperation(ctx, tx, command.ID); err != nil {
		return drafts.Aggregate{}, err
	}

	projectID, err := materialize(ctx, tx, revision)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	next, err := current.Approve(command, projectID)
	if err != nil {
		return drafts.Aggregate{}, err
	}

	var exists int

	err = tx.QueryRowContext(ctx, `
		SELECT 1
		FROM projects
		WHERE id = ?
		  AND deleted_at_ms IS NULL`,
		projectID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return drafts.Aggregate{}, drafts.ErrProjectUnavailable
	}

	if err != nil {
		return drafts.Aggregate{}, err
	}

	p := next.Approval

	if err := exactlyOne(tx.ExecContext(ctx, `
		INSERT INTO ai_objective_draft_approvals (
			draft_id,
			approved_revision,
			approved_proposal_digest,
			project_id,
			approved_by,
			approved_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?)`,
		p.DraftID.Bytes(),
		p.ApprovedRevision,
		p.ProposalDigest[:],
		p.ProjectID.Bytes(),
		p.Actor,
		p.At.UnixMilli(),
	)); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := updateResolution(ctx, tx, next); err != nil {
		return drafts.Aggregate{}, err
	}

	if err := tx.Commit(); err != nil {
		return drafts.Aggregate{}, err
	}

	return next, nil
}
