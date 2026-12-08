package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TaskRevisionInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	entityID id.UUID,
) (int64, error) {
	if ctx == nil {
		return 0, errors.New("Task revision context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if tx == nil {
		return 0, errors.New("Task revision transaction is required")
	}
	if entityID.IsZero() {
		return 0, errors.New("Task revision ID is required")
	}

	var revision int64

	err := tx.QueryRowContext(
		ctx,
		`SELECT revision FROM tasks
		 WHERE id = ? AND deleted_at_ms IS NULL`,
		entityID.Bytes(),
	).Scan(&revision)

	return revision, err
}
