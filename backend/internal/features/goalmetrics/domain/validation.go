package domain

import "math"

func validateDefinition(
	name string,
	targetValue float64,
	baselineValue *float64,
	direction Direction,
	maintainMinValue *float64,
	maintainMaxValue *float64,
	allowUnconfiguredMaintain bool,
) error {
	if name == "" {
		return ErrGoalMetricNameRequired
	}

	if !isFinite(targetValue) {
		return ErrInvalidGoalMetricValue
	}

	if !direction.IsValid() {
		return ErrInvalidGoalMetricDirection
	}

	if baselineValue != nil && !isFinite(*baselineValue) {
		return ErrInvalidGoalMetricValue
	}

	if maintainMinValue != nil && !isFinite(*maintainMinValue) {
		return ErrInvalidGoalMetricValue
	}

	if maintainMaxValue != nil && !isFinite(*maintainMaxValue) {
		return ErrInvalidGoalMetricValue
	}

	switch direction {
	case DirectionIncrease:
		if baselineValue == nil ||
			maintainMinValue != nil ||
			maintainMaxValue != nil {
			return ErrInvalidGoalMetricBaseline
		}

		span := targetValue - *baselineValue
		if span <= 0 || math.IsInf(span, 0) || math.IsNaN(span) {
			return ErrInvalidGoalMetricBaseline
		}

	case DirectionDecrease:
		if baselineValue == nil ||
			maintainMinValue != nil ||
			maintainMaxValue != nil {
			return ErrInvalidGoalMetricBaseline
		}

		span := *baselineValue - targetValue
		if span <= 0 || math.IsInf(span, 0) || math.IsNaN(span) {
			return ErrInvalidGoalMetricBaseline
		}

	case DirectionMaintain:
		if baselineValue != nil {
			return ErrInvalidGoalMetricBaseline
		}

		if maintainMinValue == nil && maintainMaxValue == nil {
			if allowUnconfiguredMaintain {
				return nil
			}
			return ErrInvalidGoalMetricMaintainRange
		}

		if maintainMinValue != nil &&
			maintainMaxValue != nil &&
			*maintainMinValue > *maintainMaxValue {
			return ErrInvalidGoalMetricMaintainRange
		}

		if maintainMinValue != nil && targetValue < *maintainMinValue {
			return ErrInvalidGoalMetricMaintainRange
		}

		if maintainMaxValue != nil && targetValue > *maintainMaxValue {
			return ErrInvalidGoalMetricMaintainRange
		}
	}

	return nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func cloneFloat64(value *float64) *float64 {
	if value == nil {
		return nil
	}

	copied := *value
	return &copied
}

func equalFloat64Pointers(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}
