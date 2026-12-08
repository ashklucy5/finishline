package readmodel

import (
	"math"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func cacheTestID(t *testing.T, minute int) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(
		time.Date(2026, 12, 8, 12, minute, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func cacheTestSnapshot(
	t *testing.T,
	projectID id.UUID,
	revision int64,
	title string,
) *Snapshot {
	t.Helper()

	taskID := cacheTestID(t, int(revision)+10)

	taskGraph, err := graph.NewGraph(
		[]graph.Node{
			{ID: taskID, State: graph.NodePending},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	return &Snapshot{
		ReadModelVersion: ReadModelVersion,
		ProjectID:        projectID,
		GraphRevision:    revision,
		Project: ProjectNode{
			ID:       projectID,
			Title:    title,
			Revision: 1,
		},
		Tasks: []TaskNode{
			{
				ID:         taskID,
				Title:      "Test Task",
				GraphState: graph.NodePending,
				Revision:   1,
			},
		},
		Graph:    taskGraph,
		LoadedAt: time.Now().UTC(),
	}
}

func TestCacheSeparatesProjectGraphRevisions(t *testing.T) {
	cache, err := NewCache(4)
	if err != nil {
		t.Fatal(err)
	}

	projectID := cacheTestID(t, 1)

	if err := cache.Put(cacheTestSnapshot(t, projectID, 1, "Revision One")); err != nil {
		t.Fatal(err)
	}

	if err := cache.Put(cacheTestSnapshot(t, projectID, 2, "Revision Two")); err != nil {
		t.Fatal(err)
	}

	first, ok := cache.Get(projectID, 1)
	if !ok || first.Project.Title != "Revision One" {
		t.Fatal("revision one cache entry was not isolated")
	}

	second, ok := cache.Get(projectID, 2)
	if !ok || second.Project.Title != "Revision Two" {
		t.Fatal("revision two cache entry was not isolated")
	}
}

func TestCacheReturnsDefensiveCopies(t *testing.T) {
	cache, err := NewCache(2)
	if err != nil {
		t.Fatal(err)
	}

	projectID := cacheTestID(t, 1)

	if err := cache.Put(cacheTestSnapshot(t, projectID, 1, "Original")); err != nil {
		t.Fatal(err)
	}

	first, ok := cache.Get(projectID, 1)
	if !ok {
		t.Fatal("expected cache hit")
	}

	first.Project.Title = "Tampered"
	first.Tasks[0].Title = "Tampered"

	second, ok := cache.Get(projectID, 1)
	if !ok {
		t.Fatal("expected second cache hit")
	}

	if second.Project.Title != "Original" ||
		second.Tasks[0].Title != "Test Task" {
		t.Fatal("cache returned mutable internal data")
	}
}

func TestCacheEvictsLeastRecentlyUsedEntry(t *testing.T) {
	cache, err := NewCache(2)
	if err != nil {
		t.Fatal(err)
	}

	a := cacheTestID(t, 1)
	b := cacheTestID(t, 2)
	c := cacheTestID(t, 3)

	if err := cache.Put(cacheTestSnapshot(t, a, 1, "A")); err != nil {
		t.Fatal(err)
	}

	if err := cache.Put(cacheTestSnapshot(t, b, 1, "B")); err != nil {
		t.Fatal(err)
	}

	if _, ok := cache.Get(a, 1); !ok {
		t.Fatal("expected A cache hit")
	}

	if err := cache.Put(cacheTestSnapshot(t, c, 1, "C")); err != nil {
		t.Fatal(err)
	}

	if _, ok := cache.Get(b, 1); ok {
		t.Fatal("least recently used B was not evicted")
	}

	if _, ok := cache.Get(a, 1); !ok {
		t.Fatal("recently used A should remain cached")
	}

	stats := cache.Stats()

	if stats.Entries != 2 || stats.Evictions != 1 {
		t.Fatalf("unexpected cache statistics: %#v", stats)
	}
}

func TestCacheInvalidatesEveryRevisionOfProject(t *testing.T) {
	cache, err := NewCache(4)
	if err != nil {
		t.Fatal(err)
	}

	projectID := cacheTestID(t, 1)

	for revision := int64(1); revision <= 3; revision++ {
		if err := cache.Put(
			cacheTestSnapshot(t, projectID, revision, "Project"),
		); err != nil {
			t.Fatal(err)
		}
	}

	cache.InvalidateProject(projectID)

	for revision := int64(1); revision <= 3; revision++ {
		if _, ok := cache.Get(projectID, revision); ok {
			t.Fatalf("revision %d survived invalidation", revision)
		}
	}
}

func TestCacheRejectsInvalidSnapshots(t *testing.T) {
	cache, err := NewCache(2)
	if err != nil {
		t.Fatal(err)
	}

	if err := cache.Put(nil); err == nil {
		t.Fatal("nil snapshot was accepted")
	}

	if err := cache.Put(&Snapshot{}); err == nil {
		t.Fatal("invalid snapshot was accepted")
	}
}

func TestValidateLayoutUpdatesRejectsInvalidCoordinates(t *testing.T) {
	nodeID := cacheTestID(t, 1)

	tests := []struct {
		name   string
		update LayoutUpdate
	}{
		{
			name: "NaN",
			update: LayoutUpdate{
				NodeID: nodeID,
				X:      math.NaN(),
			},
		},
		{
			name: "infinite",
			update: LayoutUpdate{
				NodeID: nodeID,
				X:      math.Inf(1),
			},
		},
		{
			name: "outside coordinate range",
			update: LayoutUpdate{
				NodeID: nodeID,
				X:      MaxCoordinate + 1,
			},
		},
		{
			name: "negative expected revision",
			update: LayoutUpdate{
				NodeID:           nodeID,
				ExpectedRevision: -1,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateLayoutUpdates(
				"main",
				[]LayoutUpdate{test.update},
			)

			if err == nil {
				t.Fatal("invalid layout update was accepted")
			}
		})
	}
}

func TestValidateLayoutUpdatesRejectsDuplicateNodes(t *testing.T) {
	nodeID := cacheTestID(t, 1)

	err := ValidateLayoutUpdates(
		"main",
		[]LayoutUpdate{
			{NodeID: nodeID},
			{NodeID: nodeID},
		},
	)

	if err != ErrDuplicateLayoutNode {
		t.Fatalf("error = %v, want ErrDuplicateLayoutNode", err)
	}
}

func TestValidateLayoutUpdatesAcceptsValidCoordinates(t *testing.T) {
	err := ValidateLayoutUpdates(
		"main",
		[]LayoutUpdate{
			{
				NodeID:           cacheTestID(t, 1),
				X:                -120.5,
				Y:                450.25,
				Pinned:           true,
				ExpectedRevision: 0,
			},
		},
	)

	if err != nil {
		t.Fatalf("valid layout rejected: %v", err)
	}
}
