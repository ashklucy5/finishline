package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/capture/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	writer *sql.DB
	reader *sql.DB
}

func NewRepository(writer, reader *sql.DB) (*Repository, error) {
	if writer == nil {
		return nil, errors.New(
			"capture writer database connection is required",
		)
	}

	if reader == nil {
		return nil, errors.New(
			"capture reader database connection is required",
		)
	}

	return &Repository{
		writer: writer,
		reader: reader,
	}, nil
}

const captureColumns = `
    id,
    raw_text,
    source,
    captured_at_ms,
    status,
    processed_at_ms,
    created_at_ms,
    updated_at_ms
`

func (r *Repository) Create(
	ctx context.Context,
	item *domain.CaptureItem,
) error {
	if err := validateRepositoryInput(ctx, item); err != nil {
		return err
	}

	snapshot := item.Snapshot()

	const query = `
        INSERT INTO capture_items (
            id,
            raw_text,
            source,
            captured_at_ms,
            status,
            processed_at_ms,
            created_at_ms,
            updated_at_ms
        )
        VALUES (?, ?, ?, ?, ?, ?, ?, ?);
    `

	_, err := r.writer.ExecContext(
		ctx,
		query,
		snapshot.ID.Bytes(),
		snapshot.RawText,
		string(snapshot.Source),
		snapshot.CapturedAt.UnixMilli(),
		string(snapshot.Status),
		encodeTimestamp(snapshot.ProcessedAt),
		snapshot.CreatedAt.UnixMilli(),
		snapshot.UpdatedAt.UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf(
			"insert capture item %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	return nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	captureID id.UUID,
) (*domain.CaptureItem, error) {
	if ctx == nil {
		return nil, errors.New(
			"capture context cannot be nil",
		)
	}

	if captureID.IsZero() {
		return nil, domain.ErrInvalidCaptureItemID
	}

	query := `
        SELECT ` + captureColumns + `
        FROM capture_items
        WHERE id = ?;
    `

	item, err := scanCaptureItem(
		r.reader.QueryRowContext(
			ctx,
			query,
			captureID.Bytes(),
		),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrCaptureItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"read capture item %s: %w",
			captureID.String(),
			err,
		)
	}

	return item, nil
}

func (r *Repository) List(
	ctx context.Context,
	options ports.ListOptions,
) ([]*domain.CaptureItem, error) {
	if ctx == nil {
		return nil, errors.New(
			"capture context cannot be nil",
		)
	}

	query := `
        SELECT ` + captureColumns + `
        FROM capture_items
        WHERE 1 = 1
    `

	args := make([]any, 0, 6)

	if !options.IncludeArchived {
		query += " AND status <> ?"
		args = append(args, string(domain.StatusArchived))
	}

	if options.Status != nil {
		query += " AND status = ?"
		args = append(args, string(*options.Status))
	}

	if options.Source != nil {
		query += " AND source = ?"
		args = append(args, string(*options.Source))
	}

	query += `
        ORDER BY captured_at_ms DESC, id ASC
        LIMIT ? OFFSET ?;
    `

	args = append(args, options.Limit, options.Offset)

	rows, err := r.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf(
			"query capture items: %w",
			err,
		)
	}
	defer rows.Close()

	items := make([]*domain.CaptureItem, 0)

	for rows.Next() {
		item, err := scanCaptureItem(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"scan capture item: %w",
				err,
			)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate capture items: %w",
			err,
		)
	}

	return items, nil
}

func (r *Repository) Save(
	ctx context.Context,
	item *domain.CaptureItem,
	expectedUpdatedAt time.Time,
) error {
	if err := validateRepositoryInput(ctx, item); err != nil {
		return err
	}

	if expectedUpdatedAt.IsZero() {
		return errors.New(
			"expected capture update timestamp is required",
		)
	}

	snapshot := item.Snapshot()

	if snapshot.UpdatedAt.UnixMilli() <= expectedUpdatedAt.UnixMilli() {
		return errors.New(
			"updated capture timestamp must exceed expected timestamp",
		)
	}

	const query = `
        UPDATE capture_items
        SET
            status = ?,
            processed_at_ms = ?,
            updated_at_ms = ?
        WHERE id = ?
          AND updated_at_ms = ?;
    `

	result, err := r.writer.ExecContext(
		ctx,
		query,
		string(snapshot.Status),
		encodeTimestamp(snapshot.ProcessedAt),
		snapshot.UpdatedAt.UnixMilli(),
		snapshot.ID.Bytes(),
		expectedUpdatedAt.UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf(
			"update capture item %s: %w",
			snapshot.ID.String(),
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"read capture update result: %w",
			err,
		)
	}

	if affected == 0 {
		return r.resolveSaveConflict(ctx, snapshot.ID)
	}

	return nil
}

func (r *Repository) resolveSaveConflict(
	ctx context.Context,
	captureID id.UUID,
) error {
	var exists int

	err := r.writer.QueryRowContext(
		ctx,
		`SELECT 1 FROM capture_items WHERE id = ?`,
		captureID.Bytes(),
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrCaptureItemNotFound
	}
	if err != nil {
		return fmt.Errorf(
			"resolve capture update conflict: %w",
			err,
		)
	}

	return ports.ErrCaptureItemConflict
}

func validateRepositoryInput(
	ctx context.Context,
	item *domain.CaptureItem,
) error {
	if ctx == nil {
		return errors.New(
			"capture context cannot be nil",
		)
	}

	if item == nil {
		return errors.New(
			"capture item cannot be nil",
		)
	}

	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCaptureItem(row rowScanner) (*domain.CaptureItem, error) {
	var (
		rawID       []byte
		rawText     string
		source      string
		capturedAt  int64
		status      string
		processedAt sql.NullInt64
		createdAt   int64
		updatedAt   int64
	)

	err := row.Scan(
		&rawID,
		&rawText,
		&source,
		&capturedAt,
		&status,
		&processedAt,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(rawID) != 16 {
		return nil, errors.New(
			"invalid capture item UUID binary length",
		)
	}

	var captureID id.UUID
	copy(captureID[:], rawID)

	var parsedProcessedAt *time.Time
	if processedAt.Valid {
		timestamp := time.UnixMilli(processedAt.Int64).UTC()
		parsedProcessedAt = &timestamp
	}

	return domain.ReconstituteCaptureItem(
		domain.Snapshot{
			ID:          captureID,
			RawText:     rawText,
			Source:      domain.Source(source),
			CapturedAt:  time.UnixMilli(capturedAt).UTC(),
			Status:      domain.Status(status),
			ProcessedAt: parsedProcessedAt,
			CreatedAt:   time.UnixMilli(createdAt).UTC(),
			UpdatedAt:   time.UnixMilli(updatedAt).UTC(),
		},
	)
}

func encodeTimestamp(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.UnixMilli()
}
