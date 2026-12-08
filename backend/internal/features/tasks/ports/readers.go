package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type ProjectReference struct {
	ID       id.UUID
	Archived bool
}

type LifeAreaReference struct {
	ID       id.UUID
	Archived bool
}

type GoalReference struct {
	ID       id.UUID
	Archived bool
}

type MilestoneReference struct {
	ID        id.UUID
	ProjectID id.UUID
	Archived  bool
}

type DeliverableReference struct {
	ID          id.UUID
	ProjectID   id.UUID
	MilestoneID *id.UUID
	Archived    bool
}

// ProjectReader provides read-only Project validation.
type ProjectReader interface {
	FindProject(
		ctx context.Context,
		projectID id.UUID,
	) (ProjectReference, error)
}

// LifeAreaReader provides read-only Life Area validation.
type LifeAreaReader interface {
	FindLifeArea(
		ctx context.Context,
		lifeAreaID id.UUID,
	) (LifeAreaReference, error)
}

// GoalReader provides read-only Goal validation.
type GoalReader interface {
	FindGoal(
		ctx context.Context,
		goalID id.UUID,
	) (GoalReference, error)
}

// MilestoneReader provides read-only Milestone validation.
type MilestoneReader interface {
	FindMilestone(
		ctx context.Context,
		milestoneID id.UUID,
	) (MilestoneReference, error)
}

// DeliverableReader provides read-only Deliverable validation.
type DeliverableReader interface {
	FindDeliverable(
		ctx context.Context,
		deliverableID id.UUID,
	) (DeliverableReference, error)
}
