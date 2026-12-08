package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	roadmapengine "github.com/ashklucy5/finishline/backend/internal/intelligence/roadmap"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type applicationGraphRepositoryStub struct {
	snapshot *graphreadmodel.Snapshot
	revision int64
	loads    int
}

func (repository *applicationGraphRepositoryStub) GraphRevision(
	ctx context.Context,
	projectID id.UUID,
) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if repository.snapshot == nil ||
		repository.snapshot.ProjectID != projectID {
		return 0, graphreadmodel.ErrProjectNotFound
	}

	return repository.revision, nil
}

func (repository *applicationGraphRepositoryStub) LoadProjectGraph(
	ctx context.Context,
	projectID id.UUID,
	expectedRevision int64,
) (*graphreadmodel.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	repository.loads++

	if repository.snapshot == nil ||
		repository.snapshot.ProjectID != projectID {
		return nil, graphreadmodel.ErrProjectNotFound
	}

	if expectedRevision != repository.revision {
		return nil, graphreadmodel.ErrGraphRevisionChanged
	}

	return repository.snapshot.Clone(), nil
}

type applicationGraphLayoutRepositoryStub struct {
	positions []graphreadmodel.LayoutPosition
	saves     int
}

func (repository *applicationGraphLayoutRepositoryStub) ListLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
) ([]graphreadmodel.LayoutPosition, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return append(
		[]graphreadmodel.LayoutPosition(nil),
		repository.positions...,
	), nil
}

func (repository *applicationGraphLayoutRepositoryStub) SaveLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
	updates []graphreadmodel.LayoutUpdate,
	occurredAt time.Time,
) ([]graphreadmodel.LayoutPosition, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	repository.saves++

	result := make(
		[]graphreadmodel.LayoutPosition,
		0,
		len(updates),
	)

	for _, update := range updates {
		result = append(result, graphreadmodel.LayoutPosition{
			NodeID:    update.NodeID,
			X:         update.X,
			Y:         update.Y,
			Pinned:    update.Pinned,
			Revision:  update.ExpectedRevision + 1,
			UpdatedAt: occurredAt.UTC(),
		})
	}

	repository.positions = result

	return append(
		[]graphreadmodel.LayoutPosition(nil),
		result...,
	), nil
}

func applicationGraphTestID(
	t *testing.T,
	minute int,
) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(
		time.Date(
			2026,
			12,
			8,
			12,
			minute,
			0,
			0,
			time.UTC,
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func applicationGraphTestSnapshot(
	t *testing.T,
) *graphreadmodel.Snapshot {
	t.Helper()

	projectID := applicationGraphTestID(t, 1)
	milestoneID := applicationGraphTestID(t, 2)
	taskID := applicationGraphTestID(t, 3)

	duration := int64(60)
	target := time.Date(
		2026,
		12,
		15,
		12,
		0,
		0,
		0,
		time.UTC,
	).UnixMilli()

	taskGraph, err := graph.NewGraph(
		[]graph.Node{
			{
				ID:    taskID,
				State: graph.NodePending,
			},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	return &graphreadmodel.Snapshot{
		ReadModelVersion: graphreadmodel.ReadModelVersion,
		ProjectID:        projectID,
		GraphRevision:    1,

		Project: graphreadmodel.ProjectNode{
			ID:       projectID,
			Title:    "Application integration test",
			Status:   "active",
			Revision: 1,
		},

		Milestones: []graphreadmodel.MilestoneNode{
			{
				ID:         milestoneID,
				Title:      "Implementation",
				Sequence:   0,
				Status:     "planned",
				TargetAtMS: &target,
				Revision:   1,
			},
		},

		Tasks: []graphreadmodel.TaskNode{
			{
				ID:              taskID,
				Title:           "Implement feature",
				Status:          "ready",
				GraphState:      graph.NodePending,
				TaskType:        "task",
				Priority:        3,
				MilestoneID:     &milestoneID,
				EstimateMinutes: &duration,
				Revision:        1,
			},
		},

		Dependencies: nil,
		Hierarchy:    nil,
		Graph:        taskGraph,
		LoadedAt:     time.Now().UTC(),
	}
}

func newApplicationWithGraphReadModel(
	t *testing.T,
) (*Application, *applicationGraphRepositoryStub, *applicationGraphLayoutRepositoryStub) {
	t.Helper()

	application, _, _ := newTestApplication(t)

	snapshot := applicationGraphTestSnapshot(t)

	repository := &applicationGraphRepositoryStub{
		snapshot: snapshot,
		revision: snapshot.GraphRevision,
	}

	layouts := &applicationGraphLayoutRepositoryStub{}

	service, err := graphreadmodel.NewService(
		repository,
		nil,
		layouts,
	)
	if err != nil {
		t.Fatalf("create graph read model service: %v", err)
	}

	if err := application.SetGraphReadModel(service); err != nil {
		t.Fatalf("install graph read model service: %v", err)
	}

	return application, repository, layouts
}

func TestApplicationLoadsProjectGraph(t *testing.T) {
	application, repository, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	snapshot := applicationGraphTestSnapshot(t)

	// The repository's Project identity is the authoritative test identity.
	projectID := repository.snapshot.ProjectID

	result, err := application.LoadProjectGraph(
		context.Background(),
		projectID,
	)
	if err != nil {
		t.Fatalf("LoadProjectGraph(): %v", err)
	}

	if result.ProjectID != projectID ||
		result.GraphRevision != 1 {
		t.Fatalf("unexpected Project graph: %#v", result)
	}

	if len(result.Tasks) != 1 ||
		len(result.Milestones) != 1 {
		t.Fatal("Project graph is incomplete")
	}

	if snapshot.ProjectID.IsZero() {
		t.Fatal("test snapshot Project ID is invalid")
	}
}

func TestApplicationBuildsProjectRoadmap(t *testing.T) {
	application, repository, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	result, err := application.BuildProjectRoadmap(
		context.Background(),
		repository.snapshot.ProjectID,
		roadmapengine.ProjectionOptions{
			AsOf: time.Date(
				2026,
				12,
				8,
				12,
				0,
				0,
				0,
				time.UTC,
			),
		},
	)
	if err != nil {
		t.Fatalf("BuildProjectRoadmap(): %v", err)
	}

	if result.ProjectID != repository.snapshot.ProjectID ||
		result.GraphRevision != 1 {
		t.Fatal("roadmap Project identity is incorrect")
	}

	if len(result.Milestones) != 1 ||
		result.Milestones[0].Title != "Implementation" {
		t.Fatalf("unexpected roadmap: %#v", result.Milestones)
	}

	if result.ProjectProgress.Total != 1 {
		t.Fatal("Project progress was not calculated")
	}
}

func TestApplicationAnalyzesProjectCriticalPath(t *testing.T) {
	application, repository, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	result, err := application.AnalyzeProjectCriticalPath(
		context.Background(),
		repository.snapshot.ProjectID,
	)
	if err != nil {
		t.Fatalf("AnalyzeProjectCriticalPath(): %v", err)
	}

	if result.ProjectDurationMinutes != 60 {
		t.Fatalf(
			"Project duration = %d, want 60",
			result.ProjectDurationMinutes,
		)
	}

	if len(result.Tasks) != 1 ||
		len(result.CriticalTaskIDs) != 1 {
		t.Fatalf("unexpected critical path: %#v", result)
	}
}

func TestApplicationAnalyzesProjectRoadmapImpact(t *testing.T) {
	application, repository, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	taskID := repository.snapshot.Tasks[0].ID

	result, err := application.AnalyzeProjectRoadmapImpact(
		context.Background(),
		repository.snapshot.ProjectID,
		roadmapengine.RoadmapImpactInput{
			DurationIncreases: map[id.UUID]int64{
				taskID: 30,
			},
		},
	)
	if err != nil {
		t.Fatalf("AnalyzeProjectRoadmapImpact(): %v", err)
	}

	if result.BaselineProjectDurationMinutes != 60 ||
		result.AdjustedProjectDurationMinutes != 90 ||
		result.ProjectDelayMinutes != 30 {
		t.Fatalf("unexpected impact result: %#v", result)
	}
}

func TestApplicationCriticalPathReportsMissingEstimates(t *testing.T) {
	application, repository, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	repository.snapshot.Tasks[0].EstimateMinutes = nil

	_, err := application.AnalyzeProjectCriticalPath(
		context.Background(),
		repository.snapshot.ProjectID,
	)

	if !errors.Is(err, roadmapengine.ErrMissingDurationEstimate) {
		t.Fatalf(
			"error = %v, want ErrMissingDurationEstimate",
			err,
		)
	}
}

func TestApplicationSavesAndLoadsGraphLayout(t *testing.T) {
	application, repository, layouts := newApplicationWithGraphReadModel(t)
	defer application.Close()

	taskID := repository.snapshot.Tasks[0].ID
	occurredAt := time.Date(
		2026,
		12,
		8,
		14,
		0,
		0,
		0,
		time.UTC,
	)

	saved, err := application.SaveProjectGraphLayout(
		context.Background(),
		repository.snapshot.ProjectID,
		"main",
		[]graphreadmodel.LayoutUpdate{
			{
				NodeID: taskID,
				X:      250,
				Y:      350,
				Pinned: true,
			},
		},
		occurredAt,
	)
	if err != nil {
		t.Fatalf("SaveProjectGraphLayout(): %v", err)
	}

	if len(saved) != 1 ||
		saved[0].NodeID != taskID ||
		saved[0].Revision != 1 {
		t.Fatalf("unexpected saved layout: %#v", saved)
	}

	loaded, err := application.GetProjectGraphLayout(
		context.Background(),
		repository.snapshot.ProjectID,
		"main",
	)
	if err != nil {
		t.Fatalf("GetProjectGraphLayout(): %v", err)
	}

	if len(loaded) != 1 ||
		loaded[0].X != 250 ||
		loaded[0].Y != 350 ||
		!loaded[0].Pinned {
		t.Fatalf("unexpected loaded layout: %#v", loaded)
	}

	if layouts.saves != 1 {
		t.Fatalf("layout saves = %d, want 1", layouts.saves)
	}
}

func TestApplicationGraphOperationsRejectCanceledContext(t *testing.T) {
	application, repository, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := application.LoadProjectGraph(
		ctx,
		repository.snapshot.ProjectID,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestApplicationGraphOperationsRejectNilApplication(t *testing.T) {
	var application *Application

	_, err := application.LoadProjectGraph(
		context.Background(),
		applicationGraphTestID(t, 1),
	)

	if !errors.Is(err, ErrGraphIntelligenceUnavailable) {
		t.Fatalf(
			"error = %v, want ErrGraphIntelligenceUnavailable",
			err,
		)
	}
}

func TestApplicationRoadmapImpactDoesNotMutateCanonicalSnapshot(t *testing.T) {
	application, repository, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	taskID := repository.snapshot.Tasks[0].ID

	originalTitle := repository.snapshot.Tasks[0].Title
	originalEstimate := *repository.snapshot.Tasks[0].EstimateMinutes
	originalRevision := repository.snapshot.GraphRevision

	_, err := application.AnalyzeProjectRoadmapImpact(
		context.Background(),
		repository.snapshot.ProjectID,
		roadmapengine.RoadmapImpactInput{
			DurationIncreases: map[id.UUID]int64{
				taskID: 45,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if repository.snapshot.Tasks[0].Title != originalTitle ||
		*repository.snapshot.Tasks[0].EstimateMinutes != originalEstimate ||
		repository.snapshot.GraphRevision != originalRevision {
		t.Fatal("What-If analysis modified canonical Project data")
	}
}
