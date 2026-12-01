package projects

import (
	"context"

	projectapp "github.com/ashklucy5/finishline/backend/internal/features/projects/application"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Public contract types.
// Consumers use the projects package rather than internal layers.

type Project = domain.Project
type Status = domain.Status
type Priority = domain.Priority

type CreateProjectCommand = projectapp.CreateProjectCommand
type UpdateProjectCommand = projectapp.UpdateProjectCommand
type ChangeProjectStatusCommand = projectapp.ChangeProjectStatusCommand
type ArchiveProjectCommand = projectapp.ArchiveProjectCommand
type RestoreProjectCommand = projectapp.RestoreProjectCommand
type ListProjectsQuery = projectapp.ListProjectsQuery

// Service defines the public application contract of Projects.
type Service interface {
	CreateProject(
		ctx context.Context,
		command CreateProjectCommand,
	) (*Project, error)

	GetProject(
		ctx context.Context,
		projectID id.UUID,
	) (*Project, error)

	ListProjects(
		ctx context.Context,
		query ListProjectsQuery,
	) ([]*Project, error)

	UpdateProject(
		ctx context.Context,
		command UpdateProjectCommand,
	) (*Project, error)

	ChangeProjectStatus(
		ctx context.Context,
		command ChangeProjectStatusCommand,
	) (*Project, error)

	ArchiveProject(
		ctx context.Context,
		command ArchiveProjectCommand,
	) (*Project, error)

	RestoreProject(
		ctx context.Context,
		command RestoreProjectCommand,
	) (*Project, error)
}

// Module owns the construction of the Projects feature.
type Module struct {
	service Service
}

// Compile-time contract verification.
var _ Service = (*projectapp.Service)(nil)

// NewModule constructs the Projects feature using injected dependencies.
func NewModule(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := projectapp.NewService(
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

// Service exposes the public Projects application contract.
func (m *Module) Service() Service {
	if m == nil {
		return nil
	}

	return m.service
}
