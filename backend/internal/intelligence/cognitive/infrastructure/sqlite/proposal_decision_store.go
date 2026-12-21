package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func (r *Repository) LoadDecision(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
) (cognitive.DecisionReceipt, error) {
	if err := validateContext(ctx); err != nil {
		return cognitive.DecisionReceipt{}, err
	}
	if taskID.IsZero() || digest == ([32]byte{}) {
		return cognitive.DecisionReceipt{}, cognitive.ErrInvalidDecision
	}

	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return cognitive.DecisionReceipt{}, fmt.Errorf("begin cognitive decision read: %w", err)
	}
	defer tx.Rollback()

	receipt, err := loadDecisionByDigest(ctx, tx, taskID, digest)
	if err != nil {
		return cognitive.DecisionReceipt{}, err
	}
	if err := ctx.Err(); err != nil {
		return cognitive.DecisionReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return cognitive.DecisionReceipt{}, fmt.Errorf("finish cognitive decision read: %w", err)
	}

	return receipt, nil
}

func (r *Repository) ListDecisions(
	ctx context.Context,
	taskID id.UUID,
) ([]cognitive.DecisionReceipt, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, cognitive.ErrInvalidDecision
	}

	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin cognitive decision list: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(
		ctx,
		`
		SELECT
			proposal_digest,
			action,
			actor,
			reason,
			decided_at_ms,
			history_sequence,
			receipt_format,
			receipt_json
		FROM cognitive_proposal_decisions
		WHERE task_id = ?
		ORDER BY decided_at_ms, proposal_digest
		`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query cognitive decision history: %w", err)
	}

	result := make([]cognitive.DecisionReceipt, 0)
	for rows.Next() {
		var digestBytes []byte
		var action string
		var actor string
		var reason string
		var decidedAt int64
		var historySequence int64
		var format int
		var raw string

		if err := rows.Scan(
			&digestBytes,
			&action,
			&actor,
			&reason,
			&decidedAt,
			&historySequence,
			&format,
			&raw,
		); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan cognitive decision history: %w", err)
		}

		digest, err := digestFromBytes(digestBytes)
		if err != nil {
			_ = rows.Close()
			return nil, err
		}
		receipt, err := decodeDecisionReceipt(
			taskID,
			digest,
			action,
			actor,
			reason,
			decidedAt,
			historySequence,
			format,
			raw,
		)
		if err != nil {
			_ = rows.Close()
			return nil, err
		}
		result = append(result, receipt)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("iterate cognitive decision history: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close cognitive decision history: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("finish cognitive decision list: %w", err)
	}

	return result, nil
}

func sameDecisionCommand(
	receipt cognitive.DecisionReceipt,
	command cognitive.DecisionCommand,
) bool {
	return receipt.ProposalDigest == command.ExpectedDigest &&
		receipt.Action == command.Action &&
		receipt.Actor == command.Actor &&
		receipt.Reason == command.Reason &&
		receipt.At.Equal(command.At)
}

func loadDecisionByDigest(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
	digest [32]byte,
) (cognitive.DecisionReceipt, error) {
	var action string
	var actor string
	var reason string
	var decidedAt int64
	var historySequence int64
	var format int
	var raw string

	err := tx.QueryRowContext(
		ctx,
		`
		SELECT
			action,
			actor,
			reason,
			decided_at_ms,
			history_sequence,
			receipt_format,
			receipt_json
		FROM cognitive_proposal_decisions
		WHERE task_id = ? AND proposal_digest = ?
		`,
		taskID.Bytes(),
		digest[:],
	).Scan(
		&action,
		&actor,
		&reason,
		&decidedAt,
		&historySequence,
		&format,
		&raw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return cognitive.DecisionReceipt{}, cognitive.ErrDecisionNotFound
	}
	if err != nil {
		return cognitive.DecisionReceipt{}, fmt.Errorf("read cognitive decision receipt: %w", err)
	}

	return decodeDecisionReceipt(
		taskID,
		digest,
		action,
		actor,
		reason,
		decidedAt,
		historySequence,
		format,
		raw,
	)
}

func decodeDecisionReceipt(
	taskID id.UUID,
	digest [32]byte,
	action string,
	actor string,
	reason string,
	decidedAt int64,
	historySequence int64,
	format int,
	raw string,
) (cognitive.DecisionReceipt, error) {
	if format != cognitive.DecisionReceiptFormat {
		return cognitive.DecisionReceipt{}, cognitive.ErrProposalCorrupt
	}

	receipt, err := cognitive.RestoreDecisionReceipt(raw)
	if err != nil {
		return cognitive.DecisionReceipt{}, fmt.Errorf("%w: %v", cognitive.ErrProposalCorrupt, err)
	}

	if receipt.ProposalDigest != digest ||
		receipt.Source.Root.Source.TaskID != taskID ||
		string(receipt.Action) != action ||
		receipt.Actor != actor ||
		receipt.Reason != reason ||
		receipt.At.UnixMilli() != decidedAt ||
		receipt.HistorySequence != historySequence {
		return cognitive.DecisionReceipt{}, cognitive.ErrProposalCorrupt
	}

	return receipt, nil
}

func digestFromBytes(raw []byte) ([32]byte, error) {
	var digest [32]byte
	if len(raw) != len(digest) {
		return digest, cognitive.ErrProposalCorrupt
	}
	copy(digest[:], raw)
	return digest, nil
}
