package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrMilestoneNotFound = errors.New(
		"milestone not found",
	)

	ErrMilestoneRevisionConflict = errors.New(
		"milestone revision conflict",
	)

	ErrMilestoneSequenceConflict = errors.New(
		"milestone sequence already exists within project",
	)
)

// ProjectChildListOptions controls listing of milestones and deliverables.
type ProjectChildListOptions struct {
	IncludeArchived bool
	Limit           int
	Offset          int
}

// MilestoneRepository defines persistence operations for milestones.
type MilestoneRepository interface {
	Create(
		ctx context.Context,
		milestone *domain.Milestone,
	) error

	FindByID(
		ctx context.Context,
		milestoneID id.UUID,
	) (*domain.Milestone, error)

	ListByProjectID(
		ctx context.Context,
		projectID id.UUID,
		options ProjectChildListOptions,
	) ([]*domain.Milestone, error)

	Save(
		ctx context.Context,
		milestone *domain.Milestone,
		expectedRevision int64,
	) error
}
