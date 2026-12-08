package ports

import "errors"

var (
	ErrDefinitionItemNotFound = errors.New(
		"definition of done item not found",
	)

	ErrDefinitionItemAlreadyExists = errors.New(
		"definition of done item already exists",
	)

	ErrDefinitionItemRevisionConflict = errors.New(
		"definition of done item revision conflict",
	)

	ErrTaskCompletionRevisionConflict = errors.New(
		"task completion checklist changed during completion review",
	)
)
