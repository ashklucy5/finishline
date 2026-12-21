package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	proposalStatusPending  = "pending"
	proposalStatusApproved = "approved"
	proposalStatusRejected = "rejected"
	proposalStatusStale    = "stale"
)

var _ cognitive.ProposalRepository = (*Repository)(nil)

type proposalRow struct {
	digest    []byte
	format    int
	raw       string
	status    string
	createdAt int64
}

func (row proposalRow) decode(
	taskID id.UUID,
) (cognitive.Proposal, error) {
	digest, err := digestFromBytes(row.digest)
	if err != nil {
		return cognitive.Proposal{}, err
	}

	p, err := cognitive.RestoreProposal(row.raw)
	if err != nil {
		return cognitive.Proposal{}, fmt.Errorf(
			"%w: %v",
			cognitive.ErrProposalCorrupt,
			err,
		)
	}

	d, err := p.Document()
	if err != nil {
		return cognitive.Proposal{}, err
	}

	if p.Digest() != digest ||
		d.Format != row.format ||
		d.CreatedAt.UnixMilli() != row.createdAt ||
		d.Source.Root.Source.TaskID != taskID {
		return cognitive.Proposal{}, cognitive.ErrProposalCorrupt
	}

	switch row.status {
	case proposalStatusPending,
		proposalStatusApproved,
		proposalStatusRejected,
		proposalStatusStale:

	default:
		return cognitive.Proposal{}, cognitive.ErrProposalCorrupt
	}

	return p, nil
}

func readProposalRow(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
	digest [32]byte,
) (proposalRow, error) {
	row := proposalRow{
		digest: digest[:],
	}

	err := tx.QueryRowContext(
		ctx,
		`
		SELECT
			proposal_format,
			proposal_json,
			status,
			created_at_ms
		FROM cognitive_proposals
		WHERE task_id = ?
		  AND proposal_digest = ?
		`,
		taskID.Bytes(),
		digest[:],
	).Scan(
		&row.format,
		&row.raw,
		&row.status,
		&row.createdAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return proposalRow{}, cognitive.ErrProposalNotFound
	}

	if err != nil {
		return proposalRow{}, fmt.Errorf(
			"read cognitive proposal: %w",
			err,
		)
	}

	return row, nil
}

func requireOne(result sql.Result) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n != 1 {
		return cognitive.ErrProposalCorrupt
	}

	return nil
}

func staleProposal(err error) bool {
	return isStaleDecision(err) ||
		errors.Is(err, cognitive.ErrStaleResource)
}

// SaveProposal validates all source journals and any
// canonical resource before creating a pending proposal.
//
// Repeating an identical, current pending save is safe.
func (r *Repository) SaveProposal(
	ctx context.Context,
	taskID id.UUID,
	p cognitive.Proposal,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}

	if taskID.IsZero() {
		return cognitive.ErrInvalidProposal
	}

	d, err := p.Document()
	if err != nil {
		return err
	}

	if d.Source.Root.Source.TaskID != taskID {
		return cognitive.ErrInvalidProposal
	}

	digest := p.Digest()

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err = requireLiveTask(ctx, tx, taskID); err != nil {
		return err
	}

	row, err := readProposalRow(ctx, tx, taskID, digest)
	existing := err == nil

	switch {
	case existing:
		old, err := row.decode(taskID)
		if err != nil {
			return err
		}

		if old.JSON() != p.JSON() {
			return cognitive.ErrProposalDigest
		}

		switch row.status {
		case proposalStatusPending:
			// Revalidate before accepting the repeated save.

		case proposalStatusStale:
			return cognitive.ErrStaleProposal

		default:
			return cognitive.ErrProposalAlreadyDecided
		}

	case errors.Is(err, cognitive.ErrProposalNotFound):
		// Continue with validation and insertion.

	default:
		return err
	}

	roots, entries, err := readStreams(ctx, tx, taskID)
	if err != nil {
		return err
	}

	root, h, err := restoreCurrentState(
		taskID, roots, entries,
	)
	if err != nil {
		return err
	}

	if err = validateProposalTx(
		ctx, tx, root, h, p,
	); err != nil {
		return err
	}

	if !existing {
		result, err := tx.ExecContext(
			ctx,
			`
			INSERT INTO cognitive_proposals (
				task_id,
				proposal_digest,
				proposal_format,
				proposal_json,
				status,
				created_at_ms,
				resolved_at_ms
			)
			VALUES (?, ?, ?, ?, 'pending', ?, NULL)
			`,
			taskID.Bytes(),
			digest[:],
			d.Format,
			p.JSON(),
			d.CreatedAt.UnixMilli(),
		)
		if err != nil {
			return fmt.Errorf(
				"insert cognitive proposal: %w",
				err,
			)
		}

		if err = requireOne(result); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ListPendingProposals uses a consistent read snapshot
// covering proposals, both journals and resource metadata.
func (r *Repository) ListPendingProposals(
	ctx context.Context,
	taskID id.UUID,
) ([]cognitive.PendingProposal, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if taskID.IsZero() {
		return nil, cognitive.ErrInvalidProposal
	}

	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err = requireLiveTask(ctx, tx, taskID); err != nil {
		return nil, err
	}

	rows, err := tx.QueryContext(
		ctx,
		`
		SELECT
			proposal_digest,
			proposal_format,
			proposal_json,
			status,
			created_at_ms
		FROM cognitive_proposals
		WHERE task_id = ?
		  AND status = 'pending'
		ORDER BY created_at_ms, proposal_digest
		`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stored := make([]cognitive.Proposal, 0)

	for rows.Next() {
		var row proposalRow

		if err = rows.Scan(
			&row.digest,
			&row.format,
			&row.raw,
			&row.status,
			&row.createdAt,
		); err != nil {
			return nil, err
		}

		p, err := row.decode(taskID)
		if err != nil {
			return nil, err
		}

		stored = append(stored, p)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if err = rows.Close(); err != nil {
		return nil, err
	}

	result := make(
		[]cognitive.PendingProposal,
		0,
		len(stored),
	)

	if len(stored) > 0 {
		roots, entries, err := readStreams(
			ctx, tx, taskID,
		)
		if err != nil {
			return nil, err
		}

		root, h, err := restoreCurrentState(
			taskID, roots, entries,
		)
		if err != nil {
			return nil, err
		}

		for _, p := range stored {
			err := validateProposalTx(
				ctx, tx, root, h, p,
			)

			stale := staleProposal(err)

			if err != nil && !stale {
				return nil, err
			}

			result = append(
				result,
				cognitive.PendingProposal{
					Proposal: p,
					Stale:    stale,
				},
			)
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}

// LoadProposal returns the historical proposal without
// requiring its source or resource to remain current.
func (r *Repository) LoadProposal(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
) (cognitive.Proposal, error) {
	if err := validateContext(ctx); err != nil {
		return cognitive.Proposal{}, err
	}

	if taskID.IsZero() ||
		digest == ([32]byte{}) {
		return cognitive.Proposal{}, cognitive.ErrInvalidProposal
	}

	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return cognitive.Proposal{}, err
	}
	defer tx.Rollback()

	row, err := readProposalRow(
		ctx, tx, taskID, digest,
	)
	if err != nil {
		return cognitive.Proposal{}, err
	}

	p, err := row.decode(taskID)
	if err != nil {
		return cognitive.Proposal{}, err
	}

	if err = tx.Commit(); err != nil {
		return cognitive.Proposal{}, err
	}

	return p, nil
}

// DecideProposal commits human decisions atomically.
// Binding proposals additionally verify canonical resource
// metadata inside this same writer transaction.
func (r *Repository) DecideProposal(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
	cmd cognitive.DecisionCommand,
) (cognitive.DecisionResult, error) {
	if err := validateContext(ctx); err != nil {
		return cognitive.DecisionResult{}, err
	}

	if taskID.IsZero() ||
		digest == ([32]byte{}) {
		return cognitive.DecisionResult{}, cognitive.ErrInvalidDecision
	}

	if cmd.ExpectedDigest != digest {
		return cognitive.DecisionResult{}, cognitive.ErrProposalDigest
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return cognitive.DecisionResult{}, err
	}
	defer tx.Rollback()

	if err = requireLiveTask(ctx, tx, taskID); err != nil {
		return cognitive.DecisionResult{}, err
	}

	row, err := readProposalRow(
		ctx, tx, taskID, digest,
	)
	if err != nil {
		return cognitive.DecisionResult{}, err
	}

	p, err := row.decode(taskID)
	if err != nil {
		return cognitive.DecisionResult{}, err
	}

	d, err := p.Document()
	if err != nil {
		return cognitive.DecisionResult{}, err
	}

	switch row.status {
	case proposalStatusApproved, proposalStatusRejected:
		receipt, err := loadDecisionByDigest(
			ctx, tx, taskID, digest,
		)

		if errors.Is(err, cognitive.ErrDecisionNotFound) {
			return cognitive.DecisionResult{}, cognitive.ErrProposalCorrupt
		}

		if err != nil {
			return cognitive.DecisionResult{}, err
		}

		if receipt.Source != d.Source ||
			(row.status == proposalStatusApproved &&
				receipt.Action != cognitive.ApproveProposal) ||
			(row.status == proposalStatusRejected &&
				receipt.Action != cognitive.RejectProposal) {
			return cognitive.DecisionResult{}, cognitive.ErrProposalCorrupt
		}

		if !sameDecisionCommand(receipt, cmd) {
			return cognitive.DecisionResult{}, cognitive.ErrProposalAlreadyDecided
		}

		if err = tx.Commit(); err != nil {
			return cognitive.DecisionResult{}, err
		}

		return cognitive.DecisionResult{
			Receipt:        receipt,
			AlreadyDecided: true,
		}, nil

	case proposalStatusStale:
		return cognitive.DecisionResult{}, cognitive.ErrStaleProposal

	case proposalStatusPending:
		// Continue with transactional validation.

	default:
		return cognitive.DecisionResult{}, cognitive.ErrProposalCorrupt
	}

	roots, entries, err := readStreams(ctx, tx, taskID)
	if err != nil {
		return cognitive.DecisionResult{}, err
	}

	root, h, err := restoreCurrentState(
		taskID, roots, entries,
	)
	if err != nil {
		return cognitive.DecisionResult{}, err
	}

	resolution, err := resolveProposalTx(
		ctx, tx, root, h, p, cmd,
	)
	if err != nil {
		if !staleProposal(err) {
			return cognitive.DecisionResult{}, err
		}

		if e := markProposalStale(
			ctx,
			tx,
			taskID,
			digest,
			cmd.At.UnixMilli(),
		); e != nil {
			return cognitive.DecisionResult{}, e
		}

		if e := tx.Commit(); e != nil {
			return cognitive.DecisionResult{}, e
		}

		return cognitive.DecisionResult{}, cognitive.ErrStaleProposal
	}

	if resolution.Entry != nil {
		if _, err = h.Apply(
			root, *resolution.Entry,
		); err != nil {
			return cognitive.DecisionResult{}, err
		}

		if err = insertHistoryEntry(
			ctx, tx, *resolution.Entry,
		); err != nil {
			return cognitive.DecisionResult{}, err
		}
	}

	receipt := resolution.Receipt

	raw, err := cognitive.MarshalDecisionReceipt(receipt)
	if err != nil {
		return cognitive.DecisionResult{}, err
	}

	result, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO cognitive_proposal_decisions (
			task_id,
			proposal_digest,
			action,
			actor,
			reason,
			decided_at_ms,
			history_sequence,
			receipt_format,
			receipt_json
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
		taskID.Bytes(),
		digest[:],
		string(receipt.Action),
		receipt.Actor,
		receipt.Reason,
		receipt.At.UnixMilli(),
		receipt.HistorySequence,
		cognitive.DecisionReceiptFormat,
		raw,
	)
	if err != nil {
		return cognitive.DecisionResult{}, fmt.Errorf(
			"insert cognitive decision receipt: %w",
			err,
		)
	}

	if err = requireOne(result); err != nil {
		return cognitive.DecisionResult{}, err
	}

	status := proposalStatusRejected

	if receipt.Action == cognitive.ApproveProposal {
		status = proposalStatusApproved
	}

	result, err = tx.ExecContext(
		ctx,
		`
		UPDATE cognitive_proposals
		SET status = ?,
		    resolved_at_ms = ?
		WHERE task_id = ?
		  AND proposal_digest = ?
		  AND status = 'pending'
		`,
		status,
		receipt.At.UnixMilli(),
		taskID.Bytes(),
		digest[:],
	)
	if err != nil {
		return cognitive.DecisionResult{}, err
	}

	if err = requireOne(result); err != nil {
		return cognitive.DecisionResult{}, err
	}

	if err = tx.Commit(); err != nil {
		return cognitive.DecisionResult{}, err
	}

	return cognitive.DecisionResult{
		Receipt: receipt,
	}, nil
}
