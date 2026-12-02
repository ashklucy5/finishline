package domain

import "errors"

var (
	ErrInvalidProjectID = errors.New(
		"invalid project identifier",
	)

	ErrProjectTitleRequired = errors.New(
		"project title is required",
	)

	ErrInvalidProjectPriority = errors.New(
		"invalid project priority",
	)

	ErrInvalidProjectStatus = errors.New(
		"invalid project status",
	)

	ErrInvalidProjectTransition = errors.New(
		"invalid project status transition",
	)

	ErrInvalidProjectDateRange = errors.New(
		"project target date cannot precede start date",
	)

	ErrInvalidProjectTimezone = errors.New(
		"project timezone is required",
	)

	ErrInvalidProjectTimestamp = errors.New(
		"invalid project timestamp",
	)

	ErrProjectArchived = errors.New(
		"project is archived",
	)

	ErrProjectNotArchived = errors.New(
		"project is not archived",
	)

	ErrInvalidGoalProjectGoalID = errors.New(
		"invalid goal identifier for project association",
	)

	ErrInvalidGoalProjectWeight = errors.New(
		"contribution weight must be a finite non-negative number",
	)
)
