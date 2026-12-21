package domain

import "errors"

var (
	ErrInvalidAvailabilityRuleID = errors.New(
		"invalid availability rule identifier",
	)
	ErrInvalidAvailabilityWeekday = errors.New(
		"invalid availability weekday",
	)
	ErrInvalidAvailabilityTime = errors.New(
		"invalid availability local time",
	)
	ErrInvalidAvailabilityWindow = errors.New(
		"availability end time must be after start time on the same local day",
	)
	ErrInvalidAvailabilityTimeZone = errors.New(
		"invalid availability IANA time zone",
	)
	ErrInvalidAvailabilityDate = errors.New(
		"invalid availability effective date",
	)
	ErrInvalidAvailabilityDateRange = errors.New(
		"availability effective-until date precedes effective-from date",
	)
	ErrInvalidAvailabilityTimestamp = errors.New(
		"invalid availability rule timestamp",
	)
	ErrInvalidAvailabilityRevision = errors.New(
		"invalid availability rule revision",
	)
	ErrAvailabilityRuleArchived = errors.New(
		"availability rule is archived",
	)
	ErrAvailabilityRuleNotArchived = errors.New(
		"availability rule is not archived",
	)
)
