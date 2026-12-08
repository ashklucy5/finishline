package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskReference struct {
	ID       id.UUID
	Archived bool
}

// TaskReader provides read-only Task validation.
// The Tags feature does not own or modify Tasks.
type TaskReader interface {
	FindTask(
		ctx context.Context,
		taskID id.UUID,
	) (TaskReference, error)
}
