package app

import (
	"errors"

	proposalapproval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
)

// ProposalApproval exposes the deterministic proposal approval use case.
func (a *Application) ProposalApproval() *proposalapproval.Service {
	if a == nil {
		return nil
	}
	return a.proposalApproval
}

// SetProposalApproval installs the proposal approval use case during bootstrap.
func (a *Application) SetProposalApproval(service *proposalapproval.Service) error {
	if a == nil {
		return errors.New("application is required")
	}
	if service == nil {
		return errors.New("proposal approval service is required")
	}
	if a.proposalApproval != nil {
		return errors.New("proposal approval service is already configured")
	}

	a.proposalApproval = service
	return nil
}
