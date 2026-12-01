package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New(
			"life area database connection is required",
		)
	}

	return &Repository{
		db: db,
	}, nil
}

const lifeAreaColumns = `
    id,
    name,
    description,
    color,
    sort_order,
    archived_at_ms,
    created_at_ms,
    updated_at_ms,
    revision
`

// Create inserts a new life area.
func (r *Repository) Create(
	ctx context.Context,
	area *domain.LifeArea,
) error {
	if ctx == nil {
		return errors.New(
			"life area context cannot be nil",
		)
	}

	if area == nil {
		return errors.New(
			"life area cannot be nil",
		)
	}

	snapshot := area.Snapshot()

	const query = `
        INSERT INTO life_areas (
            id,
            name,
            description,
            color,
            sort_order,
            archived_at_ms,
            created_at_ms,
            updated_at_ms,
            revision
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		snapshot.Name,
		snapshot.Description,
		snapshot.Color,
		snapshot.SortOrder,
		encodeTimestamp(snapshot.ArchivedAt),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
	)
	if err != nil {
		return fmt.Errorf(
			"insert life area %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

// FindByID retrieves a life area, including archived records.
func (r *Repository) FindByID(
	ctx context.Context,
	areaID id.UUID,
) (*domain.LifeArea, error) {
	if ctx == nil {
		return nil, errors.New(
			"life area context cannot be nil",
		)
	}

	if areaID.IsZero() {
		return nil, domain.ErrInvalidLifeAreaID
	}

	query := `
        SELECT ` + lifeAreaColumns + `
        FROM life_areas
        WHERE id = ?;
    `

	area, err := scanLifeArea(
		r.db.QueryRowContext(
			ctx,
			query,
			areaID.Bytes(),
		),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrLifeAreaNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"read life area %s: %w",
			areaID.String(),
			err,
		)
	}

	return area, nil
}

// List returns life areas in deterministic user-defined order.
func (r *Repository) List(
	ctx context.Context,
	options ports.ListOptions,
) ([]*domain.LifeArea, error) {
	if ctx == nil {
		return nil, errors.New(
			"life area context cannot be nil",
		)
	}

	query := `
        SELECT ` + lifeAreaColumns + `
        FROM life_areas
        WHERE 1 = 1
    `

	args := make([]any, 0, 3)

	if !options.IncludeArchived {
		query += " AND archived_at_ms IS NULL"
	}

	query += `
        ORDER BY
            sort_order ASC,
            name COLLATE NOCASE ASC,
            id ASC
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
			"query life areas: %w",
			err,
		)
	}
	defer rows.Close()

	areas := make([]*domain.LifeArea, 0)

	for rows.Next() {
		area, err := scanLifeArea(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"scan life area: %w",
				err,
			)
		}

		areas = append(areas, area)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate life area results: %w",
			err,
		)
	}

	return areas, nil
}

// Save persists a changed life area using optimistic concurrency.
func (r *Repository) Save(
	ctx context.Context,
	area *domain.LifeArea,
	expectedRevision int64,
) error {
	if ctx == nil {
		return errors.New(
			"life area context cannot be nil",
		)
	}

	if area == nil {
		return errors.New(
			"life area cannot be nil",
		)
	}

	if expectedRevision < 1 {
		return errors.New(
			"expected life area revision must be positive",
		)
	}

	snapshot := area.Snapshot()

	if snapshot.Revision <= expectedRevision {
		return errors.New(
			"updated life area revision must exceed expected revision",
		)
	}

	const query = `
        UPDATE life_areas
        SET
            name = ?,
            description = ?,
            color = ?,
            sort_order = ?,
            archived_at_ms = ?,
            updated_at_ms = ?,
            revision = ?
        WHERE id = ?
          AND revision = ?;
    `

	result, err := r.db.ExecContext(
		ctx,
		query,
		snapshot.Name,
		snapshot.Description,
		snapshot.Color,
		snapshot.SortOrder,
		encodeTimestamp(snapshot.ArchivedAt),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf(
			"update life area %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"read life area update result: %w",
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
	areaID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM life_areas WHERE id = ?`,
		areaID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrLifeAreaNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"resolve life area update conflict: %w",
			err,
		)
	}

	return ports.ErrLifeAreaRevisionConflict
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanLifeArea(row rowScanner) (*domain.LifeArea, error) {
	var (
		rawID       []byte
		name        string
		description string
		color       string
		sortOrder   int64

		archivedAt sql.NullInt64

		createdAt int64
		updatedAt int64
		revision  int64
	)

	err := row.Scan(
		&rawID,
		&name,
		&description,
		&color,
		&sortOrder,
		&archivedAt,
		&createdAt,
		&updatedAt,
		&revision,
	)
	if err != nil {
		return nil, err
	}

	if len(rawID) != 16 {
		return nil, errors.New(
			"invalid life area UUID binary length",
		)
	}

	var areaID id.UUID
	copy(areaID[:], rawID)

	var parsedArchivedAt *time.Time

	if archivedAt.Valid {
		timestamp := time.UnixMilli(
			archivedAt.Int64,
		).UTC()

		parsedArchivedAt = &timestamp
	}

	return domain.ReconstituteLifeArea(
		domain.Snapshot{
			ID:          areaID,
			Name:        name,
			Description: description,
			Color:       color,
			SortOrder:   sortOrder,
			ArchivedAt:  parsedArchivedAt,
			CreatedAt:   time.UnixMilli(createdAt).UTC(),
			UpdatedAt:   time.UnixMilli(updatedAt).UTC(),
			Revision:    revision,
		},
	)
}

func encodeTimestamp(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.UnixMilli()
}

var _ ports.Repository = (*Repository)(nil)
