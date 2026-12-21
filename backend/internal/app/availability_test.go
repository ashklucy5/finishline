package app

import (
	"context"
	"testing"

	availabilitymodule "github.com/ashklucy5/finishline/backend/internal/features/availability"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/availability/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type availabilityRepositoryStub struct{}

func (availabilityRepositoryStub) Create(
	context.Context,
	*domain.AvailabilityRule,
) error {
	return nil
}

func (availabilityRepositoryStub) FindByID(
	context.Context,
	id.UUID,
) (*domain.AvailabilityRule, error) {
	return nil, nil
}

func (availabilityRepositoryStub) List(
	context.Context,
	ports.ListOptions,
) ([]*domain.AvailabilityRule, error) {
	return nil, nil
}

func (availabilityRepositoryStub) Save(
	context.Context,
	*domain.AvailabilityRule,
	int64,
) error {
	return nil
}

var _ ports.Repository = availabilityRepositoryStub{}

func TestAvailabilityCanBeInstalledOnce(t *testing.T) {
	application, _, _ := newTestApplication(t)
	defer application.Close()

	if application.Availability() != nil {
		t.Fatal("Availability should be nil before installation")
	}

	module, err := availabilitymodule.NewModule(
		availabilityRepositoryStub{},
		sharedclock.SystemClock{},
	)
	if err != nil {
		t.Fatalf("construct Availability module: %v", err)
	}

	if err := application.SetAvailability(module.Service()); err != nil {
		t.Fatalf("install Availability service: %v", err)
	}

	if application.Availability() != module.Service() {
		t.Fatal("Availability returned a different service")
	}

	if err := application.SetAvailability(module.Service()); err == nil {
		t.Fatal("second Availability installation should fail")
	}
}

func TestSetAvailabilityRejectsNil(t *testing.T) {
	application, _, _ := newTestApplication(t)
	defer application.Close()

	if err := application.SetAvailability(nil); err == nil {
		t.Fatal("nil Availability service should be rejected")
	}
}

func TestNilApplicationAvailabilityIsSafe(t *testing.T) {
	var application *Application

	if application.Availability() != nil {
		t.Fatal("nil Application should return nil Availability")
	}

	if err := application.SetAvailability(nil); err == nil {
		t.Fatal("nil Application should reject installation")
	}
}
