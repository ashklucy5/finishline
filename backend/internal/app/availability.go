package app

import (
	"errors"

	availabilitymodule "github.com/ashklucy5/finishline/backend/internal/features/availability"
)

// Availability exposes the recurring local-time working-window service.
func (a *Application) Availability() availabilitymodule.Service {
	if a == nil {
		return nil
	}

	return a.availabilityService
}

// SetAvailability installs the Availability feature service during bootstrap.
func (a *Application) SetAvailability(
	service availabilitymodule.Service,
) error {
	if a == nil {
		return errors.New("application is required")
	}
	if service == nil {
		return errors.New("availability service is required")
	}
	if a.availabilityService != nil {
		return errors.New("availability service is already configured")
	}

	a.availabilityService = service
	return nil
}
