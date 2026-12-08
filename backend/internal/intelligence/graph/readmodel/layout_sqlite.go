package readmodel

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type SQLiteLayoutRepository struct {
	db *sql.DB
}

func NewSQLiteLayoutRepository(
	db *sql.DB,
) (*SQLiteLayoutRepository, error) {
	if db == nil {
		return nil, errors.New("graph layout database is required")
	}

	return &SQLiteLayoutRepository{db: db}, nil
}

func (repository *SQLiteLayoutRepository) ListLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
) ([]LayoutPosition, error) {
	if err := validateGraphContext(ctx); err != nil {
		return nil, err
	}

	if projectID.IsZero() {
		return nil, ErrProjectNotFound
	}

	if !validViewID(viewID) {
		return nil, ErrInvalidViewID
	}

	const query = `
		SELECT
			node_id,
			x,
			y,
			pinned,
			revision,
			updated_at_ms
		FROM graph_layouts
		WHERE project_id = ?
		  AND view_id = ?
		ORDER BY node_id;
	`

	rows, err := repository.db.QueryContext(
		ctx,
		query,
		projectID.Bytes(),
		viewID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"query graph layout: %w",
			err,
		)
	}
	defer rows.Close()

	result := make([]LayoutPosition, 0)

	for rows.Next() {
		var (
			item      LayoutPosition
			rawNodeID []byte
			pinned    int
			updatedAt int64
		)

		if err := rows.Scan(
			&rawNodeID,
			&item.X,
			&item.Y,
			&pinned,
			&item.Revision,
			&updatedAt,
		); err != nil {
			return nil, fmt.Errorf(
				"scan graph layout: %w",
				err,
			)
		}

		item.NodeID, err = decodeGraphUUID(rawNodeID)
		if err != nil {
			return nil, err
		}

		if (pinned != 0 && pinned != 1) ||
			item.Revision < 1 {
			return nil, ErrInvalidLayout
		}

		item.Pinned = pinned == 1
		item.UpdatedAt = time.UnixMilli(updatedAt).UTC()

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate graph layout: %w",
			err,
		)
	}

	return result, nil
}

func (repository *SQLiteLayoutRepository) SaveLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
	updates []LayoutUpdate,
	occurredAt time.Time,
) ([]LayoutPosition, error) {
	if err := validateGraphContext(ctx); err != nil {
		return nil, err
	}

	if projectID.IsZero() {
		return nil, ErrProjectNotFound
	}

	if occurredAt.IsZero() {
		return nil, ErrInvalidLayout
	}

	if err := ValidateLayoutUpdates(viewID, updates); err != nil {
		return nil, err
	}

	if len(updates) == 0 {
		return repository.ListLayout(
			ctx,
			projectID,
			viewID,
		)
	}

	tx, err := repository.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf(
			"begin graph layout transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	var projectExists int

	if err := tx.QueryRowContext(
		ctx,
		`SELECT EXISTS(
			SELECT 1
			FROM projects
			WHERE id = ?
			  AND deleted_at_ms IS NULL
		)`,
		projectID.Bytes(),
	).Scan(&projectExists); err != nil {
		return nil, fmt.Errorf(
			"validate graph layout Project: %w",
			err,
		)
	}

	if projectExists != 1 {
		return nil, ErrProjectNotFound
	}

	for _, update := range updates {
		exists, err := graphLayoutNodeExists(
			ctx,
			tx,
			projectID,
			update.NodeID,
		)
		if err != nil {
			return nil, err
		}

		if !exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrLayoutNodeNotFound,
				update.NodeID.String(),
			)
		}

		var currentRevision int64

		err = tx.QueryRowContext(
			ctx,
			`SELECT revision
			 FROM graph_layouts
			 WHERE project_id = ?
			   AND view_id = ?
			   AND node_id = ?`,
			projectID.Bytes(),
			viewID,
			update.NodeID.Bytes(),
		).Scan(&currentRevision)

		switch {
		case errors.Is(err, sql.ErrNoRows):
			if update.ExpectedRevision != 0 {
				return nil, fmt.Errorf(
					"%w: layout node %s does not exist",
					ErrLayoutConflict,
					update.NodeID.String(),
				)
			}

			_, err = tx.ExecContext(
				ctx,
				`INSERT INTO graph_layouts (
					project_id,
					view_id,
					node_id,
					x,
					y,
					pinned,
					revision,
					updated_at_ms
				)
				VALUES (?, ?, ?, ?, ?, ?, 1, ?)`,
				projectID.Bytes(),
				viewID,
				update.NodeID.Bytes(),
				update.X,
				update.Y,
				boolToInteger(update.Pinned),
				occurredAt.UTC().UnixMilli(),
			)
			if err != nil {
				return nil, fmt.Errorf(
					"insert graph layout node %s: %w",
					update.NodeID.String(),
					err,
				)
			}

		case err != nil:
			return nil, fmt.Errorf(
				"read graph layout revision: %w",
				err,
			)

		default:
			if currentRevision != update.ExpectedRevision {
				return nil, fmt.Errorf(
					"%w: node %s expected revision %d, current revision %d",
					ErrLayoutConflict,
					update.NodeID.String(),
					update.ExpectedRevision,
					currentRevision,
				)
			}

			result, err := tx.ExecContext(
				ctx,
				`UPDATE graph_layouts
				 SET x = ?,
				     y = ?,
				     pinned = ?,
				     revision = revision + 1,
				     updated_at_ms = ?
				 WHERE project_id = ?
				   AND view_id = ?
				   AND node_id = ?
				   AND revision = ?`,
				update.X,
				update.Y,
				boolToInteger(update.Pinned),
				occurredAt.UTC().UnixMilli(),
				projectID.Bytes(),
				viewID,
				update.NodeID.Bytes(),
				update.ExpectedRevision,
			)
			if err != nil {
				return nil, fmt.Errorf(
					"update graph layout: %w",
					err,
				)
			}

			affected, err := result.RowsAffected()
			if err != nil {
				return nil, fmt.Errorf(
					"inspect graph layout update: %w",
					err,
				)
			}

			if affected != 1 {
				return nil, ErrLayoutConflict
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"commit graph layout transaction: %w",
			err,
		)
	}

	return repository.ListLayout(
		ctx,
		projectID,
		viewID,
	)
}

func graphLayoutNodeExists(
	ctx context.Context,
	tx *sql.Tx,
	projectID id.UUID,
	nodeID id.UUID,
) (bool, error) {
	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM projects
			WHERE id = ?
			  AND deleted_at_ms IS NULL

			UNION ALL

			SELECT 1
			FROM milestones
			WHERE id = ?
			  AND project_id = ?
			  AND deleted_at_ms IS NULL

			UNION ALL

			SELECT 1
			FROM tasks
			WHERE id = ?
			  AND project_id = ?
			  AND deleted_at_ms IS NULL
		);
	`

	var exists int

	err := tx.QueryRowContext(
		ctx,
		query,
		nodeID.Bytes(),
		nodeID.Bytes(),
		projectID.Bytes(),
		nodeID.Bytes(),
		projectID.Bytes(),
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf(
			"validate graph layout node: %w",
			err,
		)
	}

	return exists == 1, nil
}

func boolToInteger(value bool) int {
	if value {
		return 1
	}

	return 0
}

var _ LayoutRepository = (*SQLiteLayoutRepository)(nil)
