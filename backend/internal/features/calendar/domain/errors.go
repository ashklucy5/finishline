package domain

import "errors"

var (
	ErrCalendarBlockRequired = errors.New(
		"calendar block is required",
	)
	ErrInvalidCalendarBlockID = errors.New(
		"invalid calendar block identifier",
	)
	ErrCalendarBlockTitleRequired = errors.New(
		"calendar block title is required",
	)
	ErrInvalidCalendarBlockType = errors.New(
		"invalid calendar block type",
	)
	ErrInvalidCalendarBlockSource = errors.New(
		"invalid calendar block source",
	)
	ErrInvalidCalendarBlockWindow = errors.New(
		"calendar block end must be after its start",
	)
	ErrInvalidCalendarBlockTimeZone = errors.New(
		"invalid calendar block IANA time zone",
	)
	ErrInvalidCalendarBlockTimestamp = errors.New(
		"invalid calendar block timestamp",
	)
	ErrInvalidCalendarBlockRevision = errors.New(
		"invalid calendar block revision",
	)
	ErrCalendarBlockArchived = errors.New(
		"calendar block is archived",
	)
	ErrCalendarBlockNotArchived = errors.New(
		"calendar block is not archived",
	)
)
