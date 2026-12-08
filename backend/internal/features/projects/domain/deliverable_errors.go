package domain

import "errors"

var (
	ErrInvalidDeliverableID = errors.New(
		"invalid deliverable identifier",
	)

	ErrInvalidDeliverableProjectID = errors.New(
		"invalid deliverable project identifier",
	)

	ErrInvalidDeliverableMilestoneID = errors.New(
		"invalid deliverable milestone identifier",
	)

	ErrDeliverableTitleRequired = errors.New(
		"deliverable title is required",
	)

	ErrInvalidDeliverableStatus = errors.New(
		"invalid deliverable status",
	)

	ErrInvalidDeliverableTransition = errors.New(
		"invalid deliverable status transition",
	)

	ErrInvalidDeliverableTimestamp = errors.New(
		"invalid deliverable timestamp",
	)

	ErrDeliverableArchived = errors.New(
		"deliverable is archived",
	)

	ErrDeliverableNotArchived = errors.New(
		"deliverable is not archived",
	)
)
