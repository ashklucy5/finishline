package sqlite

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
)

func (r *Repository) List(
	ctx context.Context,
	options ports.TaskListOptions,
) ([]*domain.Task, error) {
	if ctx == nil {
		return nil, errors.New("task context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if options.Limit < 1 || options.Limit > 200 {
		return nil, errors.New("task page size must be between 1 and 200")
	}
	if options.Offset < 0 {
		return nil, errors.New("task offset cannot be negative")
	}
	if options.ProjectID != nil && options.ProjectID.IsZero() {
		return nil, domain.ErrInvalidTaskProjectID
	}
	if options.LifeAreaID != nil && options.LifeAreaID.IsZero() {
		return nil, domain.ErrInvalidTaskLifeAreaID
	}
	if options.ParentTaskID != nil && options.ParentTaskID.IsZero() {
		return nil, domain.ErrInvalidTaskParentID
	}
	if options.Status != nil && !options.Status.IsValid() {
		return nil, domain.ErrInvalidTaskStatus
	}
	if options.Type != nil && !options.Type.IsValid() {
		return nil, domain.ErrInvalidTaskType
	}

	var query strings.Builder
	query.WriteString("SELECT ")
	query.WriteString(taskColumns)
	query.WriteString(" FROM tasks WHERE 1 = 1")

	args := make([]any, 0, 9)

	if !options.IncludeArchived {
		query.WriteString(" AND deleted_at_ms IS NULL")
	}
	if options.ProjectID != nil {
		query.WriteString(" AND project_id = ?")
		args = append(args, options.ProjectID.Bytes())
	}
	if options.LifeAreaID != nil {
		query.WriteString(" AND life_area_id = ?")
		args = append(args, options.LifeAreaID.Bytes())
	}
	if options.ParentTaskID != nil {
		query.WriteString(" AND parent_task_id = ?")
		args = append(args, options.ParentTaskID.Bytes())
	}
	if options.Status != nil {
		query.WriteString(" AND status = ?")
		args = append(args, string(*options.Status))
	}
	if options.Type != nil {
		query.WriteString(" AND task_type = ?")
		args = append(args, string(*options.Type))
	}

	query.WriteString(" ORDER BY updated_at_ms DESC, id ASC LIMIT ? OFFSET ?;")
	args = append(args, options.Limit, options.Offset)

	rows, err := r.db.QueryContext(ctx, query.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	items := make([]*domain.Task, 0)

	for rows.Next() {
		item, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("scan task list item: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate task list: %w", err)
	}

	return items, nil
}

var _ ports.TaskListRepository = (*Repository)(nil)
