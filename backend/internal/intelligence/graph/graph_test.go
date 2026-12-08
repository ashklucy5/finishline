package graph

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func graphTestID(t *testing.T, minute int) id.UUID {
	t.Helper()

	at := time.Date(
		2026, 12, 8,
		12, minute, 0, 0,
		time.UTC,
	)

	value, err := id.NewUUIDv7At(at)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func graphTestDependency(
	t *testing.T,
	predecessor id.UUID,
	successor id.UUID,
	kind domain.DependencyType,
	lag int,
) domain.TaskDependency {
	t.Helper()

	dependency, err := domain.NewTaskDependency(
		predecessor,
		successor,
		kind,
		lag,
	)
	if err != nil {
		t.Fatal(err)
	}

	return *dependency
}

func TestGraphProducesDeterministicTopologicalLayers(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)
	c := graphTestID(t, 3)
	d := graphTestID(t, 4)

	graph, err := NewGraph(
		[]Node{
			{ID: d},
			{ID: c},
			{ID: b},
			{ID: a},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, c, d, domain.DependencyFinishToStart, 0),
			graphTestDependency(t, b, c, domain.DependencyFinishToStart, 0),
			graphTestDependency(t, a, c, domain.DependencyFinishToStart, 0),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := graph.Analyze(AnalysisInput{})
	if err != nil {
		t.Fatal(err)
	}

	wantOrder := []id.UUID{a, b, c, d}

	if !reflect.DeepEqual(result.TopologicalOrder, wantOrder) {
		t.Fatalf(
			"topological order = %v, want %v",
			result.TopologicalOrder,
			wantOrder,
		)
	}

	wantLayers := [][]id.UUID{
		{a, b},
		{c},
		{d},
	}

	if !reflect.DeepEqual(result.TopologicalLayers, wantLayers) {
		t.Fatalf(
			"topological layers = %v, want %v",
			result.TopologicalLayers,
			wantLayers,
		)
	}

	if !reflect.DeepEqual(
		result.ReadyToStart,
		[]id.UUID{a, b},
	) {
		t.Fatalf("ready Tasks = %v, want %v", result.ReadyToStart, []id.UUID{a, b})
	}
}

func TestGraphSupportsAllFourDependencyTypes(t *testing.T) {
	tests := []struct {
		name        string
		kind        domain.DependencyType
		startReady  bool
		finishReady bool
	}{
		{
			name:        "finish to start",
			kind:        domain.DependencyFinishToStart,
			startReady:  false,
			finishReady: true,
		},
		{
			name:        "start to start",
			kind:        domain.DependencyStartToStart,
			startReady:  false,
			finishReady: true,
		},
		{
			name:        "finish to finish",
			kind:        domain.DependencyFinishToFinish,
			startReady:  true,
			finishReady: false,
		},
		{
			name:        "start to finish",
			kind:        domain.DependencyStartToFinish,
			startReady:  true,
			finishReady: false,
		},
	}

	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			a := graphTestID(t, i*2+1)
			b := graphTestID(t, i*2+2)

			graph, err := NewGraph(
				[]Node{
					{ID: a, State: NodePending},
					{ID: b, State: NodePending},
				},
				[]domain.TaskDependency{
					graphTestDependency(t, a, b, test.kind, 15),
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			result, err := graph.Analyze(AnalysisInput{})
			if err != nil {
				t.Fatal(err)
			}

			var evaluation NodeEvaluation

			for _, item := range result.Nodes {
				if item.TaskID == b {
					evaluation = item
					break
				}
			}

			if evaluation.DependencyStartPermitted != test.startReady {
				t.Fatalf(
					"start permitted = %v, want %v",
					evaluation.DependencyStartPermitted,
					test.startReady,
				)
			}

			if evaluation.FinishPermitted != test.finishReady {
				t.Fatalf(
					"finish permitted = %v, want %v",
					evaluation.FinishPermitted,
					test.finishReady,
				)
			}

			if evaluation.BlockingStartDependencies == nil &&
				!test.startReady {
				t.Fatal("missing start dependency explanation")
			}

			if evaluation.BlockingFinishDependencies == nil &&
				!test.finishReady {
				t.Fatal("missing finish dependency explanation")
			}
		})
	}
}

func TestGraphStartAndFinishGatesForInProgressPredecessor(t *testing.T) {
	tests := []struct {
		kind        domain.DependencyType
		startReady  bool
		finishReady bool
	}{
		{domain.DependencyFinishToStart, false, true},
		{domain.DependencyStartToStart, true, true},
		{domain.DependencyFinishToFinish, true, false},
		{domain.DependencyStartToFinish, true, true},
	}

	for i, test := range tests {
		t.Run(string(test.kind), func(t *testing.T) {
			a := graphTestID(t, i*2+1)
			b := graphTestID(t, i*2+2)

			graph, err := NewGraph(
				[]Node{
					{ID: a, State: NodeInProgress},
					{ID: b, State: NodePending},
				},
				[]domain.TaskDependency{
					graphTestDependency(t, a, b, test.kind, 0),
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			result, err := graph.Analyze(AnalysisInput{})
			if err != nil {
				t.Fatal(err)
			}

			evaluation := findNodeEvaluation(t, result, b)

			if evaluation.DependencyStartPermitted != test.startReady ||
				evaluation.FinishPermitted != test.finishReady {
				t.Fatalf(
					"start=%v finish=%v; want start=%v finish=%v",
					evaluation.DependencyStartPermitted,
					evaluation.FinishPermitted,
					test.startReady,
					test.finishReady,
				)
			}
		})
	}
}

func TestGraphRejectsDependencyCycleWithActualPath(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)
	c := graphTestID(t, 3)

	_, err := NewGraph(
		[]Node{
			{ID: a},
			{ID: b},
			{ID: c},
		},
		[]domain.TaskDependency{
			graphTestDependency(t, a, b, domain.DependencyFinishToStart, 0),
			graphTestDependency(t, b, c, domain.DependencyFinishToStart, 0),
			graphTestDependency(t, c, a, domain.DependencyFinishToStart, 0),
		},
	)

	if !errors.Is(err, ErrDependencyCycle) {
		t.Fatalf("error = %v, want ErrDependencyCycle", err)
	}

	var cycleErr *DependencyCycleError

	if !errors.As(err, &cycleErr) {
		t.Fatalf("error %T does not expose cycle path", err)
	}

	want := []id.UUID{a, b, c, a}

	if !reflect.DeepEqual(cycleErr.Path(), want) {
		t.Fatalf("cycle path = %v, want %v", cycleErr.Path(), want)
	}
}

func TestGraphRejectsDuplicateNodesAndEdges(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	_, err := NewGraph(
		[]Node{
			{ID: a},
			{ID: a},
		},
		nil,
	)

	if !errors.Is(err, ErrDuplicateGraphNode) {
		t.Fatalf("duplicate node error = %v", err)
	}

	dependency := graphTestDependency(
		t,
		a,
		b,
		domain.DependencyFinishToStart,
		0,
	)

	_, err = NewGraph(
		[]Node{
			{ID: a},
			{ID: b},
		},
		[]domain.TaskDependency{dependency, dependency},
	)

	if !errors.Is(err, ErrDuplicateGraphEdge) {
		t.Fatalf("duplicate edge error = %v", err)
	}
}

func TestGraphRejectsUnknownDependencyNodes(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	_, err := NewGraph(
		[]Node{{ID: a}},
		[]domain.TaskDependency{
			graphTestDependency(t, a, b, domain.DependencyFinishToStart, 0),
		},
	)

	if !errors.Is(err, ErrUnknownDependencyNode) {
		t.Fatalf("error = %v, want unknown dependency node", err)
	}
}

func TestGraphRejectsInvalidNodeState(t *testing.T) {
	a := graphTestID(t, 1)

	_, err := NewGraph(
		[]Node{
			{ID: a, State: "maybe_done"},
		},
		nil,
	)

	if !errors.Is(err, ErrInvalidNodeState) {
		t.Fatalf("error = %v, want invalid node state", err)
	}
}

func TestGraphNodesAndDependenciesAreDefensivelyCopied(t *testing.T) {
	a := graphTestID(t, 1)
	b := graphTestID(t, 2)

	dependency := graphTestDependency(
		t,
		a,
		b,
		domain.DependencyFinishToStart,
		10,
	)

	graph, err := NewGraph(
		[]Node{
			{ID: a},
			{ID: b},
		},
		[]domain.TaskDependency{dependency},
	)
	if err != nil {
		t.Fatal(err)
	}

	nodes := graph.Nodes()
	nodes[0] = Node{}

	dependencies := graph.Dependencies()
	dependencies[0] = domain.TaskDependency{}

	if _, exists := graph.Node(a); !exists {
		t.Fatal("graph nodes were modified through returned slice")
	}

	if graph.Dependencies()[0].PredecessorTaskID() != a {
		t.Fatal("graph dependencies were modified through returned slice")
	}
}

func findNodeEvaluation(
	t *testing.T,
	result AnalysisResult,
	taskID id.UUID,
) NodeEvaluation {
	t.Helper()

	for _, evaluation := range result.Nodes {
		if evaluation.TaskID == taskID {
			return evaluation
		}
	}

	t.Fatalf("Task %s was not evaluated", taskID.String())
	return NodeEvaluation{}
}
