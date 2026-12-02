package projects

import (
	"context"

	projectapp "github.com/ashklucy5/finishline/backend/internal/features/projects/application"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Public domain contract.
type Project = domain.Project
type Status = domain.Status
type Priority = domain.Priority
type GoalProjectLink = domain.GoalProjectLink

// Public project application commands and queries.
type CreateProjectCommand = projectapp.CreateProjectCommand
type UpdateProjectCommand = projectapp.UpdateProjectCommand
type ChangeProjectStatusCommand = projectapp.ChangeProjectStatusCommand
type ArchiveProjectCommand = projectapp.ArchiveProjectCommand
type RestoreProjectCommand = projectapp.RestoreProjectCommand
type ListProjectsQuery = projectapp.ListProjectsQuery

// Public Goal-Project association commands and queries.
type LinkProjectToGoalCommand = projectapp.LinkProjectToGoalCommand
type UnlinkProjectFromGoalCommand = projectapp.UnlinkProjectFromGoalCommand
type UpdateGoalProjectWeightCommand = projectapp.UpdateGoalProjectWeightCommand
type ListGoalProjectLinksByGoalQuery = projectapp.ListGoalProjectLinksByGoalQuery
type ListGoalProjectLinksByProjectQuery = projectapp.ListGoalProjectLinksByProjectQuery

// Service defines the existing public Projects application contract.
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

// GoalProjectService defines the public Goal-Project association contract.
// It is separate from Projects.Service to preserve existing consumers.
type GoalProjectService interface {
	LinkProjectToGoal(
		ctx context.Context,
		command LinkProjectToGoalCommand,
	) (*GoalProjectLink, error)

	UnlinkProjectFromGoal(
		ctx context.Context,
		command UnlinkProjectFromGoalCommand,
	) error

	UpdateContributionWeight(
		ctx context.Context,
		command UpdateGoalProjectWeightCommand,
	) (*GoalProjectLink, error)

	ListGoalProjectLinksByGoal(
		ctx context.Context,
		query ListGoalProjectLinksByGoalQuery,
	) ([]*GoalProjectLink, error)

	ListGoalProjectLinksByProject(
		ctx context.Context,
		query ListGoalProjectLinksByProjectQuery,
	) ([]*GoalProjectLink, error)
}

// Module owns construction of Projects and its Goal-Project associations.
type Module struct {
	service            Service
	goalProjectService GoalProjectService
}

// Compile-time contract verification.
var (
	_ Service            = (*projectapp.Service)(nil)
	_ GoalProjectService = (*projectapp.GoalProjectService)(nil)
)

// NewModule constructs the existing Projects feature.
// This constructor preserves the original Projects-only behavior.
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

// NewModuleWithGoalProjects constructs Projects with its association service.
func NewModuleWithGoalProjects(
	repository ports.Repository,
	associations ports.GoalProjectRepository,
	goals ports.GoalReader,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := projectapp.NewService(
		repository,
		clock,
	)
	if err != nil {
		return nil, err
	}

	goalProjectService, err := projectapp.NewGoalProjectService(
		repository,
		associations,
		goals,
	)
	if err != nil {
		return nil, err
	}

	return &Module{
		service:            service,
		goalProjectService: goalProjectService,
	}, nil
}

// Service exposes the public Projects application contract.
func (m *Module) Service() Service {
	if m == nil {
		return nil
	}

	return m.service
}

// GoalProjects exposes the public association application contract.
func (m *Module) GoalProjects() GoalProjectService {
	if m == nil {
		return nil
	}

	return m.goalProjectService
}
