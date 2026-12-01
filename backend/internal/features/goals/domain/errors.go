package domain

import "errors"

var (
	ErrInvalidGoalID = errors.New(
		"invalid goal identifier",
	)

	ErrInvalidGoalAreaID = errors.New(
		"invalid goal life area identifier",
	)

	ErrGoalTitleRequired = errors.New(
		"goal title is required",
	)

	ErrInvalidGoalPriority = errors.New(
		"invalid goal priority",
	)

	ErrInvalidGoalStatus = errors.New(
		"invalid goal status",
	)

	ErrInvalidGoalTransition = errors.New(
		"invalid goal status transition",
	)

	ErrInvalidGoalTargetDate = errors.New(
		"invalid goal target date",
	)

	ErrInvalidGoalTimestamp = errors.New(
		"invalid goal timestamp",
	)

	ErrInvalidGoalRevision = errors.New(
		"invalid goal revision",
	)

	ErrGoalArchived = errors.New(
		"goal is archived",
	)

	ErrGoalNotArchived = errors.New(
		"goal is not archived",
	)
)
