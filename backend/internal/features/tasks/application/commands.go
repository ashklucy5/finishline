package application

import (
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateTaskCommand struct {
	ProjectID    *id.UUID
	LifeAreaID   *id.UUID
	MilestoneID  *id.UUID
	ParentTaskID *id.UUID

	Title       string
	Description string

	Type     domain.TaskType
	Priority domain.TaskPriority

	Estimate *domain.DurationEstimate
	Deadline *domain.Deadline
}

// UpdateTaskCommand uses pointers to distinguish unchanged fields
// from explicitly supplied values. Clear flags explicitly remove
// optional relationships or estimates.
type UpdateTaskCommand struct {
	TaskID           id.UUID
	ExpectedRevision int64

	Title       *string
	Description *string
	Type        *domain.TaskType
	Priority    *domain.TaskPriority

	ProjectID    *id.UUID
	ClearProject bool

	LifeAreaID    *id.UUID
	ClearLifeArea bool

	MilestoneID    *id.UUID
	ClearMilestone bool

	ParentTaskID    *id.UUID
	ClearParentTask bool

	Estimate      *domain.DurationEstimate
	ClearEstimate bool

	Deadline      *domain.Deadline
	ClearDeadline bool
}

type ChangeTaskStatusCommand struct {
	TaskID           id.UUID
	ExpectedRevision int64
	Status           domain.TaskStatus
}

type ArchiveTaskCommand struct {
	TaskID           id.UUID
	ExpectedRevision int64
}

type RestoreTaskCommand struct {
	TaskID           id.UUID
	ExpectedRevision int64
}

// Direct Task-Goal associations.
type LinkTaskGoalCommand struct {
	TaskID id.UUID
	GoalID id.UUID
}

type UnlinkTaskGoalCommand struct {
	TaskID id.UUID
	GoalID id.UUID
}

// Task-Deliverable contributions.
type LinkTaskDeliverableCommand struct {
	TaskID        id.UUID
	DeliverableID id.UUID
	Role          domain.DeliverableContributionRole
}

type UpdateTaskDeliverableRoleCommand struct {
	TaskID        id.UUID
	DeliverableID id.UUID
	Role          domain.DeliverableContributionRole
}

type UnlinkTaskDeliverableCommand struct {
	TaskID        id.UUID
	DeliverableID id.UUID
}

// Task dependencies.
type AddTaskDependencyCommand struct {
	PredecessorTaskID id.UUID
	SuccessorTaskID   id.UUID
	Type              domain.DependencyType
	LagMinutes        int
}

type RemoveTaskDependencyCommand struct {
	PredecessorTaskID id.UUID
	SuccessorTaskID   id.UUID
}
