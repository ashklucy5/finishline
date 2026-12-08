package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// ------------------------------------------------------------
// TASK-GOAL REPOSITORY
// ------------------------------------------------------------

// TaskGoalLinkRepository persists direct Task-Goal associations.
type TaskGoalLinkRepository struct {
	db *sql.DB
}

func NewTaskGoalLinkRepository(
	db *sql.DB,
) (*TaskGoalLinkRepository, error) {
	if db == nil {
		return nil, errors.New("task-goal database connection is required")
	}

	return &TaskGoalLinkRepository{db: db}, nil
}

func (r *TaskGoalLinkRepository) Create(
	ctx context.Context,
	link *domain.TaskGoalLink,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}
	if link == nil {
		return errors.New("task-goal link cannot be nil")
	}

	validated, err := domain.NewTaskGoalLink(
		link.TaskID(),
		link.GoalID(),
	)
	if err != nil {
		return fmt.Errorf("validate task-goal link: %w", err)
	}

	const query = `
		INSERT INTO task_goal_links (
			task_id,
			goal_id
		)
		VALUES (?, ?)
		ON CONFLICT(task_id, goal_id) DO NOTHING;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		validated.TaskID().Bytes(),
		validated.GoalID().Bytes(),
	)
	if err != nil {
		return fmt.Errorf("insert task-goal link: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task-goal insert: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskGoalLinkConflict
	}

	return nil
}

func (r *TaskGoalLinkRepository) Delete(
	ctx context.Context,
	taskID id.UUID,
	goalID id.UUID,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}
	if taskID.IsZero() || goalID.IsZero() {
		return domain.ErrInvalidTaskGoalLink
	}

	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM task_goal_links
		 WHERE task_id = ? AND goal_id = ?;`,
		taskID.Bytes(),
		goalID.Bytes(),
	)
	if err != nil {
		return fmt.Errorf("delete task-goal link: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task-goal deletion: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskGoalLinkNotFound
	}

	return nil
}

func (r *TaskGoalLinkRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskGoalLink, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskGoalLink
	}

	const query = `
		SELECT task_id, goal_id
		FROM task_goal_links
		WHERE task_id = ?
		ORDER BY goal_id;
	`

	return r.listGoalLinks(ctx, query, taskID.Bytes())
}

func (r *TaskGoalLinkRepository) ListByGoalID(
	ctx context.Context,
	goalID id.UUID,
) ([]*domain.TaskGoalLink, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if goalID.IsZero() {
		return nil, domain.ErrInvalidTaskGoalLink
	}

	const query = `
		SELECT task_id, goal_id
		FROM task_goal_links
		WHERE goal_id = ?
		ORDER BY task_id;
	`

	return r.listGoalLinks(ctx, query, goalID.Bytes())
}

func (r *TaskGoalLinkRepository) listGoalLinks(
	ctx context.Context,
	query string,
	argument []byte,
) ([]*domain.TaskGoalLink, error) {
	rows, err := r.db.QueryContext(ctx, query, argument)
	if err != nil {
		return nil, fmt.Errorf("query task-goal links: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.TaskGoalLink, 0)

	for rows.Next() {
		var rawTaskID, rawGoalID []byte

		if err := rows.Scan(&rawTaskID, &rawGoalID); err != nil {
			return nil, fmt.Errorf("scan task-goal link: %w", err)
		}

		taskID, err := taskRelationshipUUID(rawTaskID)
		if err != nil {
			return nil, fmt.Errorf("decode task-goal task ID: %w", err)
		}

		goalID, err := taskRelationshipUUID(rawGoalID)
		if err != nil {
			return nil, fmt.Errorf("decode task-goal goal ID: %w", err)
		}

		link, err := domain.NewTaskGoalLink(taskID, goalID)
		if err != nil {
			return nil, fmt.Errorf("reconstitute task-goal link: %w", err)
		}

		result = append(result, link)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate task-goal links: %w", err)
	}

	return result, nil
}

// ------------------------------------------------------------
// TASK-DELIVERABLE REPOSITORY
// ------------------------------------------------------------

// TaskDeliverableLinkRepository persists Task-Deliverable contributions.
type TaskDeliverableLinkRepository struct {
	db *sql.DB
}

func NewTaskDeliverableLinkRepository(
	db *sql.DB,
) (*TaskDeliverableLinkRepository, error) {
	if db == nil {
		return nil, errors.New("task-deliverable database connection is required")
	}

	return &TaskDeliverableLinkRepository{db: db}, nil
}

func (r *TaskDeliverableLinkRepository) Create(
	ctx context.Context,
	link *domain.TaskDeliverableLink,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}
	if link == nil {
		return errors.New("task-deliverable link cannot be nil")
	}

	validated, err := domain.NewTaskDeliverableLink(
		link.TaskID(),
		link.DeliverableID(),
		link.Role(),
	)
	if err != nil {
		return fmt.Errorf("validate task-deliverable link: %w", err)
	}

	const query = `
		INSERT INTO task_deliverable_links (
			task_id,
			deliverable_id,
			role
		)
		VALUES (?, ?, ?)
		ON CONFLICT(task_id, deliverable_id) DO NOTHING;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		validated.TaskID().Bytes(),
		validated.DeliverableID().Bytes(),
		string(validated.Role()),
	)
	if err != nil {
		return fmt.Errorf("insert task-deliverable link: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task-deliverable insert: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskDeliverableLinkConflict
	}

	return nil
}

func (r *TaskDeliverableLinkRepository) UpdateRole(
	ctx context.Context,
	taskID id.UUID,
	deliverableID id.UUID,
	role domain.DeliverableContributionRole,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}

	validated, err := domain.NewTaskDeliverableLink(
		taskID,
		deliverableID,
		role,
	)
	if err != nil {
		return err
	}

	const query = `
		UPDATE task_deliverable_links
		SET role = ?
		WHERE task_id = ?
		  AND deliverable_id = ?;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		string(validated.Role()),
		validated.TaskID().Bytes(),
		validated.DeliverableID().Bytes(),
	)
	if err != nil {
		return fmt.Errorf("update task-deliverable role: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task-deliverable role update: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskDeliverableLinkNotFound
	}

	return nil
}

func (r *TaskDeliverableLinkRepository) Delete(
	ctx context.Context,
	taskID id.UUID,
	deliverableID id.UUID,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}

	if _, err := domain.NewTaskDeliverableLink(
		taskID,
		deliverableID,
		domain.DeliverableContributionRequired,
	); err != nil {
		return err
	}

	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM task_deliverable_links
		 WHERE task_id = ? AND deliverable_id = ?;`,
		taskID.Bytes(),
		deliverableID.Bytes(),
	)
	if err != nil {
		return fmt.Errorf("delete task-deliverable link: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task-deliverable deletion: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskDeliverableLinkNotFound
	}

	return nil
}

func (r *TaskDeliverableLinkRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskDeliverableLink, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskDeliverableLink
	}

	const query = `
		SELECT task_id, deliverable_id, role
		FROM task_deliverable_links
		WHERE task_id = ?
		ORDER BY deliverable_id;
	`

	return r.listDeliverableLinks(ctx, query, taskID.Bytes())
}

func (r *TaskDeliverableLinkRepository) ListByDeliverableID(
	ctx context.Context,
	deliverableID id.UUID,
) ([]*domain.TaskDeliverableLink, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if deliverableID.IsZero() {
		return nil, domain.ErrInvalidTaskDeliverableLink
	}

	const query = `
		SELECT task_id, deliverable_id, role
		FROM task_deliverable_links
		WHERE deliverable_id = ?
		ORDER BY task_id;
	`

	return r.listDeliverableLinks(ctx, query, deliverableID.Bytes())
}

func (r *TaskDeliverableLinkRepository) listDeliverableLinks(
	ctx context.Context,
	query string,
	argument []byte,
) ([]*domain.TaskDeliverableLink, error) {
	rows, err := r.db.QueryContext(ctx, query, argument)
	if err != nil {
		return nil, fmt.Errorf("query task-deliverable links: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.TaskDeliverableLink, 0)

	for rows.Next() {
		var (
			rawTaskID        []byte
			rawDeliverableID []byte
			role             string
		)

		if err := rows.Scan(
			&rawTaskID,
			&rawDeliverableID,
			&role,
		); err != nil {
			return nil, fmt.Errorf("scan task-deliverable link: %w", err)
		}

		taskID, err := taskRelationshipUUID(rawTaskID)
		if err != nil {
			return nil, fmt.Errorf("decode task-deliverable task ID: %w", err)
		}

		deliverableID, err := taskRelationshipUUID(rawDeliverableID)
		if err != nil {
			return nil, fmt.Errorf("decode deliverable ID: %w", err)
		}

		link, err := domain.NewTaskDeliverableLink(
			taskID,
			deliverableID,
			domain.DeliverableContributionRole(role),
		)
		if err != nil {
			return nil, fmt.Errorf("reconstitute task-deliverable link: %w", err)
		}

		result = append(result, link)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate task-deliverable links: %w", err)
	}

	return result, nil
}

// ------------------------------------------------------------
// TASK DEPENDENCY REPOSITORY
// ------------------------------------------------------------

// TaskDependencyRepository persists directed Task dependencies.
type TaskDependencyRepository struct {
	db *sql.DB
}

func NewTaskDependencyRepository(
	db *sql.DB,
) (*TaskDependencyRepository, error) {
	if db == nil {
		return nil, errors.New("task dependency database connection is required")
	}

	return &TaskDependencyRepository{db: db}, nil
}

func (r *TaskDependencyRepository) Create(
	ctx context.Context,
	dependency *domain.TaskDependency,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}
	if dependency == nil {
		return errors.New("task dependency cannot be nil")
	}

	snapshot := dependency.Snapshot()

	validated, err := domain.NewTaskDependency(
		snapshot.PredecessorTaskID,
		snapshot.SuccessorTaskID,
		snapshot.Type,
		snapshot.LagMinutes,
	)
	if err != nil {
		return fmt.Errorf("validate task dependency: %w", err)
	}

	const query = `
		INSERT INTO task_dependencies (
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(predecessor_task_id, successor_task_id) DO NOTHING;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		validated.PredecessorTaskID().Bytes(),
		validated.SuccessorTaskID().Bytes(),
		string(validated.Type()),
		validated.LagMinutes(),
	)
	if err != nil {
		return fmt.Errorf("insert task dependency: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task dependency insert: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskDependencyConflict
	}

	return nil
}

func (r *TaskDependencyRepository) Delete(
	ctx context.Context,
	predecessorTaskID id.UUID,
	successorTaskID id.UUID,
) error {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return err
	}

	if _, err := domain.NewTaskDependency(
		predecessorTaskID,
		successorTaskID,
		domain.DependencyFinishToStart,
		0,
	); err != nil {
		return err
	}

	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM task_dependencies
		 WHERE predecessor_task_id = ?
		   AND successor_task_id = ?;`,
		predecessorTaskID.Bytes(),
		successorTaskID.Bytes(),
	)
	if err != nil {
		return fmt.Errorf("delete task dependency: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task dependency deletion: %w", err)
	}
	if affected == 0 {
		return ports.ErrTaskDependencyNotFound
	}

	return nil
}

// ListByTaskID returns incoming and outgoing dependencies.
func (r *TaskDependencyRepository) ListByTaskID(
	ctx context.Context,
	taskID id.UUID,
) ([]*domain.TaskDependency, error) {
	if err := validateTaskRelationshipContext(ctx); err != nil {
		return nil, err
	}
	if taskID.IsZero() {
		return nil, domain.ErrInvalidTaskDependencyID
	}

	const query = `
		SELECT
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		FROM task_dependencies
		WHERE predecessor_task_id = ?
		   OR successor_task_id = ?
		ORDER BY predecessor_task_id, successor_task_id;
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		taskID.Bytes(),
		taskID.Bytes(),
	)
	if err != nil {
		return nil, fmt.Errorf("query task dependencies: %w", err)
	}
	defer rows.Close()

	result := make([]*domain.TaskDependency, 0)

	for rows.Next() {
		var (
			rawPredecessor []byte
			rawSuccessor   []byte
			dependencyType string
			lagMinutes     int
		)

		if err := rows.Scan(
			&rawPredecessor,
			&rawSuccessor,
			&dependencyType,
			&lagMinutes,
		); err != nil {
			return nil, fmt.Errorf("scan task dependency: %w", err)
		}

		predecessorID, err := taskRelationshipUUID(rawPredecessor)
		if err != nil {
			return nil, fmt.Errorf("decode predecessor ID: %w", err)
		}

		successorID, err := taskRelationshipUUID(rawSuccessor)
		if err != nil {
			return nil, fmt.Errorf("decode successor ID: %w", err)
		}

		dependency, err := domain.NewTaskDependency(
			predecessorID,
			successorID,
			domain.DependencyType(dependencyType),
			lagMinutes,
		)
		if err != nil {
			return nil, fmt.Errorf("reconstitute task dependency: %w", err)
		}

		result = append(result, dependency)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate task dependencies: %w", err)
	}

	return result, nil
}

// ------------------------------------------------------------
// SHARED HELPERS
// ------------------------------------------------------------

func validateTaskRelationshipContext(
	ctx context.Context,
) error {
	if ctx == nil {
		return errors.New("task relationship context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return nil
}

func taskRelationshipUUID(raw []byte) (id.UUID, error) {
	var value id.UUID

	if len(raw) != len(value) {
		return value, fmt.Errorf(
			"invalid UUID binary length: got %d, want %d",
			len(raw),
			len(value),
		)
	}

	copy(value[:], raw)

	if value.IsZero() {
		return value, errors.New("zero UUID is not valid")
	}

	return value, nil
}

// Compile-time repository contract verification.
var (
	_ ports.TaskGoalLinkRepository        = (*TaskGoalLinkRepository)(nil)
	_ ports.TaskDeliverableLinkRepository = (*TaskDeliverableLinkRepository)(nil)
	_ ports.TaskDependencyRepository      = (*TaskDependencyRepository)(nil)
)
