package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrTaskNotFound = errors.New(
		"task not found",
	)

	ErrTaskAlreadyExists = errors.New(
		"task already exists",
	)

	ErrTaskRevisionConflict = errors.New(
		"task revision conflict",
	)
)

// TaskRepository defines persistence operations for Tasks.
//
// FindByID includes archived records so that restoration and
// historical relationship validation remain possible.
//
// Save must use expectedRevision for optimistic concurrency control.
type TaskRepository interface {
	Create(
		ctx context.Context,
		task *domain.Task,
	) error

	FindByID(
		ctx context.Context,
		taskID id.UUID,
	) (*domain.Task, error)

	Save(
		ctx context.Context,
		task *domain.Task,
		expectedRevision int64,
	) error
}
