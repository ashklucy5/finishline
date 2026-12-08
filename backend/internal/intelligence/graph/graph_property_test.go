package graph

import (
	"encoding/binary"
	"errors"
	"math/rand"
	"reflect"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var propertyDependencyTypes = []domain.DependencyType{
	domain.DependencyFinishToStart,
	domain.DependencyStartToStart,
	domain.DependencyFinishToFinish,
	domain.DependencyStartToFinish,
}

func propertyUUID(value uint64) id.UUID {
	var result id.UUID
	binary.BigEndian.PutUint64(result[0:8], 0x0000000000007000)
	binary.BigEndian.PutUint64(result[8:16], value)
	result[6] = (result[6] & 0x0f) | 0x70
	result[8] = (result[8] & 0x3f) | 0x80
	return result
}

func generatedPropertyDAG(
	t testing.TB,
	seed int64,
	nodeCount int,
) ([]Node, []domain.TaskDependency, map[id.UUID]int64) {
	t.Helper()

	if nodeCount < 2 {
		t.Fatalf("generated graph node count = %d, want at least 2", nodeCount)
	}

	rng := rand.New(rand.NewSource(seed))
	nodes := make([]Node, nodeCount)
	durations := make(map[id.UUID]int64, nodeCount)
	ids := make([]id.UUID, nodeCount)

	for i := 0; i < nodeCount; i++ {
		taskID := propertyUUID(uint64(i + 1))
		ids[i] = taskID
		nodes[i] = Node{ID: taskID, State: NodePending}
		durations[taskID] = int64(1 + rng.Intn(120))
	}

	dependencies := make([]domain.TaskDependency, 0, nodeCount*2)
	seen := make(map[[2]int]struct{})

	addEdge := func(from, to int, dependencyType domain.DependencyType) {
		t.Helper()

		key := [2]int{from, to}
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}

		dependency, err := domain.NewTaskDependency(
			ids[from],
			ids[to],
			dependencyType,
			rng.Intn(16),
		)
		if err != nil {
			t.Fatalf("create generated dependency %d -> %d: %v", from, to, err)
		}
		dependencies = append(dependencies, *dependency)
	}

	// A chain guarantees a known path from the first node to the last.
	// The chain cycles through all four dependency types.
	for i := 0; i < nodeCount-1; i++ {
		addEdge(i, i+1, propertyDependencyTypes[i%len(propertyDependencyTypes)])
	}

	// Additional forward-only edges preserve DAG ordering.
	for from := 0; from < nodeCount; from++ {
		for to := from + 2; to < nodeCount; to++ {
			if rng.Intn(100) < 7 {
				addEdge(from, to, propertyDependencyTypes[rng.Intn(len(propertyDependencyTypes))])
			}
		}
	}

	// Input ordering must not influence graph results.
	rng.Shuffle(len(nodes), func(i, j int) {
		nodes[i], nodes[j] = nodes[j], nodes[i]
	})
	rng.Shuffle(len(dependencies), func(i, j int) {
		dependencies[i], dependencies[j] = dependencies[j], dependencies[i]
	})

	return nodes, dependencies, durations
}

func generatedDependencyOffset(
	dependency domain.TaskDependency,
	durations map[id.UUID]int64,
) int64 {
	predecessorDuration := durations[dependency.PredecessorTaskID()]
	successorDuration := durations[dependency.SuccessorTaskID()]
	lag := int64(dependency.LagMinutes())

	switch dependency.Type() {
	case domain.DependencyFinishToStart:
		return predecessorDuration + lag
	case domain.DependencyStartToStart:
		return lag
	case domain.DependencyFinishToFinish:
		return predecessorDuration - successorDuration + lag
	case domain.DependencyStartToFinish:
		return lag - successorDuration
	default:
		panic("generated property graph contains an unsupported dependency type")
	}
}

func assertGeneratedGraphProperties(
	t *testing.T,
	nodes []Node,
	dependencies []domain.TaskDependency,
	durations map[id.UUID]int64,
) {
	t.Helper()

	built, err := NewGraph(nodes, dependencies)
	if err != nil {
		t.Fatalf("NewGraph() rejected generated DAG: %v", err)
	}

	analysis, err := built.Analyze(AnalysisInput{})
	if err != nil {
		t.Fatalf("Analyze() rejected generated DAG: %v", err)
	}

	if len(analysis.TopologicalOrder) != len(nodes) {
		t.Fatalf(
			"topological order contains %d nodes, want %d",
			len(analysis.TopologicalOrder),
			len(nodes),
		)
	}

	position := make(map[id.UUID]int, len(nodes))
	for index, taskID := range analysis.TopologicalOrder {
		if _, exists := position[taskID]; exists {
			t.Fatalf("topological order contains duplicate Task %s", taskID)
		}
		position[taskID] = index
	}

	layerOf := make(map[id.UUID]int, len(nodes))
	for layerIndex, layer := range analysis.TopologicalLayers {
		for _, taskID := range layer {
			if _, exists := layerOf[taskID]; exists {
				t.Fatalf("topological layers contain duplicate Task %s", taskID)
			}
			layerOf[taskID] = layerIndex
		}
	}

	if len(layerOf) != len(nodes) {
		t.Fatalf("topological layers contain %d nodes, want %d", len(layerOf), len(nodes))
	}

	for _, dependency := range dependencies {
		predecessor := dependency.PredecessorTaskID()
		successor := dependency.SuccessorTaskID()

		if position[predecessor] >= position[successor] {
			t.Fatalf("topological order violates edge %s -> %s", predecessor, successor)
		}
		if layerOf[predecessor] >= layerOf[successor] {
			t.Fatalf("topological layers violate edge %s -> %s", predecessor, successor)
		}
	}

	assertCriticalPathProperties(t, built, dependencies, durations)

	// Reversing the input order must not change deterministic results.
	reversedNodes := append([]Node(nil), nodes...)
	reversedDependencies := append([]domain.TaskDependency(nil), dependencies...)

	for left, right := 0, len(reversedNodes)-1; left < right; left, right = left+1, right-1 {
		reversedNodes[left], reversedNodes[right] = reversedNodes[right], reversedNodes[left]
	}
	for left, right := 0, len(reversedDependencies)-1; left < right; left, right = left+1, right-1 {
		reversedDependencies[left], reversedDependencies[right] = reversedDependencies[right], reversedDependencies[left]
	}

	reordered, err := NewGraph(reversedNodes, reversedDependencies)
	if err != nil {
		t.Fatalf("NewGraph() rejected reordered generated DAG: %v", err)
	}

	reorderedAnalysis, err := reordered.Analyze(AnalysisInput{})
	if err != nil {
		t.Fatalf("Analyze() rejected reordered generated DAG: %v", err)
	}
	if !reflect.DeepEqual(analysis, reorderedAnalysis) {
		t.Fatal("graph analysis changed when input node/dependency order changed")
	}

	baselineCPM, err := built.AnalyzeCriticalPath(CriticalPathInput{Durations: durations})
	if err != nil {
		t.Fatalf("baseline Critical Path analysis failed: %v", err)
	}
	reorderedCPM, err := reordered.AnalyzeCriticalPath(CriticalPathInput{Durations: durations})
	if err != nil {
		t.Fatalf("reordered Critical Path analysis failed: %v", err)
	}
	if !reflect.DeepEqual(baselineCPM, reorderedCPM) {
		t.Fatal("Critical Path result changed when input order changed")
	}
}

func assertCriticalPathProperties(
	t *testing.T,
	built *Graph,
	dependencies []domain.TaskDependency,
	durations map[id.UUID]int64,
) {
	t.Helper()

	result, err := built.AnalyzeCriticalPath(CriticalPathInput{Durations: durations})
	if err != nil {
		t.Fatalf("AnalyzeCriticalPath(): %v", err)
	}

	earliestStart := make(map[id.UUID]int64, len(durations))
	earliestFinish := make(map[id.UUID]int64, len(durations))
	criticalByID := make(map[id.UUID]bool, len(durations))
	criticalIDs := make([]id.UUID, 0)
	var expectedProjectDuration int64

	// Independent forward pass.
	for _, item := range result.Tasks {
		expectedStart := int64(0)
		for _, dependency := range dependencies {
			if dependency.SuccessorTaskID() != item.TaskID {
				continue
			}
			candidate := earliestStart[dependency.PredecessorTaskID()] +
				generatedDependencyOffset(dependency, durations)
			if candidate > expectedStart {
				expectedStart = candidate
			}
		}

		expectedFinish := expectedStart + durations[item.TaskID]
		if item.EarliestStartMinutes != expectedStart {
			t.Fatalf("Task %s ES = %d, independently calculated %d", item.TaskID, item.EarliestStartMinutes, expectedStart)
		}
		if item.EarliestFinishMinutes != expectedFinish {
			t.Fatalf("Task %s EF = %d, independently calculated %d", item.TaskID, item.EarliestFinishMinutes, expectedFinish)
		}

		earliestStart[item.TaskID] = expectedStart
		earliestFinish[item.TaskID] = expectedFinish
		if expectedFinish > expectedProjectDuration {
			expectedProjectDuration = expectedFinish
		}
	}

	if result.ProjectDurationMinutes != expectedProjectDuration {
		t.Fatalf("project duration = %d, independently calculated %d", result.ProjectDurationMinutes, expectedProjectDuration)
	}

	// Independent backward pass.
	latestStart := make(map[id.UUID]int64, len(durations))
	latestFinish := make(map[id.UUID]int64, len(durations))
	for taskID, duration := range durations {
		latestStart[taskID] = expectedProjectDuration - duration
	}

	for index := len(result.Tasks) - 1; index >= 0; index-- {
		item := result.Tasks[index]
		for _, dependency := range dependencies {
			if dependency.PredecessorTaskID() != item.TaskID {
				continue
			}
			candidate := latestStart[dependency.SuccessorTaskID()] -
				generatedDependencyOffset(dependency, durations)
			if candidate < latestStart[item.TaskID] {
				latestStart[item.TaskID] = candidate
			}
		}
		latestFinish[item.TaskID] = latestStart[item.TaskID] + durations[item.TaskID]
	}

	for _, item := range result.Tasks {
		expectedTotalFloat := latestStart[item.TaskID] - earliestStart[item.TaskID]
		if item.LatestStartMinutes != latestStart[item.TaskID] {
			t.Fatalf("Task %s LS = %d, independently calculated %d", item.TaskID, item.LatestStartMinutes, latestStart[item.TaskID])
		}
		if item.LatestFinishMinutes != latestFinish[item.TaskID] {
			t.Fatalf("Task %s LF = %d, independently calculated %d", item.TaskID, item.LatestFinishMinutes, latestFinish[item.TaskID])
		}
		if item.TotalFloatMinutes != expectedTotalFloat {
			t.Fatalf("Task %s total float = %d, independently calculated %d", item.TaskID, item.TotalFloatMinutes, expectedTotalFloat)
		}
		if expectedTotalFloat < 0 {
			t.Fatalf("Task %s has negative total float %d", item.TaskID, expectedTotalFloat)
		}

		expectedFreeFloat := int64(^uint64(0) >> 1)
		hasOutgoing := false
		for _, dependency := range dependencies {
			if dependency.PredecessorTaskID() != item.TaskID {
				continue
			}
			hasOutgoing = true
			candidate := earliestStart[dependency.SuccessorTaskID()] -
				(earliestStart[item.TaskID] + generatedDependencyOffset(dependency, durations))
			if candidate < expectedFreeFloat {
				expectedFreeFloat = candidate
			}
		}
		if !hasOutgoing {
			expectedFreeFloat = expectedProjectDuration - earliestFinish[item.TaskID]
		}
		if item.FreeFloatMinutes != expectedFreeFloat {
			t.Fatalf("Task %s free float = %d, independently calculated %d", item.TaskID, item.FreeFloatMinutes, expectedFreeFloat)
		}
		if expectedFreeFloat < 0 {
			t.Fatalf("Task %s has negative free float %d", item.TaskID, expectedFreeFloat)
		}

		expectedCritical := expectedTotalFloat == 0
		if item.Critical != expectedCritical {
			t.Fatalf("Task %s critical = %v, want %v", item.TaskID, item.Critical, expectedCritical)
		}
		criticalByID[item.TaskID] = expectedCritical
		if expectedCritical {
			criticalIDs = append(criticalIDs, item.TaskID)
		}
	}

	if !reflect.DeepEqual(result.CriticalTaskIDs, criticalIDs) {
		t.Fatalf("critical Task IDs = %v, independently calculated %v", result.CriticalTaskIDs, criticalIDs)
	}

	// Every returned critical path must contain only critical Tasks and
	// every adjacent pair must be a tight dependency constraint.
	tightIncoming := make(map[id.UUID]int)
	tightOutgoing := make(map[id.UUID]int)
	tightEdges := make(map[[2]id.UUID]struct{})

	for _, dependency := range dependencies {
		predecessor := dependency.PredecessorTaskID()
		successor := dependency.SuccessorTaskID()

		if !criticalByID[predecessor] || !criticalByID[successor] {
			continue
		}

		if earliestStart[successor] == earliestStart[predecessor]+generatedDependencyOffset(dependency, durations) {
			key := [2]id.UUID{predecessor, successor}
			tightEdges[key] = struct{}{}
			tightOutgoing[predecessor]++
			tightIncoming[successor]++
		}
	}

	for _, path := range result.CriticalPaths {
		if len(path) == 0 {
			t.Fatal("Critical Path result contains an empty path")
		}
		for _, taskID := range path {
			if !criticalByID[taskID] {
				t.Fatalf("critical path contains noncritical Task %s", taskID)
			}
		}
		if tightIncoming[path[0]] != 0 {
			t.Fatalf("critical path starts at Task %s with a tight predecessor", path[0])
		}
		if tightOutgoing[path[len(path)-1]] != 0 {
			t.Fatalf("critical path ends at Task %s with a tight successor", path[len(path)-1])
		}
		for index := 1; index < len(path); index++ {
			key := [2]id.UUID{path[index-1], path[index]}
			if _, exists := tightEdges[key]; !exists {
				t.Fatalf("critical path contains a non-tight or missing edge %s -> %s", path[index-1], path[index])
			}
		}
	}
}

func TestGraphPropertiesGeneratedDAGs(t *testing.T) {
	for seed := int64(1); seed <= 100; seed++ {
		nodeCount := 2 + int(seed%63)
		t.Run("seed_"+itoa(seed), func(t *testing.T) {
			nodes, dependencies, durations := generatedPropertyDAG(t, seed, nodeCount)
			assertGeneratedGraphProperties(t, nodes, dependencies, durations)
		})
	}
}

func TestGraphPropertiesGeneratedCyclesAreRejected(t *testing.T) {
	for seed := int64(1); seed <= 50; seed++ {
		nodeCount := 2 + int(seed%63)
		t.Run("seed_"+itoa(seed), func(t *testing.T) {
			nodes, dependencies, _ := generatedPropertyDAG(t, seed, nodeCount)

			closingEdge, err := domain.NewTaskDependency(
				propertyUUID(uint64(nodeCount)),
				propertyUUID(1),
				domain.DependencyFinishToStart,
				0,
			)
			if err != nil {
				t.Fatal(err)
			}

			cyclic := append(append([]domain.TaskDependency(nil), dependencies...), *closingEdge)

			_, err = NewGraph(nodes, cyclic)
			if !errors.Is(err, ErrDependencyCycle) {
				t.Fatalf("NewGraph() error = %v, want ErrDependencyCycle", err)
			}

			var cycleError *DependencyCycleError
			if !errors.As(err, &cycleError) {
				t.Fatalf("cycle error %T does not expose DependencyCycleError", err)
			}

			path := cycleError.Path()
			if len(path) < 3 || path[0] != path[len(path)-1] {
				t.Fatalf("cycle path is not closed: %v", path)
			}

			edges := make(map[[2]id.UUID]struct{}, len(cyclic))
			for _, dependency := range cyclic {
				edges[[2]id.UUID{dependency.PredecessorTaskID(), dependency.SuccessorTaskID()}] = struct{}{}
			}
			for index := 1; index < len(path); index++ {
				if _, exists := edges[[2]id.UUID{path[index-1], path[index]}]; !exists {
					t.Fatalf("reported cycle path contains nonexistent edge %s -> %s", path[index-1], path[index])
				}
			}
		})
	}
}

func FuzzGraphGeneratedDAGInvariants(f *testing.F) {
	f.Add(uint64(1), uint8(12))
	f.Add(uint64(42), uint8(32))
	f.Add(uint64(20261208), uint8(48))

	f.Fuzz(func(t *testing.T, seed uint64, rawNodeCount uint8) {
		nodeCount := 2 + int(rawNodeCount%63)
		nodes, dependencies, durations := generatedPropertyDAG(t, int64(seed), nodeCount)
		assertGeneratedGraphProperties(t, nodes, dependencies, durations)

		closingEdge, err := domain.NewTaskDependency(
			propertyUUID(uint64(nodeCount)),
			propertyUUID(1),
			domain.DependencyFinishToStart,
			0,
		)
		if err != nil {
			t.Fatal(err)
		}

		cyclic := append(append([]domain.TaskDependency(nil), dependencies...), *closingEdge)
		if _, err := NewGraph(nodes, cyclic); !errors.Is(err, ErrDependencyCycle) {
			t.Fatalf("generated cycle was not rejected: %v", err)
		}
	})
}

func itoa(value int64) string {
	if value == 0 {
		return "0"
	}
	var buffer [20]byte
	index := len(buffer)
	for value > 0 {
		index--
		buffer[index] = byte('0' + value%10)
		value /= 10
	}
	return string(buffer[index:])
}
