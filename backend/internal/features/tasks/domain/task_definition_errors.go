package domain

import "errors"

var (
	ErrInvalidDefinitionItemID = errors.New(
		"invalid definition of done item identifier",
	)

	ErrInvalidDefinitionTaskID = errors.New(
		"invalid definition of done task identifier",
	)

	ErrDefinitionItemTitleRequired = errors.New(
		"definition of done item title is required",
	)

	ErrInvalidDefinitionItemPosition = errors.New(
		"definition of done item position cannot be negative",
	)

	ErrInvalidDefinitionItemStatus = errors.New(
		"invalid definition of done item status",
	)

	ErrDefinitionItemNotOpen = errors.New(
		"definition of done item must be open for this operation",
	)

	ErrDefinitionItemWaiverReasonRequired = errors.New(
		"waiver explanation is required",
	)

	ErrInvalidTaskCompletionMode = errors.New(
		"invalid task completion mode",
	)

	ErrTaskCompletionCriteriaOutstanding = errors.New(
		"required completion criteria remain outstanding",
	)

	ErrTaskCompletionExceptionReasonRequired = errors.New(
		"completion exception explanation is required",
	)

	ErrTaskCompletionExceptionNotRequired = errors.New(
		"completion exceptions are not required",
	)

	ErrTaskCompletionReviewMismatch = errors.New(
		"completion review does not match the task",
	)

	ErrTaskTreeNilTask = errors.New(
		"task tree cannot contain nil tasks",
	)

	ErrTaskTreeDuplicateID = errors.New(
		"task tree contains duplicate task identifiers",
	)

	ErrInvalidTaskCompletionDecisionID = errors.New(
		"invalid task completion decision identifier",
	)

	ErrTaskCompletionLocked = errors.New(
		"definition of done cannot be modified after task completion",
	)

	ErrTaskAlreadyCompleted = errors.New(
		"task is already completed",
	)

	ErrTaskCompletionRequiresReview = errors.New(
		"task completion must go through completion review",
	)
)
