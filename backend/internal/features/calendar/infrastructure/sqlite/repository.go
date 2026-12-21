package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/calendar/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maximumCalendarBlockPageSize = 200

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {
	if db == nil {
		return nil, errors.New(
			"calendar block database connection is required",
		)
	}

	return &Repository{db: db}, nil
}

const calendarBlockColumns = `
	id,
	title,
	description,
	block_type,
	source,
	start_at_ms,
	end_at_ms,
	time_zone,
	created_at_ms,
	updated_at_ms,
	revision,
	deleted_at_ms
`

type rowScanner interface {
	Scan(dest ...any) error
}

func (r *Repository) Create(
	ctx context.Context,
	block *domain.CalendarBlock,
) error {
	if err := validateCalendarRepositoryContext(ctx); err != nil {
		return err
	}
	if block == nil {
		return errors.New("calendar block cannot be nil")
	}

	snapshot := block.Snapshot()

	if snapshot.ID.IsZero() {
		return domain.ErrInvalidCalendarBlockID
	}
	if snapshot.Revision != 1 || snapshot.DeletedAt != nil {
		return domain.ErrInvalidCalendarBlockRevision
	}
	if _, err := domain.ReconstituteCalendarBlock(snapshot); err != nil {
		return fmt.Errorf("validate calendar block: %w", err)
	}

	const query = `
		INSERT INTO calendar_blocks (
			id,
			title,
			description,
			block_type,
			source,
			start_at_ms,
			end_at_ms,
			time_zone,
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
		string(snapshot.BlockType),
		string(snapshot.Source),
		snapshot.StartAt.UnixMilli(),
		snapshot.EndAt.UnixMilli(),
		snapshot.TimeZone,
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		nullableCalendarTimestamp(snapshot.DeletedAt),
	)
	if err != nil {
		return fmt.Errorf(
			"insert calendar block %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	blockID id.UUID,
) (*domain.CalendarBlock, error) {
	if err := validateCalendarRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if blockID.IsZero() {
		return nil, domain.ErrInvalidCalendarBlockID
	}

	query := `
		SELECT ` + calendarBlockColumns + `
		FROM calendar_blocks
		WHERE id = ?;
	`

	block, err := scanCalendarBlock(
		r.db.QueryRowContext(ctx, query, blockID.Bytes()),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrCalendarBlockNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read calendar block %s: %w",
			blockID.String(),
			err,
		)
	}

	return block, nil
}

func (r *Repository) List(
	ctx context.Context,
	options ports.ListOptions,
) ([]*domain.CalendarBlock, error) {
	if err := validateCalendarRepositoryContext(ctx); err != nil {
		return nil, err
	}

	if options.Limit < 1 ||
		options.Limit > maximumCalendarBlockPageSize {
		return nil, errors.New(
			"calendar block list limit must be between 1 and 200",
		)
	}
	if options.Offset < 0 {
		return nil, errors.New(
			"calendar block list offset cannot be negative",
		)
	}

	if (options.WindowStart == nil) != (options.WindowEnd == nil) {
		return nil, errors.New(
			"calendar block overlap query requires both window boundaries",
		)
	}

	if options.WindowStart != nil {
		if options.WindowStart.IsZero() ||
			options.WindowEnd.IsZero() ||
			!options.WindowEnd.After(*options.WindowStart) {
			return nil, errors.New(
				"calendar block overlap query has an invalid window",
			)
		}
	}

	if options.BlockType != nil && !options.BlockType.IsValid() {
		return nil, domain.ErrInvalidCalendarBlockType
	}

	includeArchived := 0
	if options.IncludeArchived {
		includeArchived = 1
	}

	var windowStart any
	var windowEnd any
	var blockType any

	if options.WindowStart != nil {
		windowStart = options.WindowStart.UTC().UnixMilli()
		windowEnd = options.WindowEnd.UTC().UnixMilli()
	}
	if options.BlockType != nil {
		blockType = string(*options.BlockType)
	}

	const query = `
		SELECT ` + calendarBlockColumns + `
		FROM calendar_blocks
		WHERE (? = 1 OR deleted_at_ms IS NULL)
		  AND (? IS NULL OR start_at_ms < ?)
		  AND (? IS NULL OR end_at_ms > ?)
		  AND (? IS NULL OR block_type = ?)
		ORDER BY start_at_ms ASC, id ASC
		LIMIT ? OFFSET ?;
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		includeArchived,
		windowEnd,
		windowEnd,
		windowStart,
		windowStart,
		blockType,
		blockType,
		options.Limit,
		options.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query calendar blocks: %w", err)
	}
	defer rows.Close()

	blocks := make([]*domain.CalendarBlock, 0)

	for rows.Next() {
		block, err := scanCalendarBlock(rows)
		if err != nil {
			return nil, fmt.Errorf("scan calendar block: %w", err)
		}

		blocks = append(blocks, block)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate calendar blocks: %w", err)
	}

	return blocks, nil
}

// Save performs one atomic optimistic-concurrency update.
func (r *Repository) Save(
	ctx context.Context,
	block *domain.CalendarBlock,
	expectedRevision int64,
) error {
	if err := validateCalendarRepositoryContext(ctx); err != nil {
		return err
	}
	if block == nil {
		return errors.New("calendar block cannot be nil")
	}
	if expectedRevision < 1 {
		return domain.ErrInvalidCalendarBlockRevision
	}

	snapshot := block.Snapshot()

	if _, err := domain.ReconstituteCalendarBlock(snapshot); err != nil {
		return fmt.Errorf("validate calendar block before save: %w", err)
	}

	if snapshot.Revision != expectedRevision+1 {
		return domain.ErrInvalidCalendarBlockRevision
	}

	const query = `
		UPDATE calendar_blocks
		SET
			title = ?,
			description = ?,
			block_type = ?,
			source = ?,
			start_at_ms = ?,
			end_at_ms = ?,
			time_zone = ?,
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
		string(snapshot.BlockType),
		string(snapshot.Source),
		snapshot.StartAt.UnixMilli(),
		snapshot.EndAt.UnixMilli(),
		snapshot.TimeZone,
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.Revision,
		nullableCalendarTimestamp(snapshot.DeletedAt),
		snapshot.ID.Bytes(),
		expectedRevision,
	)
	if err != nil {
		return fmt.Errorf(
			"update calendar block %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"read calendar block update result: %w",
			err,
		)
	}
	if affected == 0 {
		return r.resolveCalendarBlockConflict(ctx, snapshot.ID)
	}

	return nil
}

func (r *Repository) resolveCalendarBlockConflict(
	ctx context.Context,
	blockID id.UUID,
) error {
	var exists int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM calendar_blocks WHERE id = ?;`,
		blockID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrCalendarBlockNotFound
	}
	if err != nil {
		return fmt.Errorf(
			"resolve calendar block update conflict: %w",
			err,
		)
	}

	return ports.ErrCalendarBlockRevisionConflict
}

func scanCalendarBlock(row rowScanner) (*domain.CalendarBlock, error) {
	var (
		rawID       []byte
		title       string
		description string
		blockType   string
		source      string
		startAtMS   int64
		endAtMS     int64
		timeZone    string
		createdAtMS int64
		updatedAtMS int64
		revision    int64
		deletedAtMS sql.NullInt64
	)

	if err := row.Scan(
		&rawID,
		&title,
		&description,
		&blockType,
		&source,
		&startAtMS,
		&endAtMS,
		&timeZone,
		&createdAtMS,
		&updatedAtMS,
		&revision,
		&deletedAtMS,
	); err != nil {
		return nil, err
	}

	if len(rawID) != 16 {
		return nil, fmt.Errorf(
			"invalid calendar block UUID binary length: got %d, want 16",
			len(rawID),
		)
	}

	var blockID id.UUID
	copy(blockID[:], rawID)

	var deletedAt *time.Time
	if deletedAtMS.Valid {
		value := time.UnixMilli(deletedAtMS.Int64).UTC()
		deletedAt = &value
	}

	return domain.ReconstituteCalendarBlock(domain.Snapshot{
		ID:          blockID,
		Title:       title,
		Description: description,
		BlockType:   domain.CalendarBlockType(blockType),
		Source:      domain.CalendarBlockSource(source),
		StartAt:     time.UnixMilli(startAtMS).UTC(),
		EndAt:       time.UnixMilli(endAtMS).UTC(),
		TimeZone:    timeZone,
		CreatedAt:   time.UnixMilli(createdAtMS).UTC(),
		UpdatedAt:   time.UnixMilli(updatedAtMS).UTC(),
		Revision:    revision,
		DeletedAt:   deletedAt,
	})
}

func nullableCalendarTimestamp(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC().UnixMilli()
}

func validateCalendarRepositoryContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("calendar repository context cannot be nil")
	}
	return ctx.Err()
}

var _ ports.Repository = (*Repository)(nil)
