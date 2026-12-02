package domain

// Progress calculates progress using the metric's direction.
func (m *GoalMetric) Progress() Progress {
	switch m.direction {
	case DirectionIncrease:
		if m.baselineValue == nil {
			return Progress{
				Direction:          m.direction,
				NeedsConfiguration: true,
			}
		}

		percentage := increaseProgress(
			m.currentValue,
			*m.baselineValue,
			m.targetValue,
		)

		return Progress{
			Direction:  m.direction,
			Percentage: &percentage,
			Satisfied:  m.currentValue >= m.targetValue,
		}

	case DirectionDecrease:
		if m.baselineValue == nil {
			return Progress{
				Direction:          m.direction,
				NeedsConfiguration: true,
			}
		}

		percentage := decreaseProgress(
			m.currentValue,
			*m.baselineValue,
			m.targetValue,
		)

		return Progress{
			Direction:  m.direction,
			Percentage: &percentage,
			Satisfied:  m.currentValue <= m.targetValue,
		}

	case DirectionMaintain:
		state := m.maintainState()

		return Progress{
			Direction:          m.direction,
			Satisfied:          state == MaintainStateWithinRange,
			MaintainState:      state,
			NeedsConfiguration: state == MaintainStateNeedsConfiguration,
		}

	default:
		return Progress{
			Direction: m.direction,
			Satisfied: false,
		}
	}
}

func (m *GoalMetric) maintainState() MaintainState {
	if m.maintainMinValue == nil && m.maintainMaxValue == nil {
		return MaintainStateNeedsConfiguration
	}

	if m.maintainMinValue != nil &&
		m.currentValue < *m.maintainMinValue {
		return MaintainStateBelowRange
	}

	if m.maintainMaxValue != nil &&
		m.currentValue > *m.maintainMaxValue {
		return MaintainStateAboveRange
	}

	return MaintainStateWithinRange
}

func increaseProgress(current, baseline, target float64) float64 {
	if current <= baseline {
		return 0
	}
	if current >= target {
		return 100
	}

	return clampPercentage(((current - baseline) / (target - baseline)) * 100)
}

func decreaseProgress(current, baseline, target float64) float64 {
	if current >= baseline {
		return 0
	}
	if current <= target {
		return 100
	}

	return clampPercentage(((baseline - current) / (baseline - target)) * 100)
}

func clampPercentage(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}
