package projects

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type repositoryStub struct{}

func (repositoryStub) Create(
	context.Context,
	*domain.Project,
) error {
	return nil
}

func (repositoryStub) FindByID(
	context.Context,
	id.UUID,
) (*domain.Project, error) {
	return nil, ports.ErrProjectNotFound
}

func (repositoryStub) List(
	context.Context,
	ports.ListOptions,
) ([]*domain.Project, error) {
	return nil, nil
}

func (repositoryStub) Save(
	context.Context,
	*domain.Project,
	int64,
) error {
	return nil
}

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

var _ ports.Repository = repositoryStub{}
var _ clock.Clock = fixedClock{}

func TestNewModuleRequiresRepository(t *testing.T) {
	_, err := NewModule(
		nil,
		fixedClock{now: time.Now().UTC()},
	)

	if err == nil {
		t.Fatal("expected repository validation error")
	}
}

func TestNewModuleRequiresClock(t *testing.T) {
	_, err := NewModule(
		repositoryStub{},
		nil,
	)

	if err == nil {
		t.Fatal("expected clock validation error")
	}
}

func TestNewModuleConstructsService(t *testing.T) {
	module, err := NewModule(
		repositoryStub{},
		fixedClock{
			now: time.Date(
				2026,
				time.November,
				30,
				12,
				0,
				0,
				0,
				time.UTC,
			),
		},
	)

	if err != nil {
		t.Fatalf("NewModule() error: %v", err)
	}

	if module == nil {
		t.Fatal("module is nil")
	}

	if module.Service() == nil {
		t.Fatal("module service is nil")
	}
}

func TestNilModuleReturnsNilService(t *testing.T) {
	var module *Module

	if module.Service() != nil {
		t.Fatal("nil module should return nil service")
	}
}

func TestModuleServiceCanBeUsedThroughContract(t *testing.T) {
	module, err := NewModule(
		repositoryStub{},
		fixedClock{now: time.Now().UTC()},
	)
	if err != nil {
		t.Fatal(err)
	}

	var service Service = module.Service()

	_, err = service.GetProject(
		context.Background(),
		id.UUID{},
	)

	if !errors.Is(err, domain.ErrInvalidProjectID) {
		t.Fatalf(
			"got %v, want invalid project identifier",
			err,
		)
	}
}
