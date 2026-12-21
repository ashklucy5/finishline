package app

import (
	"context"
	"errors"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// TaskDurationBaseline loads the current Task and derives its planning
// estimate. Pass nil history when measured active effort is unavailable.
func (a *Application) TaskDurationBaseline(
	ctx context.Context,
	taskID id.UUID,
	history []estimation.CompletedEffort,
) (estimation.Baseline, error) {
	if ctx == nil {
		return estimation.Baseline{}, errors.New("task duration baseline requires a context")
	}
	if err := ctx.Err(); err != nil {
		return estimation.Baseline{}, err
	}
	if taskID.IsZero() {
		return estimation.Baseline{}, taskdomain.ErrInvalidTaskID
	}
	if a == nil || a.Tasks() == nil {
		return estimation.Baseline{}, errors.New("task service is unavailable")
	}

	task, err := a.Tasks().GetTask(ctx, taskID)
	if err != nil {
		return estimation.Baseline{}, err
	}
	history, err = a.executionHistory(ctx, history)
	if err != nil {
		return estimation.Baseline{}, err
	}
	return estimation.Resolve(task, history)
}
