package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrGoalProjectLinkNotFound = errors.New(
		"goal-project association not found",
	)

	ErrGoalProjectLinkAlreadyExists = errors.New(
		"goal-project association already exists",
	)

	ErrGoalProjectWeightConflict = errors.New(
		"goal-project contribution weight conflict",
	)
)

// AssociationListOptions controls pagination of association queries.
type AssociationListOptions struct {
	Limit  int
	Offset int
}

// GoalProjectRepository owns persistence of the goal_projects table.
type GoalProjectRepository interface {
	Create(
		ctx context.Context,
		link *domain.GoalProjectLink,
	) error

	Find(
		ctx context.Context,
		goalID id.UUID,
		projectID id.UUID,
	) (*domain.GoalProjectLink, error)

	Delete(
		ctx context.Context,
		goalID id.UUID,
		projectID id.UUID,
	) error

	// UpdateContributionWeight uses the existing stored weight as
	// an optimistic comparison value. The schema has no association
	// revision column, so this operation uses compare-and-set.
	UpdateContributionWeight(
		ctx context.Context,
		goalID id.UUID,
		projectID id.UUID,
		expectedWeight float64,
		newWeight float64,
	) error

	ListByGoalID(
		ctx context.Context,
		goalID id.UUID,
		options AssociationListOptions,
	) ([]*domain.GoalProjectLink, error)

	ListByProjectID(
		ctx context.Context,
		projectID id.UUID,
		options AssociationListOptions,
	) ([]*domain.GoalProjectLink, error)
}
