package domain

import "errors"

var (
	ErrInvalidGoalMetricID = errors.New(
		"invalid goal metric identifier",
	)

	ErrInvalidGoalMetricGoalID = errors.New(
		"invalid goal metric goal identifier",
	)

	ErrGoalMetricNameRequired = errors.New(
		"goal metric name is required",
	)

	ErrInvalidGoalMetricDirection = errors.New(
		"invalid goal metric direction",
	)

	ErrInvalidGoalMetricValue = errors.New(
		"goal metric values must be finite numbers",
	)

	ErrInvalidGoalMetricBaseline = errors.New(
		"invalid goal metric baseline for direction",
	)

	ErrInvalidGoalMetricMaintainRange = errors.New(
		"invalid goal metric maintain range",
	)

	ErrGoalMetricCurrentValueRequired = errors.New(
		"goal metric current value is required for maintain direction",
	)

	ErrInvalidGoalMetricTimestamp = errors.New(
		"invalid goal metric timestamp",
	)

	ErrInvalidGoalMetricRevision = errors.New(
		"invalid goal metric revision",
	)
)
