package sqlite_test

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type graphRevisionFixture struct {
	db *platformsqlite.Database

	projectA id.UUID
	projectB id.UUID

	milestone id.UUID
	taskA     id.UUID
	taskB     id.UUID

	now time.Time
}

func newGraphRevisionFixture(
	t *testing.T,
) *graphRevisionFixture {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "graph-revision.db"),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	clear(key)

	if err != nil {
		t.Fatalf("open database: %v", err)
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

	// Installation must be idempotent.
	if err := projectsqlite.EnsureGraphRevisionTriggers(
		ctx,
		database.Writer(),
	); err != nil {
		t.Fatalf("repeat graph revision trigger installation: %v", err)
	}

	fixture := &graphRevisionFixture{
		db:  database,
		now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
	}

	fixture.projectA = graphRevisionTestID(t, fixture.now, 1)
	fixture.projectB = graphRevisionTestID(t, fixture.now, 2)
	fixture.milestone = graphRevisionTestID(t, fixture.now, 3)
	fixture.taskA = graphRevisionTestID(t, fixture.now, 4)
	fixture.taskB = graphRevisionTestID(t, fixture.now, 5)

	for _, projectID := range []id.UUID{
		fixture.projectA,
		fixture.projectB,
	} {
		_, err := database.Writer().ExecContext(
			ctx,
			`INSERT INTO projects (
				id, title, description, status, priority,
				timezone, created_at_ms, updated_at_ms, revision
			)
			VALUES (?, 'Graph test', '', 'planning', 3, 'UTC', ?, ?, 1)`,
			projectID.Bytes(),
			fixture.now.UnixMilli(),
			fixture.now.UnixMilli(),
		)
		if err != nil {
			t.Fatalf("insert Project: %v", err)
		}
	}

	_, err = database.Writer().ExecContext(
		ctx,
		`INSERT INTO milestones (
			id, project_id, title, description, sequence,
			status, created_at_ms, updated_at_ms, revision
		)
		VALUES (?, ?, 'Planning', '', 0, 'planned', ?, ?, 1)`,
		fixture.milestone.Bytes(),
		fixture.projectA.Bytes(),
		fixture.now.UnixMilli(),
		fixture.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert Milestone: %v", err)
	}

	for _, taskID := range []id.UUID{
		fixture.taskA,
		fixture.taskB,
	} {
		_, err := database.Writer().ExecContext(
			ctx,
			`INSERT INTO tasks (
				id, project_id, milestone_id,
				title, description, task_type, status,
				priority, created_at_ms, updated_at_ms, revision
			)
			VALUES (?, ?, ?, 'Graph Task', '', 'task', 'ready', 3, ?, ?, 1)`,
			taskID.Bytes(),
			fixture.projectA.Bytes(),
			fixture.milestone.Bytes(),
			fixture.now.UnixMilli(),
			fixture.now.UnixMilli(),
		)
		if err != nil {
			t.Fatalf("insert Task: %v", err)
		}
	}

	return fixture
}

func graphRevisionTestID(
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

func (fixture *graphRevisionFixture) revision(
	t *testing.T,
	projectID id.UUID,
) int64 {
	t.Helper()

	var revision int64

	err := fixture.db.Writer().QueryRowContext(
		context.Background(),
		`SELECT graph_revision FROM projects WHERE id = ?`,
		projectID.Bytes(),
	).Scan(&revision)
	if err != nil {
		t.Fatalf("read graph revision: %v", err)
	}

	return revision
}

func TestGraphRevisionTriggersTrackCanonicalChanges(t *testing.T) {
	fixture := newGraphRevisionFixture(t)
	ctx := context.Background()

	initial := fixture.revision(t, fixture.projectA)

	// Fixture creates one Project, one Milestone and two Tasks.
	// Every graph-relevant insert increments graph_revision.
	if initial != 4 {
		t.Fatalf("initial graph revision = %d, want 4", initial)
	}
	// Milestone insertion.
	if got := fixture.revision(t, fixture.projectA); got != 4 {
		// The fixture already inserted one Milestone and two Tasks.
		// Each graph-relevant insert must have incremented the revision.
		t.Fatalf("revision after initial graph creation = %d, want 3", got)
	}

	// Dependency insertion.
	_, err := fixture.db.Writer().ExecContext(
		ctx,
		`INSERT INTO task_dependencies (
			predecessor_task_id, successor_task_id,
			dependency_type, lag_minutes
		)
		VALUES (?, ?, 'finish_to_start', 15)`,
		fixture.taskA.Bytes(),
		fixture.taskB.Bytes(),
	)
	if err != nil {
		t.Fatalf("insert dependency: %v", err)
	}

	if got := fixture.revision(t, fixture.projectA); got != 5 {
		t.Fatalf("revision after dependency insertion = %d, want 5", got)
	}

	// Dependency update.
	_, err = fixture.db.Writer().ExecContext(
		ctx,
		`UPDATE task_dependencies
		 SET lag_minutes = 30
		 WHERE predecessor_task_id = ?
		   AND successor_task_id = ?`,
		fixture.taskA.Bytes(),
		fixture.taskB.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := fixture.revision(t, fixture.projectA); got != 6 {
		t.Fatalf("revision after dependency update = %d, want 6", got)
	}

	// Task update.
	_, err = fixture.db.Writer().ExecContext(
		ctx,
		`UPDATE tasks SET title = 'Updated graph Task'
		 WHERE id = ?`,
		fixture.taskA.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := fixture.revision(t, fixture.projectA); got != 7 {
		t.Fatalf("revision after Task update = %d, want 7", got)
	}

	// Milestone update.
	_, err = fixture.db.Writer().ExecContext(
		ctx,
		`UPDATE milestones SET sequence = 5 WHERE id = ?`,
		fixture.milestone.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := fixture.revision(t, fixture.projectA); got != 8 {
		t.Fatalf("revision after Milestone update = %d, want 8", got)
	}

	// Project update.
	_, err = fixture.db.Writer().ExecContext(
		ctx,
		`UPDATE projects SET title = 'Updated graph Project' WHERE id = ?`,
		fixture.projectA.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := fixture.revision(t, fixture.projectA); got != 9 {
		t.Fatalf("revision after Project update = %d, want 9", got)
	}

	// An UPDATE statement with unchanged values must not invalidate cache.
	_, err = fixture.db.Writer().ExecContext(
		ctx,
		`UPDATE projects SET title = title WHERE id = ?`,
		fixture.projectA.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := fixture.revision(t, fixture.projectA); got != 9 {
		t.Fatalf("no-op update changed graph revision: %d", got)
	}

	// Layout persistence must not invalidate canonical graph cache.
	_, err = fixture.db.Writer().ExecContext(
		ctx,
		`INSERT INTO graph_layouts (
			project_id, view_id, node_id,
			x, y, pinned, revision, updated_at_ms
		)
		VALUES (?, 'main', ?, 100, 200, 1, 1, ?)`,
		fixture.projectA.Bytes(),
		fixture.taskA.Bytes(),
		fixture.now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert graph layout: %v", err)
	}

	if got := fixture.revision(t, fixture.projectA); got != 9 {
		t.Fatalf("layout changed graph revision: %d", got)
	}
}

func TestGraphRevisionTriggersTrackProjectMoves(t *testing.T) {
	fixture := newGraphRevisionFixture(t)
	ctx := context.Background()

	beforeA := fixture.revision(t, fixture.projectA)
	beforeB := fixture.revision(t, fixture.projectB)

	_, err := fixture.db.Writer().ExecContext(
		ctx,
		`UPDATE tasks SET project_id = ? WHERE id = ?`,
		fixture.projectB.Bytes(),
		fixture.taskA.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := fixture.revision(t, fixture.projectA); got != beforeA+1 {
		t.Fatalf("old Project revision = %d, want %d", got, beforeA+1)
	}

	if got := fixture.revision(t, fixture.projectB); got != beforeB+1 {
		t.Fatalf("new Project revision = %d, want %d", got, beforeB+1)
	}
}

func TestGraphRevisionTriggersTrackDependencyDeletion(t *testing.T) {
	fixture := newGraphRevisionFixture(t)
	ctx := context.Background()

	_, err := fixture.db.Writer().ExecContext(
		ctx,
		`INSERT INTO task_dependencies (
			predecessor_task_id, successor_task_id,
			dependency_type, lag_minutes
		)
		VALUES (?, ?, 'finish_to_start', 0)`,
		fixture.taskA.Bytes(),
		fixture.taskB.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	before := fixture.revision(t, fixture.projectA)

	_, err = fixture.db.Writer().ExecContext(
		ctx,
		`DELETE FROM task_dependencies
		 WHERE predecessor_task_id = ?
		   AND successor_task_id = ?`,
		fixture.taskA.Bytes(),
		fixture.taskB.Bytes(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := fixture.revision(t, fixture.projectA); got != before+1 {
		t.Fatalf("revision after dependency deletion = %d, want %d", got, before+1)
	}
}
