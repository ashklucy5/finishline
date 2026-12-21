package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/capture/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// FindCaptureInTransaction loads the capture from the caller's
// transaction rather than using a separate reader connection.
//
// A missing record returns sql.ErrNoRows.
func FindCaptureInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	key id.UUID,
) (*domain.CaptureItem, error) {
	if ctx == nil || tx == nil || key.IsZero() {
		return nil, domain.ErrInvalidCaptureItemID
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	query := `
		SELECT ` + captureColumns + `
		FROM capture_items
		WHERE id = ?;
	`

	return scanCaptureItem(
		tx.QueryRowContext(
			ctx,
			query,
			key.Bytes(),
		),
	)
}

// ProcessCaptureInTransaction applies the domain lifecycle transition
// using optimistic validation against the original capture state.
//
// The caller owns transaction commit and rollback.
func ProcessCaptureInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	item *domain.CaptureItem,
	at time.Time,
) error {
	if ctx == nil || tx == nil || item == nil {
		return domain.ErrInvalidCaptureItemID
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if item.Status() != domain.StatusInbox {
		return ports.ErrCaptureItemConflict
	}

	before := item.Snapshot()

	if err := item.ChangeStatus(
		domain.StatusProcessed,
		at,
	); err != nil {
		return err
	}

	after := item.Snapshot()

	result, err := tx.ExecContext(
		ctx,
		`
		UPDATE capture_items
		SET status = ?,
		    processed_at_ms = ?,
		    updated_at_ms = ?
		WHERE id = ?
		  AND status = ?
		  AND updated_at_ms = ?
		  AND raw_text = ?;
		`,
		string(after.Status),
		encodeTimestamp(after.ProcessedAt),
		after.UpdatedAt.UnixMilli(),
		before.ID.Bytes(),
		string(before.Status),
		before.UpdatedAt.UnixMilli(),
		before.RawText,
	)
	if err != nil {
		return fmt.Errorf(
			"process approved capture: %w",
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return ports.ErrCaptureItemConflict
	}

	return nil
}
