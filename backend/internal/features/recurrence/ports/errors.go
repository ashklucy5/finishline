package ports

import "errors"

var (
	ErrSeriesNotFound = errors.New(
		"recurrence series not found",
	)

	ErrSeriesAlreadyExists = errors.New(
		"recurrence series already exists",
	)

	ErrSeriesRevisionConflict = errors.New(
		"recurrence series revision conflict",
	)

	ErrOccurrenceNotFound = errors.New(
		"recurrence occurrence not found",
	)

	ErrOccurrenceAlreadyExists = errors.New(
		"recurrence occurrence already exists",
	)

	ErrTemplateTaskNotFound = errors.New(
		"recurrence template Task not found",
	)

	ErrTemplateTaskArchived = errors.New(
		"recurrence template Task is archived",
	)

	ErrTaskNotFound = errors.New(
		"occurrence Task not found",
	)

	ErrTaskArchived = errors.New(
		"occurrence Task is archived",
	)
)
