package application

import "errors"

var (
	ErrPlanningProjectArchived = errors.New(
		"cannot modify planning records under an archived project",
	)

	ErrPlanningMilestoneProjectMismatch = errors.New(
		"milestone does not belong to the specified project",
	)

	ErrPlanningInvalidRepositoryResult = errors.New(
		"planning repository returned an invalid result",
	)

	ErrPlanningPageSize = errors.New(
		"planning page size must be between 1 and 200",
	)

	ErrPlanningOffset = errors.New(
		"planning offset cannot be negative",
	)
)
