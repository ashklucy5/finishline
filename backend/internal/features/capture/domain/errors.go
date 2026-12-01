package domain

import "errors"

var (
	ErrInvalidCaptureItemID = errors.New(
		"invalid capture item identifier",
	)

	ErrCaptureTextRequired = errors.New(
		"capture text is required",
	)

	ErrInvalidCaptureSource = errors.New(
		"invalid capture source",
	)

	ErrInvalidCaptureStatus = errors.New(
		"invalid capture status",
	)

	ErrInvalidCaptureTransition = errors.New(
		"invalid capture status transition",
	)

	ErrInvalidCaptureTimestamp = errors.New(
		"invalid capture timestamp",
	)
)
