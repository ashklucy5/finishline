package bootstrap

import (
	"context"
	"errors"
	"fmt"

	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	goalsports "github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	projectports "github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// projectGoalReaderAdapter implements the Projects-owned GoalReader port
// through the public Goals application contract.
type projectGoalReaderAdapter struct {
	service goalsmodule.Service
}

func (a projectGoalReaderAdapter) FindGoal(
	ctx context.Context,
	goalID id.UUID,
) (projectports.GoalReference, error) {
	if a.service == nil {
		return projectports.GoalReference{},
			errors.New("goals service is required")
	}

	goal, err := a.service.GetGoal(ctx, goalID)

	if errors.Is(err, goalsports.ErrGoalNotFound) {
		return projectports.GoalReference{},
			projectports.ErrGoalNotFound
	}

	if err != nil {
		return projectports.GoalReference{},
			fmt.Errorf("read associated goal: %w", err)
	}

	if goal == nil {
		return projectports.GoalReference{},
			errors.New("goals service returned nil goal")
	}

	if goal.ID().IsZero() || goal.ID() != goalID {
		return projectports.GoalReference{},
			errors.New("goals service returned an invalid goal")
	}

	return projectports.GoalReference{
		ID:       goal.ID(),
		Archived: goal.IsArchived(),
	}, nil
}

var _ projectports.GoalReader = projectGoalReaderAdapter{}
