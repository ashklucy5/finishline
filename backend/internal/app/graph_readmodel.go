package app

import (
	"errors"

	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
)

// GraphReadModel exposes the Project graph read model and layout service.
func (a *Application) GraphReadModel() *graphreadmodel.Service {
	if a == nil {
		return nil
	}

	return a.graphReadModel
}

// SetGraphReadModel installs the Project graph read model during bootstrap.
func (a *Application) SetGraphReadModel(
	service *graphreadmodel.Service,
) error {
	if a == nil {
		return errors.New("application is required")
	}

	if service == nil {
		return errors.New("Project graph read model service is required")
	}

	if a.graphReadModel != nil {
		return errors.New(
			"Project graph read model service is already configured",
		)
	}

	a.graphReadModel = service
	return nil
}
