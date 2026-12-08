package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sqlite3 "github.com/0xCarbon/go-sqlite3"

	"github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskTagRepository struct {
	db *sql.DB
}

func NewTaskTagRepository(db *sql.DB) (*TaskTagRepository, error) {
	if db == nil {
		return nil, errors.New("task-tag database connection is required")
	}

	return &TaskTagRepository{db: db}, nil
}

func (r *TaskTagRepository) Create(
	ctx context.Context,
	link *domain.TaskTagLink,
) error {
	if err := validateTagRepositoryContext(ctx); err != nil {
		return err
	}
	if link == nil {
		return errors.New("task-tag link cannot be nil")
	}

	if _, err := domain.NewTaskTagLink(link.TaskID(), link.TagID()); err != nil {
		return err
	}

	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO task_tags (task_id, tag_id)
		 VALUES (?, ?);`,
		link.TaskID().Bytes(),
		link.TagID().Bytes(),
	)
	if err != nil {
		if isTaskTagUniqueConstraint(err) {
			return ports.ErrTaskTagAlreadyExists
		}
		return fmt.Errorf("insert Task-Tag relationship: %w", err)
	}

	return nil
}

func (r *TaskTagRepository) Delete(
	ctx context.Context,
	taskID id.UUID,
	tagID id.UUID,
) error {
	if err := validateTagRepositoryContext(ctx); err != nil {
		return err
	}

	if taskID.IsZero() || tagID.IsZero() {
		return domain.ErrInvalidTaskTagLink
	}

	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM task_tags
		 WHERE task_id = ? AND tag_id = ?;`,
		taskID.Bytes(),
		tagID.Bytes(),
	)
	if err != nil {
		return fmt.Errorf("delete Task-Tag relationship: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect Task-Tag deletion: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskTagNotFound
	}

	return nil
}

func (r *TaskTagRepository) ListTagsByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.Tag, error) {
	if err := validateTagRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskTagLink
	}

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			t.id,
			t.name,
			t.color,
			t.created_at_ms
		 FROM tags AS t
		 INNER JOIN task_tags AS tt ON tt.tag_id = t.id
		 WHERE tt.task_id = ?
		 ORDER BY t.name COLLATE NOCASE, t.id;`,
		taskID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query Tags for Task: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.Tag, 0)

	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, fmt.Errorf("scan Task Tag: %w", err)
		}
		result = append(result, tag)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Task Tags: %w", err)
	}

	return result, nil
}

func (r *TaskTagRepository) ListTaskIDsByTagID(
	ctx context.Context,
	tagID id.UUID,
) ([]id.UUID, error) {
	if err := validateTagRepositoryContext(ctx); err != nil {
		return nil, err
	}
	if tagID.IsZero() {
		return nil, domain.ErrInvalidTagID
	}

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT task_id
		 FROM task_tags
		 WHERE tag_id = ?
		 ORDER BY task_id;`,
		tagID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query Tasks for Tag: %w", err)
	}
	defer rows.Close()

	result := make([]id.UUID, 0)

	for rows.Next() {
		var rawID []byte
		if err := rows.Scan(&rawID); err != nil {
			return nil, fmt.Errorf("scan tagged Task ID: %w", err)
		}

		taskID, err := tagUUIDFromBytes(rawID)
		if err != nil {
			return nil, fmt.Errorf("decode tagged Task ID: %w", err)
		}

		result = append(result, taskID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Tasks for Tag: %w", err)
	}

	return result, nil
}

func isTaskTagUniqueConstraint(err error) bool {
	var sqliteError sqlite3.Error
	if !errors.As(err, &sqliteError) {
		return false
	}

	return sqliteError.ExtendedCode == sqlite3.ErrConstraintUnique ||
		sqliteError.ExtendedCode == sqlite3.ErrConstraintPrimaryKey
}

var _ ports.TaskTagRepository = (*TaskTagRepository)(nil)
