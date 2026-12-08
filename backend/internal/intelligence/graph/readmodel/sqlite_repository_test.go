package readmodel_test

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type graphDatabaseFixture struct {
	database *platformsqlite.Database

	projectID   id.UUID
	milestoneID id.UUID
	taskA       id.UUID
	taskB       id.UUID

	now time.Time
}

func newGraphDatabaseFixture(
	t *testing.T,
) *graphDatabaseFixture {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "graph.db"),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	clear(key)

	if err != nil {
		t.Fatalf("open SQLCipher database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	if _, err := migrator.Apply(
		ctx,
		database.Writer(),
		logger,
	); err != nil {
		t.Fatalf("apply Atlas migrations: %v", err)
	}

	if err := projectsqlite.EnsureGraphRevisionTriggers(
		ctx,
		database.Writer(),
	); err != nil {
		t.Fatalf("install graph revision triggers: %v", err)
	}

	fixture := &graphDatabaseFixture{
		database: database,
		now:      time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
	}

	fixture.projectID = graphDatabaseID(t, fixture.now, 1)
	fixture.milestoneID = graphDatabaseID(t, fixture.now, 2)
	fixture.taskA = graphDatabaseID(t, fixture.now, 3)
	fixture.taskB = graphDatabaseID(t, fixture.now, 4)

	_, err = database.Writer().ExecContext(
		ctx,
		`INSERT INTO projects (
			id,
			title,
			description,
			status,
			priority,
			timezone,
			created_at_ms,
			updated_at_ms,
			revision
		)
		VALUES (?, 'Graph Project', 'Graph test', 'planning', 3, 'UTC', ?, ?, 1)`,
		fixture.projectID.Bytes(),
		fixture.now.UnixMilli(),
		fixture.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert Project: %v", err)
	}

	_, err = database.Writer().ExecContext(
		ctx,
		`INSERT INTO milestones (
			id,
			project_id,
			title,
			description,
			sequence,
			status,
			created_at_ms,
			updated_at_ms,
			revision
		)
		VALUES (?, ?, 'Planning', '', 0, 'planned', ?, ?, 1)`,
		fixture.milestoneID.Bytes(),
		fixture.projectID.Bytes(),
		fixture.now.UnixMilli(),
		fixture.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert Milestone: %v", err)
	}

	for _, item := range []struct {
		id     id.UUID
		title  string
		status string
	}{
		{
			id:     fixture.taskA,
			title:  "Prepare",
			status: "completed",
		},
		{
			id:     fixture.taskB,
			title:  "Deliver",
			status: "ready",
		},
	} {
		_, err := database.Writer().ExecContext(
			ctx,
			`INSERT INTO tasks (
				id,
				project_id,
				milestone_id,
				title,
				description,
				task_type,
				status,
				priority,
				estimate_minutes,
				created_at_ms,
				updated_at_ms,
				revision
			)
			VALUES (?, ?, ?, ?, '', 'task', ?, 3, 60, ?, ?, 1)`,
			item.id.Bytes(),
			fixture.projectID.Bytes(),
			fixture.milestoneID.Bytes(),
			item.title,
			item.status,
			fixture.now.UnixMilli(),
			fixture.now.UnixMilli(),
		)
		if err != nil {
			t.Fatalf("insert Task %s: %v", item.title, err)
		}
	}

	_, err = database.Writer().ExecContext(
		ctx,
		`INSERT INTO task_dependencies (
			predecessor_task_id,
			successor_task_id,
			dependency_type,
			lag_minutes
		)
		VALUES (?, ?, 'finish_to_start', 15)`,
		fixture.taskA.Bytes(),
		fixture.taskB.Bytes(),
	)
	if err != nil {
		t.Fatalf("insert dependency: %v", err)
	}

	return fixture
}

func graphDatabaseID(
	t *testing.T,
	now time.Time,
	minute int,
) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(
		now.Add(time.Duration(minute) * time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func TestSQLiteRepositoryLoadsConsistentProjectGraph(t *testing.T) {
	fixture := newGraphDatabaseFixture(t)

	repository, err := readmodel.NewSQLiteRepository(
		fixture.database.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	revision, err := repository.GraphRevision(
		context.Background(),
		fixture.projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	snapshot, err := repository.LoadProjectGraph(
		context.Background(),
		fixture.projectID,
		revision,
	)
	if err != nil {
		t.Fatalf("LoadProjectGraph(): %v", err)
	}

	if snapshot.Project.ID != fixture.projectID ||
		snapshot.GraphRevision != revision {
		t.Fatal("Project identity or graph revision is incorrect")
	}

	if len(snapshot.Milestones) != 1 ||
		len(snapshot.Tasks) != 2 ||
		len(snapshot.Dependencies) != 1 {
		t.Fatalf("unexpected graph contents: %#v", snapshot)
	}

	if snapshot.Tasks[0].GraphState != graph.NodeCompleted {
		t.Fatalf(
			"first Task graph state = %s",
			snapshot.Tasks[0].GraphState,
		)
	}

	result, err := snapshot.Graph.Analyze(graph.AnalysisInput{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.TopologicalOrder) != 2 ||
		result.TopologicalOrder[0] != fixture.taskA ||
		result.TopologicalOrder[1] != fixture.taskB {
		t.Fatalf(
			"unexpected graph ordering: %#v",
			result.TopologicalOrder,
		)
	}
}

func TestSQLiteRepositoryDetectsGraphRevisionChanges(t *testing.T) {
	fixture := newGraphDatabaseFixture(t)

	repository, err := readmodel.NewSQLiteRepository(
		fixture.database.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	revision, err := repository.GraphRevision(
		context.Background(),
		fixture.projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.database.Writer().ExecContext(
		context.Background(),
		`UPDATE tasks
		 SET title = 'Changed Task',
		     revision = revision + 1
		 WHERE id = ?`,
		fixture.taskA.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.LoadProjectGraph(
		context.Background(),
		fixture.projectID,
		revision,
	)

	if !errors.Is(err, readmodel.ErrGraphRevisionChanged) {
		t.Fatalf(
			"error = %v, want ErrGraphRevisionChanged",
			err,
		)
	}
}

func TestSQLiteRepositoryRejectsUnknownProject(t *testing.T) {
	fixture := newGraphDatabaseFixture(t)

	repository, err := readmodel.NewSQLiteRepository(
		fixture.database.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	unknown := graphDatabaseID(t, fixture.now, 100)

	_, err = repository.GraphRevision(
		context.Background(),
		unknown,
	)

	if !errors.Is(err, readmodel.ErrProjectNotFound) {
		t.Fatalf(
			"error = %v, want ErrProjectNotFound",
			err,
		)
	}
}

func TestSQLiteLayoutRepositoryPersistsOptimisticPositions(t *testing.T) {
	fixture := newGraphDatabaseFixture(t)

	layouts, err := readmodel.NewSQLiteLayoutRepository(
		fixture.database.Writer(),
	)
	if err != nil {
		t.Fatal(err)
	}

	occurredAt := fixture.now.Add(time.Hour)

	created, err := layouts.SaveLayout(
		context.Background(),
		fixture.projectID,
		"main",
		[]readmodel.LayoutUpdate{
			{
				NodeID: fixture.projectID,
				X:      100,
				Y:      200,
				Pinned: true,
			},
			{
				NodeID: fixture.taskA,
				X:      300,
				Y:      400,
			},
		},
		occurredAt,
	)
	if err != nil {
		t.Fatalf("create layout: %v", err)
	}

	if len(created) != 2 {
		t.Fatalf("layout positions = %d, want 2", len(created))
	}

	var taskPosition readmodel.LayoutPosition

	for _, item := range created {
		if item.NodeID == fixture.taskA {
			taskPosition = item
		}
	}

	if taskPosition.Revision != 1 ||
		taskPosition.X != 300 ||
		taskPosition.Y != 400 {
		t.Fatalf("unexpected initial position: %#v", taskPosition)
	}

	updated, err := layouts.SaveLayout(
		context.Background(),
		fixture.projectID,
		"main",
		[]readmodel.LayoutUpdate{
			{
				NodeID:           fixture.taskA,
				X:                500,
				Y:                600,
				Pinned:           true,
				ExpectedRevision: 1,
			},
		},
		occurredAt.Add(time.Minute),
	)
	if err != nil {
		t.Fatalf("update layout: %v", err)
	}

	found := false

	for _, item := range updated {
		if item.NodeID == fixture.taskA {
			found = true

			if item.Revision != 2 ||
				item.X != 500 ||
				item.Y != 600 ||
				!item.Pinned {
				t.Fatalf("unexpected updated layout: %#v", item)
			}
		}
	}

	if !found {
		t.Fatal("updated Task layout was not returned")
	}

	_, err = layouts.SaveLayout(
		context.Background(),
		fixture.projectID,
		"main",
		[]readmodel.LayoutUpdate{
			{
				NodeID:           fixture.taskA,
				X:                700,
				Y:                800,
				ExpectedRevision: 1,
			},
		},
		occurredAt.Add(2*time.Minute),
	)

	if !errors.Is(err, readmodel.ErrLayoutConflict) {
		t.Fatalf(
			"stale update error = %v, want ErrLayoutConflict",
			err,
		)
	}
}

func TestSQLiteLayoutRepositoryRejectsNodesOutsideProject(t *testing.T) {
	fixture := newGraphDatabaseFixture(t)

	layouts, err := readmodel.NewSQLiteLayoutRepository(
		fixture.database.Writer(),
	)
	if err != nil {
		t.Fatal(err)
	}

	unknown := graphDatabaseID(t, fixture.now, 100)

	_, err = layouts.SaveLayout(
		context.Background(),
		fixture.projectID,
		"main",
		[]readmodel.LayoutUpdate{
			{
				NodeID: unknown,
				X:      10,
				Y:      20,
			},
		},
		fixture.now.Add(time.Hour),
	)

	if !errors.Is(err, readmodel.ErrLayoutNodeNotFound) {
		t.Fatalf(
			"error = %v, want ErrLayoutNodeNotFound",
			err,
		)
	}
}

func TestLayoutDoesNotIncrementProjectGraphRevision(t *testing.T) {
	fixture := newGraphDatabaseFixture(t)

	repository, err := readmodel.NewSQLiteRepository(
		fixture.database.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	layouts, err := readmodel.NewSQLiteLayoutRepository(
		fixture.database.Writer(),
	)
	if err != nil {
		t.Fatal(err)
	}

	before, err := repository.GraphRevision(
		context.Background(),
		fixture.projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = layouts.SaveLayout(
		context.Background(),
		fixture.projectID,
		"main",
		[]readmodel.LayoutUpdate{
			{
				NodeID: fixture.taskA,
				X:      150,
				Y:      250,
			},
		},
		fixture.now.Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	after, err := repository.GraphRevision(
		context.Background(),
		fixture.projectID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if before != after {
		t.Fatalf(
			"layout changed graph revision: before=%d after=%d",
			before,
			after,
		)
	}
}
