package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New(
			"goal database connection is required",
		)
	}

	return &Repository{
		db: db,
	}, nil
}

const goalColumns = `
    id,
    area_id,
    title,
    outcome,
    success_criteria,
    target_date,
    status,
    priority,
    created_at_ms,
    updated_at_ms,
    revision,
    deleted_at_ms
`

// Create inserts a new goal.
func (r *Repository) Create(
	ctx context.Context,
	goal *domain.Goal,
) error {
	if ctx == nil {
		return errors.New(
			"goal context cannot be nil",
		)
	}

	if goal == nil {
		return errors.New(
			"goal cannot be nil",
		)
	}

	snapshot := goal.Snapshot()

	const query = `
        INSERT INTO goals (
            id,
            area_id,
            title,
            outcome,
            success_criteria,
            target_date,
            status,
            priority,
            created_at_ms,
            updated_at_ms,
            revision,
            deleted_at_ms
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		snapshot.AreaID.Bytes(),
		snapshot.Title,
		snapshot.Outcome,
		snapshot.SuccessCriteria,
		encodeDate(snapshot.TargetDate),
		string(snapshot.Status),
		int(snapshot.Priority),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
	)

	if err != nil {
		return fmt.Errorf(
			"insert goal %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

// FindByID retrieves a goal, including archived records.
func (r *Repository) FindByID(
	ctx context.Context,
	goalID id.UUID,
) (*domain.Goal, error) {
	if ctx == nil {
		return nil, errors.New(
			"goal context cannot be nil",
		)
	}

	if goalID.IsZero() {
		return nil, domain.ErrInvalidGoalID
	}

	query := `
        SELECT ` + goalColumns + `
        FROM goals
        WHERE id = ?;
    `

	goal, err := scanGoal(
		r.db.QueryRowContext(
			ctx,
			query,
			goalID.Bytes(),
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrGoalNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"read goal %s: %w",
			goalID.String(),
			err,
		)
	}

	return goal, nil
}

// List returns goals matching the requested filters.
func (r *Repository) List(
	ctx context.Context,
	options ports.ListOptions,
) ([]*domain.Goal, error) {
	if ctx == nil {
		return nil, errors.New(
			"goal context cannot be nil",
		)
	}

	query := `
        SELECT ` + goalColumns + `
        FROM goals
        WHERE 1 = 1
    `

	args := make([]any, 0, 6)

	if !options.IncludeArchived {
		query += " AND deleted_at_ms IS NULL"
	}

	if options.AreaID != nil {
		query += " AND area_id = ?"
		args = append(
			args,
			options.AreaID.Bytes(),
		)
	}

	if options.Status != nil {
		query += " AND status = ?"
		args = append(
			args,
			string(*options.Status),
		)
	}

	if options.Priority != nil {
		query += " AND priority = ?"
		args = append(
			args,
			int(*options.Priority),
		)
	}

	query += `
        ORDER BY updated_at_ms DESC, id ASC
        LIMIT ? OFFSET ?;
    `

	args = append(
		args,
		options.Limit,
		options.Offset,
	)

	rows, err := r.db.QueryContext(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query goals: %w",
			err,
		)
	}
	defer rows.Close()

	goals := make([]*domain.Goal, 0)

	for rows.Next() {
		goal, err := scanGoal(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"scan goal: %w",
				err,
			)
		}

		goals = append(goals, goal)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate goal results: %w",
			err,
		)
	}

	return goals, nil
}

// Save persists a changed goal using optimistic concurrency.
func (r *Repository) Save(
	ctx context.Context,
	goal *domain.Goal,
	expectedRevision int64,
) error {
	if ctx == nil {
		return errors.New(
			"goal context cannot be nil",
		)
	}

	if goal == nil {
		return errors.New(
			"goal cannot be nil",
		)
	}

	if expectedRevision < 1 {
		return errors.New(
			"expected goal revision must be positive",
		)
	}

	snapshot := goal.Snapshot()

	if snapshot.Revision <= expectedRevision {
		return errors.New(
			"updated goal revision must exceed expected revision",
		)
	}

	const query = `
        UPDATE goals
        SET
            area_id = ?,
            title = ?,
            outcome = ?,
            success_criteria = ?,
            target_date = ?,
            status = ?,
            priority = ?,
            updated_at_ms = ?,
            revision = ?,
            deleted_at_ms = ?
        WHERE id = ?
          AND revision = ?;
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.AreaID.Bytes(),
		snapshot.Title,
		snapshot.Outcome,
		snapshot.SuccessCriteria,
		encodeDate(snapshot.TargetDate),
		string(snapshot.Status),
		int(snapshot.Priority),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)

	if err != nil {
		return fmt.Errorf(
			"update goal %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"read goal update result: %w",
			err,
		)
	}

	if affected == 0 {
		return r.resolveUpdateConflict(
			ctx,
			snapshot.ID,
		)
	}

	return nil
}

func (r *Repository) resolveUpdateConflict(
	ctx context.Context,
	goalID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM goals WHERE id = ?`,
		goalID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrGoalNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"resolve goal update conflict: %w",
			err,
		)
	}

	return ports.ErrGoalRevisionConflict
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGoal(row rowScanner) (*domain.Goal, error) {
	var (
		rawID           []byte
		rawAreaID       []byte
		title           string
		outcome         string
		successCriteria string
		status          string
		priority        int64

		targetDate sql.NullString

		createdAt int64
		updatedAt int64
		revision  int64

		deletedAt sql.NullInt64
	)

	err := row.Scan(
		&rawID,
		&rawAreaID,
		&title,
		&outcome,
		&successCriteria,
		&targetDate,
		&status,
		&priority,
		&createdAt,
		&updatedAt,
		&revision,
		&deletedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(rawID) != 16 {
		return nil, errors.New(
			"invalid goal UUID binary length",
		)
	}

	if len(rawAreaID) != 16 {
		return nil, errors.New(
			"invalid goal life area UUID binary length",
		)
	}

	var goalID id.UUID
	copy(goalID[:], rawID)

	var areaID id.UUID
	copy(areaID[:], rawAreaID)

	parsedTargetDate, err := decodeDate(targetDate)
	if err != nil {
		return nil, fmt.Errorf(
			"decode goal target date: %w",
			err,
		)
	}

	var parsedDeletedAt *time.Time

	if deletedAt.Valid {
		timestamp := time.UnixMilli(
			deletedAt.Int64,
		).UTC()

		parsedDeletedAt = &timestamp
	}

	return domain.ReconstituteGoal(
		domain.Snapshot{
			ID:              goalID,
			AreaID:          areaID,
			Title:           title,
			Outcome:         outcome,
			SuccessCriteria: successCriteria,
			TargetDate:      parsedTargetDate,
			Status:          domain.Status(status),
			Priority:        domain.Priority(priority),
			CreatedAt:       time.UnixMilli(createdAt).UTC(),
			UpdatedAt:       time.UnixMilli(updatedAt).UTC(),
			Revision:        revision,
			DeletedAt:       parsedDeletedAt,
		},
	)
}

// Date-only values are stored as ISO-8601 YYYY-MM-DD strings.
func encodeDate(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.Format("2006-01-02")
}

func decodeDate(value sql.NullString) (*time.Time, error) {
	if !value.Valid {
		return nil, nil
	}

	parsed, err := time.Parse(
		"2006-01-02",
		value.String,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid ISO-8601 date %q: %w",
			value.String,
			err,
		)
	}

	return &parsed, nil
}

func encodeTimestamp(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.UnixMilli()
}

var _ ports.Repository = (*Repository)(nil)
