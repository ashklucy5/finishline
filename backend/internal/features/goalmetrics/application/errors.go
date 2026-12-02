package application

import "errors"

var (
	ErrGoalMetricGoalNotFound = errors.New(
		"goal metric parent goal not found",
	)

	ErrGoalMetricGoalArchived = errors.New(
		"goal metric parent goal is archived",
	)

	ErrInvalidGoalServiceResult = errors.New(
		"goals service returned an invalid result",
	)

	ErrInvalidExpectedGoalMetricRevision = errors.New(
		"expected goal metric revision must be positive",
	)

	ErrGoalMetricPageSize = errors.New(
		"goal metric page size must be between 1 and 200",
	)

	ErrGoalMetricOffset = errors.New(
		"goal metric offset cannot be negative",
	)
)
