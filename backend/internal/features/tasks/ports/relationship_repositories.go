package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// TaskDependencyRepository persists directed task dependencies.
type TaskDependencyRepository interface {
	Create(
		ctx context.Context,
		dependency *domain.TaskDependency,
	) error

	Delete(
		ctx context.Context,
		predecessorTaskID id.UUID,
		successorTaskID id.UUID,
	) error
	// ListByTaskID returns every dependency where taskID is
	// either the predecessor or the successor.
	ListByTaskID(
		ctx context.Context,
		taskID id.UUID,
	) ([]*domain.TaskDependency, error)
}

// TaskGoalLinkRepository persists direct Task-Goal associations.
type TaskGoalLinkRepository interface {
	Create(
		ctx context.Context,
		link *domain.TaskGoalLink,
	) error

	Delete(
		ctx context.Context,
		taskID id.UUID,
		goalID id.UUID,
	) error

	ListByTaskID(
		ctx context.Context,
		taskID id.UUID,
	) ([]*domain.TaskGoalLink, error)

	ListByGoalID(
		ctx context.Context,
		goalID id.UUID,
	) ([]*domain.TaskGoalLink, error)
}

// TaskDeliverableLinkRepository persists Task-Deliverable contributions.
type TaskDeliverableLinkRepository interface {
	Create(
		ctx context.Context,
		link *domain.TaskDeliverableLink,
	) error

	UpdateRole(
		ctx context.Context,
		taskID id.UUID,
		deliverableID id.UUID,
		role domain.DeliverableContributionRole,
	) error

	Delete(
		ctx context.Context,
		taskID id.UUID,
		deliverableID id.UUID,
	) error

	ListByTaskID(
		ctx context.Context,
		taskID id.UUID,
	) ([]*domain.TaskDeliverableLink, error)

	ListByDeliverableID(
		ctx context.Context,
		deliverableID id.UUID,
	) ([]*domain.TaskDeliverableLink, error)
}
