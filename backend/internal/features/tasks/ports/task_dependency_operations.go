package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

// TaskDependencyUpdater changes dependency type and lag.
type TaskDependencyUpdater interface {
	Update(ctx context.Context, dependency *domain.TaskDependency) error
}

// TaskDependencyAcyclicCreator atomically validates and creates a dependency.
type TaskDependencyAcyclicCreator interface {
	CreateAcyclic(ctx context.Context, dependency *domain.TaskDependency) error
}
