package lifeareas

import (
	"context"

	lifeareaapp "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/application"
	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Public domain contract.
type LifeArea = domain.LifeArea

// Public application commands and queries.
type CreateLifeAreaCommand = lifeareaapp.CreateLifeAreaCommand
type UpdateLifeAreaCommand = lifeareaapp.UpdateLifeAreaCommand
type ArchiveLifeAreaCommand = lifeareaapp.ArchiveLifeAreaCommand
type RestoreLifeAreaCommand = lifeareaapp.RestoreLifeAreaCommand
type ListLifeAreasQuery = lifeareaapp.ListLifeAreasQuery

// Service defines the public application contract of Life Areas.
type Service interface {
	CreateLifeArea(
		ctx context.Context,
		command CreateLifeAreaCommand,
	) (*LifeArea, error)

	GetLifeArea(
		ctx context.Context,
		areaID id.UUID,
	) (*LifeArea, error)

	ListLifeAreas(
		ctx context.Context,
		query ListLifeAreasQuery,
	) ([]*LifeArea, error)

	UpdateLifeArea(
		ctx context.Context,
		command UpdateLifeAreaCommand,
	) (*LifeArea, error)

	ArchiveLifeArea(
		ctx context.Context,
		command ArchiveLifeAreaCommand,
	) (*LifeArea, error)

	RestoreLifeArea(
		ctx context.Context,
		command RestoreLifeAreaCommand,
	) (*LifeArea, error)
}

type Module struct {
	service Service
}

var _ Service = (*lifeareaapp.Service)(nil)

// NewModule constructs the Life Areas module using injected dependencies.
func NewModule(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := lifeareaapp.NewService(
		repository,
		clock,
	)
	if err != nil {
		return nil, err
	}

	return &Module{
		service: service,
	}, nil
}

// Service exposes the public application contract.
func (m *Module) Service() Service {
	if m == nil {
		return nil
	}

	return m.service
}
