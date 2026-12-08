package sqlite

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
)

// GenerateOccurrence commits three operations in one SQLite transaction:
//
//  1. Advance the recurrence series cursor.
//  2. Create the concrete occurrence Task.
//  3. Insert the unique occurrence record.
//
// If any operation fails, the transaction is rolled back.
//
// Repeating a committed occurrence key returns the original occurrence
// without creating another Task or advancing the series again.
func (r *Repository) GenerateOccurrence(
	ctx context.Context,
	series *domain.RecurrenceSeries,
	occurrence *domain.Occurrence,
	task ports.OccurrenceTask,
	taskWriter ports.TaskTransactionalWriter,
	expectedRevision int64,
) (*domain.Occurrence, bool, error) {
	if err := validateRepositoryContext(ctx); err != nil {
		return nil, false, err
	}

	if occurrence == nil {
		return nil, false, domain.ErrInvalidOccurrenceKey
	}

	if occurrence.SeriesID.IsZero() {
		return nil, false, domain.ErrInvalidSeriesID
	}

	if !validOccurrenceKey(occurrence.Key) {
		return nil, false, domain.ErrInvalidOccurrenceKey
	}

	// Idempotency lookup must precede revision validation.
	// A successful earlier generation may have advanced the revision.
	existing, err := findOccurrence(
		ctx,
		r.db,
		occurrence.SeriesID,
		occurrence.Key,
	)
	if err == nil {
		return existing, false, nil
	}

	if !errors.Is(err, ports.ErrOccurrenceNotFound) {
		return nil, false, err
	}

	if series == nil {
		return nil, false, errors.New(
			"recurrence series is required",
		)
	}

	if taskWriter == nil {
		return nil, false, errors.New(
			"transactional Task writer is required",
		)
	}

	if expectedRevision < 1 {
		return nil, false, domain.ErrInvalidSeriesRevision
	}

	if task.ID.IsZero() || task.ID != occurrence.TaskID {
		return nil, false, domain.ErrInvalidOccurrenceTaskID
	}

	if task.Title == "" ||
		task.CreatedAt.IsZero() ||
		task.UpdatedAt.IsZero() ||
		!task.CreatedAt.Equal(occurrence.GeneratedAt) ||
		!task.UpdatedAt.Equal(occurrence.GeneratedAt) {
		return nil, false, domain.ErrInvalidSeriesTimestamp
	}

	snapshot := series.Snapshot()

	if err := validateOccurrenceForSeries(
		snapshot,
		occurrence,
		expectedRevision,
	); err != nil {
		return nil, false, err
	}

	stored, created, err := r.generateOccurrenceTransaction(
		ctx,
		snapshot,
		occurrence,
		task,
		taskWriter,
		expectedRevision,
	)
	if err == nil {
		return stored, created, nil
	}

	// A competing generator may have committed this occurrence
	// after the initial lookup. Resolve the idempotency key again.
	existing, lookupErr := findOccurrence(
		ctx,
		r.db,
		occurrence.SeriesID,
		occurrence.Key,
	)
	if lookupErr == nil {
		return existing, false, nil
	}

	return nil, false, err
}

func (r *Repository) generateOccurrenceTransaction(
	ctx context.Context,
	snapshot domain.SeriesSnapshot,
	occurrence *domain.Occurrence,
	task ports.OccurrenceTask,
	taskWriter ports.TaskTransactionalWriter,
	expectedRevision int64,
) (*domain.Occurrence, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, fmt.Errorf(
			"begin atomic occurrence generation: %w",
			err,
		)
	}

	defer tx.Rollback()

	// Recheck inside the transaction. Another process may have
	// committed this occurrence between the initial lookup and BeginTx.
	existing, err := findOccurrence(
		ctx,
		tx,
		occurrence.SeriesID,
		occurrence.Key,
	)
	if err == nil {
		return existing, false, nil
	}

	if !errors.Is(err, ports.ErrOccurrenceNotFound) {
		return nil, false, err
	}

	// Step 1: advance the recurrence series using optimistic
	// concurrency control. The update remains uncommitted.
	if err := updateSeries(
		ctx,
		tx,
		snapshot,
		expectedRevision,
	); err != nil {
		return nil, false, err
	}

	// Step 2: create the actual Task using the same transaction.
	if err := taskWriter.CreateInTransaction(
		ctx,
		tx,
		task,
	); err != nil {
		return nil, false, fmt.Errorf(
			"persist generated occurrence Task: %w",
			err,
		)
	}

	// Step 3: insert the occurrence record.
	// The database enforces uniqueness of series_id + occurrence_key.
	if err := insertOccurrence(
		ctx,
		tx,
		occurrence,
	); err != nil {
		if isUniqueConstraint(err) {
			return nil, false, ports.ErrOccurrenceAlreadyExists
		}

		return nil, false, fmt.Errorf(
			"persist recurrence occurrence: %w",
			err,
		)
	}

	// All three operations commit together.
	if err := tx.Commit(); err != nil {
		return nil, false, fmt.Errorf(
			"commit atomic occurrence generation: %w",
			err,
		)
	}

	return occurrence, true, nil
}

var _ ports.Repository = (*Repository)(nil)
