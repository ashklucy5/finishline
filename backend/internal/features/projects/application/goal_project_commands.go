package application

import "github.com/ashklucy5/finishline/backend/internal/shared/id"

// LinkProjectToGoalCommand links an existing Project to an existing Goal.
// A nil contribution weight means the schema's default value of 1.0.
type LinkProjectToGoalCommand struct {
	GoalID             id.UUID
	ProjectID          id.UUID
	ContributionWeight *float64
}

// UnlinkProjectFromGoalCommand removes an existing association.
type UnlinkProjectFromGoalCommand struct {
	GoalID    id.UUID
	ProjectID id.UUID
}

// UpdateGoalProjectWeightCommand changes an association's contribution weight.
// ExpectedContributionWeight provides compare-and-set concurrency protection.
type UpdateGoalProjectWeightCommand struct {
	GoalID                     id.UUID
	ProjectID                  id.UUID
	ExpectedContributionWeight float64
	ContributionWeight         float64
}

// ListGoalProjectLinksByGoalQuery lists Projects associated with a Goal.
type ListGoalProjectLinksByGoalQuery struct {
	GoalID id.UUID
	Limit  int
	Offset int
}

// ListGoalProjectLinksByProjectQuery lists Goals associated with a Project.
type ListGoalProjectLinksByProjectQuery struct {
	ProjectID id.UUID
	Limit     int
	Offset    int
}
