package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrInvalidRepository = errors.New(
		"objective journal requires writer and reader pools",
	)

	ErrTaskUnavailable = errors.New(
		"objective journal task does not exist or is deleted",
	)
)

// Repository persists the append-only objective journal.
//
// Writer must be the platform's single-connection writer pool,
// configured with BEGIN IMMEDIATE.
//
// Reader must be the platform's query-only reader pool.
//
// The repository does not own or close either pool.
type Repository struct {
	writer *sql.DB
	reader *sql.DB
}

var _ objective.JournalRepository = (*Repository)(nil)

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

// queryer is shared by the read pool and write transactions.
//
// Append deliberately uses the transaction rather than the
// reader pool so validation and insertion observe one
// consistent database state.
type queryer interface {
	QueryContext(
		ctx context.Context,
		query string,
		args ...any,
	) (*sql.Rows, error)
}

func validateContext(
	ctx context.Context,
) error {
	if ctx == nil {
		return objective.ErrInvalidJournal
	}

	return ctx.Err()
}

// Load returns the complete validated journal in sequence order.
//
// Historical records remain readable after Task soft deletion.
// New records cannot be appended to a deleted Task.
//
// The single ordered SELECT observes one SQLite read snapshot.
// No partial history is returned when validation fails.
func (r *Repository) Load(
	ctx context.Context,
	taskID id.UUID,
) ([]objective.JournalEntry, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if taskID.IsZero() {
		return nil, objective.ErrInvalidJournal
	}

	entries, _, err := readJournal(
		ctx,
		r.reader,
		taskID,
	)
	if err != nil {
		return nil, err
	}

	if len(entries) == 0 {
		return nil, objective.ErrJournalNotFound
	}

	return entries, nil
}

// Append validates and stores one journal record atomically.
//
// The expected sequence refers to the complete objective
// journal, not the canonical Task revision or the current
// clarification session revision.
//
// No existing journal record is updated or deleted.
func (r *Repository) Append(
	ctx context.Context,
	expected int64,
	entry objective.JournalEntry,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}

	if expected < 0 ||
		entry.TaskID.IsZero() ||
		entry.Sequence < 1 ||
		entry.Format != objective.JournalFormat ||
		len(entry.EntryJSON) == 0 ||
		len(entry.EntryJSON) > objective.MaxJournalEntryBytes {

		return objective.ErrInvalidJournal
	}

	tx, err := r.writer.BeginTx(
		ctx,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"begin objective journal transaction: %w",
			err,
		)
	}

	defer tx.Rollback()

	if err := requireLiveTask(
		ctx,
		tx,
		entry.TaskID,
	); err != nil {
		return err
	}

	_, current, err := readJournal(
		ctx,
		tx,
		entry.TaskID,
	)
	if err != nil {
		return err
	}

	if current.Sequence() != expected {
		return objective.ErrStaleRevision
	}

	// Validate the new record by replaying it against the exact
	// persisted state. This checks sequence, format, transition,
	// source revision, canonical encoding and result digest.
	next, err := current.Apply(entry)
	if err != nil {
		return err
	}

	if next.Sequence() != entry.Sequence {
		return objective.ErrInvalidJournal
	}

	result, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO objective_journal_entries (
			task_id,
			sequence,
			entry_format,
			entry_json
		)
		VALUES (?, ?, ?, ?)
		`,
		entry.TaskID.Bytes(),
		entry.Sequence,
		entry.Format,
		entry.EntryJSON,
	)
	if err != nil {
		return fmt.Errorf(
			"append objective journal record: %w",
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"verify objective journal insertion: %w",
			err,
		)
	}

	if affected != 1 {
		return fmt.Errorf(
			"%w: unexpected insertion count %d",
			objective.ErrInvalidJournal,
			affected,
		)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit objective journal transaction: %w",
			err,
		)
	}

	return nil
}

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
		WHERE id = ?
		  AND deleted_at_ms IS NULL
		`,
		taskID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrTaskUnavailable
	}

	if err != nil {
		return fmt.Errorf(
			"verify objective journal Task: %w",
			err,
		)
	}

	return nil
}

// readJournal reconstructs state while loading records.
//
// Records are replayed in database sequence order.
// Missing records, invalid transitions and corrupted payloads
// cause the entire read to fail.
//
// An empty stream returns a valid uninitialized journal state.
// The public Load method translates that case to not found.
func readJournal(
	ctx context.Context,
	q queryer,
	taskID id.UUID,
) (
	[]objective.JournalEntry,
	objective.JournalState,
	error,
) {
	state, err := objective.NewJournal(taskID)
	if err != nil {
		return nil, objective.JournalState{}, err
	}

	rows, err := q.QueryContext(
		ctx,
		`
		SELECT
			sequence,
			entry_format,
			entry_json
		FROM objective_journal_entries
		WHERE task_id = ?
		ORDER BY sequence ASC
		`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil,
			objective.JournalState{},
			fmt.Errorf(
				"load objective journal: %w",
				err,
			)
	}

	defer rows.Close()

	var entries []objective.JournalEntry

	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return nil, objective.JournalState{}, err
		}

		entry := objective.JournalEntry{
			TaskID: taskID,
		}

		if err := rows.Scan(
			&entry.Sequence,
			&entry.Format,
			&entry.EntryJSON,
		); err != nil {

			return nil,
				objective.JournalState{},
				fmt.Errorf(
					"read objective journal record: %w",
					err,
				)
		}

		next, err := state.Apply(entry)
		if err != nil {
			return nil,
				objective.JournalState{},
				fmt.Errorf(
					"validate objective journal sequence %d: %w",
					entry.Sequence,
					err,
				)
		}

		entries = append(
			entries,
			entry,
		)

		state = next
	}

	if err := rows.Err(); err != nil {
		return nil,
			objective.JournalState{},
			fmt.Errorf(
				"iterate objective journal records: %w",
				err,
			)
	}

	if err := ctx.Err(); err != nil {
		return nil, objective.JournalState{}, err
	}

	return entries, state, nil
}
