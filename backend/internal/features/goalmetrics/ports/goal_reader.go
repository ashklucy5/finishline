package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrGoalNotFound = errors.New(
	"goal not found",
)

// GoalReference contains only the parent-goal information required by
// Goal Metrics. It deliberately avoids importing the Goals feature domain.
type GoalReference struct {
	ID       id.UUID
	Archived bool
}

// GoalReader is the Goal Metrics-owned boundary for validating its parent goal.
type GoalReader interface {
	FindGoal(
		ctx context.Context,
		goalID id.UUID,
	) (GoalReference, error)
}
