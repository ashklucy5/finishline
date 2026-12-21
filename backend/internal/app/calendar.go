package app

import (
	"errors"

	calendarmodule "github.com/ashklucy5/finishline/backend/internal/features/calendar"
)

// Calendar exposes the calendar block application service.
func (a *Application) Calendar() calendarmodule.Service {
	if a == nil {
		return nil
	}

	return a.calendarService
}

// SetCalendar installs the calendar block service during bootstrap.
func (a *Application) SetCalendar(
	service calendarmodule.Service,
) error {
	if a == nil {
		return errors.New("application is required")
	}
	if service == nil {
		return errors.New("calendar service is required")
	}
	if a.calendarService != nil {
		return errors.New("calendar service is already configured")
	}

	a.calendarService = service
	return nil
}
