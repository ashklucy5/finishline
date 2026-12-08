package graph

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func durationGraph(
	t *testing.T,
	nodes []Node,
	dependencies []domain.TaskDependency,
) *Graph {
	t.Helper()

	result, err := NewGraph(nodes, dependencies)
	if err != nil {
		t.Fatalf("NewGraph(): %v", err)
	}

	return result
}

func TestCriticalPathCalculatesEarliestLatestAndFloat(t *testing.T) {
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

	result, err := graph.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: map[id.UUID]int64{
				a: 60,
				b: 30,
				c: 90,
			},
		},
	)
	if err != nil {
		t.Fatalf("AnalyzeCriticalPath(): %v", err)
	}

	if result.ProjectDurationMinutes != 150 {
		t.Fatalf(
			"project duration = %d, want 150",
			result.ProjectDurationMinutes,
		)
	}

	aResult := findCriticality(t, result, a)
	bResult := findCriticality(t, result, b)
	cResult := findCriticality(t, result, c)

	if aResult.EarliestStartMinutes != 0 ||
		aResult.EarliestFinishMinutes != 60 ||
		aResult.LatestStartMinutes != 0 ||
		aResult.LatestFinishMinutes != 60 {
		t.Fatalf("unexpected A calculations: %#v", aResult)
	}

	if bResult.TotalFloatMinutes != 30 ||
		bResult.FreeFloatMinutes != 30 ||
		bResult.Critical {
		t.Fatalf("unexpected B calculations: %#v", bResult)
	}

	if cResult.EarliestStartMinutes != 60 ||
		cResult.EarliestFinishMinutes != 150 ||
		cResult.LatestStartMinutes != 60 ||
		cResult.LatestFinishMinutes != 150 ||
		!cResult.Critical {
		t.Fatalf("unexpected C calculations: %#v", cResult)
	}

	if !reflect.DeepEqual(
		result.CriticalTaskIDs,
		[]id.UUID{a, c},
	) {
		t.Fatalf(
			"critical Tasks = %v, want [%s %s]",
			result.CriticalTaskIDs,
			a.String(),
			c.String(),
		)
	}

	if len(result.CriticalPaths) != 1 ||
		!reflect.DeepEqual(result.CriticalPaths[0], []id.UUID{a, c}) {
		t.Fatalf("critical paths = %#v", result.CriticalPaths)
	}
}

func TestCriticalPathSupportsAllFourDependencyTypesAndLag(t *testing.T) {
	tests := []struct {
		name string
		kind domain.DependencyType
		want int64
	}{
		{
			name: "finish to start",
			kind: domain.DependencyFinishToStart,
			want: 70,
		},
		{
			name: "start to start",
			kind: domain.DependencyStartToStart,
			want: 10,
		},
		{
			name: "finish to finish",
			kind: domain.DependencyFinishToFinish,
			want: 40,
		},
		{
			name: "start to finish",
			kind: domain.DependencyStartToFinish,
			want: 0,
		},
	}

	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			a := graphTestID(t, i*2+1)
			b := graphTestID(t, i*2+2)

			graph := durationGraph(
				t,
				[]Node{
					{ID: a},
					{ID: b},
				},
				[]domain.TaskDependency{
					graphTestDependency(t, a, b, test.kind, 10),
				},
			)

			result, err := graph.AnalyzeCriticalPath(
				CriticalPathInput{
					Durations: map[id.UUID]int64{
						a: 60,
						b: 30,
					},
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			task := findCriticality(t, result, b)

			if task.EarliestStartMinutes != test.want {
				t.Fatalf(
					"earliest start = %d, want %d",
					task.EarliestStartMinutes,
					test.want,
				)
			}
		})
	}
}

func TestCriticalPathFindsMultipleIndependentCriticalPaths(t *testing.T) {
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

	result, err := graph.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: map[id.UUID]int64{
				a: 60,
				b: 60,
				c: 30,
				d: 30,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ProjectDurationMinutes != 90 {
		t.Fatalf("project duration = %d, want 90", result.ProjectDurationMinutes)
	}

	want := [][]id.UUID{
		{a, c},
		{b, d},
	}

	if !reflect.DeepEqual(result.CriticalPaths, want) {
		t.Fatalf(
			"critical paths = %#v, want %#v",
			result.CriticalPaths,
			want,
		)
	}
}

func TestCriticalPathAccountsForPositiveLag(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, a, b, domain.DependencyFinishToStart, 25),
		},
	)

	result, err := graph.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: map[id.UUID]int64{
				a: 60,
				b: 30,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	task := findCriticality(t, result, b)

	if task.EarliestStartMinutes != 85 ||
		task.EarliestFinishMinutes != 115 {
		t.Fatalf("unexpected lag calculation: %#v", task)
	}

	if result.ProjectDurationMinutes != 115 {
		t.Fatalf(
			"project duration = %d, want 115",
			result.ProjectDurationMinutes,
		)
	}
}

func TestCriticalPathHandlesIndependentTasks(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
		},
		nil,
	)

	result, err := graph.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: map[id.UUID]int64{
				a: 60,
				b: 30,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.ProjectDurationMinutes != 60 {
		t.Fatalf("project duration = %d, want 60", result.ProjectDurationMinutes)
	}

	aResult := findCriticality(t, result, a)
	bResult := findCriticality(t, result, b)

	if !aResult.Critical ||
		bResult.Critical ||
		bResult.TotalFloatMinutes != 30 ||
		bResult.FreeFloatMinutes != 30 {
		t.Fatal("independent Task float calculations are incorrect")
	}

	if len(result.CriticalPaths) != 1 ||
		!reflect.DeepEqual(result.CriticalPaths[0], []id.UUID{a}) {
		t.Fatalf("critical paths = %#v", result.CriticalPaths)
	}
}

func TestCriticalPathRejectsMissingExtraAndNegativeDurations(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)
	extra := graphTestID(t, 3)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
		},
		nil,
	)

	tests := []struct {
		name      string
		durations map[id.UUID]int64
	}{
		{
			name: "missing",
			durations: map[id.UUID]int64{
				a: 60,
			},
		},
		{
			name: "extra",
			durations: map[id.UUID]int64{
				a:     60,
				b:     30,
				extra: 10,
			},
		},
		{
			name: "negative",
			durations: map[id.UUID]int64{
				a: 60,
				b: -1,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := graph.AnalyzeCriticalPath(
				CriticalPathInput{
					Durations: test.durations,
				},
			)

			if !errors.Is(err, ErrInvalidDurationEstimate) {
				t.Fatalf("error = %v, want ErrInvalidDurationEstimate", err)
			}
		})
	}
}

func TestCriticalPathRejectsDurationOverflow(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, a, b, domain.DependencyFinishToStart, 1),
		},
	)

	_, err := graph.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: map[id.UUID]int64{
				a: math.MaxInt64,
				b: 1,
			},
		},
	)

	if !errors.Is(err, ErrDurationOverflow) {
		t.Fatalf("error = %v, want ErrDurationOverflow", err)
	}
}

func TestCriticalPathRejectsNegativeDurationAndLagOverflow(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	graph := durationGraph(
		t,
		[]Node{
			{ID: a},
			{ID: b},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, a, b, domain.DependencyFinishToStart, math.MaxInt32),
		},
	)

	_, err := graph.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: map[id.UUID]int64{
				a: math.MaxInt64,
				b: 1,
			},
		},
	)

	if !errors.Is(err, ErrDurationOverflow) {
		t.Fatalf("error = %v, want ErrDurationOverflow", err)
	}
}

func findCriticality(
	t *testing.T,
	result CriticalPathResult,
	taskID id.UUID,
) TaskCriticality {
	t.Helper()

	for _, item := range result.Tasks {
		if item.TaskID == taskID {
			return item
		}
	}

	t.Fatalf("criticality for Task %s not found", taskID.String())
	return TaskCriticality{}
}
