package domain

import "errors"

var (
	ErrInvalidTaskID = errors.New(
		"invalid task identifier",
	)

	ErrInvalidTaskProjectID = errors.New(
		"invalid task project identifier",
	)

	ErrInvalidTaskLifeAreaID = errors.New(
		"invalid task life area identifier",
	)

	ErrInvalidTaskMilestoneID = errors.New(
		"invalid task milestone identifier",
	)

	ErrInvalidTaskParentID = errors.New(
		"invalid task parent identifier",
	)

	ErrTaskTitleRequired = errors.New(
		"task title is required",
	)

	ErrInvalidTaskType = errors.New(
		"invalid task type",
	)

	ErrInvalidTaskStatus = errors.New(
		"invalid task status",
	)

	ErrInvalidTaskPriority = errors.New(
		"task priority must be between 1 and 5",
	)

	ErrInvalidTaskTransition = errors.New(
		"invalid task status transition",
	)

	ErrInvalidTaskTimestamp = errors.New(
		"invalid task timestamp",
	)

	ErrTaskArchived = errors.New(
		"task is archived",
	)

	ErrTaskNotArchived = errors.New(
		"task is not archived",
	)

	ErrInvalidDurationEstimate = errors.New(
		"invalid duration estimate",
	)

	ErrInvalidDeadline = errors.New(
		"invalid task deadline",
	)

	ErrInvalidDeadlineKind = errors.New(
		"deadline must be hard or flexible",
	)

	ErrInvalidDeadlineBoundary = errors.New(
		"flexible deadline boundary cannot precede the target date",
	)

	ErrInvalidTaskHierarchy = errors.New(
		"invalid task hierarchy",
	)
)
