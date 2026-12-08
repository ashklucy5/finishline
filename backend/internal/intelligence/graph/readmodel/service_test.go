package readmodel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type testGraphRepository struct {
	revision int64
	snapshot *Snapshot

	loads          int
	revisionErrors int
}

func (repository *testGraphRepository) GraphRevision(
	ctx context.Context,
	projectID id.UUID,
) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	return repository.revision, nil
}

func (repository *testGraphRepository) LoadProjectGraph(
	ctx context.Context,
	projectID id.UUID,
	expectedRevision int64,
) (*Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	repository.loads++

	if repository.revisionErrors > 0 {
		repository.revisionErrors--
		return nil, ErrGraphRevisionChanged
	}

	if expectedRevision != repository.revision {
		return nil, ErrGraphRevisionChanged
	}

	return repository.snapshot.Clone(), nil
}

func TestServiceCachesProjectGraphByRevision(t *testing.T) {
	projectID := cacheTestID(t, 1)

	repository := &testGraphRepository{
		revision: 1,
		snapshot: cacheTestSnapshot(t, projectID, 1, "Original"),
	}

	cache, err := NewCache(4)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewService(repository, cache, nil)
	if err != nil {
		t.Fatal(err)
	}

	first, err := service.GetProjectGraph(
		context.Background(),
		projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	second, err := service.GetProjectGraph(
		context.Background(),
		projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if repository.loads != 1 {
		t.Fatalf("repository loads = %d, want 1", repository.loads)
	}

	if first.Project.Title != second.Project.Title {
		t.Fatal("cached result changed between reads")
	}

	stats := service.CacheStats()

	if stats.Hits != 1 || stats.Misses != 1 {
		t.Fatalf("unexpected cache statistics: %#v", stats)
	}
}

func TestServiceAutomaticallyUsesNewGraphRevision(t *testing.T) {
	projectID := cacheTestID(t, 1)

	repository := &testGraphRepository{
		revision: 1,
		snapshot: cacheTestSnapshot(t, projectID, 1, "Revision One"),
	}

	service, err := NewService(repository, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	first, err := service.GetProjectGraph(
		context.Background(),
		projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if first.Project.Title != "Revision One" {
		t.Fatal("incorrect initial graph")
	}

	repository.revision = 2
	repository.snapshot = cacheTestSnapshot(
		t,
		projectID,
		2,
		"Revision Two",
	)

	second, err := service.GetProjectGraph(
		context.Background(),
		projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if second.Project.Title != "Revision Two" ||
		second.GraphRevision != 2 {
		t.Fatalf("stale graph was returned: %#v", second)
	}

	if repository.loads != 2 {
		t.Fatalf("repository loads = %d, want 2", repository.loads)
	}
}

func TestServiceRetriesRevisionChangesDuringLoading(t *testing.T) {
	projectID := cacheTestID(t, 1)

	repository := &testGraphRepository{
		revision:       1,
		snapshot:       cacheTestSnapshot(t, projectID, 1, "Stable"),
		revisionErrors: 1,
	}

	service, err := NewService(repository, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.GetProjectGraph(
		context.Background(),
		projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.Project.Title != "Stable" {
		t.Fatal("retry did not return the consistent graph")
	}

	if repository.loads != 2 {
		t.Fatalf("repository loads = %d, want 2", repository.loads)
	}
}

func TestServiceReturnsRevisionChangedAfterRetryLimit(t *testing.T) {
	projectID := cacheTestID(t, 1)

	repository := &testGraphRepository{
		revision:       1,
		snapshot:       cacheTestSnapshot(t, projectID, 1, "Unstable"),
		revisionErrors: maxGraphRevisionRetries,
	}

	service, err := NewService(repository, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.GetProjectGraph(
		context.Background(),
		projectID,
	)

	if !errors.Is(err, ErrGraphRevisionChanged) {
		t.Fatalf("error = %v, want ErrGraphRevisionChanged", err)
	}
}

func TestServiceRejectsCanceledContext(t *testing.T) {
	projectID := cacheTestID(t, 1)

	repository := &testGraphRepository{
		revision: 1,
		snapshot: cacheTestSnapshot(t, projectID, 1, "Project"),
	}

	service, err := NewService(repository, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = service.GetProjectGraph(ctx, projectID)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestServiceRequiresLayoutRepository(t *testing.T) {
	projectID := cacheTestID(t, 1)

	repository := &testGraphRepository{
		revision: 1,
		snapshot: cacheTestSnapshot(t, projectID, 1, "Project"),
	}

	service, err := NewService(repository, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.GetLayout(
		context.Background(),
		projectID,
		"main",
	)

	if !errors.Is(err, ErrLayoutRepositoryUnavailable) {
		t.Fatalf("error = %v, want ErrLayoutRepositoryUnavailable", err)
	}
}

func TestServiceLayoutRequiresValidTimestamp(t *testing.T) {
	projectID := cacheTestID(t, 1)

	repository := &testGraphRepository{
		revision: 1,
		snapshot: cacheTestSnapshot(t, projectID, 1, "Project"),
	}

	layoutRepository := &testLayoutRepository{}

	service, err := NewService(repository, nil, layoutRepository)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.SaveLayout(
		context.Background(),
		projectID,
		"main",
		[]LayoutUpdate{
			{
				NodeID: cacheTestID(t, 2),
				X:      100,
				Y:      200,
			},
		},
		time.Time{},
	)

	if !errors.Is(err, ErrInvalidLayout) {
		t.Fatalf("error = %v, want ErrInvalidLayout", err)
	}
}

type testLayoutRepository struct{}

func (repository *testLayoutRepository) ListLayout(
	context.Context,
	id.UUID,
	string,
) ([]LayoutPosition, error) {
	return nil, nil
}

func (repository *testLayoutRepository) SaveLayout(
	context.Context,
	id.UUID,
	string,
	[]LayoutUpdate,
	time.Time,
) ([]LayoutPosition, error) {
	return nil, nil
}
