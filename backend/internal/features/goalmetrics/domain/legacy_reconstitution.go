package domain

import "strings"

// ReconstituteGoalMetricFromStorage restores a metric from persisted state,
// including legacy increase/decrease rows whose original schema did not store
// a baseline. Such rows remain explicitly unconfigured until the user supplies
// a real baseline. New metrics must still use NewGoalMetric, which requires
// complete configuration.
func ReconstituteGoalMetricFromStorage(
	snapshot Snapshot,
) (*GoalMetric, error) {
	if snapshot.BaselineValue != nil ||
		(snapshot.Direction != DirectionIncrease &&
			snapshot.Direction != DirectionDecrease) {
		return ReconstituteGoalMetric(snapshot)
	}

	if snapshot.ID.IsZero() {
		return nil, ErrInvalidGoalMetricID
	}
	if snapshot.GoalID.IsZero() {
		return nil, ErrInvalidGoalMetricGoalID
	}
	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidGoalMetricTimestamp
	}
	if snapshot.Revision < 1 {
		return nil, ErrInvalidGoalMetricRevision
	}

	name := strings.TrimSpace(snapshot.Name)
	unit := strings.TrimSpace(snapshot.Unit)

	if name == "" {
		return nil, ErrGoalMetricNameRequired
	}
	if !snapshot.Direction.IsValid() {
		return nil, ErrInvalidGoalMetricDirection
	}
	if !isFinite(snapshot.TargetValue) ||
		!isFinite(snapshot.CurrentValue) {
		return nil, ErrInvalidGoalMetricValue
	}
	if snapshot.MaintainMinValue != nil ||
		snapshot.MaintainMaxValue != nil {
		return nil, ErrInvalidGoalMetricBaseline
	}

	return &GoalMetric{
		id:               snapshot.ID,
		goalID:           snapshot.GoalID,
		name:             name,
		targetValue:      snapshot.TargetValue,
		currentValue:     snapshot.CurrentValue,
		baselineValue:    nil,
		unit:             unit,
		direction:        snapshot.Direction,
		maintainMinValue: nil,
		maintainMaxValue: nil,
		createdAt:        snapshot.CreatedAt.UTC(),
		updatedAt:        snapshot.UpdatedAt.UTC(),
		revision:         snapshot.Revision,
	}, nil
}
