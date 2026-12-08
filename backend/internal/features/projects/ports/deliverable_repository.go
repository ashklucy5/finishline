package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrDeliverableNotFound = errors.New(
		"deliverable not found",
	)

	ErrDeliverableRevisionConflict = errors.New(
		"deliverable revision conflict",
	)

	ErrDeliverableMilestoneProjectMismatch = errors.New(
		"deliverable milestone belongs to a different project",
	)
)

// DeliverableRepository defines persistence operations for deliverables.
type DeliverableRepository interface {
	Create(
		ctx context.Context,
		deliverable *domain.Deliverable,
	) error

	FindByID(
		ctx context.Context,
		deliverableID id.UUID,
	) (*domain.Deliverable, error)

	ListByProjectID(
		ctx context.Context,
		projectID id.UUID,
		options ProjectChildListOptions,
	) ([]*domain.Deliverable, error)

	ListByMilestoneID(
		ctx context.Context,
		milestoneID id.UUID,
		options ProjectChildListOptions,
	) ([]*domain.Deliverable, error)

	Save(
		ctx context.Context,
		deliverable *domain.Deliverable,
		expectedRevision int64,
	) error
}
