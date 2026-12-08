package domain

import "errors"

var (
	ErrTaskProjectNotFound = errors.New(
		"task project not found",
	)

	ErrTaskProjectArchived = errors.New(
		"task project is archived",
	)

	ErrTaskLifeAreaNotFound = errors.New(
		"task life area not found",
	)

	ErrTaskLifeAreaArchived = errors.New(
		"task life area is archived",
	)

	ErrTaskMilestoneNotFound = errors.New(
		"task milestone not found",
	)

	ErrTaskMilestoneArchived = errors.New(
		"task milestone is archived",
	)

	ErrTaskMilestoneProjectMismatch = errors.New(
		"task milestone belongs to a different project",
	)

	ErrTaskGoalNotFound = errors.New(
		"task goal not found",
	)

	ErrTaskGoalArchived = errors.New(
		"task goal is archived",
	)

	ErrTaskDeliverableNotFound = errors.New(
		"task deliverable not found",
	)

	ErrTaskDeliverableArchived = errors.New(
		"task deliverable is archived",
	)

	ErrTaskDeliverableProjectMismatch = errors.New(
		"task and deliverable belong to different projects",
	)

	ErrTaskReaderUnavailable = errors.New(
		"required task relationship reader is unavailable",
	)
)
