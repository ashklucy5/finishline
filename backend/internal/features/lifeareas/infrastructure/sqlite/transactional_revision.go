package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func LifeAreaRevisionInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	entityID id.UUID,
) (int64, error) {
	if ctx == nil {
		return 0, errors.New("Life Area revision context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if tx == nil || entityID.IsZero() {
		return 0, errors.New("Life Area revision transaction and ID are required")
	}

	var revision int64

	err := tx.QueryRowContext(
		ctx,
		`SELECT revision FROM life_areas
		 WHERE id = ? AND archived_at_ms IS NULL`,
		entityID.Bytes(),
	).Scan(&revision)

	return revision, err
}
