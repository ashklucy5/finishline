package domain

import (
	"math"
	"testing"
	"time"
)

func TestIncreaseProgressIsDeterministicAndClamped(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	baseline := 10.0

	tests := []struct {
		name    string
		current float64
		want    float64
		reached bool
	}{
		{name: "below baseline", current: 5, want: 0},
		{name: "at baseline", current: 10, want: 0},
		{name: "halfway", current: 35, want: 50},
		{name: "at target", current: 60, want: 100, reached: true},
		{name: "above target", current: 70, want: 100, reached: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metric, err := NewGoalMetric(metricID, CreateParams{
				GoalID: goalID, Name: "Increase metric", TargetValue: 60,
				CurrentValue:  float64Pointer(test.current),
				BaselineValue: &baseline, Direction: DirectionIncrease,
			}, goalMetricTestTime())
			if err != nil {
				t.Fatal(err)
			}

			progress := metric.Progress()
			if progress.Percentage == nil {
				t.Fatal("increase metric returned no percentage")
			}
			if math.Abs(*progress.Percentage-test.want) > 1e-9 {
				t.Fatalf("percentage = %v, want %v", *progress.Percentage, test.want)
			}
			if progress.Satisfied != test.reached {
				t.Fatalf("target reached = %v, want %v", progress.Satisfied, test.reached)
			}
		})
	}
}

func TestDecreaseProgressIsDeterministicAndClamped(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	baseline := 20.0

	tests := []struct {
		name    string
		current float64
		want    float64
		reached bool
	}{
		{name: "above baseline", current: 25, want: 0},
		{name: "at baseline", current: 20, want: 0},
		{name: "halfway", current: 10, want: 50},
		{name: "at target", current: 0, want: 100, reached: true},
		{name: "below target", current: -5, want: 100, reached: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metric, err := NewGoalMetric(metricID, CreateParams{
				GoalID: goalID, Name: "Decrease metric", TargetValue: 0,
				CurrentValue:  float64Pointer(test.current),
				BaselineValue: &baseline, Direction: DirectionDecrease,
			}, goalMetricTestTime())
			if err != nil {
				t.Fatal(err)
			}

			progress := metric.Progress()
			if progress.Percentage == nil {
				t.Fatal("decrease metric returned no percentage")
			}
			if math.Abs(*progress.Percentage-test.want) > 1e-9 {
				t.Fatalf("percentage = %v, want %v", *progress.Percentage, test.want)
			}
			if progress.Satisfied != test.reached {
				t.Fatalf("target reached = %v, want %v", progress.Satisfied, test.reached)
			}
		})
	}
}

func TestMaintainProgressUsesInclusiveBounds(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	minimum := 7.0
	maximum := 9.0

	tests := []struct {
		name    string
		current float64
		want    MaintainState
		reached bool
	}{
		{name: "below lower bound", current: 6.9, want: MaintainStateBelowRange},
		{name: "at lower bound", current: 7, want: MaintainStateWithinRange, reached: true},
		{name: "inside range", current: 8, want: MaintainStateWithinRange, reached: true},
		{name: "at upper bound", current: 9, want: MaintainStateWithinRange, reached: true},
		{name: "above upper bound", current: 9.1, want: MaintainStateAboveRange},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metric, err := NewGoalMetric(metricID, CreateParams{
				GoalID: goalID, Name: "Maintain sleep duration",
				TargetValue: 8, CurrentValue: float64Pointer(test.current),
				Direction:        DirectionMaintain,
				MaintainMinValue: &minimum, MaintainMaxValue: &maximum,
			}, goalMetricTestTime())
			if err != nil {
				t.Fatal(err)
			}

			progress := metric.Progress()
			if progress.Percentage != nil {
				t.Fatal("maintain metric must not return a percentage")
			}
			if progress.MaintainState != test.want {
				t.Fatalf("maintain state = %q, want %q", progress.MaintainState, test.want)
			}
			if progress.Satisfied != test.reached {
				t.Fatalf("target reached = %v, want %v", progress.Satisfied, test.reached)
			}
		})
	}
}

func TestMaintainProgressSupportsSingleSidedAndExactRanges(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	minimum := 3.5
	maximum := 500.0

	tests := []struct {
		name    string
		target  float64
		current float64
		min     *float64
		max     *float64
		want    MaintainState
	}{
		{
			name: "minimum only below", target: 3.5, current: 3.4,
			min: &minimum, want: MaintainStateBelowRange,
		},
		{
			name: "minimum only above", target: 3.5, current: 3.8,
			min: &minimum, want: MaintainStateWithinRange,
		},
		{
			name: "maximum only below", target: 500, current: 450,
			max: &maximum, want: MaintainStateWithinRange,
		},
		{
			name: "maximum only above", target: 500, current: 501,
			max: &maximum, want: MaintainStateAboveRange,
		},
		{
			name: "exact value", target: 3.5, current: 3.5,
			min: &minimum, max: &minimum, want: MaintainStateWithinRange,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metric, err := NewGoalMetric(metricID, CreateParams{
				GoalID: goalID, Name: "Maintain metric",
				TargetValue: test.target, CurrentValue: float64Pointer(test.current),
				Direction:        DirectionMaintain,
				MaintainMinValue: test.min, MaintainMaxValue: test.max,
			}, goalMetricTestTime())
			if err != nil {
				t.Fatal(err)
			}

			if got := metric.Progress().MaintainState; got != test.want {
				t.Fatalf("maintain state = %q, want %q", got, test.want)
			}
		})
	}
}

func TestGoalMetricReconstitutionRejectsNonFiniteCurrentValue(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	now := goalMetricTestTime()
	baseline := 0.0

	_, err := ReconstituteGoalMetric(Snapshot{
		ID: metricID, GoalID: goalID, Name: "Metric",
		TargetValue: 10, CurrentValue: math.Inf(1),
		BaselineValue: &baseline, Direction: DirectionIncrease,
		CreatedAt: now, UpdatedAt: now, Revision: 1,
	})
	if err == nil {
		t.Fatal("expected non-finite current value to be rejected")
	}
}

func TestGoalMetricTouchRejectsZeroTimestampWithoutMutation(t *testing.T) {
	metric := newIncreaseGoalMetric(t)
	before := metric.Snapshot()

	if err := metric.RecordMeasurement(40, time.Time{}); err == nil {
		t.Fatal("expected zero timestamp to be rejected")
	}

	after := metric.Snapshot()
	if after.CurrentValue != before.CurrentValue ||
		after.Revision != before.Revision ||
		!after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatal("failed measurement changed metric state")
	}
}
