package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

// CreateInTransaction inserts a new Task using the caller's transaction.
// The caller owns commit and rollback.
func CreateInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	task *domain.Task,
) error {
	if err := validateTaskRepositoryInput(ctx, task); err != nil {
		return err
	}
	if tx == nil {
		return errors.New("task transaction is required")
	}
	if task.IsArchived() ||
		task.Revision() != 1 ||
		task.Status() != domain.TaskStatusReady {
		return errors.New(
			"transactional Task creation requires a new, ready Task",
		)
	}

	s := task.Snapshot()

	query := `INSERT INTO tasks (
		id, project_id, life_area_id, milestone_id, parent_task_id,
		title, description, task_type, status, priority,
		estimate_minutes, estimate_min_minutes, estimate_max_minutes,
		deadline_kind, due_at_ms, due_date, flexible_until_ms,
		created_at_ms, updated_at_ms, revision, deleted_at_ms
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`

	_, err := tx.ExecContext(
		ctx,
		query,
		s.ID.Bytes(),
		uuidBytes(s.ProjectID),
		uuidBytes(s.LifeAreaID),
		uuidBytes(s.MilestoneID),
		uuidBytes(s.ParentTaskID),
		s.Title,
		s.Description,
		string(s.Type),
		string(s.Status),
		int(s.Priority),
		estimateValue(s.Estimate, estimateLikely),
		estimateValue(s.Estimate, estimateMinimum),
		estimateValue(s.Estimate, estimateMaximum),
		deadlineKind(s.Deadline),
		deadlineValue(s.Deadline, deadlineTimestamp),
		deadlineValue(s.Deadline, deadlineDate),
		deadlineValue(s.Deadline, deadlineFlexibleUntil),
		s.CreatedAt.UTC().UnixMilli(),
		s.UpdatedAt.UTC().UnixMilli(),
		s.Revision,
		nullableTimeMillis(s.DeletedAt),
	)
	if err != nil {
		return fmt.Errorf(
			"insert generated Task %s: %w",
			s.ID.String(),
			err,
		)
	}

	return nil
}
