package app

import (
	"context"
	"errors"
	"testing"
	"time"

	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Embedding the existing service interface keeps the fixture focused on
// the one operation this read-only application query may call.
type baselineTaskReader struct {
	taskmodule.Service
	task  *taskdomain.Task
	err   error
	calls int
}

func (r *baselineTaskReader) GetTask(
	_ context.Context,
	taskID id.UUID,
) (*taskmodule.Task, error) {
	r.calls++
	if r.err != nil {
		return nil, r.err
	}
	if r.task == nil || r.task.ID() != taskID {
		return nil, errors.New("unexpected Task ID in baseline test")
	}
	return r.task, nil
}

func baselineID(value byte) id.UUID {
	return id.UUID{15: value}
}

func baselineTask(
	t *testing.T,
	area *id.UUID,
	estimate *taskdomain.DurationEstimate,
) *taskdomain.Task {
	t.Helper()
	task, err := taskdomain.NewTask(
		baselineID(1),
		taskdomain.TaskCreateParams{
			Title:      "Prepare weekly review",
			Type:       taskdomain.TaskTypeTask,
			LifeAreaID: area,
			Estimate:   estimate,
		},
		time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func baselineObservation(taskID byte, minutes int) estimation.CompletedEffort {
	return estimation.CompletedEffort{
		TaskID:        baselineID(taskID),
		TaskType:      taskdomain.TaskTypeTask,
		LifeAreaID:    baselineID(90),
		ActiveMinutes: minutes,
	}
}

func runBaseline(
	t *testing.T,
	task *taskdomain.Task,
	history []estimation.CompletedEffort,
) estimation.Baseline {
	t.Helper()
	reader := &baselineTaskReader{task: task}
	application := &Application{taskService: reader}

	got, err := application.TaskDurationBaseline(context.Background(), task.ID(), history)
	if err != nil {
		t.Fatal(err)
	}
	if reader.calls != 1 || got.TaskID != task.ID() {
		t.Fatalf("reads = %d, result Task = %v", reader.calls, got.TaskID)
	}
	return got
}

func TestTaskDurationBaselineExplicit(t *testing.T) {
	area := baselineID(90)
	zero, err := taskdomain.NewLikelyDurationEstimate(0)
	if err != nil {
		t.Fatal(err)
	}
	full, err := taskdomain.NewDurationEstimate(10, 20, 45)
	if err != nil {
		t.Fatal(err)
	}
	equal, err := taskdomain.NewDurationEstimate(15, 15, 15)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		input      *taskdomain.DurationEstimate
		confidence estimation.Confidence
		reason     estimation.Reason
	}{
		{"legacy explicit zero", zero, estimation.ConfidenceLimited, estimation.ReasonExplicitLikely},
		{"three point", full, estimation.ConfidenceModerate, estimation.ReasonExplicitRange},
		{"equal bounds", equal, estimation.ConfidenceModerate, estimation.ReasonExplicitRange},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			task := baselineTask(t, &area, tc.input)
			history := []estimation.CompletedEffort{
				baselineObservation(2, 100),
				baselineObservation(3, 110),
				baselineObservation(4, 120),
			}
			got := runBaseline(t, task, history)
			if got.Source != estimation.SourceExplicit || got.Confidence != tc.confidence ||
				got.Reason != tc.reason || got.HistoryTasks != 0 || got.HistoryP75Mins != nil {
				t.Fatalf("unexpected evidence: %+v", got)
			}
			if got.Estimate == nil || got.Estimate.LikelyMinutes == nil ||
				*got.Estimate.LikelyMinutes != *tc.input.LikelyMinutes {
				t.Fatalf("explicit likely value changed: %+v", got.Estimate)
			}
			if tc.input.MinimumMinutes == nil {
				if got.Estimate.MinimumMinutes != nil || got.Estimate.MaximumMinutes != nil {
					t.Fatal("invented bounds for a likely-only estimate")
				}
			} else if got.Estimate.MinimumMinutes == nil || got.Estimate.MaximumMinutes == nil ||
				*got.Estimate.MinimumMinutes != *tc.input.MinimumMinutes ||
				*got.Estimate.MaximumMinutes != *tc.input.MaximumMinutes {
				t.Fatal("explicit bounds changed")
			}

			*got.Estimate.LikelyMinutes = 999
			if *task.Estimate().LikelyMinutes != *tc.input.LikelyMinutes {
				t.Fatal("changing the result mutated the stored Task estimate")
			}
		})
	}
}

func TestTaskDurationBaselineHistoricalRange(t *testing.T) {
	area := baselineID(90)
	task := baselineTask(t, &area, nil)

	otherArea := baselineObservation(7, 900)
	otherArea.LifeAreaID = baselineID(91)
	otherType := baselineObservation(8, 800)
	otherType.TaskType = taskdomain.TaskTypeHabit

	history := []estimation.CompletedEffort{
		baselineObservation(5, 80),
		baselineObservation(2, 0),
		baselineObservation(3, 20),
		baselineObservation(4, 41),
		baselineObservation(3, 20),  // Duplicate total for the same Task.
		baselineObservation(1, 700), // The target cannot support its own prior.
		otherArea,
		otherType,
	}

	check := func() {
		t.Helper()
		got := runBaseline(t, task, history)
		if got.Source != estimation.SourceHistory ||
			got.Confidence != estimation.ConfidenceLimited ||
			got.Reason != estimation.ReasonHistoricalRange ||
			got.HistoryTasks != 4 {
			t.Fatalf("unexpected historical evidence: %+v", got)
		}
		e := got.Estimate
		if e == nil || e.MinimumMinutes == nil || e.LikelyMinutes == nil ||
			e.MaximumMinutes == nil || got.HistoryP75Mins == nil {
			t.Fatalf("incomplete historical estimate: %+v", got)
		}
		if *e.MinimumMinutes != 0 || *e.LikelyMinutes != 30 ||
			*e.MaximumMinutes != 80 || *got.HistoryP75Mins != 41 {
			t.Fatalf("min/median/max/P75 = %d/%d/%d/%d",
				*e.MinimumMinutes, *e.LikelyMinutes, *e.MaximumMinutes, *got.HistoryP75Mins)
		}
		if task.Estimate() != nil {
			t.Fatal("historical estimate was written back to the Task")
		}
	}
	check()
	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}
	check()
}

func TestTaskDurationBaselineThresholdAndMissingReasons(t *testing.T) {
	area := baselineID(90)
	task := baselineTask(t, &area, nil)
	history := []estimation.CompletedEffort{
		baselineObservation(2, 8),
		baselineObservation(3, 15),
		baselineObservation(4, 40),
	}

	tests := []struct {
		name    string
		task    *taskdomain.Task
		history []estimation.CompletedEffort
		reason  estimation.Reason
		count   int
	}{
		{"no category", baselineTask(t, nil, nil), history, estimation.ReasonNoCategory, 0},
		{"no measurements", task, nil, estimation.ReasonNoHistory, 0},
		{"below threshold", task, history[:2], estimation.ReasonInsufficientHistory, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := runBaseline(t, tc.task, tc.history)
			if got.Source != estimation.SourceMissing || got.Estimate != nil ||
				got.Confidence != estimation.ConfidenceUnknown || got.Reason != tc.reason ||
				got.HistoryTasks != tc.count || got.HistoryP75Mins != nil {
				t.Fatalf("unexpected missing result: %+v", got)
			}
		})
	}

	got := runBaseline(t, task, history)
	if got.Source != estimation.SourceHistory || got.Estimate == nil ||
		got.Estimate.LikelyMinutes == nil || *got.Estimate.LikelyMinutes != 15 ||
		got.HistoryP75Mins == nil || *got.HistoryP75Mins != 40 {
		t.Fatalf("unexpected result at threshold: %+v", got)
	}
}

func TestTaskDurationBaselineRejectsInvalidMeasurements(t *testing.T) {
	area := baselineID(90)
	task := baselineTask(t, &area, nil)
	application := &Application{taskService: &baselineTaskReader{task: task}}
	tests := [][]estimation.CompletedEffort{
		{baselineObservation(0, 15)},
		{baselineObservation(2, -1)},
		{baselineObservation(2, 10), baselineObservation(2, 11)},
	}
	for _, history := range tests {
		if _, err := application.TaskDurationBaseline(
			context.Background(), task.ID(), history,
		); err == nil {
			t.Fatalf("accepted invalid measurements: %+v", history)
		}
	}
}

func TestTaskDurationBaselineReadErrors(t *testing.T) {
	failure := errors.New("task repository read failed")
	reader := &baselineTaskReader{err: failure}
	application := &Application{taskService: reader}
	taskID := baselineID(1)

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := application.TaskDurationBaseline(cancelled, taskID, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
	if _, err := application.TaskDurationBaseline(context.Background(), id.UUID{}, nil); !errors.Is(err, taskdomain.ErrInvalidTaskID) {
		t.Fatalf("zero Task ID: %v", err)
	}
	if reader.calls != 0 {
		t.Fatalf("invalid requests triggered %d reads", reader.calls)
	}
	if _, err := application.TaskDurationBaseline(context.Background(), taskID, nil); !errors.Is(err, failure) {
		t.Fatalf("repository error: %v", err)
	}
}
func TestTaskDurationBaselineUsesChronologicalAdaptiveHistory(
	t *testing.T,
) {
	area := baselineID(90)
	task := baselineTask(t, &area, nil)

	start := time.Date(
		2026, 12, 21,
		8, 0, 0, 0,
		time.UTC,
	)

	first := baselineObservation(2, 20)
	first.CompletedAt = start

	second := baselineObservation(3, 20)
	second.CompletedAt = start.Add(time.Hour)

	latest := baselineObservation(4, 100)
	latest.CompletedAt = start.Add(2 * time.Hour)

	history := []estimation.CompletedEffort{
		latest,
		first,
		second,
	}

	check := func() {
		t.Helper()

		got := runBaseline(t, task, history)

		if got.Source != estimation.SourceHistory ||
			got.Reason != estimation.ReasonHistoricalAdaptive ||
			got.HistoryPolicy != estimation.AdaptivePolicyVersion {
			t.Fatalf(
				"unexpected adaptive policy: %+v",
				got,
			)
		}

		if got.HistoryTasks != 3 {
			t.Fatalf(
				"history count = %d, want 3",
				got.HistoryTasks,
			)
		}

		if got.HistoryMedianMins == nil ||
			*got.HistoryMedianMins != 20 {
			t.Fatal("incorrect historical median")
		}

		if got.HistoryP75Mins == nil ||
			*got.HistoryP75Mins != 100 {
			t.Fatal("incorrect historical P75")
		}

		if got.HistoryEWMAMins == nil ||
			*got.HistoryEWMAMins != 40 {
			t.Fatalf(
				"incorrect adaptive mean: %+v",
				got,
			)
		}

		if got.Estimate == nil ||
			got.Estimate.LikelyMinutes == nil ||
			*got.Estimate.LikelyMinutes != 40 {
			t.Fatal("adaptive estimate was not used")
		}

		if got.HistoryLatestCompletedAt == nil ||
			!got.HistoryLatestCompletedAt.Equal(
				latest.CompletedAt,
			) {
			t.Fatal("missing completion provenance")
		}

		if task.Estimate() != nil {
			t.Fatal("adaptive estimation modified the Task")
		}
	}

	check()

	// Input ordering must not affect chronological estimation.
	history[0], history[2] = history[2], history[0]

	check()

	// Duplicate measurements must not inflate the sample size.
	history = append(history, first)

	check()
}

func TestTaskDurationBaselineFallsBackWithoutChronology(
	t *testing.T,
) {
	area := baselineID(90)
	task := baselineTask(t, &area, nil)

	start := time.Date(
		2026, 12, 21,
		8, 0, 0, 0,
		time.UTC,
	)

	first := baselineObservation(2, 20)
	first.CompletedAt = start

	second := baselineObservation(3, 20)

	latest := baselineObservation(4, 100)
	latest.CompletedAt = start.Add(2 * time.Hour)

	got := runBaseline(
		t,
		task,
		[]estimation.CompletedEffort{
			first,
			second,
			latest,
		},
	)

	if got.HistoryPolicy != estimation.MedianPolicyVersion ||
		got.Reason != estimation.ReasonHistoricalRange {
		t.Fatal("missing chronology should use the median policy")
	}

	if got.HistoryEWMAMins != nil ||
		got.HistoryLatestCompletedAt != nil {
		t.Fatal("adaptive chronology was incorrectly inferred")
	}

	if got.Estimate == nil ||
		got.Estimate.LikelyMinutes == nil ||
		*got.Estimate.LikelyMinutes != 20 {
		t.Fatal("historical median was not preserved")
	}
}

func TestTaskDurationBaselinePreservesExplicitOverAdaptiveEstimate(
	t *testing.T,
) {
	area := baselineID(90)

	explicit, err := taskdomain.NewLikelyDurationEstimate(15)
	if err != nil {
		t.Fatal(err)
	}

	task := baselineTask(t, &area, explicit)

	start := time.Date(
		2026, 12, 21,
		8, 0, 0, 0,
		time.UTC,
	)

	history := []estimation.CompletedEffort{
		baselineObservation(2, 100),
		baselineObservation(3, 150),
		baselineObservation(4, 200),
	}

	for i := range history {
		history[i].CompletedAt = start.Add(
			time.Duration(i) * time.Hour,
		)
	}

	got := runBaseline(t, task, history)

	if got.Source != estimation.SourceExplicit ||
		got.Estimate == nil ||
		got.Estimate.LikelyMinutes == nil ||
		*got.Estimate.LikelyMinutes != 15 {
		t.Fatal("adaptive history overrode explicit effort")
	}

	if got.HistoryEWMAMins != nil {
		t.Fatal("explicit estimate should bypass adaptation")
	}
}

func TestTaskDurationBaselineRejectsConflictingChronology(
	t *testing.T,
) {
	area := baselineID(90)
	task := baselineTask(t, &area, nil)

	first := baselineObservation(2, 20)

	first.CompletedAt = time.Date(
		2026, 12, 21,
		8, 0, 0, 0,
		time.UTC,
	)

	conflict := first

	conflict.CompletedAt = first.CompletedAt.Add(time.Hour)

	_, err := estimation.Resolve(
		task,
		[]estimation.CompletedEffort{
			first,
			conflict,
		},
	)

	if err == nil {
		t.Fatal("conflicting completion evidence was accepted")
	}
}
