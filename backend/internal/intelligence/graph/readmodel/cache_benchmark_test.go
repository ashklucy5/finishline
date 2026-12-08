package readmodel

import (
	"testing"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	cacheBenchmarkNodeCount = 1000
	cacheBenchmarkEdgeCount = 5000
)

var benchmarkSnapshotSink *Snapshot

func makeCacheBenchmarkSnapshot(b *testing.B) *Snapshot {
	b.Helper()

	baseTime := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	projectID, err := id.NewUUIDv7At(baseTime)
	if err != nil {
		b.Fatalf("generate benchmark Project ID: %v", err)
	}

	nodes := make([]graph.Node, cacheBenchmarkNodeCount)
	tasks := make([]TaskNode, cacheBenchmarkNodeCount)
	taskIDs := make([]id.UUID, cacheBenchmarkNodeCount)

	for index := 0; index < cacheBenchmarkNodeCount; index++ {
		taskID, err := id.NewUUIDv7At(
			baseTime.Add(time.Duration(index+1) * time.Millisecond),
		)
		if err != nil {
			b.Fatalf("generate benchmark Task ID %d: %v", index, err)
		}

		taskIDs[index] = taskID
		nodes[index] = graph.Node{
			ID:    taskID,
			State: graph.NodePending,
		}

		tasks[index] = TaskNode{
			ID:         taskID,
			Title:      "Synthetic benchmark Task",
			Status:     "ready",
			GraphState: graph.NodePending,
			TaskType:   "task",
			Priority:   3,
			Revision:   1,
		}
	}

	domainDependencies := make(
		[]taskdomain.TaskDependency,
		0,
		cacheBenchmarkEdgeCount,
	)

	dependencies := make(
		[]DependencyEdge,
		0,
		cacheBenchmarkEdgeCount,
	)

	addEdge := func(from, to int) {
		b.Helper()

		dependency, err := taskdomain.NewTaskDependency(
			taskIDs[from],
			taskIDs[to],
			taskdomain.DependencyFinishToStart,
			0,
		)
		if err != nil {
			b.Fatalf("create benchmark dependency %d -> %d: %v", from, to, err)
		}

		domainDependencies = append(domainDependencies, *dependency)

		dependencies = append(dependencies, DependencyEdge{
			PredecessorTaskID: taskIDs[from],
			SuccessorTaskID:   taskIDs[to],
			Type:              string(taskdomain.DependencyFinishToStart),
			LagMinutes:        0,
		})
	}

	for distance := 1; distance < cacheBenchmarkNodeCount &&
		len(domainDependencies) < cacheBenchmarkEdgeCount; distance++ {
		for from := 0; from+distance < cacheBenchmarkNodeCount &&
			len(domainDependencies) < cacheBenchmarkEdgeCount; from++ {
			addEdge(from, from+distance)
		}
	}

	if len(domainDependencies) != cacheBenchmarkEdgeCount {
		b.Fatalf(
			"benchmark generated %d dependencies, want %d",
			len(domainDependencies),
			cacheBenchmarkEdgeCount,
		)
	}

	taskGraph, err := graph.NewGraph(nodes, domainDependencies)
	if err != nil {
		b.Fatalf("build benchmark graph: %v", err)
	}

	return &Snapshot{
		ReadModelVersion: ReadModelVersion,
		ProjectID:        projectID,
		GraphRevision:    1,

		Project: ProjectNode{
			ID:       projectID,
			Title:    "Synthetic benchmark Project",
			Status:   "active",
			Priority: 3,
			Timezone: "UTC",
			Revision: 1,
		},

		Milestones:   make([]MilestoneNode, 0),
		Tasks:        tasks,
		Dependencies: dependencies,
		Hierarchy:    make([]HierarchyEdge, 0),

		Graph:    taskGraph,
		LoadedAt: baseTime,
	}
}

func BenchmarkGraphReadModelCacheHit1000Nodes5000Edges(b *testing.B) {
	snapshot := makeCacheBenchmarkSnapshot(b)

	cache, err := NewCache(4)
	if err != nil {
		b.Fatal(err)
	}

	if err := cache.Put(snapshot); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ReportMetric(cacheBenchmarkNodeCount, "nodes/op")
	b.ReportMetric(cacheBenchmarkEdgeCount, "edges/op")
	b.ResetTimer()

	for iteration := 0; iteration < b.N; iteration++ {
		result, ok := cache.Get(
			snapshot.ProjectID,
			snapshot.GraphRevision,
		)
		if !ok {
			b.Fatal("expected warm graph cache hit")
		}

		benchmarkSnapshotSink = result
	}
}

func BenchmarkGraphReadModelCacheMiss1000Nodes5000Edges(b *testing.B) {
	snapshot := makeCacheBenchmarkSnapshot(b)

	cache, err := NewCache(4)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ReportMetric(cacheBenchmarkNodeCount, "nodes/op")
	b.ReportMetric(cacheBenchmarkEdgeCount, "edges/op")
	b.ResetTimer()

	for iteration := 0; iteration < b.N; iteration++ {
		revision := int64(iteration + 1)

		if _, ok := cache.Get(snapshot.ProjectID, revision); ok {
			b.Fatal("expected cold graph cache miss")
		}
	}
}

func BenchmarkGraphReadModelCacheMissAndPopulate1000Nodes5000Edges(b *testing.B) {
	snapshot := makeCacheBenchmarkSnapshot(b)

	cache, err := NewCache(1)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ReportMetric(cacheBenchmarkNodeCount, "nodes/op")
	b.ReportMetric(cacheBenchmarkEdgeCount, "edges/op")
	b.ResetTimer()

	for iteration := 0; iteration < b.N; iteration++ {
		revision := int64(iteration + 1)
		snapshot.GraphRevision = revision

		if _, ok := cache.Get(snapshot.ProjectID, revision); ok {
			b.Fatal("expected cold graph cache miss")
		}

		if err := cache.Put(snapshot); err != nil {
			b.Fatal(err)
		}
	}
}
