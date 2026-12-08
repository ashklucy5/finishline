package ports

import "errors"

var (
	ErrTaskDependencyNotFound = errors.New(
		"task dependency not found",
	)

	ErrTaskDependencyConflict = errors.New(
		"task dependency already exists",
	)

	ErrTaskGoalLinkNotFound = errors.New(
		"task-goal relationship not found",
	)

	ErrTaskGoalLinkConflict = errors.New(
		"task-goal relationship already exists",
	)

	ErrTaskDeliverableLinkNotFound = errors.New(
		"task-deliverable relationship not found",
	)

	ErrTaskDeliverableLinkConflict = errors.New(
		"task-deliverable relationship already exists",
	)
)
