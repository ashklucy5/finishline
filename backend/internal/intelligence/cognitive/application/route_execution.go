package application

import (
	"context"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// LoadRouteExecution returns the authoritative point-in-time execution
// projection of the latest human-approved route.
func (s *Service) LoadRouteExecution(
	ctx context.Context,
	taskID id.UUID,
) (cognitive.RouteExecution, error) {
	if err := s.validate(ctx); err != nil {
		return cognitive.RouteExecution{}, err
	}

	repository, ok := s.repository.(cognitive.RouteExecutionRepository)
	if !ok {
		return cognitive.RouteExecution{}, ErrRouteRepositoryUnavailable
	}

	result, err := repository.LoadRouteExecution(ctx, taskID)
	if err != nil {
		return cognitive.RouteExecution{}, fmt.Errorf(
			"load approved route execution: %w",
			err,
		)
	}

	return result, nil
}

// RouteSlotPreview is conditional on supplied capacity. It cannot be
// persisted as a schedule commitment or used as execution authorization.
type RouteSlotPreview struct {
	Execution cognitive.RouteExecution
	Decisions []scheduling.SlotDecision
}

// PreviewApprovedRouteSlots loads a fresh authoritative execution snapshot
// and uses the existing allocator to calculate hypothetical placements.
func (s *Service) PreviewApprovedRouteSlots(
	ctx context.Context,
	taskID id.UUID,
	horizon scheduling.Interval,
	free []scheduling.Interval,
	focus scheduling.FocusPolicy,
) (RouteSlotPreview, error) {
	execution, err := s.LoadRouteExecution(ctx, taskID)
	if err != nil {
		return RouteSlotPreview{}, err
	}

	decisions, err := execution.PreviewSlots(
		ctx,
		horizon,
		free,
		focus,
	)
	if err != nil {
		return RouteSlotPreview{}, fmt.Errorf(
			"preview approved route slots: %w",
			err,
		)
	}

	return RouteSlotPreview{
		Execution: execution,
		Decisions: decisions,
	}, nil
}
