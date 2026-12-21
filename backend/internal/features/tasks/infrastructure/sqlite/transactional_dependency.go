package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

// CreateDependencyInTransaction inserts a previously validated
// dependency into the caller's transaction.
//
// The caller must validate the complete graph before calling this
// method. Reviewed proposal approval only connects newly created
// tasks belonging to its validated project graph.
func CreateDependencyInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	dependency *domain.TaskDependency,
) error {
	if ctx == nil || tx == nil {
		return errors.New(
			"dependency transaction is required",
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if dependency == nil || !dependency.IsValid() {
		return errors.New(
			"valid task dependency is required",
		)
	}

	_, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO task_dependencies (
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		)
		VALUES (?, ?, ?, ?);
		`,
		dependency.PredecessorTaskID().Bytes(),
		dependency.SuccessorTaskID().Bytes(),
		string(dependency.Type()),
		dependency.LagMinutes(),
	)
	if err != nil {
		return fmt.Errorf(
			"persist approved dependency: %w",
			err,
		)
	}

	return nil
}
