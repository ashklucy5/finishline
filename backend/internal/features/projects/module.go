package projects

import (
	"context"

	projectapp "github.com/ashklucy5/finishline/backend/internal/features/projects/application"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Public domain contracts.
type Project = domain.Project
type Status = domain.Status
type Priority = domain.Priority

type GoalProjectLink = domain.GoalProjectLink

type Milestone = domain.Milestone
type Deliverable = domain.Deliverable

type MilestoneStatus = domain.MilestoneStatus
type DeliverableStatus = domain.DeliverableStatus

type MilestoneReference = ports.MilestoneReference

// Public Projects application commands and queries.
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

// Public Milestone commands and queries.
type CreateMilestoneCommand = projectapp.CreateMilestoneCommand
type UpdateMilestoneCommand = projectapp.UpdateMilestoneCommand
type ChangeMilestoneStatusCommand = projectapp.ChangeMilestoneStatusCommand
type ArchiveMilestoneCommand = projectapp.ArchiveMilestoneCommand
type RestoreMilestoneCommand = projectapp.RestoreMilestoneCommand
type ListMilestonesQuery = projectapp.ListMilestonesQuery

// Public Deliverable commands and queries.
type CreateDeliverableCommand = projectapp.CreateDeliverableCommand
type UpdateDeliverableCommand = projectapp.UpdateDeliverableCommand
type ChangeDeliverableStatusCommand = projectapp.ChangeDeliverableStatusCommand
type ArchiveDeliverableCommand = projectapp.ArchiveDeliverableCommand
type RestoreDeliverableCommand = projectapp.RestoreDeliverableCommand
type ListDeliverablesByProjectQuery = projectapp.ListDeliverablesByProjectQuery
type ListDeliverablesByMilestoneQuery = projectapp.ListDeliverablesByMilestoneQuery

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

// PlanningService defines the public Milestone and Deliverable contract.
type PlanningService interface {
	CreateMilestone(
		context.Context,
		CreateMilestoneCommand,
	) (*Milestone, error)

	GetMilestone(
		context.Context,
		id.UUID,
	) (*Milestone, error)

	FindMilestone(
		context.Context,
		id.UUID,
	) (MilestoneReference, error)

	ListMilestones(
		context.Context,
		ListMilestonesQuery,
	) ([]*Milestone, error)

	UpdateMilestone(
		context.Context,
		UpdateMilestoneCommand,
	) (*Milestone, error)

	ChangeMilestoneStatus(
		context.Context,
		ChangeMilestoneStatusCommand,
	) (*Milestone, error)

	ArchiveMilestone(
		context.Context,
		ArchiveMilestoneCommand,
	) (*Milestone, error)

	RestoreMilestone(
		context.Context,
		RestoreMilestoneCommand,
	) (*Milestone, error)

	CreateDeliverable(
		context.Context,
		CreateDeliverableCommand,
	) (*Deliverable, error)

	GetDeliverable(
		context.Context,
		id.UUID,
	) (*Deliverable, error)

	ListDeliverablesByProject(
		context.Context,
		ListDeliverablesByProjectQuery,
	) ([]*Deliverable, error)

	ListDeliverablesByMilestone(
		context.Context,
		ListDeliverablesByMilestoneQuery,
	) ([]*Deliverable, error)

	UpdateDeliverable(
		context.Context,
		UpdateDeliverableCommand,
	) (*Deliverable, error)

	ChangeDeliverableStatus(
		context.Context,
		ChangeDeliverableStatusCommand,
	) (*Deliverable, error)

	ArchiveDeliverable(
		context.Context,
		ArchiveDeliverableCommand,
	) (*Deliverable, error)

	RestoreDeliverable(
		context.Context,
		RestoreDeliverableCommand,
	) (*Deliverable, error)
}

// Module owns construction of Projects and its related application services.
type Module struct {
	service            Service
	goalProjectService GoalProjectService
	planningService    PlanningService
}

// Compile-time contract verification.
var (
	_ Service            = (*projectapp.Service)(nil)
	_ GoalProjectService = (*projectapp.GoalProjectService)(nil)
	_ PlanningService    = (*projectapp.PlanningService)(nil)
)

// NewModule constructs the existing Projects feature.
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

// NewModuleWithPlanningAndGoalProjects constructs all three Projects
// application services while preserving the existing constructors.
func NewModuleWithPlanningAndGoalProjects(
	repository ports.Repository,
	associations ports.GoalProjectRepository,
	goals ports.GoalReader,
	milestones ports.MilestoneRepository,
	deliverables ports.DeliverableRepository,
	clock sharedclock.Clock,
) (*Module, error) {
	module, err := NewModuleWithGoalProjects(
		repository,
		associations,
		goals,
		clock,
	)
	if err != nil {
		return nil, err
	}

	planningService, err := projectapp.NewPlanningService(
		repository,
		milestones,
		deliverables,
		clock,
	)
	if err != nil {
		return nil, err
	}

	module.planningService = planningService

	return module, nil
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

// Planning exposes milestone and deliverable operations.
func (m *Module) Planning() PlanningService {
	if m == nil {
		return nil
	}

	return m.planningService
}
