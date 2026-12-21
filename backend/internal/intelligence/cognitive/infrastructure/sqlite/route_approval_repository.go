package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var _ cognitive.RouteApprovalRepository = (*Repository)(nil)

type routeLedger struct {
	root    objective.JournalState
	history cognitive.History
	state   cognitive.RouteApprovalState
	live    bool
}

func routeCorrupt(err error) error {
	return fmt.Errorf("%w: %v", cognitive.ErrRouteLedgerCorrupt, err)
}

// readRouteLedger replays the current journals and validates each stored
// proposal/receipt against its historical source. It shares the caller's tx.
func readRouteLedger(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
) (routeLedger, error) {
	var l routeLedger

	err := tx.QueryRowContext(
		ctx,
		`
		SELECT EXISTS(
			SELECT 1 FROM tasks
			WHERE id = ? AND deleted_at_ms IS NULL
		)
		`,
		taskID.Bytes(),
	).Scan(&l.live)
	if err != nil {
		return l, err
	}

	roots, entries, err := readStreams(ctx, tx, taskID)
	if err != nil {
		return l, err
	}

	l.root, l.history, err = cognitive.RestoreHistory(
		taskID, roots, entries,
	)
	if err != nil {
		return l, err
	}

	rows, err := tx.QueryContext(
		ctx,
		`
		SELECT
			p.proposal_digest,
			p.objective_sequence,
			p.history_sequence,
			p.base_approval_sequence,
			p.proposal_format,
			p.proposal_json,
			p.created_at_ms,
			d.action,
			d.approval_sequence,
			d.decided_at_ms,
			d.receipt_format,
			d.receipt_json
		FROM cognitive_route_proposals p
		LEFT JOIN cognitive_route_decisions d
		  ON d.task_id = p.task_id
		 AND d.proposal_digest = p.proposal_digest
		WHERE p.task_id = ?
		ORDER BY p.created_at_ms, p.proposal_digest
		`,
		taskID.Bytes(),
	)
	if err != nil {
		return l, err
	}
	defer rows.Close()

	l.state.Records = make([]cognitive.RouteRecord, 0)
	approvals := make(map[int64]bool)

	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return l, err
		}

		var digest []byte
		var rootSeq, historySeq, base, format, created int64
		var raw string
		var action, receiptJSON sql.NullString
		var approval, decided, receiptFormat sql.NullInt64

		err := rows.Scan(
			&digest,
			&rootSeq,
			&historySeq,
			&base,
			&format,
			&raw,
			&created,
			&action,
			&approval,
			&decided,
			&receiptFormat,
			&receiptJSON,
		)
		if err != nil {
			return l, err
		}

		p, err := cognitive.RestoreRouteProposal(raw)
		if err != nil {
			return l, routeCorrupt(err)
		}

		d, err := p.Document()
		if err != nil {
			return l, routeCorrupt(err)
		}

		hash := p.Digest()

		if len(digest) != 32 ||
			string(digest) != string(hash[:]) ||
			d.Selection.Source.Root.Source.TaskID != taskID ||
			d.Selection.Source.Root.Sequence != rootSeq ||
			d.Selection.Source.HistorySequence != historySeq ||
			d.BaseApprovalSequence != base ||
			int64(d.Format) != format ||
			d.CreatedAt.UnixMilli() != created ||
			rootSeq < 1 ||
			rootSeq > int64(len(roots)) ||
			historySeq < 1 ||
			historySeq > int64(len(entries)) {
			return l, cognitive.ErrRouteLedgerCorrupt
		}

		// Verify historical integrity independently of current freshness.
		oldRoot, oldHistory, err := cognitive.RestoreHistory(
			taskID,
			roots[:int(rootSeq)],
			entries[:int(historySeq)],
		)
		if err != nil {
			return l, routeCorrupt(err)
		}

		if _, err = p.Route(oldRoot, oldHistory); err != nil {
			return l, routeCorrupt(err)
		}

		rec := cognitive.RouteRecord{
			Proposal: p,
		}

		if action.Valid {
			if !decided.Valid ||
				!receiptFormat.Valid ||
				!receiptJSON.Valid ||
				receiptFormat.Int64 != cognitive.RouteApprovalFormat ||
				len(receiptJSON.String) == 0 ||
				len(receiptJSON.String) > cognitive.MaxRouteReceiptBytes {
				return l, cognitive.ErrRouteLedgerCorrupt
			}

			var receipt cognitive.RouteDecisionReceipt

			if err := json.Unmarshal(
				[]byte(receiptJSON.String),
				&receipt,
			); err != nil {
				return l, routeCorrupt(err)
			}

			expected, err := cognitive.ResolveRouteDecision(
				oldRoot,
				oldHistory,
				p,
				base,
				cognitive.DecisionCommand{
					ExpectedDigest: hash,
					Action:         receipt.Action,
					Actor:          receipt.Actor,
					Reason:         receipt.Reason,
					At:             receipt.At,
				},
			)
			if err != nil {
				return l, routeCorrupt(err)
			}

			canonical, err := json.Marshal(expected)
			if err != nil {
				return l, err
			}

			if string(canonical) != receiptJSON.String ||
				string(expected.Action) != action.String ||
				expected.At.UnixMilli() != decided.Int64 {
				return l, cognitive.ErrRouteLedgerCorrupt
			}

			if expected.Action == cognitive.ApproveProposal {
				seq := expected.ApprovalSequence

				if !approval.Valid ||
					approval.Int64 != seq ||
					approvals[seq] {
					return l, cognitive.ErrRouteLedgerCorrupt
				}

				approvals[seq] = true

				if seq > l.state.LatestSequence {
					l.state.LatestSequence = seq
				}
			} else if approval.Valid {
				return l, cognitive.ErrRouteLedgerCorrupt
			}

			rec.Receipt = &expected
		} else if approval.Valid ||
			decided.Valid ||
			receiptFormat.Valid ||
			receiptJSON.Valid {
			return l, cognitive.ErrRouteLedgerCorrupt
		}

		// Current freshness is distinct from historical integrity.
		if _, err = p.Route(l.root, l.history); err != nil {
			if !errors.Is(err, cognitive.ErrStaleRoute) {
				return l, routeCorrupt(err)
			}

			rec.Stale = true
		}

		rec.Stale = rec.Stale || !l.live

		l.state.Records = append(l.state.Records, rec)
	}

	if err := rows.Err(); err != nil {
		return l, err
	}

	if err := rows.Close(); err != nil {
		return l, err
	}

	// Positive, unique approval sequences must be consecutive.
	if int64(len(approvals)) != l.state.LatestSequence {
		return l, cognitive.ErrRouteLedgerCorrupt
	}

	for i := range l.state.Records {
		rec := &l.state.Records[i]

		d, err := rec.Proposal.Document()
		if err != nil {
			return l, routeCorrupt(err)
		}

		if d.BaseApprovalSequence > l.state.LatestSequence {
			return l, cognitive.ErrRouteLedgerCorrupt
		}

		if rec.Receipt == nil {
			rec.Stale = rec.Stale ||
				d.BaseApprovalSequence != l.state.LatestSequence
		}

		if rec.Receipt != nil &&
			rec.Receipt.Action == cognitive.ApproveProposal {
			rec.Superseded =
				rec.Receipt.ApprovalSequence != l.state.LatestSequence
		}
	}

	return l, ctx.Err()
}

func (l routeLedger) find(
	digest [32]byte,
) (cognitive.RouteRecord, bool) {
	for _, rec := range l.state.Records {
		if rec.Proposal.Digest() == digest {
			return rec, true
		}
	}

	return cognitive.RouteRecord{}, false
}

func routeContext(ctx context.Context, taskID id.UUID) error {
	if err := validateContext(ctx); err != nil {
		return err
	}

	if taskID.IsZero() {
		return cognitive.ErrInvalidRouteProposal
	}

	return nil
}

func (r *Repository) SaveRouteProposal(
	ctx context.Context,
	taskID id.UUID,
	p cognitive.RouteProposal,
) error {
	if err := routeContext(ctx, taskID); err != nil {
		return err
	}

	d, err := p.Document()
	if err != nil {
		return err
	}

	if d.Selection.Source.Root.Source.TaskID != taskID {
		return cognitive.ErrInvalidRouteProposal
	}

	digest := p.Digest()

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	l, err := readRouteLedger(ctx, tx, taskID)
	if err != nil {
		return err
	}

	if !l.live {
		return ErrTaskUnavailable
	}

	if rec, ok := l.find(digest); ok {
		if rec.Proposal.JSON() != p.JSON() {
			return cognitive.ErrProposalDigest
		}

		if rec.Receipt != nil {
			return cognitive.ErrRouteAlreadyDecided
		}

		if err = cognitive.ValidateRouteProposal(
			l.root,
			l.history,
			p,
			l.state.LatestSequence,
		); err != nil {
			return err
		}

		return tx.Commit()
	}

	if err = cognitive.ValidateRouteProposal(
		l.root,
		l.history,
		p,
		l.state.LatestSequence,
	); err != nil {
		return err
	}

	result, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO cognitive_route_proposals (
			task_id,
			proposal_digest,
			objective_sequence,
			history_sequence,
			base_approval_sequence,
			proposal_format,
			proposal_json,
			created_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`,
		taskID.Bytes(),
		digest[:],
		d.Selection.Source.Root.Sequence,
		d.Selection.Source.HistorySequence,
		d.BaseApprovalSequence,
		d.Format,
		p.JSON(),
		d.CreatedAt.UnixMilli(),
	)
	if err != nil {
		return err
	}

	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return cognitive.ErrRouteLedgerCorrupt
	}

	return tx.Commit()
}

func (r *Repository) LoadRouteApprovals(
	ctx context.Context,
	taskID id.UUID,
) (cognitive.RouteApprovalState, error) {
	if err := routeContext(ctx, taskID); err != nil {
		return cognitive.RouteApprovalState{}, err
	}

	tx, err := r.reader.BeginTx(ctx, nil)
	if err != nil {
		return cognitive.RouteApprovalState{}, err
	}
	defer tx.Rollback()

	l, err := readRouteLedger(ctx, tx, taskID)
	if err != nil {
		return cognitive.RouteApprovalState{}, err
	}

	if err = tx.Commit(); err != nil {
		return cognitive.RouteApprovalState{}, err
	}

	return l.state, nil
}

func (r *Repository) DecideRouteProposal(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
	cmd cognitive.DecisionCommand,
) (cognitive.RouteDecisionResult, error) {
	var zero cognitive.RouteDecisionResult

	if err := routeContext(ctx, taskID); err != nil {
		return zero, err
	}

	if digest == ([32]byte{}) || cmd.ExpectedDigest != digest {
		return zero, cognitive.ErrProposalDigest
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()

	l, err := readRouteLedger(ctx, tx, taskID)
	if err != nil {
		return zero, err
	}

	if !l.live {
		return zero, ErrTaskUnavailable
	}

	rec, ok := l.find(digest)
	if !ok {
		return zero, cognitive.ErrRouteProposalNotFound
	}

	// Identical retries return the committed receipt.
	// A changed decision can never overwrite it.
	if rec.Receipt != nil {
		old := *rec.Receipt

		if old.Action != cmd.Action ||
			old.Actor != cmd.Actor ||
			old.Reason != cmd.Reason ||
			!old.At.Equal(cmd.At) {
			return zero, cognitive.ErrRouteAlreadyDecided
		}

		if err = tx.Commit(); err != nil {
			return zero, err
		}

		return cognitive.RouteDecisionResult{
			Receipt:        old,
			AlreadyDecided: true,
		}, nil
	}

	receipt, err := cognitive.ResolveRouteDecision(
		l.root,
		l.history,
		rec.Proposal,
		l.state.LatestSequence,
		cmd,
	)
	if err != nil {
		return zero, err
	}

	raw, err := json.Marshal(receipt)
	if err != nil {
		return zero, err
	}

	// Rejections have NULL approval_sequence in SQLite.
	var seq any

	if receipt.Action == cognitive.ApproveProposal {
		seq = receipt.ApprovalSequence
	}

	result, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO cognitive_route_decisions (
			task_id,
			proposal_digest,
			action,
			approval_sequence,
			decided_at_ms,
			receipt_format,
			receipt_json
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		`,
		taskID.Bytes(),
		digest[:],
		string(receipt.Action),
		seq,
		receipt.At.UnixMilli(),
		receipt.Format,
		string(raw),
	)
	if err != nil {
		return zero, err
	}

	if n, err := result.RowsAffected(); err != nil {
		return zero, err
	} else if n != 1 {
		return zero, cognitive.ErrRouteLedgerCorrupt
	}

	if err = tx.Commit(); err != nil {
		return zero, err
	}

	return cognitive.RouteDecisionResult{
		Receipt: receipt,
	}, nil
}
