package graph

import (
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type syntheticGraphShape struct {
	name      string
	nodeCount int
	edgeCount int
	kind      string
}

type syntheticGraphData struct {
	nodes        []Node
	dependencies []domain.TaskDependency
	durations    map[id.UUID]int64
	increases    map[id.UUID]int64
}

var benchmarkShapes = []syntheticGraphShape{
	{
		name:      "dense_1000_nodes_5000_edges",
		nodeCount: 1000,
		edgeCount: 5000,
		kind:      "dense",
	},
	{
		name:      "long_chain_10000_nodes_9999_edges",
		nodeCount: 10000,
		edgeCount: 9999,
		kind:      "chain",
	},
	{
		name:      "wide_parallel_10000_nodes_5000_edges",
		nodeCount: 10000,
		edgeCount: 5000,
		kind:      "parallel",
	},
}

var (
	benchmarkGraphSink        *Graph
	benchmarkAnalysisSink     AnalysisResult
	benchmarkCriticalPathSink CriticalPathResult
	benchmarkImpactSink       ImpactResult
)

func makeSyntheticGraphData(
	b *testing.B,
	shape syntheticGraphShape,
) syntheticGraphData {
	b.Helper()

	if shape.nodeCount < 1 || shape.edgeCount < 0 {
		b.Fatalf("invalid synthetic graph shape: %#v", shape)
	}

	data := syntheticGraphData{
		nodes:        make([]Node, shape.nodeCount),
		dependencies: make([]domain.TaskDependency, 0, shape.edgeCount),
		durations:    make(map[id.UUID]int64, shape.nodeCount),
		increases:    make(map[id.UUID]int64),
	}

	baseTime := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	ids := make([]id.UUID, shape.nodeCount)

	for index := 0; index < shape.nodeCount; index++ {
		taskID, err := id.NewUUIDv7At(baseTime.Add(time.Duration(index) * time.Millisecond))
		if err != nil {
			b.Fatalf("generate synthetic Task ID %d: %v", index, err)
		}

		ids[index] = taskID
		data.nodes[index] = Node{ID: taskID, State: NodePending}
		data.durations[taskID] = int64(5 + index%17)

		if index%97 == 0 {
			data.increases[taskID] = 5
		}
	}

	addEdge := func(from, to int) {
		b.Helper()
		dependency, err := domain.NewTaskDependency(
			ids[from],
			ids[to],
			domain.DependencyFinishToStart,
			0,
		)
		if err != nil {
			b.Fatalf("create synthetic dependency %d -> %d: %v", from, to, err)
		}
		data.dependencies = append(data.dependencies, *dependency)
	}

	switch shape.kind {
	case "dense":
		// Enumerate forward-only pairs by increasing distance.
		// This creates an acyclic DAG with exactly the requested edge count.
		for distance := 1; distance < shape.nodeCount && len(data.dependencies) < shape.edgeCount; distance++ {
			for from := 0; from+distance < shape.nodeCount && len(data.dependencies) < shape.edgeCount; from++ {
				addEdge(from, from+distance)
			}
		}

	case "chain":
		for index := 0; index < shape.nodeCount-1; index++ {
			addEdge(index, index+1)
		}

	case "parallel":
		for pair := 0; pair < shape.edgeCount; pair++ {
			from := pair * 2
			to := from + 1
			if to >= shape.nodeCount {
				b.Fatalf("parallel graph shape has too few nodes for %d edges", shape.edgeCount)
			}
			addEdge(from, to)
		}

	default:
		b.Fatalf("unknown synthetic graph shape %q", shape.kind)
	}

	if len(data.dependencies) != shape.edgeCount {
		b.Fatalf(
			"synthetic graph generated %d edges, want %d",
			len(data.dependencies),
			shape.edgeCount,
		)
	}

	return data
}

func buildSyntheticGraph(
	b *testing.B,
	data syntheticGraphData,
) *Graph {
	b.Helper()

	result, err := NewGraph(data.nodes, data.dependencies)
	if err != nil {
		b.Fatalf("NewGraph() for synthetic benchmark: %v", err)
	}

	return result
}

func BenchmarkGraphBuild(b *testing.B) {
	for _, shape := range benchmarkShapes {
		shape := shape
		b.Run(shape.name, func(b *testing.B) {
			data := makeSyntheticGraphData(b, shape)
			b.ReportAllocs()
			b.ReportMetric(float64(shape.nodeCount), "nodes/op")
			b.ReportMetric(float64(shape.edgeCount), "edges/op")
			b.ResetTimer()

			for iteration := 0; iteration < b.N; iteration++ {
				result, err := NewGraph(data.nodes, data.dependencies)
				if err != nil {
					b.Fatal(err)
				}
				benchmarkGraphSink = result
			}
		})
	}
}

func BenchmarkGraphAnalyze(b *testing.B) {
	for _, shape := range benchmarkShapes {
		shape := shape
		b.Run(shape.name, func(b *testing.B) {
			data := makeSyntheticGraphData(b, shape)
			built := buildSyntheticGraph(b, data)
			b.ReportAllocs()
			b.ReportMetric(float64(shape.nodeCount), "nodes/op")
			b.ReportMetric(float64(shape.edgeCount), "edges/op")
			b.ResetTimer()

			for iteration := 0; iteration < b.N; iteration++ {
				result, err := built.Analyze(AnalysisInput{})
				if err != nil {
					b.Fatal(err)
				}
				benchmarkAnalysisSink = result
			}
		})
	}
}

func BenchmarkGraphCriticalPath(b *testing.B) {
	for _, shape := range benchmarkShapes {
		shape := shape
		b.Run(shape.name, func(b *testing.B) {
			data := makeSyntheticGraphData(b, shape)
			built := buildSyntheticGraph(b, data)
			b.ReportAllocs()
			b.ReportMetric(float64(shape.nodeCount), "nodes/op")
			b.ReportMetric(float64(shape.edgeCount), "edges/op")
			b.ResetTimer()

			for iteration := 0; iteration < b.N; iteration++ {
				result, err := built.AnalyzeCriticalPath(
					CriticalPathInput{Durations: data.durations},
				)
				if err != nil {
					b.Fatal(err)
				}
				benchmarkCriticalPathSink = result
			}
		})
	}
}

func BenchmarkGraphImpact(b *testing.B) {
	for _, shape := range benchmarkShapes {
		shape := shape
		b.Run(shape.name, func(b *testing.B) {
			data := makeSyntheticGraphData(b, shape)
			built := buildSyntheticGraph(b, data)
			b.ReportAllocs()
			b.ReportMetric(float64(shape.nodeCount), "nodes/op")
			b.ReportMetric(float64(shape.edgeCount), "edges/op")
			b.ResetTimer()

			for iteration := 0; iteration < b.N; iteration++ {
				result, err := built.AnalyzeImpact(
					ImpactInput{
						Durations:         data.durations,
						DurationIncreases: data.increases,
					},
				)
				if err != nil {
					b.Fatal(err)
				}
				benchmarkImpactSink = result
			}
		})
	}
}
