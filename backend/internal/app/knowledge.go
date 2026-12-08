package app

import (
	"errors"
	"io"

	knowledgemodule "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
)

// Knowledge exposes project/task Notes, Project decisions and encrypted
// attachment metadata through the application boundary.
func (a *Application) Knowledge() knowledgemodule.Service {
	if a == nil {
		return nil
	}
	return a.knowledgeService
}

// SetKnowledge installs the Knowledge module and transfers ownership of the
// encrypted attachment store to the Application lifecycle.
func (a *Application) SetKnowledge(
	service knowledgemodule.Service,
	attachmentStore io.Closer,
) error {
	if a == nil {
		return errors.New("application is required")
	}
	if service == nil {
		return errors.New("knowledge service is required")
	}
	if a.knowledgeService != nil {
		return errors.New("knowledge service is already configured")
	}

	a.knowledgeService = service
	a.attachmentStore = attachmentStore

	return nil
}
