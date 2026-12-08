package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskListOptions struct {
	ProjectID       *id.UUID
	LifeAreaID      *id.UUID
	ParentTaskID    *id.UUID
	Status          *domain.TaskStatus
	Type            *domain.TaskType
	IncludeArchived bool
	Limit           int
	Offset          int
}

type TaskListRepository interface {
	List(ctx context.Context, options TaskListOptions) ([]*domain.Task, error)
}
