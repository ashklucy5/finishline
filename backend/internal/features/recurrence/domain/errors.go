package domain

import "errors"

var (
	ErrInvalidSeriesID = errors.New(
		"invalid recurrence series identifier",
	)

	ErrInvalidTemplateTaskID = errors.New(
		"invalid recurrence template Task identifier",
	)

	ErrInvalidSeriesTimestamp = errors.New(
		"invalid recurrence series timestamp",
	)

	ErrInvalidSeriesRevision = errors.New(
		"invalid recurrence series revision",
	)

	ErrInvalidRecurrenceRule = errors.New(
		"invalid recurrence rule",
	)

	ErrInvalidRecurrenceTimeZone = errors.New(
		"invalid recurrence time zone",
	)

	ErrInvalidRecurrenceDate = errors.New(
		"invalid recurrence date",
	)

	ErrInvalidRecurrenceTime = errors.New(
		"invalid recurrence local time",
	)

	ErrInvalidRecurrenceEndDate = errors.New(
		"recurrence end date precedes start date",
	)

	ErrInvalidOccurrenceLimit = errors.New(
		"recurrence occurrence limit must be positive",
	)

	ErrNoScheduledOccurrence = errors.New(
		"recurrence series has no occurrence within its date range",
	)

	ErrSeriesNotActive = errors.New(
		"recurrence series is not active",
	)

	ErrSeriesNotPaused = errors.New(
		"recurrence series is not paused",
	)

	ErrSeriesExhausted = errors.New(
		"recurrence series has no remaining occurrences",
	)

	ErrInvalidOccurrenceTaskID = errors.New(
		"invalid generated occurrence Task identifier",
	)

	ErrInvalidOccurrenceKey = errors.New(
		"invalid recurrence occurrence key",
	)
)
