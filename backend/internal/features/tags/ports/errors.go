package ports

import "errors"

var (
	ErrTagNotFound = errors.New(
		"tag not found",
	)

	ErrTagAlreadyExists = errors.New(
		"tag already exists",
	)

	ErrTaskTagAlreadyExists = errors.New(
		"task-tag relationship already exists",
	)

	ErrTaskTagNotFound = errors.New(
		"task-tag relationship not found",
	)

	ErrTaskNotFound = errors.New(
		"task not found",
	)

	ErrTaskArchived = errors.New(
		"task is archived",
	)
)
