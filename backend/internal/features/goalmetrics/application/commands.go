package application

import (
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// CreateGoalMetricCommand describes a new metric attached to an existing goal.
type CreateGoalMetricCommand struct {
	GoalID           id.UUID
	Name             string
	TargetValue      float64
	CurrentValue     *float64
	BaselineValue    *float64
	Unit             string
	Direction        domain.Direction
	MaintainMinValue *float64
	MaintainMaxValue *float64
}

// UpdateGoalMetricCommand changes a metric definition using optimistic concurrency.
// The current measurement is changed only through RecordGoalMetricMeasurement.
type UpdateGoalMetricCommand struct {
	MetricID         id.UUID
	ExpectedRevision int64
	Name             string
	TargetValue      float64
	BaselineValue    *float64
	Unit             string
	Direction        domain.Direction
	MaintainMinValue *float64
	MaintainMaxValue *float64
}

// RecordGoalMetricMeasurementCommand records the latest metric measurement.
type RecordGoalMetricMeasurementCommand struct {
	MetricID         id.UUID
	ExpectedRevision int64
	Value            float64
}

// ListGoalMetricsQuery requests a paginated list for one goal.
type ListGoalMetricsQuery struct {
	GoalID id.UUID
	Limit  int
	Offset int
}
