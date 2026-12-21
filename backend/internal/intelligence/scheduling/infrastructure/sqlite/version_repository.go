package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

// Repository uses the platform's single writer
// (BEGIN IMMEDIATE) and query-only reader pool.
//
// It owns only schedule_plan_versions.
type Repository struct {
	writer *sql.DB
	reader *sql.DB
}

func NewRepository(
	writer *sql.DB,
	reader *sql.DB,
) (*Repository, error) {
	if writer == nil || reader == nil {
		return nil, errors.New(
			"schedule version writer and reader are required",
		)
	}

	return &Repository{
		writer: writer,
		reader: reader,
	}, nil
}

const versionColumns = `
	version,
	created_at_ms,
	snapshot_format,
	snapshot_json
`

const keyFilter = `
	project_id = ?
	AND plan_date = ?
	AND time_zone = ?
`

func validateRequest(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
) error {
	if ctx == nil {
		return errors.New(
			"schedule version context cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return key.Validate()
}

func keyArgs(
	key scheduling.SchedulePlanKey,
) []any {
	return []any{
		key.ProjectID.Bytes(),
		key.PlanDate,
		key.TimeZone,
	}
}

// Append validates a snapshot and atomically allocates
// the next version for its project, date and timezone.
//
// Existing versions are never updated or replaced.
func (r *Repository) Append(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	createdAt time.Time,
	snapshot scheduling.ScheduleSnapshot,
) (scheduling.SchedulePlanVersion, error) {
	var zero scheduling.SchedulePlanVersion

	if err := validateRequest(ctx, key); err != nil {
		return zero, err
	}

	// Validate and encode before acquiring the writer
	// connection. Version 1 is provisional here.
	prepared, err := scheduling.NewSchedulePlanVersion(
		key,
		1,
		createdAt,
		snapshot,
	)
	if err != nil {
		return zero, err
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return zero, fmt.Errorf(
			"begin schedule version transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	const nextVersionQuery = `
		SELECT COALESCE(MAX(version), 0)
		FROM schedule_plan_versions
		WHERE ` + keyFilter

	var latest int64

	err = tx.QueryRowContext(
		ctx,
		nextVersionQuery,
		keyArgs(key)...,
	).Scan(&latest)

	if err != nil {
		return zero, fmt.Errorf(
			"allocate schedule version: %w",
			err,
		)
	}

	if latest == math.MaxInt64 {
		return zero, scheduling.ErrScheduleVersionExhausted
	}

	next, err := scheduling.RestoreSchedulePlanVersion(
		key,
		latest+1,
		prepared.CreatedAt(),
		prepared.SnapshotFormat(),
		prepared.SnapshotJSON(),
	)
	if err != nil {
		return zero, err
	}

	const insertQuery = `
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
	`

	result, err := tx.ExecContext(
		ctx,
		insertQuery,
		key.ProjectID.Bytes(),
		key.PlanDate,
		key.TimeZone,
		next.Version(),
		next.CreatedAt().UnixMilli(),
		next.SnapshotFormat(),
		next.SnapshotJSON(),
	)
	if err != nil {
		return zero, fmt.Errorf(
			"insert schedule version: %w",
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return zero, fmt.Errorf(
			"read schedule version insert result: %w",
			err,
		)
	}

	if affected != 1 {
		return zero, errors.New(
			"schedule version insert must affect exactly one row",
		)
	}

	if err := tx.Commit(); err != nil {
		return zero, fmt.Errorf(
			"commit schedule version: %w",
			err,
		)
	}

	return next, nil
}

// FindByVersion retrieves one exact historical version.
func (r *Repository) FindByVersion(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	version int64,
) (scheduling.SchedulePlanVersion, error) {
	if err := validateRequest(ctx, key); err != nil {
		return scheduling.SchedulePlanVersion{}, err
	}

	if version < 1 {
		return scheduling.SchedulePlanVersion{},
			scheduling.ErrInvalidScheduleVersion
	}

	const query = `
		SELECT ` + versionColumns + `
		FROM schedule_plan_versions
		WHERE ` + keyFilter + `
		AND version = ?
	`

	args := append(
		keyArgs(key),
		version,
	)

	return scanVersion(
		key,
		r.reader.QueryRowContext(
			ctx,
			query,
			args...,
		),
	)
}

// Latest retrieves the highest stored version for
// the requested project, local date and timezone.
func (r *Repository) Latest(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
) (scheduling.SchedulePlanVersion, error) {
	if err := validateRequest(ctx, key); err != nil {
		return scheduling.SchedulePlanVersion{}, err
	}

	const query = `
		SELECT ` + versionColumns + `
		FROM schedule_plan_versions
		WHERE ` + keyFilter + `
		ORDER BY version DESC
		LIMIT 1
	`

	return scanVersion(
		key,
		r.reader.QueryRowContext(
			ctx,
			query,
			keyArgs(key)...,
		),
	)
}

// List returns historical versions in descending order.
//
// Cursor-based pagination prevents newly appended
// versions from shifting subsequent pages.
func (r *Repository) List(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	beforeVersion int64,
	limit int,
) ([]scheduling.SchedulePlanVersion, error) {
	if err := validateRequest(ctx, key); err != nil {
		return nil, err
	}

	if beforeVersion < 0 ||
		limit < 1 ||
		limit > scheduling.MaxScheduleVersionPageSize {
		return nil, scheduling.ErrInvalidScheduleVersionPage
	}

	query := `
		SELECT ` + versionColumns + `
		FROM schedule_plan_versions
		WHERE ` + keyFilter

	args := keyArgs(key)

	if beforeVersion > 0 {
		query += ` AND version < ?`
		args = append(args, beforeVersion)
	}

	query += `
		ORDER BY version DESC
		LIMIT ?
	`

	args = append(args, limit)

	rows, err := r.reader.QueryContext(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query schedule versions: %w",
			err,
		)
	}
	defer rows.Close()

	versions := make(
		[]scheduling.SchedulePlanVersion,
		0,
		limit,
	)

	for rows.Next() {
		version, err := scanVersion(key, rows)
		if err != nil {
			return nil, err
		}

		versions = append(versions, version)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate schedule versions: %w",
			err,
		)
	}

	return versions, nil
}

type rowScanner interface {
	Scan(...any) error
}

// scanVersion reconstructs the immutable domain model.
//
// Invalid or unsupported snapshots are rejected rather
// than silently returned as valid historical schedules.
func scanVersion(
	key scheduling.SchedulePlanKey,
	row rowScanner,
) (scheduling.SchedulePlanVersion, error) {
	var (
		version     int64
		createdAtMS int64
		format      int
		raw         string
	)

	err := row.Scan(
		&version,
		&createdAtMS,
		&format,
		&raw,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return scheduling.SchedulePlanVersion{},
				scheduling.ErrScheduleVersionNotFound
		}

		return scheduling.SchedulePlanVersion{},
			fmt.Errorf(
				"read schedule version: %w",
				err,
			)
	}

	value, err := scheduling.RestoreSchedulePlanVersion(
		key,
		version,
		time.UnixMilli(createdAtMS).UTC(),
		format,
		raw,
	)
	if err != nil {
		return scheduling.SchedulePlanVersion{},
			fmt.Errorf(
				"restore schedule version %d: %w",
				version,
				err,
			)
	}

	return value, nil
}

var _ scheduling.ScheduleVersionRepository = (*Repository)(nil)
