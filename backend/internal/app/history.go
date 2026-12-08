package app

import (
	"errors"

	historymodule "github.com/ashklucy5/finishline/backend/internal/features/history"
)

func (a *Application) History() historymodule.Service {
	if a == nil {
		return nil
	}
	return a.historyService
}

func (a *Application) SetHistory(service historymodule.Service) error {
	if a == nil {
		return errors.New("application is required")
	}
	if service == nil {
		return errors.New("history service is required")
	}
	if a.historyService != nil {
		return errors.New("history service is already configured")
	}

	a.historyService = service
	return nil
}
