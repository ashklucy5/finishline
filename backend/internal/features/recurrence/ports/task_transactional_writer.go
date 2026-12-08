package ports

import (
	"context"
	"database/sql"
)

// TaskTransactionalWriter is implemented by the Task persistence adapter.
// The supplied transaction belongs to the recurrence generation operation.
type TaskTransactionalWriter interface {
	CreateInTransaction(
		ctx context.Context,
		tx *sql.Tx,
		task OccurrenceTask,
	) error
}
