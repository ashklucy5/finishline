package app

import (
	"context"
	"testing"

	calendarmodule "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	calendardomain "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	calendarports "github.com/ashklucy5/finishline/backend/internal/features/calendar/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type calendarRepositoryStub struct{}

func (calendarRepositoryStub) Create(
	context.Context,
	*calendardomain.CalendarBlock,
) error {
	return nil
}

func (calendarRepositoryStub) FindByID(
	context.Context,
	id.UUID,
) (*calendardomain.CalendarBlock, error) {
	return nil, nil
}

func (calendarRepositoryStub) List(
	context.Context,
	calendarports.ListOptions,
) ([]*calendardomain.CalendarBlock, error) {
	return nil, nil
}

func (calendarRepositoryStub) Save(
	context.Context,
	*calendardomain.CalendarBlock,
	int64,
) error {
	return nil
}

var _ calendarports.Repository = calendarRepositoryStub{}

func TestSetCalendarInstallsServiceOnce(t *testing.T) {
	module, err := calendarmodule.NewModule(
		calendarRepositoryStub{},
		sharedclock.SystemClock{},
	)
	if err != nil {
		t.Fatalf("construct Calendar module: %v", err)
	}

	application := &Application{}

	if application.Calendar() != nil {
		t.Fatal("Calendar should be nil before installation")
	}

	if err := application.SetCalendar(module.Service()); err != nil {
		t.Fatalf("install Calendar service: %v", err)
	}

	if application.Calendar() != module.Service() {
		t.Fatal("Calendar returned a different service")
	}

	if err := application.SetCalendar(module.Service()); err == nil {
		t.Fatal("second Calendar installation should fail")
	}
}

func TestSetCalendarRejectsNilService(t *testing.T) {
	application := &Application{}

	if err := application.SetCalendar(nil); err == nil {
		t.Fatal("nil Calendar service should be rejected")
	}
}

func TestNilApplicationCalendarIsSafe(t *testing.T) {
	var application *Application

	if application.Calendar() != nil {
		t.Fatal("nil Application should return nil Calendar")
	}

	if err := application.SetCalendar(nil); err == nil {
		t.Fatal("nil Application should reject Calendar installation")
	}
}
