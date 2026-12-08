package tasks

import (
	"context"

	taskapplication "github.com/ashklucy5/finishline/backend/internal/features/tasks/application"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Task = domain.Task
type TaskType = domain.TaskType
type TaskStatus = domain.TaskStatus
type TaskPriority = domain.TaskPriority
type DurationEstimate = domain.DurationEstimate
type Deadline = domain.Deadline
type DeadlineKind = domain.DeadlineKind

type TaskGoalLink = domain.TaskGoalLink
type TaskDeliverableLink = domain.TaskDeliverableLink
type TaskDependency = domain.TaskDependency
type DependencyType = domain.DependencyType
type DeliverableContributionRole = domain.DeliverableContributionRole

type DefinitionOfDoneItem = domain.DefinitionOfDoneItem
type DefinitionItemStatus = domain.DefinitionItemStatus
type TaskCompletionMode = domain.TaskCompletionMode
type TaskCompletionDecision = domain.TaskCompletionDecision
type TaskCompletionReview = domain.TaskCompletionReview
type TaskCompletionResult = taskapplication.TaskCompletionResult

const (
	TaskTypeTask  = domain.TaskTypeTask
	TaskTypeHabit = domain.TaskTypeHabit
	TaskTypeEvent = domain.TaskTypeEvent

	TaskStatusReady      = domain.TaskStatusReady
	TaskStatusInProgress = domain.TaskStatusInProgress
	TaskStatusOnHold     = domain.TaskStatusOnHold
	TaskStatusCompleted  = domain.TaskStatusCompleted
	TaskStatusCancelled  = domain.TaskStatusCancelled

	TaskPriority1 = domain.TaskPriority1
	TaskPriority2 = domain.TaskPriority2
	TaskPriority3 = domain.TaskPriority3
	TaskPriority4 = domain.TaskPriority4
	TaskPriority5 = domain.TaskPriority5

	DeadlineHard     = domain.DeadlineHard
	DeadlineFlexible = domain.DeadlineFlexible

	DependencyFinishToStart  = domain.DependencyFinishToStart
	DependencyStartToStart   = domain.DependencyStartToStart
	DependencyFinishToFinish = domain.DependencyFinishToFinish
	DependencyStartToFinish  = domain.DependencyStartToFinish

	DeliverableContributionRequired   = domain.DeliverableContributionRequired
	DeliverableContributionSupporting = domain.DeliverableContributionSupporting

	DefinitionItemOpen      = domain.DefinitionItemOpen
	DefinitionItemCompleted = domain.DefinitionItemCompleted
	DefinitionItemWaived    = domain.DefinitionItemWaived

	TaskCompletionNormal         = domain.TaskCompletionNormal
	TaskCompletionWithExceptions = domain.TaskCompletionWithExceptions
)

type CreateTaskCommand = taskapplication.CreateTaskCommand
type ListTasksQuery = taskapplication.ListTasksQuery
type UpdateTaskCommand = taskapplication.UpdateTaskCommand
type ChangeTaskStatusCommand = taskapplication.ChangeTaskStatusCommand
type ArchiveTaskCommand = taskapplication.ArchiveTaskCommand
type RestoreTaskCommand = taskapplication.RestoreTaskCommand

type LinkTaskGoalCommand = taskapplication.LinkTaskGoalCommand
type UnlinkTaskGoalCommand = taskapplication.UnlinkTaskGoalCommand
type LinkTaskDeliverableCommand = taskapplication.LinkTaskDeliverableCommand
type UpdateTaskDeliverableRoleCommand = taskapplication.UpdateTaskDeliverableRoleCommand
type UnlinkTaskDeliverableCommand = taskapplication.UnlinkTaskDeliverableCommand
type AddTaskDependencyCommand = taskapplication.AddTaskDependencyCommand
type RemoveTaskDependencyCommand = taskapplication.RemoveTaskDependencyCommand

type CreateDefinitionItemCommand = taskapplication.CreateDefinitionItemCommand
type UpdateDefinitionItemCommand = taskapplication.UpdateDefinitionItemCommand
type CompleteDefinitionItemCommand = taskapplication.CompleteDefinitionItemCommand
type WaiveDefinitionItemCommand = taskapplication.WaiveDefinitionItemCommand
type ReopenDefinitionItemCommand = taskapplication.ReopenDefinitionItemCommand
type ReviewTaskCompletionQuery = taskapplication.ReviewTaskCompletionQuery
type CompleteTaskCommand = taskapplication.CompleteTaskCommand

type Service interface {
	CreateTask(context.Context, CreateTaskCommand) (*Task, error)
	ListTasks(context.Context, ListTasksQuery) ([]*Task, error)
	GetTask(context.Context, id.UUID) (*Task, error)
	UpdateTask(context.Context, UpdateTaskCommand) (*Task, error)
	ChangeTaskStatus(context.Context, ChangeTaskStatusCommand) (*Task, error)
	ArchiveTask(context.Context, ArchiveTaskCommand) (*Task, error)
	RestoreTask(context.Context, RestoreTaskCommand) (*Task, error)
}

type RelationshipService interface {
	LinkTaskGoal(context.Context, LinkTaskGoalCommand) (*TaskGoalLink, error)
	UnlinkTaskGoal(context.Context, UnlinkTaskGoalCommand) error
	ListTaskGoals(context.Context, id.UUID) ([]*TaskGoalLink, error)
	ListTasksByGoal(context.Context, id.UUID) ([]*TaskGoalLink, error)

	LinkTaskDeliverable(context.Context, LinkTaskDeliverableCommand) (*TaskDeliverableLink, error)
	UpdateTaskDeliverableRole(context.Context, UpdateTaskDeliverableRoleCommand) error
	UnlinkTaskDeliverable(context.Context, UnlinkTaskDeliverableCommand) error
	ListTaskDeliverables(context.Context, id.UUID) ([]*TaskDeliverableLink, error)
	ListTasksByDeliverable(context.Context, id.UUID) ([]*TaskDeliverableLink, error)

	AddTaskDependency(context.Context, AddTaskDependencyCommand) (*TaskDependency, error)
	RemoveTaskDependency(context.Context, RemoveTaskDependencyCommand) error
	ListTaskDependencies(context.Context, id.UUID) ([]*TaskDependency, error)
}

type DefinitionOfDoneService interface {
	CreateItem(context.Context, CreateDefinitionItemCommand) (*DefinitionOfDoneItem, error)
	ListItems(context.Context, id.UUID) ([]*DefinitionOfDoneItem, error)
	UpdateItem(context.Context, UpdateDefinitionItemCommand) (*DefinitionOfDoneItem, error)
	CompleteItem(context.Context, CompleteDefinitionItemCommand) (*DefinitionOfDoneItem, error)
	WaiveItem(context.Context, WaiveDefinitionItemCommand) (*DefinitionOfDoneItem, error)
	ReopenItem(context.Context, ReopenDefinitionItemCommand) (*DefinitionOfDoneItem, error)
	ReviewTask(context.Context, ReviewTaskCompletionQuery) (TaskCompletionReview, error)
}

type CompletionService interface {
	ReviewTaskCompletion(context.Context, ReviewTaskCompletionQuery) (TaskCompletionReview, error)
	CompleteTask(context.Context, CompleteTaskCommand) (*TaskCompletionResult, error)
	ListDecisions(context.Context, id.UUID) ([]*TaskCompletionDecision, error)
}

type Module struct {
	service       Service
	relationships RelationshipService
	definition    DefinitionOfDoneService
	completion    CompletionService
}

var (
	_ Service                 = (*taskapplication.TaskService)(nil)
	_ RelationshipService     = (*taskapplication.RelationshipService)(nil)
	_ DefinitionOfDoneService = (*taskapplication.DefinitionOfDoneService)(nil)
	_ CompletionService       = (*taskapplication.TaskCompletionService)(nil)
)

func NewModule(
	taskRepository ports.TaskRepository,
	projectReader ports.ProjectReader,
	lifeAreaReader ports.LifeAreaReader,
	milestoneReader ports.MilestoneReader,
	goalReader ports.GoalReader,
	deliverableReader ports.DeliverableReader,
	goalLinks ports.TaskGoalLinkRepository,
	deliverableLinks ports.TaskDeliverableLinkRepository,
	dependencies ports.TaskDependencyRepository,
	definitionRepository ports.DefinitionOfDoneRepository,
	completionRepository ports.TaskCompletionRepository,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := taskapplication.NewTaskService(
		taskRepository,
		projectReader,
		lifeAreaReader,
		milestoneReader,
		clock,
	)
	if err != nil {
		return nil, err
	}

	relationships, err := taskapplication.NewRelationshipService(
		taskRepository,
		goalReader,
		deliverableReader,
		goalLinks,
		deliverableLinks,
		dependencies,
	)
	if err != nil {
		return nil, err
	}

	definition, err := taskapplication.NewDefinitionOfDoneService(
		taskRepository,
		definitionRepository,
		clock,
	)
	if err != nil {
		return nil, err
	}

	completion, err := taskapplication.NewTaskCompletionService(
		taskRepository,
		definitionRepository,
		completionRepository,
		clock,
	)
	if err != nil {
		return nil, err
	}

	return &Module{
		service:       service,
		relationships: relationships,
		definition:    definition,
		completion:    completion,
	}, nil
}

func (m *Module) Service() Service {
	if m == nil {
		return nil
	}
	return m.service
}

func (m *Module) Relationships() RelationshipService {
	if m == nil {
		return nil
	}
	return m.relationships
}

func (m *Module) DefinitionOfDone() DefinitionOfDoneService {
	if m == nil {
		return nil
	}
	return m.definition
}

func (m *Module) Completion() CompletionService {
	if m == nil {
		return nil
	}
	return m.completion
}
