package domain

import "errors"

var (
	ErrInvalidTagID = errors.New(
		"invalid tag identifier",
	)

	ErrTagNameRequired = errors.New(
		"tag name is required",
	)

	ErrInvalidTagTimestamp = errors.New(
		"invalid tag timestamp",
	)

	ErrInvalidTaskTagLink = errors.New(
		"invalid task-tag relationship",
	)
)
