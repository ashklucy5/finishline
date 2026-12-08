package graph

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestImpactPropagatesDelayThroughDependencyChain(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)
	c := graphTestID(t, 3)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
			{ID: c},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, a, c, domain.DependencyFinishToStart, 0),
			graphTestDependency(t, b, c, domain.DependencyFinishToStart, 0),
		},
	)

	result, err := graph.AnalyzeImpact(ImpactInput{
		Durations: map[id.UUID]int64{
			a: 60,
			b: 30,
			c: 90,
		},
		DurationIncreases: map[id.UUID]int64{
			a: 30,
		},
	})
	if err != nil {
		t.Fatalf("AnalyzeImpact(): %v", err)
	}

	if result.BaselineProjectDurationMinutes != 150 ||
		result.AdjustedProjectDurationMinutes != 180 ||
		result.ProjectDelayMinutes != 30 {
		t.Fatalf("unexpected project impact: %#v", result)
	}

	if !reflect.DeepEqual(
		result.DirectlyAffectedTaskIDs,
		[]id.UUID{a},
	) {
		t.Fatalf("directly affected Tasks = %v", result.DirectlyAffectedTaskIDs)
	}

	if !reflect.DeepEqual(
		result.ImpactedTaskIDs,
		[]id.UUID{a, c},
	) {
		t.Fatalf("impacted Tasks = %v", result.ImpactedTaskIDs)
	}

	aImpact := findTaskImpact(t, result, a)
	bImpact := findTaskImpact(t, result, b)
	cImpact := findTaskImpact(t, result, c)

	if aImpact.StartDelayMinutes != 0 ||
		aImpact.FinishDelayMinutes != 30 ||
		!aImpact.DirectlyAffected {
		t.Fatalf("unexpected direct impact: %#v", aImpact)
	}

	if bImpact.StartDelayMinutes != 0 ||
		bImpact.FinishDelayMinutes != 0 ||
		bImpact.DirectlyAffected {
		t.Fatalf("independent Task was incorrectly impacted: %#v", bImpact)
	}

	if cImpact.StartDelayMinutes != 30 ||
		cImpact.FinishDelayMinutes != 30 ||
		cImpact.DirectlyAffected {
		t.Fatalf("downstream impact was not propagated: %#v", cImpact)
	}
}

func TestImpactCanChangeCriticalPath(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)
	c := graphTestID(t, 3)
	d := graphTestID(t, 4)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
			{ID: c},
			{ID: d},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, a, c, domain.DependencyFinishToStart, 0),
			graphTestDependency(t, b, d, domain.DependencyFinishToStart, 0),
		},
	)

	result, err := graph.AnalyzeImpact(ImpactInput{
		Durations: map[id.UUID]int64{
			a: 60,
			b: 80,
			c: 30,
			d: 30,
		},
		DurationIncreases: map[id.UUID]int64{
			a: 30,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.BaselineProjectDurationMinutes != 110 ||
		result.AdjustedProjectDurationMinutes != 120 ||
		result.ProjectDelayMinutes != 10 {
		t.Fatalf("unexpected project duration changes: %#v", result)
	}

	if !reflect.DeepEqual(
		result.BaselineCriticalPath.CriticalTaskIDs,
		[]id.UUID{b, d},
	) {
		t.Fatalf(
			"baseline critical Tasks = %v, want [%s %s]",
			result.BaselineCriticalPath.CriticalTaskIDs,
			b.String(),
			d.String(),
		)
	}

	if !reflect.DeepEqual(
		result.AdjustedCriticalPath.CriticalTaskIDs,
		[]id.UUID{a, c},
	) {
		t.Fatalf(
			"adjusted critical Tasks = %v, want [%s %s]",
			result.AdjustedCriticalPath.CriticalTaskIDs,
			a.String(),
			c.String(),
		)
	}

	if !findTaskImpact(t, result, a).AdjustedCritical {
		t.Fatal("previously noncritical Task A did not become critical")
	}

	if findTaskImpact(t, result, b).AdjustedCritical {
		t.Fatal("Task B should no longer be critical")
	}
}

func TestImpactDoesNotModifyOriginalGraphOrDurations(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, a, b, domain.DependencyFinishToStart, 0),
		},
	)

	durations := map[id.UUID]int64{
		a: 60,
		b: 30,
	}

	_, err := graph.AnalyzeImpact(ImpactInput{
		Durations: durations,
		DurationIncreases: map[id.UUID]int64{
			a: 20,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if durations[a] != 60 || durations[b] != 30 {
		t.Fatal("impact analysis mutated the supplied duration map")
	}

	node, exists := graph.Node(a)

	if !exists || node.State != NodePending {
		t.Fatal("impact analysis mutated the original graph")
	}

	result, err := graph.AnalyzeCriticalPath(
		CriticalPathInput{Durations: durations},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ProjectDurationMinutes != 90 {
		t.Fatalf(
			"baseline graph changed: duration = %d, want 90",
			result.ProjectDurationMinutes,
		)
	}
}

func TestImpactRejectsNegativeDurationIncrease(t *testing.T) {
	a := graphTestID(t, 1)

	graph := durationGraph(
		t,
		[]Node{{ID: a}},
		nil,
	)

	_, err := graph.AnalyzeImpact(ImpactInput{
		Durations: map[id.UUID]int64{
			a: 60,
		},
		DurationIncreases: map[id.UUID]int64{
			a: -10,
		},
	})

	if !errors.Is(err, ErrInvalidDelayIncrease) {
		t.Fatalf("error = %v, want ErrInvalidDelayIncrease", err)
	}
}

func TestImpactRejectsUnknownTask(t *testing.T) {
	a := graphTestID(t, 1)
	unknown := graphTestID(t, 2)

	graph := durationGraph(
		t,
		[]Node{{ID: a}},
		nil,
	)

	_, err := graph.AnalyzeImpact(ImpactInput{
		Durations: map[id.UUID]int64{
			a: 60,
		},
		DurationIncreases: map[id.UUID]int64{
			unknown: 10,
		},
	})

	if !errors.Is(err, ErrInvalidAnalysisInput) {
		t.Fatalf("error = %v, want ErrInvalidAnalysisInput", err)
	}
}

func TestImpactRejectsDurationOverflow(t *testing.T) {
	a := graphTestID(t, 1)

	graph := durationGraph(
		t,
		[]Node{{ID: a}},
		nil,
	)

	_, err := graph.AnalyzeImpact(ImpactInput{
		Durations: map[id.UUID]int64{
			a: math.MaxInt64,
		},
		DurationIncreases: map[id.UUID]int64{
			a: 1,
		},
	})

	if !errors.Is(err, ErrDurationOverflow) {
		t.Fatalf("error = %v, want ErrDurationOverflow", err)
	}
}

func TestImpactZeroIncreaseDoesNotMarkTaskAffected(t *testing.T) {
	a := graphTestID(t, 1)

	graph := durationGraph(
		t,
		[]Node{{ID: a}},
		nil,
	)

	result, err := graph.AnalyzeImpact(ImpactInput{
		Durations: map[id.UUID]int64{
			a: 60,
		},
		DurationIncreases: map[id.UUID]int64{
			a: 0,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.ProjectDelayMinutes != 0 ||
		len(result.DirectlyAffectedTaskIDs) != 0 ||
		len(result.ImpactedTaskIDs) != 0 {
		t.Fatalf("zero increase generated an impact: %#v", result)
	}
}

func findTaskImpact(
	t *testing.T,
	result ImpactResult,
	taskID id.UUID,
) TaskImpact {
	t.Helper()

	for _, item := range result.Tasks {
		if item.TaskID == taskID {
			return item
		}
	}

	t.Fatalf("impact for Task %s not found", taskID.String())
	return TaskImpact{}
}
