package sqlite

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestTaskListRepositoryFiltersArchivesAndPaginates(t *testing.T) {
	ctx := context.Background()
	database := newTaskListTestDatabase(t)

	repository, err := NewRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	projectID := newTaskListTestID(t, now)

	_, err = database.Writer().ExecContext(
		ctx,
		`INSERT INTO projects (id, title, created_at_ms, updated_at_ms) VALUES (?, ?, ?, ?);`,
		projectID.Bytes(),
		"Task List Project",
		now.UnixMilli(),
		now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert Task List Project: %v", err)
	}

	first := newTaskListTestTask(t, now.Add(time.Minute), "First listed Task", &projectID)
	second := newTaskListTestTask(t, now.Add(2*time.Minute), "Second listed Task", nil)
	archived := newTaskListTestTask(t, now.Add(3*time.Minute), "Archived listed Task", nil)

	for _, task := range []*domain.Task{first, second, archived} {
		if err := repository.Create(ctx, task); err != nil {
			t.Fatalf("create Task %q: %v", task.Title(), err)
		}
	}

	firstUpdated, err := domain.ReconstituteTask(first.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if err := firstUpdated.ChangeStatus(
		domain.TaskStatusInProgress,
		now.Add(4*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(ctx, firstUpdated, 1); err != nil {
		t.Fatal(err)
	}

	archivedTask, err := domain.ReconstituteTask(archived.Snapshot())
	if err != nil {
		t.Fatal(err)
	}

	if err := archivedTask.Archive(now.Add(5 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(ctx, archivedTask, 1); err != nil {
		t.Fatal(err)
	}

	active, err := repository.List(
		ctx,
		ports.TaskListOptions{Limit: 50},
	)
	if err != nil {
		t.Fatalf("list active Tasks: %v", err)
	}

	if len(active) != 2 {
		t.Fatalf("active Task count = %d, want 2", len(active))
	}

	byProject, err := repository.List(
		ctx,
		ports.TaskListOptions{
			ProjectID: &projectID,
			Limit:     50,
		},
	)
	if err != nil {
		t.Fatalf("filter Tasks by Project: %v", err)
	}

	if len(byProject) != 1 || byProject[0].ID() != first.ID() {
		t.Fatalf("Project filter returned unexpected result: %#v", byProject)
	}

	byStatus, err := repository.List(
		ctx,
		ports.TaskListOptions{
			Status: taskListStatusPointer(domain.TaskStatusInProgress),
			Limit:  50,
		},
	)
	if err != nil {
		t.Fatalf("filter Tasks by status: %v", err)
	}

	if len(byStatus) != 1 || byStatus[0].ID() != first.ID() {
		t.Fatalf("status filter returned unexpected result: %#v", byStatus)
	}

	includingArchived, err := repository.List(
		ctx,
		ports.TaskListOptions{
			IncludeArchived: true,
			Limit:           50,
		},
	)
	if err != nil {
		t.Fatalf("list including archived Tasks: %v", err)
	}

	if len(includingArchived) != 3 {
		t.Fatalf("Task count including archived = %d, want 3", len(includingArchived))
	}

	page, err := repository.List(
		ctx,
		ports.TaskListOptions{
			IncludeArchived: true,
			Limit:           1,
			Offset:          1,
		},
	)
	if err != nil {
		t.Fatalf("list Task page: %v", err)
	}

	if len(page) != 1 {
		t.Fatalf("Task page size = %d, want 1", len(page))
	}
}

func TestTaskListRepositoryRejectsInvalidPaginationAndFilters(t *testing.T) {
	ctx := context.Background()
	database := newTaskListTestDatabase(t)

	repository, err := NewRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repository.List(
		ctx,
		ports.TaskListOptions{Limit: 0},
	); err == nil {
		t.Fatal("expected zero page size to be rejected")
	}

	if _, err := repository.List(
		ctx,
		ports.TaskListOptions{Limit: 201},
	); err == nil {
		t.Fatal("expected page size above 200 to be rejected")
	}

	if _, err := repository.List(
		ctx,
		ports.TaskListOptions{Limit: 10, Offset: -1},
	); err == nil {
		t.Fatal("expected negative offset to be rejected")
	}

	if _, err := repository.List(
		ctx,
		ports.TaskListOptions{
			Limit:  10,
			Status: taskListStatusPointer(domain.TaskStatus("invalid")),
		},
	); err == nil {
		t.Fatal("expected invalid Task status filter to be rejected")
	}
}

func newTaskListTestDatabase(t *testing.T) *platformsqlite.Database {
	t.Helper()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate SQLCipher key: %v", err)
	}

	database, err := platformsqlite.Open(
		context.Background(),
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "task-list.db"),
			Key:            key,
			ReaderPoolSize: 1,
			BusyTimeout:    5 * time.Second,
		},
	)
	clear(key)

	if err != nil {
		t.Fatalf("open SQLCipher database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close SQLCipher database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := migrator.Apply(
		context.Background(),
		database.Writer(),
		logger,
	); err != nil {
		t.Fatalf("apply Atlas migrations: %v", err)
	}

	return database
}

func newTaskListTestTask(
	t *testing.T,
	now time.Time,
	title string,
	projectID *id.UUID,
) *domain.Task {
	t.Helper()

	taskID := newTaskListTestID(t, now)

	task, err := domain.NewTask(
		taskID,
		domain.TaskCreateParams{
			ProjectID: projectID,
			Title:     title,
		},
		now,
	)
	if err != nil {
		t.Fatalf("construct Task %q: %v", title, err)
	}

	return task
}

func newTaskListTestID(t *testing.T, now time.Time) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func taskListStatusPointer(value domain.TaskStatus) *domain.TaskStatus {
	return &value
}
