package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func ProjectRevisionInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	entityID id.UUID,
) (int64, error) {
	return readRevisionInTransaction(
		ctx,
		tx,
		entityID,
		`SELECT revision FROM projects
		 WHERE id = ? AND deleted_at_ms IS NULL`,
	)
}

func MilestoneRevisionInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	entityID id.UUID,
) (int64, error) {
	return readRevisionInTransaction(
		ctx,
		tx,
		entityID,
		`SELECT m.revision
		 FROM milestones m
		 JOIN projects p ON p.id = m.project_id
		 WHERE m.id = ?
		   AND m.deleted_at_ms IS NULL
		   AND p.deleted_at_ms IS NULL`,
	)
}

func DeliverableRevisionInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	entityID id.UUID,
) (int64, error) {
	return readRevisionInTransaction(
		ctx,
		tx,
		entityID,
		`SELECT d.revision
		 FROM deliverables d
		 JOIN projects p ON p.id = d.project_id
		 WHERE d.id = ?
		   AND d.deleted_at_ms IS NULL
		   AND p.deleted_at_ms IS NULL`,
	)
}

func readRevisionInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	entityID id.UUID,
	query string,
) (int64, error) {
	if ctx == nil {
		return 0, errors.New("revision context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if tx == nil {
		return 0, errors.New("revision transaction is required")
	}
	if entityID.IsZero() {
		return 0, errors.New("revision entity ID is required")
	}

	var revision int64

	err := tx.QueryRowContext(
		ctx,
		query,
		entityID.Bytes(),
	).Scan(&revision)

	return revision, err
}
