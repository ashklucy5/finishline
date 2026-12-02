package domain

import (
	"math"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// GoalProjectLink represents the association between a Goal and a Project.
//
// The relationship is many-to-many:
// - One Goal may have multiple Projects.
// - One Project may support multiple Goals.
//
// ContributionWeight is non-negative and has no artificial upper limit.
// The default value of 1.0 is applied by the application service.
type GoalProjectLink struct {
	goalID             id.UUID
	projectID          id.UUID
	contributionWeight float64
}

// NewGoalProjectLink constructs a validated Goal-Project association.
func NewGoalProjectLink(
	goalID id.UUID,
	projectID id.UUID,
	contributionWeight float64,
) (*GoalProjectLink, error) {
	if goalID.IsZero() {
		return nil, ErrInvalidGoalProjectGoalID
	}

	if projectID.IsZero() {
		return nil, ErrInvalidProjectID
	}

	if math.IsNaN(contributionWeight) ||
		math.IsInf(contributionWeight, 0) ||
		contributionWeight < 0 {
		return nil, ErrInvalidGoalProjectWeight
	}

	// Normalize negative zero to positive zero.
	if contributionWeight == 0 {
		contributionWeight = 0
	}

	return &GoalProjectLink{
		goalID:             goalID,
		projectID:          projectID,
		contributionWeight: contributionWeight,
	}, nil
}

// GoalID returns the associated Goal identifier.
func (link *GoalProjectLink) GoalID() id.UUID {
	return link.goalID
}

// ProjectID returns the associated Project identifier.
func (link *GoalProjectLink) ProjectID() id.UUID {
	return link.projectID
}

// ContributionWeight returns the relationship's contribution weight.
func (link *GoalProjectLink) ContributionWeight() float64 {
	return link.contributionWeight
}
