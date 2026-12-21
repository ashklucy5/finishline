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

var (
	ErrInvalidRepository = errors.New(
		"cognitive history requires writer and reader pools",
	)

	ErrTaskUnavailable = errors.New(
		"cognitive history task does not exist or is deleted",
	)
)

// Repository borrows the platform BEGIN IMMEDIATE writer
// and query-only reader.
//
// It does not authorize network changes or own the pools.
type Repository struct {
	writer *sql.DB
	reader *sql.DB
}

var _ cognitive.HistoryRepository = (*Repository)(nil)

func NewRepository(
	writer *sql.DB,
	reader *sql.DB,
) (*Repository, error) {
	if writer == nil || reader == nil {
		return nil, ErrInvalidRepository
	}

	return &Repository{
		writer: writer,
		reader: reader,
	}, nil
}

func validateContext(
	ctx context.Context,
) error {
	if ctx == nil {
		return cognitive.ErrInvalidHistory
	}

	return ctx.Err()
}

// Load uses one deferred read transaction so both streams
// share a WAL snapshot.
//
// Historical records remain readable after Task soft deletion.
func (r *Repository) Load(
	ctx context.Context,
	taskID id.UUID,
) (
	[]objective.JournalEntry,
	[]cognitive.HistoryEntry,
	error,
) {
	if err := validateContext(ctx); err != nil {
		return nil, nil, err
	}

	if taskID.IsZero() {
		return nil, nil, cognitive.ErrInvalidHistory
	}

	tx, err := r.reader.BeginTx(
		ctx,
		nil,
	)

	if err != nil {
		return nil, nil, fmt.Errorf(
			"begin cognitive read: %w",
			err,
		)
	}

	defer tx.Rollback()

	roots, entries, err := readStreams(
		ctx,
		tx,
		taskID,
	)

	if err != nil {
		return nil, nil, err
	}

	if _, _, err = cognitive.RestoreHistory(
		taskID,
		roots,
		entries,
	); err != nil {

		return nil, nil, err
	}

	if err = ctx.Err(); err != nil {
		return nil, nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf(
			"finish cognitive read: %w",
			err,
		)
	}

	return roots, entries, nil
}

// Append checks the latest root AND cognitive sequences
// under the same write lock.
//
// It validates both histories and the candidate before
// inserting anything.
func (r *Repository) Append(
	ctx context.Context,
	expected int64,
	entry cognitive.HistoryEntry,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}

	if expected < 0 ||
		entry.TaskID.IsZero() ||
		entry.Sequence < 1 ||
		entry.ObjectiveSequence < 1 ||
		entry.Format != cognitive.HistoryFormat ||
		len(entry.EntryJSON) == 0 ||
		len(entry.EntryJSON) > cognitive.MaxHistoryEntryBytes {

		return cognitive.ErrInvalidHistory
	}

	tx, err := r.writer.BeginTx(
		ctx,
		nil,
	)

	if err != nil {
		return fmt.Errorf(
			"begin cognitive append: %w",
			err,
		)
	}

	defer tx.Rollback()

	var exists int

	err = tx.QueryRowContext(
		ctx,
		`
		SELECT 1
		FROM tasks
		WHERE id = ?
		  AND deleted_at_ms IS NULL
		`,
		entry.TaskID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrTaskUnavailable
	}

	if err != nil {
		return fmt.Errorf(
			"verify cognitive Task: %w",
			err,
		)
	}

	roots, entries, err := readStreams(
		ctx,
		tx,
		entry.TaskID,
	)

	if err != nil {
		return err
	}

	var root objective.JournalState

	var history cognitive.History

	if len(entries) == 0 {
		root, err = objective.RestoreJournal(
			entry.TaskID,
			roots,
		)

		if err != nil {
			return err
		}

		history, err = cognitive.NewHistory(
			entry.TaskID,
		)
	} else {
		root, history, err = cognitive.RestoreHistory(
			entry.TaskID,
			roots,
			entries,
		)
	}

	if err != nil {
		return err
	}

	if root.Sequence() != entry.ObjectiveSequence ||
		history.Sequence() != expected {

		return objective.ErrStaleRevision
	}

	if _, err = history.Apply(
		root,
		entry,
	); err != nil {

		return err
	}

	if err = ctx.Err(); err != nil {
		return err
	}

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
		return fmt.Errorf(
			"append cognitive record: %w",
			err,
		)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"verify cognitive insertion: %w",
			err,
		)
	}

	if affected != 1 {
		return cognitive.ErrInvalidHistory
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit cognitive append: %w",
			err,
		)
	}

	return nil
}

func readStreams(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
) (
	[]objective.JournalEntry,
	[]cognitive.HistoryEntry,
	error,
) {
	roots, err := readRoots(
		ctx,
		tx,
		taskID,
	)

	if err != nil {
		return nil, nil, err
	}

	entries, err := readHistory(
		ctx,
		tx,
		taskID,
	)

	if err != nil {
		return nil, nil, err
	}

	return roots, entries, nil
}

func readRoots(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
) ([]objective.JournalEntry, error) {
	rows, err := tx.QueryContext(
		ctx,
		`
		SELECT
			sequence,
			entry_format,
			entry_json
		FROM objective_journal_entries
		WHERE task_id = ?
		ORDER BY sequence
		`,
		taskID.Bytes(),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"read objective stream: %w",
			err,
		)
	}

	defer rows.Close()

	var entries []objective.JournalEntry

	for rows.Next() {
		if err = ctx.Err(); err != nil {
			return nil, err
		}

		e := objective.JournalEntry{
			TaskID: taskID,
		}

		if err = rows.Scan(
			&e.Sequence,
			&e.Format,
			&e.EntryJSON,
		); err != nil {

			return nil, fmt.Errorf(
				"scan objective stream: %w",
				err,
			)
		}

		entries = append(
			entries,
			e,
		)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return entries, ctx.Err()
}

func readHistory(
	ctx context.Context,
	tx *sql.Tx,
	taskID id.UUID,
) ([]cognitive.HistoryEntry, error) {
	rows, err := tx.QueryContext(
		ctx,
		`
		SELECT
			sequence,
			objective_sequence,
			entry_format,
			entry_json
		FROM cognitive_history_entries
		WHERE task_id = ?
		ORDER BY sequence
		`,
		taskID.Bytes(),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"read cognitive stream: %w",
			err,
		)
	}

	defer rows.Close()

	var entries []cognitive.HistoryEntry

	for rows.Next() {
		if err = ctx.Err(); err != nil {
			return nil, err
		}

		e := cognitive.HistoryEntry{
			TaskID: taskID,
		}

		if err = rows.Scan(
			&e.Sequence,
			&e.ObjectiveSequence,
			&e.Format,
			&e.EntryJSON,
		); err != nil {

			return nil, fmt.Errorf(
				"scan cognitive stream: %w",
				err,
			)
		}

		entries = append(
			entries,
			e,
		)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return entries, ctx.Err()
}
