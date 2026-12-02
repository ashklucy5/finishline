package domain

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func goalMetricTestTime() time.Time {
	return time.Date(
		2026,
		time.December,
		2,
		12,
		0,
		0,
		0,
		time.UTC,
	)
}

func goalMetricTestIDs(t *testing.T) (id.UUID, id.UUID) {
	t.Helper()

	now := goalMetricTestTime()
	metricID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("create metric ID: %v", err)
	}

	goalID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatalf("create goal ID: %v", err)
	}

	return metricID, goalID
}

func float64Pointer(value float64) *float64 {
	return &value
}

func newIncreaseGoalMetric(t *testing.T) *GoalMetric {
	t.Helper()

	metricID, goalID := goalMetricTestIDs(t)
	baseline := 0.0
	current := 36.0

	metric, err := NewGoalMetric(metricID, CreateParams{
		GoalID:        goalID,
		Name:          "Completed credits",
		TargetValue:   60,
		CurrentValue:  &current,
		BaselineValue: &baseline,
		Unit:          " credits ",
		Direction:     DirectionIncrease,
	}, goalMetricTestTime())
	if err != nil {
		t.Fatalf("create increase metric: %v", err)
	}

	return metric
}

func TestNewGoalMetricNormalizesAndInitializes(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	baseline := 10.0
	current := 10.0
	now := goalMetricTestTime().In(time.FixedZone("UTC+9", 9*60*60))

	metric, err := NewGoalMetric(metricID, CreateParams{
		GoalID:        goalID,
		Name:          "  Completed credits  ",
		TargetValue:   60,
		CurrentValue:  &current,
		BaselineValue: &baseline,
		Unit:          " credits ",
		Direction:     DirectionIncrease,
	}, now)
	if err != nil {
		t.Fatalf("create metric: %v", err)
	}

	if metric.Name() != "Completed credits" || metric.Unit() != "credits" {
		t.Fatal("metric text fields were not normalized")
	}
	if metric.ID() != metricID || metric.GoalID() != goalID {
		t.Fatal("metric identifiers were not preserved")
	}
	if metric.Direction() != DirectionIncrease {
		t.Fatalf("direction = %q, want %q", metric.Direction(), DirectionIncrease)
	}
	if metric.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", metric.Revision())
	}
	if !metric.CreatedAt().Equal(now.UTC()) || !metric.UpdatedAt().Equal(now.UTC()) {
		t.Fatal("creation timestamps were not normalized to UTC")
	}
	if metric.BaselineValue() == nil || *metric.BaselineValue() != 10 {
		t.Fatal("baseline was not preserved")
	}
}

func TestNewGoalMetricDefaultsCurrentValueToBaseline(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	baseline := 20.0

	metric, err := NewGoalMetric(metricID, CreateParams{
		GoalID:        goalID,
		Name:          "Remaining assignments",
		TargetValue:   0,
		BaselineValue: &baseline,
		Direction:     DirectionDecrease,
	}, goalMetricTestTime())
	if err != nil {
		t.Fatalf("create metric: %v", err)
	}

	if metric.CurrentValue() != baseline {
		t.Fatalf("current value = %v, want baseline %v", metric.CurrentValue(), baseline)
	}
	if progress := metric.Progress(); progress.Percentage == nil || *progress.Percentage != 0 {
		t.Fatalf("initial progress = %#v, want 0 percent", progress)
	}
}

func TestNewGoalMetricMaintainRequiresCurrentValueAndRange(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	minimum := 3.5
	current := 3.7

	metric, err := NewGoalMetric(metricID, CreateParams{
		GoalID:           goalID,
		Name:             "Maintain GPA",
		TargetValue:      3.5,
		CurrentValue:     &current,
		Direction:        DirectionMaintain,
		MaintainMinValue: &minimum,
	}, goalMetricTestTime())
	if err != nil {
		t.Fatalf("create maintain metric: %v", err)
	}

	progress := metric.Progress()
	if progress.Percentage != nil {
		t.Fatal("maintain metric must not expose a percentage")
	}
	if progress.MaintainState != MaintainStateWithinRange || !progress.Satisfied {
		t.Fatalf("maintain progress = %#v, want within range", progress)
	}
}

func TestNewGoalMetricRejectsInvalidInput(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	baseline := 0.0
	current := 1.0
	minimum := 2.0
	maximum := 4.0
	invalidNaN := math.NaN()

	tests := []struct {
		name   string
		id     id.UUID
		params CreateParams
		now    time.Time
		want   error
	}{
		{
			name: "zero metric ID",
			id:   id.UUID{},
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 10,
				BaselineValue: &baseline, Direction: DirectionIncrease,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricID,
		},
		{
			name: "zero goal ID",
			id:   metricID,
			params: CreateParams{
				Name: "Metric", TargetValue: 10,
				BaselineValue: &baseline, Direction: DirectionIncrease,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricGoalID,
		},
		{
			name: "blank name",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "  ", TargetValue: 10,
				BaselineValue: &baseline, Direction: DirectionIncrease,
			},
			now:  goalMetricTestTime(),
			want: ErrGoalMetricNameRequired,
		},
		{
			name: "invalid direction",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 10,
				Direction: Direction("sideways"),
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricDirection,
		},
		{
			name: "non-finite target",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: invalidNaN,
				BaselineValue: &baseline, Direction: DirectionIncrease,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricValue,
		},
		{
			name: "increase requires baseline",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 10,
				Direction: DirectionIncrease,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricBaseline,
		},
		{
			name: "increase target must exceed baseline",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 0,
				BaselineValue: &baseline, Direction: DirectionIncrease,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricBaseline,
		},
		{
			name: "decrease target must be below baseline",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 10,
				BaselineValue: &baseline, Direction: DirectionDecrease,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricBaseline,
		},
		{
			name: "maintain requires range",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 3.5,
				CurrentValue: &current, Direction: DirectionMaintain,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricMaintainRange,
		},
		{
			name: "maintain rejects reversed range",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 3,
				CurrentValue: &current, Direction: DirectionMaintain,
				MaintainMinValue: &maximum, MaintainMaxValue: &minimum,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricMaintainRange,
		},
		{
			name: "maintain target must be within range",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 5,
				CurrentValue: &current, Direction: DirectionMaintain,
				MaintainMinValue: &minimum, MaintainMaxValue: &maximum,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricMaintainRange,
		},
		{
			name: "maintain current value required",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 3.5,
				Direction: DirectionMaintain, MaintainMinValue: &minimum,
			},
			now:  goalMetricTestTime(),
			want: ErrGoalMetricCurrentValueRequired,
		},
		{
			name: "maintain does not use baseline",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 3.5,
				CurrentValue: &current, BaselineValue: &baseline,
				Direction: DirectionMaintain, MaintainMinValue: &minimum,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricBaseline,
		},
		{
			name: "increase does not use maintain bounds",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 10,
				BaselineValue: &baseline, Direction: DirectionIncrease,
				MaintainMinValue: &minimum,
			},
			now:  goalMetricTestTime(),
			want: ErrInvalidGoalMetricBaseline,
		},
		{
			name: "zero timestamp",
			id:   metricID,
			params: CreateParams{
				GoalID: goalID, Name: "Metric", TargetValue: 10,
				BaselineValue: &baseline, Direction: DirectionIncrease,
			},
			want: ErrInvalidGoalMetricTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewGoalMetric(test.id, test.params, test.now)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestGoalMetricUpdateDetailsAndNoOp(t *testing.T) {
	metric := newIncreaseGoalMetric(t)
	now := metric.UpdatedAt().Add(time.Hour)
	baseline := 0.0

	if err := metric.UpdateDetails(UpdateParams{
		Name:          "Published papers",
		TargetValue:   3,
		BaselineValue: &baseline,
		Unit:          " papers ",
		Direction:     DirectionIncrease,
	}, now); err != nil {
		t.Fatalf("update metric: %v", err)
	}

	if metric.Name() != "Published papers" ||
		metric.TargetValue() != 3 ||
		metric.Unit() != "papers" ||
		metric.Revision() != 2 {
		t.Fatal("metric definition was not updated correctly")
	}

	before := metric.Snapshot()
	if err := metric.UpdateDetails(UpdateParams{
		Name:             before.Name,
		TargetValue:      before.TargetValue,
		BaselineValue:    before.BaselineValue,
		Unit:             before.Unit,
		Direction:        before.Direction,
		MaintainMinValue: before.MaintainMinValue,
		MaintainMaxValue: before.MaintainMaxValue,
	}, now.Add(time.Hour)); err != nil {
		t.Fatalf("repeat unchanged update: %v", err)
	}

	if metric.Revision() != before.Revision || !metric.UpdatedAt().Equal(before.UpdatedAt) {
		t.Fatal("no-op update changed revision or timestamp")
	}
}

func TestGoalMetricUpdateDetailsCanChangeDirection(t *testing.T) {
	metric := newIncreaseGoalMetric(t)
	minimum := 3.5
	maximum := 4.0

	err := metric.UpdateDetails(UpdateParams{
		Name:             "Maintain GPA",
		TargetValue:      3.8,
		Unit:             "GPA",
		Direction:        DirectionMaintain,
		MaintainMinValue: &minimum,
		MaintainMaxValue: &maximum,
	}, metric.UpdatedAt().Add(time.Hour))
	if err != nil {
		t.Fatalf("change metric direction: %v", err)
	}

	if metric.Direction() != DirectionMaintain || metric.BaselineValue() != nil {
		t.Fatal("metric did not change to maintain direction")
	}
	if metric.Progress().MaintainState != MaintainStateAboveRange {
		t.Fatalf("maintain state = %q, want above range", metric.Progress().MaintainState)
	}
}

func TestGoalMetricRecordMeasurementAndRevision(t *testing.T) {
	metric := newIncreaseGoalMetric(t)
	firstUpdate := metric.UpdatedAt().Add(time.Hour)

	if err := metric.RecordMeasurement(42, firstUpdate); err != nil {
		t.Fatalf("record measurement: %v", err)
	}
	if metric.CurrentValue() != 42 || metric.Revision() != 2 {
		t.Fatal("measurement did not update current value and revision")
	}

	updatedAt := metric.UpdatedAt()
	if err := metric.RecordMeasurement(42, firstUpdate.Add(time.Hour)); err != nil {
		t.Fatalf("record unchanged measurement: %v", err)
	}
	if metric.Revision() != 2 || !metric.UpdatedAt().Equal(updatedAt) {
		t.Fatal("unchanged measurement modified metric state")
	}

	if err := metric.RecordMeasurement(48, firstUpdate.Add(-time.Hour)); err != nil {
		t.Fatalf("record measurement with earlier clock: %v", err)
	}
	if metric.Revision() != 3 || !metric.UpdatedAt().Equal(updatedAt) {
		t.Fatal("clock rollback moved updated timestamp backwards or failed to revise")
	}
}

func TestGoalMetricInvalidDefinitionUpdateDoesNotMutateState(t *testing.T) {
	metric := newIncreaseGoalMetric(t)
	before := metric.Snapshot()
	baseline := 60.0

	err := metric.UpdateDetails(UpdateParams{
		Name:          "Invalid update",
		TargetValue:   30,
		BaselineValue: &baseline,
		Direction:     DirectionIncrease,
	}, metric.UpdatedAt().Add(time.Hour))
	if !errors.Is(err, ErrInvalidGoalMetricBaseline) {
		t.Fatalf("update error = %v, want ErrInvalidGoalMetricBaseline", err)
	}

	after := metric.Snapshot()
	if after.Name != before.Name ||
		after.TargetValue != before.TargetValue ||
		after.CurrentValue != before.CurrentValue ||
		after.Revision != before.Revision ||
		!after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatal("invalid definition update mutated metric state")
	}
}

func TestMaintainMeasurementOutsideRangeIsRecorded(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	minimum := 3.5
	current := 3.8

	metric, err := NewGoalMetric(metricID, CreateParams{
		GoalID: goalID, Name: "Maintain GPA", TargetValue: 3.5,
		CurrentValue: &current, Direction: DirectionMaintain,
		MaintainMinValue: &minimum,
	}, goalMetricTestTime())
	if err != nil {
		t.Fatal(err)
	}

	if err := metric.RecordMeasurement(3.2, metric.UpdatedAt().Add(time.Hour)); err != nil {
		t.Fatalf("record below-range measurement: %v", err)
	}

	progress := metric.Progress()
	if metric.CurrentValue() != 3.2 ||
		progress.MaintainState != MaintainStateBelowRange ||
		progress.Satisfied {
		t.Fatalf("out-of-range measurement was not retained and classified: %#v", progress)
	}
}

func TestGoalMetricRecordMeasurementRejectsNonFiniteValue(t *testing.T) {
	metric := newIncreaseGoalMetric(t)
	before := metric.Snapshot()

	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if err := metric.RecordMeasurement(value, metric.UpdatedAt().Add(time.Hour)); !errors.Is(err, ErrInvalidGoalMetricValue) {
			t.Errorf("measurement %v error = %v, want ErrInvalidGoalMetricValue", value, err)
		}
	}

	after := metric.Snapshot()
	if after.CurrentValue != before.CurrentValue || after.Revision != before.Revision {
		t.Fatal("invalid measurement changed metric state")
	}
}

func TestReconstituteGoalMetricAndLegacyMaintainConfiguration(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	now := goalMetricTestTime()

	metric, err := ReconstituteGoalMetric(Snapshot{
		ID:           metricID,
		GoalID:       goalID,
		Name:         "Legacy maintain metric",
		TargetValue:  3.5,
		CurrentValue: 3.2,
		Unit:         "GPA",
		Direction:    DirectionMaintain,
		CreatedAt:    now,
		UpdatedAt:    now,
		Revision:     1,
	})
	if err != nil {
		t.Fatalf("reconstitute legacy maintain metric: %v", err)
	}

	progress := metric.Progress()
	if progress.MaintainState != MaintainStateNeedsConfiguration || progress.Satisfied {
		t.Fatalf("legacy maintain progress = %#v, want needs configuration", progress)
	}

	newID, err := id.NewUUIDv7At(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewGoalMetric(newID, CreateParams{
		GoalID: goalID, Name: "Unconfigured maintain metric",
		TargetValue: 3.5, CurrentValue: float64Pointer(3.2),
		Direction: DirectionMaintain,
	}, now)
	if !errors.Is(err, ErrInvalidGoalMetricMaintainRange) {
		t.Fatalf("new unconfigured maintain metric error = %v", err)
	}
}

func TestGoalMetricSnapshotCopiesOptionalValues(t *testing.T) {
	metric := newIncreaseGoalMetric(t)
	snapshot := metric.Snapshot()
	*snapshot.BaselineValue = 99

	baseline := metric.BaselineValue()
	if baseline == nil || *baseline != 0 {
		t.Fatal("snapshot mutation changed the aggregate baseline")
	}

	baselineCopy := metric.BaselineValue()
	*baselineCopy = 50
	if got := *metric.BaselineValue(); got != 0 {
		t.Fatalf("getter mutation changed aggregate baseline: %v", got)
	}
}

func TestReconstituteGoalMetricRejectsInvalidState(t *testing.T) {
	metricID, goalID := goalMetricTestIDs(t)
	now := goalMetricTestTime()
	baseline := 10.0

	tests := []struct {
		name     string
		snapshot Snapshot
		want     error
	}{
		{
			name: "zero metric ID",
			snapshot: Snapshot{
				GoalID: goalID, Name: "Metric", TargetValue: 20,
				CurrentValue: 10, BaselineValue: &baseline,
				Direction: DirectionIncrease, CreatedAt: now,
				UpdatedAt: now, Revision: 1,
			},
			want: ErrInvalidGoalMetricID,
		},
		{
			name: "invalid revision",
			snapshot: Snapshot{
				ID: metricID, GoalID: goalID, Name: "Metric",
				TargetValue: 20, CurrentValue: 10,
				BaselineValue: &baseline, Direction: DirectionIncrease,
				CreatedAt: now, UpdatedAt: now, Revision: 0,
			},
			want: ErrInvalidGoalMetricRevision,
		},
		{
			name: "updated before created",
			snapshot: Snapshot{
				ID: metricID, GoalID: goalID, Name: "Metric",
				TargetValue: 20, CurrentValue: 10,
				BaselineValue: &baseline, Direction: DirectionIncrease,
				CreatedAt: now, UpdatedAt: now.Add(-time.Second), Revision: 1,
			},
			want: ErrInvalidGoalMetricTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ReconstituteGoalMetric(test.snapshot)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}
