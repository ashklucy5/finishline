package bootstrap

import (
	"context"
	"errors"
	"fmt"

	goalmetricsports "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/ports"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	goalsports "github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// goalReaderAdapter implements the Goal Metrics-owned GoalReader port
// using the public Goals application contract.
type goalReaderAdapter struct {
	service goalsmodule.Service
}

func (a goalReaderAdapter) FindGoal(
	ctx context.Context,
	goalID id.UUID,
) (goalmetricsports.GoalReference, error) {
	if a.service == nil {
		return goalmetricsports.GoalReference{},
			errors.New("goals service is required")
	}

	goal, err := a.service.GetGoal(ctx, goalID)

	if errors.Is(err, goalsports.ErrGoalNotFound) {
		return goalmetricsports.GoalReference{},
			goalmetricsports.ErrGoalNotFound
	}

	if err != nil {
		return goalmetricsports.GoalReference{},
			fmt.Errorf("read parent goal: %w", err)
	}

	if goal == nil {
		return goalmetricsports.GoalReference{},
			errors.New("goals service returned nil goal")
	}

	if goal.ID().IsZero() || goal.ID() != goalID {
		return goalmetricsports.GoalReference{},
			errors.New("goals service returned an invalid goal")
	}

	return goalmetricsports.GoalReference{
		ID:       goal.ID(),
		Archived: goal.IsArchived(),
	}, nil
}

var _ goalmetricsports.GoalReader = goalReaderAdapter{}
