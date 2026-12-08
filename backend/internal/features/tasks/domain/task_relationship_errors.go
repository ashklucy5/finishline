package domain

import "errors"

var (
	ErrInvalidTaskDependencyID = errors.New(
		"invalid task dependency identifier",
	)

	ErrInvalidTaskDependency = errors.New(
		"invalid task dependency",
	)

	ErrInvalidTaskDependencyType = errors.New(
		"invalid task dependency type",
	)

	ErrInvalidTaskDependencyLag = errors.New(
		"task dependency lag cannot be negative",
	)

	ErrTaskDependencySelfReference = errors.New(
		"a task cannot depend on itself",
	)

	ErrTaskDependencyAlreadyExists = errors.New(
		"task dependency already exists",
	)

	ErrTaskDependencyCycle = errors.New(
		"task dependency would create a cycle",
	)

	ErrInvalidTaskGoalLink = errors.New(
		"invalid task-goal relationship",
	)

	ErrTaskGoalLinkAlreadyExists = errors.New(
		"task-goal relationship already exists",
	)

	ErrInvalidTaskDeliverableLink = errors.New(
		"invalid task-deliverable relationship",
	)

	ErrInvalidTaskDeliverableRole = errors.New(
		"invalid deliverable contribution role",
	)

	ErrTaskDeliverableLinkAlreadyExists = errors.New(
		"task-deliverable relationship already exists",
	)

	ErrTaskParentNotFound = errors.New(
		"parent task not found",
	)

	ErrTaskParentArchived = errors.New(
		"parent task is archived",
	)

	ErrTaskParentProjectMismatch = errors.New(
		"parent and child tasks must belong to the same project",
	)

	ErrTaskParentMismatch = errors.New(
		"task parent reference does not match",
	)

	ErrTaskHierarchyCycle = errors.New(
		"task hierarchy would create a cycle",
	)
)
