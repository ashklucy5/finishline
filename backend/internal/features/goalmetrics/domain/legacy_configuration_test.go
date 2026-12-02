package domain

import "testing"

func TestReconstituteLegacyDirectionalMetricsWithoutBaseline(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	now := goalMetricTestTime()

	tests := []struct {
		name      string
		direction Direction
		target    float64
		current   float64
	}{
		{
			name:      "increase metric",
			direction: DirectionIncrease,
			target:    10,
			current:   6,
		},
		{
			name:      "decrease metric",
			direction: DirectionDecrease,
			target:    0,
			current:   4,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metric, err := ReconstituteGoalMetricFromStorage(Snapshot{
				ID:           metricID,
				GoalID:       goalID,
				Name:         test.name,
				TargetValue:  test.target,
				CurrentValue: test.current,
				Direction:    test.direction,
				CreatedAt:    now,
				UpdatedAt:    now,
				Revision:     1,
			})
			if err != nil {
				t.Fatalf("reconstitute legacy metric: %v", err)
			}

			progress := metric.Progress()

			if !progress.NeedsConfiguration {
				t.Fatal("legacy metric must require baseline configuration")
			}
			if progress.Percentage != nil {
				t.Fatal("unconfigured legacy metric must not report a percentage")
			}
			if progress.Satisfied {
				t.Fatal("unconfigured legacy metric must not report target satisfaction")
			}
		})
	}
}

func TestNewDirectionalMetricStillRequiresBaseline(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)

	_, err := NewGoalMetric(metricID, CreateParams{
		GoalID:      goalID,
		Name:        "Credits completed",
		TargetValue: 60,
		Direction:   DirectionIncrease,
	}, goalMetricTestTime())

	if err != ErrInvalidGoalMetricBaseline {
		t.Fatalf(
			"error = %v, want ErrInvalidGoalMetricBaseline",
			err,
		)
	}
}
