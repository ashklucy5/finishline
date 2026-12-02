package application

import "errors"

var (
	ErrGoalProjectGoalNotFound = errors.New(
		"associated goal not found",
	)

	ErrGoalProjectProjectNotFound = errors.New(
		"associated project not found",
	)

	ErrGoalProjectGoalArchived = errors.New(
		"cannot create or modify an association with an archived goal",
	)

	ErrGoalProjectProjectArchived = errors.New(
		"cannot create or modify an association with an archived project",
	)

	ErrInvalidGoalReaderResult = errors.New(
		"goal reader returned an invalid result",
	)

	ErrInvalidProjectRepositoryResult = errors.New(
		"project repository returned an invalid result",
	)

	ErrInvalidGoalProjectRepositoryResult = errors.New(
		"goal-project repository returned an invalid result",
	)

	ErrGoalProjectPageSize = errors.New(
		"association page size must be between 1 and 200",
	)

	ErrGoalProjectOffset = errors.New(
		"association offset cannot be negative",
	)
)
