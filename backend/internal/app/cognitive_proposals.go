package app

import (
	"errors"

	cognitiveapplication "github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive/application"
)

// CognitiveProposals exposes durable proposal review and decision workflows.
func (a *Application) CognitiveProposals() *cognitiveapplication.Service {
	if a == nil {
		return nil
	}
	return a.cognitiveProposals
}

// SetCognitiveProposals installs the cognitive proposal service during bootstrap.
func (a *Application) SetCognitiveProposals(
	service *cognitiveapplication.Service,
) error {
	if a == nil {
		return errors.New("application is required")
	}
	if service == nil {
		return errors.New("cognitive proposal service is required")
	}
	if a.cognitiveProposals != nil {
		return errors.New("cognitive proposal service is already configured")
	}

	a.cognitiveProposals = service
	return nil
}
