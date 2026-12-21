package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrInvalidService = errors.New(
	"cognitive proposal service is not configured",
)

type Service struct {
	repository cognitive.ProposalRepository
}

func NewService(
	repository cognitive.ProposalRepository,
) (*Service, error) {
	if repository == nil {
		return nil, ErrInvalidService
	}

	return &Service{
		repository: repository,
	}, nil
}

func (s *Service) SaveProposal(
	ctx context.Context,
	taskID id.UUID,
	proposal cognitive.Proposal,
) error {
	if err := s.validate(ctx); err != nil {
		return err
	}

	if err := s.repository.SaveProposal(
		ctx,
		taskID,
		proposal,
	); err != nil {
		return fmt.Errorf("save cognitive proposal: %w", err)
	}

	return nil
}

func (s *Service) PendingProposals(
	ctx context.Context,
	taskID id.UUID,
) ([]cognitive.PendingProposal, error) {
	if err := s.validate(ctx); err != nil {
		return nil, err
	}

	proposals, err := s.repository.ListPendingProposals(
		ctx,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("list cognitive proposals: %w", err)
	}

	return proposals, nil
}

func (s *Service) LoadProposal(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
) (cognitive.Proposal, error) {
	if err := s.validate(ctx); err != nil {
		return cognitive.Proposal{}, err
	}

	proposal, err := s.repository.LoadProposal(
		ctx,
		taskID,
		digest,
	)
	if err != nil {
		return cognitive.Proposal{}, fmt.Errorf("load cognitive proposal: %w", err)
	}

	return proposal, nil
}

func (s *Service) DecideProposal(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
	command cognitive.DecisionCommand,
) (cognitive.DecisionResult, error) {
	if err := s.validate(ctx); err != nil {
		return cognitive.DecisionResult{}, err
	}

	if digest == ([32]byte{}) || command.ExpectedDigest != digest {
		return cognitive.DecisionResult{}, cognitive.ErrProposalDigest
	}

	result, err := s.repository.DecideProposal(
		ctx,
		taskID,
		digest,
		command,
	)
	if err != nil {
		return cognitive.DecisionResult{}, fmt.Errorf(
			"commit cognitive proposal decision: %w",
			err,
		)
	}

	return result, nil
}

func (s *Service) Decision(
	ctx context.Context,
	taskID id.UUID,
	digest [32]byte,
) (cognitive.DecisionReceipt, error) {
	if err := s.validate(ctx); err != nil {
		return cognitive.DecisionReceipt{}, err
	}

	receipt, err := s.repository.LoadDecision(
		ctx,
		taskID,
		digest,
	)
	if err != nil {
		return cognitive.DecisionReceipt{}, fmt.Errorf(
			"load cognitive decision: %w",
			err,
		)
	}

	return receipt, nil
}

func (s *Service) Decisions(
	ctx context.Context,
	taskID id.UUID,
) ([]cognitive.DecisionReceipt, error) {
	if err := s.validate(ctx); err != nil {
		return nil, err
	}

	receipts, err := s.repository.ListDecisions(
		ctx,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("list cognitive decisions: %w", err)
	}

	return receipts, nil
}

func (s *Service) validate(
	ctx context.Context,
) error {
	if s == nil || s.repository == nil {
		return ErrInvalidService
	}
	if ctx == nil {
		return errors.New("cognitive proposal context cannot be nil")
	}
	return ctx.Err()
}
