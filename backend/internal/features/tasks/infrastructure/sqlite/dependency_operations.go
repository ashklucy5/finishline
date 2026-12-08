package sqlite

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
)

// CreateAcyclic checks the existing graph and inserts the candidate within
// one writer transaction. FINISHLINE's SQLite writer pool is single-connection,
// so concurrent dependency writes are serialized across this transaction.
func (r *TaskDependencyRepository) CreateAcyclic(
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

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin dependency graph transaction: %w", err)
	}
	defer tx.Rollback()

	const listQuery = `
		SELECT predecessor_task_id, successor_task_id, dependency_type, lag_minutes
		FROM task_dependencies
		ORDER BY predecessor_task_id, successor_task_id;
	`

	rows, err := tx.QueryContext(ctx, listQuery)
	if err != nil {
		return fmt.Errorf("read dependency graph in transaction: %w", err)
	}

	existing := make([]domain.TaskDependency, 0)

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
			_ = rows.Close()
			return fmt.Errorf("scan dependency graph: %w", err)
		}

		predecessorID, err := taskRelationshipUUID(rawPredecessor)
		if err != nil {
			_ = rows.Close()
			return fmt.Errorf("decode dependency predecessor: %w", err)
		}

		successorID, err := taskRelationshipUUID(rawSuccessor)
		if err != nil {
			_ = rows.Close()
			return fmt.Errorf("decode dependency successor: %w", err)
		}

		current, err := domain.NewTaskDependency(
			predecessorID,
			successorID,
			domain.DependencyType(dependencyType),
			lagMinutes,
		)
		if err != nil {
			_ = rows.Close()
			return fmt.Errorf("reconstitute dependency graph edge: %w", err)
		}

		existing = append(existing, *current)
	}

	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate dependency graph: %w", err)
	}

	if err := rows.Close(); err != nil {
		return fmt.Errorf("close dependency graph rows: %w", err)
	}

	if cyclePath := domain.FindDependencyCyclePath(existing, *validated); len(cyclePath) > 0 {
		return domain.NewTaskDependencyCycleError(cyclePath)
	}

	const insertQuery = `
		INSERT INTO task_dependencies (
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(predecessor_task_id, successor_task_id) DO NOTHING;
	`

	result, err := tx.ExecContext(
		ctx,
		insertQuery,
		validated.PredecessorTaskID().Bytes(),
		validated.SuccessorTaskID().Bytes(),
		string(validated.Type()),
		validated.LagMinutes(),
	)
	if err != nil {
		return fmt.Errorf("insert acyclic task dependency: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task dependency insert: %w", err)
	}

	if affected == 0 {
		return ports.ErrTaskDependencyConflict
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit dependency graph transaction: %w", err)
	}

	return nil
}

// Update changes only dependency type and lag. The directed endpoints remain
// unchanged, so the graph's cycle properties cannot change.
func (r *TaskDependencyRepository) Update(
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
		return fmt.Errorf("validate updated task dependency: %w", err)
	}

	const query = `
		UPDATE task_dependencies
		SET dependency_type = ?, lag_minutes = ?
		WHERE predecessor_task_id = ?
		  AND successor_task_id = ?;
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		string(validated.Type()),
		validated.LagMinutes(),
		validated.PredecessorTaskID().Bytes(),
		validated.SuccessorTaskID().Bytes(),
	)
	if err != nil {
		return fmt.Errorf("update task dependency: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect task dependency update: %w", err)
	}

	if affected == 0 {
		return ports.ErrTaskDependencyNotFound
	}

	return nil
}

var (
	_ ports.TaskDependencyUpdater        = (*TaskDependencyRepository)(nil)
	_ ports.TaskDependencyAcyclicCreator = (*TaskDependencyRepository)(nil)
)
