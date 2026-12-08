package domain

import "errors"

var (
	ErrInvalidMilestoneID = errors.New(
		"invalid milestone identifier",
	)

	ErrInvalidMilestoneProjectID = errors.New(
		"invalid milestone project identifier",
	)

	ErrMilestoneTitleRequired = errors.New(
		"milestone title is required",
	)

	ErrInvalidMilestoneStatus = errors.New(
		"invalid milestone status",
	)

	ErrInvalidMilestoneTransition = errors.New(
		"invalid milestone status transition",
	)

	ErrInvalidMilestoneTimestamp = errors.New(
		"invalid milestone timestamp",
	)

	ErrMilestoneArchived = errors.New(
		"milestone is archived",
	)

	ErrMilestoneNotArchived = errors.New(
		"milestone is not archived",
	)
)
