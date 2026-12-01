package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrGoalNotFound = errors.New(
		"goal not found",
	)

	ErrGoalRevisionConflict = errors.New(
		"goal revision conflict",
	)
)

type ListOptions struct {
	AreaID          *id.UUID
	Status          *domain.Status
	Priority        *domain.Priority
	IncludeArchived bool
	Limit           int
	Offset          int
}

// Repository defines persistence operations for goals.
type Repository interface {
	Create(
		ctx context.Context,
		goal *domain.Goal,
	) error

	FindByID(
		ctx context.Context,
		goalID id.UUID,
	) (*domain.Goal, error)

	List(
		ctx context.Context,
		options ListOptions,
	) ([]*domain.Goal, error)

	// Save persists a changed goal only when the stored revision
	// matches expectedRevision.
	Save(
		ctx context.Context,
		goal *domain.Goal,
		expectedRevision int64,
	) error
}
