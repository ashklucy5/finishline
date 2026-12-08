package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrMilestoneReaderNotFound = errors.New(
	"milestone not found",
)

// MilestoneReference contains the milestone information
// another feature needs for relationship validation.
type MilestoneReference struct {
	ID        id.UUID
	ProjectID id.UUID
	Archived  bool
}

// MilestoneReader provides read-only milestone access
// without exposing the Projects domain implementation.
type MilestoneReader interface {
	FindMilestone(
		ctx context.Context,
		milestoneID id.UUID,
	) (MilestoneReference, error)
}
