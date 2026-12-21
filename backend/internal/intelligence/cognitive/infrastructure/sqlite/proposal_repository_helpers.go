package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func requireLiveTask(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
) error {
	var exists int
	err := tx.QueryRowContext(
		ctx,
		`
		SELECT 1
		FROM tasks
		WHERE id = ? AND deleted_at_ms IS NULL
		`,
		taskID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrTaskUnavailable
	}
	if err != nil {
		return fmt.Errorf("verify cognitive proposal Task: %w", err)
	}
	return nil
}

func restoreCurrentState(
	taskID id.UUID,
	roots []objective.JournalEntry,
	entries []cognitive.HistoryEntry,
) (objective.JournalState, cognitive.History, error) {
	if len(entries) == 0 {
		root, err := objective.RestoreJournal(taskID, roots)
		if err != nil {
			return objective.JournalState{}, cognitive.History{}, err
		}
		history, err := cognitive.NewHistory(taskID)
		if err != nil {
			return objective.JournalState{}, cognitive.History{}, err
		}
		return root, history, nil
	}

	return cognitive.RestoreHistory(taskID, roots, entries)
}

func insertHistoryEntry(
	ctx context.Context,
	tx *sql.Tx,
	entry cognitive.HistoryEntry,
) error {
	result, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO cognitive_history_entries (
			task_id,
			sequence,
			objective_sequence,
			entry_format,
			entry_json
		)
		VALUES (?, ?, ?, ?, ?)
		`,
		entry.TaskID.Bytes(),
		entry.Sequence,
		entry.ObjectiveSequence,
		entry.Format,
		entry.EntryJSON,
	)
	if err != nil {
		return fmt.Errorf("append approved cognitive history: %w", err)
	}
	if affected, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("verify approved cognitive history: %w", err)
	} else if affected != 1 {
		return cognitive.ErrInvalidHistory
	}
	return nil
}

func markProposalStale(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
	digest [32]byte,
	resolvedAt int64,
) error {
	result, err := tx.ExecContext(
		ctx,
		`
		UPDATE cognitive_proposals
		SET status = 'stale', resolved_at_ms = ?
		WHERE task_id = ?
		  AND proposal_digest = ?
		  AND status = 'pending'
		`,
		resolvedAt,
		taskID.Bytes(),
		digest[:],
	)
	if err != nil {
		return fmt.Errorf("mark cognitive proposal stale: %w", err)
	}
	if affected, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("verify stale cognitive proposal: %w", err)
	} else if affected != 1 {
		return cognitive.ErrProposalCorrupt
	}
	return nil
}

func isStaleDecision(err error) bool {
	return errors.Is(err, cognitive.ErrStaleProposal) ||
		errors.Is(err, cognitive.ErrStaleNetwork) ||
		errors.Is(err, cognitive.ErrStaleScope) ||
		errors.Is(err, objective.ErrIncompleteObjective) ||
		errors.Is(err, objective.ErrStaleRevision)
}
