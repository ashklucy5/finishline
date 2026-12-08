package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func GoalRevisionInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	entityID id.UUID,
) (int64, error) {
	if ctx == nil {
		return 0, errors.New("Goal revision context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if tx == nil || entityID.IsZero() {
		return 0, errors.New("Goal revision transaction and ID are required")
	}

	var revision int64

	err := tx.QueryRowContext(
		ctx,
		`SELECT revision FROM goals
		 WHERE id = ? AND deleted_at_ms IS NULL`,
		entityID.Bytes(),
	).Scan(&revision)

	return revision, err
}
