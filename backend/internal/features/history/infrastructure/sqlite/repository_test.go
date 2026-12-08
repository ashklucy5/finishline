package sqlite

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type historySQLiteFixture struct {
	database *platformsqlite.Database
	repo     *Repository
	now      time.Time
}

func newHistorySQLiteFixture(t *testing.T) *historySQLiteFixture {
	t.Helper()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate SQLCipher test key: %v", err)
	}

	database, err := platformsqlite.Open(context.Background(), platformsqlite.Config{
		Path:           filepath.Join(t.TempDir(), "history.db"),
		Key:            key,
		ReaderPoolSize: 2,
		BusyTimeout:    5 * time.Second,
	})
	clear(key)
	if err != nil {
		t.Fatalf("open History SQLCipher database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close History SQLCipher database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := migrator.Apply(context.Background(), database.Writer(), logger); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	repository, err := NewRepository(database.Reader())
	if err != nil {
		t.Fatalf("construct History repository: %v", err)
	}

	return &historySQLiteFixture{
		database: database,
		repo:     repository,
		now:      time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
	}
}

func (f *historySQLiteFixture) newID(t *testing.T, offset time.Duration) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(f.now.Add(offset))
	if err != nil {
		t.Fatalf("generate UUID: %v", err)
	}
	return value
}

func (f *historySQLiteFixture) insertProject(t *testing.T, projectID id.UUID, offset time.Duration) {
	t.Helper()

	at := f.now.Add(offset).UnixMilli()
	_, err := f.database.Writer().ExecContext(context.Background(), `
		INSERT INTO projects (
			id, title, description, status, priority, timezone,
			created_at_ms, updated_at_ms, revision
		) VALUES (?, ?, ?, 'planning', 3, 'UTC', ?, ?, 1);
	`, projectID.Bytes(), "History test project", "History test description", at, at)
	if err != nil {
		t.Fatalf("insert History test Project: %v", err)
	}
}

func (f *historySQLiteFixture) insertTask(t *testing.T, taskID, projectID id.UUID, offset time.Duration) {
	t.Helper()

	at := f.now.Add(offset).UnixMilli()
	_, err := f.database.Writer().ExecContext(context.Background(), `
		INSERT INTO tasks (
			id, project_id, title, description, task_type, status,
			priority, created_at_ms, updated_at_ms, revision
		) VALUES (?, ?, ?, ?, 'task', 'ready', 3, ?, ?, 1);
	`, taskID.Bytes(), projectID.Bytes(), "History test task", "History test task description", at, at)
	if err != nil {
		t.Fatalf("insert History test Task: %v", err)
	}
}

func TestEnsureTriggersIsIdempotent(t *testing.T) {
	fixture := newHistorySQLiteFixture(t)
	ctx := context.Background()

	if err := EnsureTriggers(ctx, fixture.database.Writer()); err != nil {
		t.Fatalf("first EnsureTriggers(): %v", err)
	}
	if err := EnsureTriggers(ctx, fixture.database.Writer()); err != nil {
		t.Fatalf("second EnsureTriggers(): %v", err)
	}

	var count int
	if err := fixture.database.Writer().QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM sqlite_master
		WHERE type = 'trigger'
		  AND name LIKE 'trg_history_%';
	`).Scan(&count); err != nil {
		t.Fatalf("count History triggers: %v", err)
	}

	if count != 4 {
		t.Fatalf("History trigger count = %d, want 4", count)
	}
}

func TestHistoryTriggersRecordProjectAndTaskLifecycle(t *testing.T) {
	fixture := newHistorySQLiteFixture(t)
	ctx := context.Background()

	if err := EnsureTriggers(ctx, fixture.database.Writer()); err != nil {
		t.Fatalf("install History triggers: %v", err)
	}

	projectID := fixture.newID(t, 0)
	taskID := fixture.newID(t, time.Second)
	fixture.insertProject(t, projectID, 0)
	fixture.insertTask(t, taskID, projectID, time.Second)

	_, err := fixture.database.Writer().ExecContext(ctx, `
		UPDATE projects
		SET status = 'active', revision = 2, updated_at_ms = ?
		WHERE id = ?;
	`, fixture.now.Add(2*time.Second).UnixMilli(), projectID.Bytes())
	if err != nil {
		t.Fatalf("update Project status: %v", err)
	}

	_, err = fixture.database.Writer().ExecContext(ctx, `
		UPDATE tasks
		SET status = 'in_progress', revision = 2, updated_at_ms = ?
		WHERE id = ?;
	`, fixture.now.Add(3*time.Second).UnixMilli(), taskID.Bytes())
	if err != nil {
		t.Fatalf("update Task status: %v", err)
	}

	// An update without a revision increase must not create history.
	_, err = fixture.database.Writer().ExecContext(ctx, `
		UPDATE tasks
		SET description = 'Unversioned maintenance update', updated_at_ms = ?
		WHERE id = ?;
	`, fixture.now.Add(4*time.Second).UnixMilli(), taskID.Bytes())
	if err != nil {
		t.Fatalf("update Task without revision: %v", err)
	}

	_, err = fixture.database.Writer().ExecContext(ctx, `
		UPDATE tasks
		SET deleted_at_ms = ?, revision = 3, updated_at_ms = ?
		WHERE id = ?;
	`, fixture.now.Add(5*time.Second).UnixMilli(), fixture.now.Add(5*time.Second).UnixMilli(), taskID.Bytes())
	if err != nil {
		t.Fatalf("archive Task: %v", err)
	}

	_, err = fixture.database.Writer().ExecContext(ctx, `
		UPDATE tasks
		SET deleted_at_ms = NULL, revision = 4, updated_at_ms = ?
		WHERE id = ?;
	`, fixture.now.Add(6*time.Second).UnixMilli(), taskID.Bytes())
	if err != nil {
		t.Fatalf("restore Task: %v", err)
	}

	_, err = fixture.database.Writer().ExecContext(ctx, `
		UPDATE projects
		SET deleted_at_ms = ?, revision = 3, updated_at_ms = ?
		WHERE id = ?;
	`, fixture.now.Add(7*time.Second).UnixMilli(), fixture.now.Add(7*time.Second).UnixMilli(), projectID.Bytes())
	if err != nil {
		t.Fatalf("archive Project: %v", err)
	}

	_, err = fixture.database.Writer().ExecContext(ctx, `
		UPDATE projects
		SET deleted_at_ms = NULL, revision = 4, updated_at_ms = ?
		WHERE id = ?;
	`, fixture.now.Add(8*time.Second).UnixMilli(), projectID.Bytes())
	if err != nil {
		t.Fatalf("restore Project: %v", err)
	}

	taskEvents, err := fixture.repo.ListTaskEvents(ctx, taskID, 50, 0)
	if err != nil {
		t.Fatalf("ListTaskEvents(): %v", err)
	}

	wantTaskEvents := []string{
		"task.restored",
		"task.archived",
		"task.status_changed",
		"task.created",
	}
	if len(taskEvents) != len(wantTaskEvents) {
		t.Fatalf("Task event count = %d, want %d", len(taskEvents), len(wantTaskEvents))
	}
	for index, want := range wantTaskEvents {
		if got := taskEvents[index].EventType(); got != want {
			t.Errorf("Task event[%d] = %q, want %q", index, got, want)
		}
		if taskEvents[index].AggregateType() != domain.AggregateTask {
			t.Errorf("Task event[%d] has aggregate type %q", index, taskEvents[index].AggregateType())
		}
		if taskEvents[index].SourceRevision() < 1 {
			t.Errorf("Task event[%d] has invalid source revision", index)
		}
	}

	projectEvents, err := fixture.repo.ListProjectEvents(ctx, projectID, 50, 0)
	if err != nil {
		t.Fatalf("ListProjectEvents(): %v", err)
	}
	if len(projectEvents) != 8 {
		t.Fatalf("Project history event count = %d, want 8", len(projectEvents))
	}

	projectCount := 0
	taskCount := 0
	for _, event := range projectEvents {
		switch event.AggregateType() {
		case domain.AggregateProject:
			projectCount++
		case domain.AggregateTask:
			taskCount++
		default:
			t.Errorf("unexpected aggregate type %q", event.AggregateType())
		}
	}
	if projectCount != 4 || taskCount != 4 {
		t.Fatalf("Project history aggregate counts: Project=%d Task=%d; want 4/4", projectCount, taskCount)
	}
}

func TestHistoryRepositoryPagination(t *testing.T) {
	fixture := newHistorySQLiteFixture(t)
	ctx := context.Background()

	if err := EnsureTriggers(ctx, fixture.database.Writer()); err != nil {
		t.Fatalf("install History triggers: %v", err)
	}

	projectID := fixture.newID(t, 0)
	taskID := fixture.newID(t, time.Second)
	fixture.insertProject(t, projectID, 0)
	fixture.insertTask(t, taskID, projectID, time.Second)

	for revision := int64(2); revision <= 5; revision++ {
		at := fixture.now.Add(time.Duration(revision) * time.Second).UnixMilli()
		_, err := fixture.database.Writer().ExecContext(ctx, `
			UPDATE tasks
			SET revision = ?, updated_at_ms = ?
			WHERE id = ?;
		`, revision, at, taskID.Bytes())
		if err != nil {
			t.Fatalf("update Task revision %d: %v", revision, err)
		}
	}

	page, err := fixture.repo.ListTaskEvents(ctx, taskID, 2, 1)
	if err != nil {
		t.Fatalf("ListTaskEvents() page: %v", err)
	}
	if len(page) != 2 {
		t.Fatalf("page length = %d, want 2", len(page))
	}
	if page[0].SourceRevision() != 4 || page[1].SourceRevision() != 3 {
		t.Fatalf("unexpected paginated source revisions: %d, %d", page[0].SourceRevision(), page[1].SourceRevision())
	}
}
