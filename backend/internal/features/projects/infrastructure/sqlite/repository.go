package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New(
			"project database connection is required",
		)
	}

	return &Repository{
		db: db,
	}, nil
}

const projectColumns = `
    id,
    title,
    description,
    status,
    priority,
    start_date,
    target_date,
    timezone,
    created_at_ms,
    updated_at_ms,
    revision,
    deleted_at_ms
`

func (r *Repository) Create(
	ctx context.Context,
	project *domain.Project,
) error {
	if ctx == nil {
		return errors.New(
			"project context cannot be nil",
		)
	}

	if project == nil {
		return errors.New(
			"project cannot be nil",
		)
	}

	snapshot := project.Snapshot()

	query := `
        INSERT INTO projects (
            id,
            title,
            description,
            status,
            priority,
            start_date,
            target_date,
            timezone,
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
		snapshot.Title,
		snapshot.Description,
		string(snapshot.Status),
		int(snapshot.Priority),
		encodeDate(snapshot.StartDate),
		encodeDate(snapshot.TargetDate),
		snapshot.Timezone,
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
	)

	if err != nil {
		return fmt.Errorf(
			"insert project %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	projectID id.UUID,
) (*domain.Project, error) {
	if ctx == nil {
		return nil, errors.New(
			"project context cannot be nil",
		)
	}

	if projectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}

	query := `
        SELECT ` + projectColumns + `
        FROM projects
        WHERE id = ?;
    `

	project, err := scanProject(
		r.db.QueryRowContext(
			ctx,
			query,
			projectID.Bytes(),
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrProjectNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"read project %s: %w",
			projectID.String(),
			err,
		)
	}

	return project, nil
}

func (r *Repository) List(
	ctx context.Context,
	options ports.ListOptions,
) ([]*domain.Project, error) {
	if ctx == nil {
		return nil, errors.New(
			"project context cannot be nil",
		)
	}

	query := `
        SELECT ` + projectColumns + `
        FROM projects
        WHERE 1 = 1
    `

	args := make([]any, 0, 5)

	if !options.IncludeArchived {
		query += " AND deleted_at_ms IS NULL"
	}

	if options.Status != nil {
		query += " AND status = ?"
		args = append(args, string(*options.Status))
	}

	if options.Priority != nil {
		query += " AND priority = ?"
		args = append(args, int(*options.Priority))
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
			"query projects: %w",
			err,
		)
	}
	defer rows.Close()

	projects := make([]*domain.Project, 0)

	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"scan project: %w",
				err,
			)
		}

		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate project results: %w",
			err,
		)
	}

	return projects, nil
}

func (r *Repository) Save(
	ctx context.Context,
	project *domain.Project,
	expectedRevision int64,
) error {
	if ctx == nil {
		return errors.New(
			"project context cannot be nil",
		)
	}

	if project == nil {
		return errors.New(
			"project cannot be nil",
		)
	}

	if expectedRevision < 1 {
		return errors.New(
			"expected project revision must be positive",
		)
	}

	snapshot := project.Snapshot()

	if snapshot.Revision <= expectedRevision {
		return errors.New(
			"updated project revision must exceed expected revision",
		)
	}

	query := `
        UPDATE projects
        SET
            title = ?,
            description = ?,
            status = ?,
            priority = ?,
            start_date = ?,
            target_date = ?,
            timezone = ?,
            updated_at_ms = ?,
            revision = ?,
            deleted_at_ms = ?
        WHERE id = ?
          AND revision = ?;
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.Title,
		snapshot.Description,
		string(snapshot.Status),
		int(snapshot.Priority),
		encodeDate(snapshot.StartDate),
		encodeDate(snapshot.TargetDate),
		snapshot.Timezone,
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		encodeTimestamp(snapshot.DeletedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)

	if err != nil {
		return fmt.Errorf(
			"update project %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"read project update result: %w",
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
	projectID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM projects WHERE id = ?`,
		projectID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrProjectNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"resolve project update conflict: %w",
			err,
		)
	}

	return ports.ErrRevisionConflict
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProject(row rowScanner) (*domain.Project, error) {
	var (
		rawID       []byte
		title       string
		description string
		status      string
		priority    int64
		timezone    string

		startDate  sql.NullString
		targetDate sql.NullString

		createdAt int64
		updatedAt int64
		revision  int64

		deletedAt sql.NullInt64
	)

	err := row.Scan(
		&rawID,
		&title,
		&description,
		&status,
		&priority,
		&startDate,
		&targetDate,
		&timezone,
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
			"invalid project UUID binary length",
		)
	}

	var projectID id.UUID
	copy(projectID[:], rawID)

	parsedStartDate, err := decodeDate(startDate)
	if err != nil {
		return nil, fmt.Errorf(
			"decode project start date: %w",
			err,
		)
	}

	parsedTargetDate, err := decodeDate(targetDate)
	if err != nil {
		return nil, fmt.Errorf(
			"decode project target date: %w",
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

	return domain.ReconstituteProject(
		domain.Snapshot{
			ID:          projectID,
			Title:       title,
			Description: description,
			Status:      domain.Status(status),
			Priority:    domain.Priority(priority),
			StartDate:   parsedStartDate,
			TargetDate:  parsedTargetDate,
			Timezone:    timezone,
			CreatedAt:   time.UnixMilli(createdAt).UTC(),
			UpdatedAt:   time.UnixMilli(updatedAt).UTC(),
			Revision:    revision,
			DeletedAt:   parsedDeletedAt,
		},
	)
}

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
		return nil, err
	}

	return &parsed, nil
}

func encodeTimestamp(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.UnixMilli()
}
