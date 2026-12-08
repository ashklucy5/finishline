package parsing

import (
	"time"
)

// Context supplies the temporal information required for relative
// expressions and local date/time interpretation.
//
// No machine-local timezone or current time is inferred.
type Context struct {
	ReferenceTime time.Time
	Location      *time.Location
}

func (context Context) validateReferenceTime() error {
	if context.ReferenceTime.IsZero() {
		return ErrReferenceTimeRequired
	}

	return nil
}

func (context Context) validateLocation() error {
	if context.Location == nil {
		return ErrLocationRequired
	}

	return nil
}

func (context Context) validateCalendarContext() error {
	if err := context.validateReferenceTime(); err != nil {
		return err
	}

	return context.validateLocation()
}
