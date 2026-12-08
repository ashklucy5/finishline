package app

import (
	"errors"

	searchmodule "github.com/ashklucy5/finishline/backend/internal/features/search"
)

func (a *Application) Search() searchmodule.Service {
	if a == nil {
		return nil
	}
	return a.searchService
}

func (a *Application) SetSearch(service searchmodule.Service) error {
	if a == nil {
		return errors.New("application is required")
	}
	if service == nil {
		return errors.New("search service is required")
	}
	if a.searchService != nil {
		return errors.New("search service is already configured")
	}

	a.searchService = service
	return nil
}
