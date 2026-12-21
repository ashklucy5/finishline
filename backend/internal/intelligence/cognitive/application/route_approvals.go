package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrRouteRepositoryUnavailable = errors.New(
	"cognitive route approval repository is not configured",
)

func (s *Service) routeRepository(
	ctx context.Context,
) (cognitive.RouteApprovalRepository, error) {
	if err := s.validate(ctx); err != nil {
		return nil, err
	}

	repository, ok := s.repository.(cognitive.RouteApprovalRepository)
	if !ok {
		return nil, ErrRouteRepositoryUnavailable
	}

	return repository, nil
}

func (s *Service) SaveRouteProposal(
	ctx context.Context,
	taskID id.UUID,
	proposal cognitive.RouteProposal,
) error {
	repository, err := s.routeRepository(ctx)
	if err != nil {
		return err
	}

	if err := repository.SaveRouteProposal(
		ctx, taskID, proposal,
	); err != nil {
		return fmt.Errorf("save route proposal: %w", err)
	}

	return nil
}

func (s *Service) LoadRouteApprovals(
	ctx context.Context,
	taskID id.UUID,
) (cognitive.RouteApprovalState, error) {
	repository, err := s.routeRepository(ctx)
	if err != nil {
		return cognitive.RouteApprovalState{}, err
	}

	state, err := repository.LoadRouteApprovals(
		ctx, taskID,
	)
	if err != nil {
		return cognitive.RouteApprovalState{}, fmt.Errorf(
			"load route approvals: %w", err,
		)
	}

	return state, nil
}

func (s *Service) DecideRouteProposal(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
	command cognitive.DecisionCommand,
) (cognitive.RouteDecisionResult, error) {
	repository, err := s.routeRepository(ctx)
	if err != nil {
		return cognitive.RouteDecisionResult{}, err
	}

	result, err := repository.DecideRouteProposal(
		ctx, taskID, digest, command,
	)
	if err != nil {
		return cognitive.RouteDecisionResult{}, fmt.Errorf(
			"decide route proposal: %w", err,
		)
	}

	return result, nil
}

func (s *Service) LatestApprovedRoute(
	ctx context.Context,
	taskID id.UUID,
) (cognitive.RouteRecord, bool, error) {
	state, err := s.LoadRouteApprovals(ctx, taskID)
	if err != nil {
		return cognitive.RouteRecord{}, false, err
	}

	record, exists := state.LatestApproved()

	return record, exists, nil
}
