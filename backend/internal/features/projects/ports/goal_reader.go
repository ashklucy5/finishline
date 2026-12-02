package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrGoalNotFound = errors.New(
	"goal not found",
)

// GoalReference contains the parent Goal information Projects
// needs to validate a Goal-Project association.
type GoalReference struct {
	ID       id.UUID
	Archived bool
}

// GoalReader is the Projects-owned boundary for reading a Goal.
type GoalReader interface {
	FindGoal(
		ctx context.Context,
		goalID id.UUID,
	) (GoalReference, error)
}
