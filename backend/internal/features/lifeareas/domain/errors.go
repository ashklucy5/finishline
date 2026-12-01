package domain

import "errors"

var (
	ErrInvalidLifeAreaID = errors.New(
		"invalid life area identifier",
	)

	ErrLifeAreaNameRequired = errors.New(
		"life area name is required",
	)

	ErrInvalidLifeAreaTimestamp = errors.New(
		"invalid life area timestamp",
	)

	ErrInvalidLifeAreaRevision = errors.New(
		"invalid life area revision",
	)

	ErrLifeAreaArchived = errors.New(
		"life area is archived",
	)

	ErrLifeAreaNotArchived = errors.New(
		"life area is not archived",
	)
)
