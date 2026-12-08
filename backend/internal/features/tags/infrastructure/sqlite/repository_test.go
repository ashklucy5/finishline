package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type tagSQLiteFixture struct {
	database *platformsqlite.Database
	tags     *TagRepository
	taskTags *TaskTagRepository
	tasks    *tasksqlite.Repository
	now      time.Time
}

func newTagSQLiteFixture(t *testing.T) *tagSQLiteFixture {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate SQLCipher key: %v", err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path: filepath.Join(
				t.TempDir(),
				"tags.db",
			),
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
			t.Errorf("close Tag test database: %v", err)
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

	tagRepository, err := NewTagRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	taskTagRepository, err := NewTaskTagRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	taskRepository, err := tasksqlite.NewRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	return &tagSQLiteFixture{
		database: database,
		tags:     tagRepository,
		taskTags: taskTagRepository,
		tasks:    taskRepository,
		now: time.Date(
			2026, 12, 4, 13, 0, 0, 0, time.UTC,
		),
	}
}

func (f *tagSQLiteFixture) createTask(t *testing.T, title string, offset time.Duration) *taskdomain.Task {
	t.Helper()

	now := f.now.Add(offset)
	taskID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	task, err := taskdomain.NewTask(
		taskID,
		taskdomain.TaskCreateParams{
			Title: title,
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.tasks.Create(context.Background(), task); err != nil {
		t.Fatalf("persist Task: %v", err)
	}

	return task
}

func (f *tagSQLiteFixture) createTag(
	t *testing.T,
	name string,
	color string,
	offset time.Duration,
) *domain.Tag {
	t.Helper()

	now := f.now.Add(offset)
	tagID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	tag, err := domain.NewTag(
		tagID,
		domain.TagCreateParams{
			Name:  name,
			Color: color,
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.tags.Create(context.Background(), tag); err != nil {
		t.Fatalf("persist Tag: %v", err)
	}

	return tag
}

func TestTagSQLiteRepositoriesCRUDAndRelationships(t *testing.T) {
	f := newTagSQLiteFixture(t)
	ctx := context.Background()

	taskA := f.createTask(t, "Research Task", time.Minute)
	taskB := f.createTask(t, "Education Task", 2*time.Minute)

	research := f.createTag(t, "Research", "#2563EB", 3*time.Minute)
	education := f.createTag(t, "Education", "#16A34A", 4*time.Minute)

	storedResearch, err := f.tags.FindByID(ctx, research.ID())
	if err != nil {
		t.Fatal(err)
	}

	if storedResearch.Name() != "Research" ||
		storedResearch.Color() != "#2563EB" {
		t.Fatal("Tag retrieval did not preserve name and color")
	}

	allTags, err := f.tags.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(allTags) != 2 {
		t.Fatalf("Tag count = %d, want 2", len(allTags))
	}
	if allTags[0].Name() != "Education" ||
		allTags[1].Name() != "Research" {
		t.Fatal("Tag listing order is incorrect")
	}

	linkA, err := domain.NewTaskTagLink(taskA.ID(), research.ID())
	if err != nil {
		t.Fatal(err)
	}
	linkB, err := domain.NewTaskTagLink(taskA.ID(), education.ID())
	if err != nil {
		t.Fatal(err)
	}
	linkC, err := domain.NewTaskTagLink(taskB.ID(), research.ID())
	if err != nil {
		t.Fatal(err)
	}

	for _, link := range []*domain.TaskTagLink{linkA, linkB, linkC} {
		if err := f.taskTags.Create(ctx, link); err != nil {
			t.Fatalf("create Task-Tag relationship: %v", err)
		}
	}

	if err := f.taskTags.Create(ctx, linkA); !errors.Is(err, ports.ErrTaskTagAlreadyExists) {
		t.Fatalf("duplicate Task-Tag relationship returned %v", err)
	}

	taskATags, err := f.taskTags.ListTagsByTaskID(ctx, taskA.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(taskATags) != 2 {
		t.Fatalf("Task A Tag count = %d, want 2", len(taskATags))
	}

	taskBTags, err := f.taskTags.ListTagsByTaskID(ctx, taskB.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(taskBTags) != 1 || taskBTags[0].ID() != research.ID() {
		t.Fatal("Task B Tag lookup returned unexpected results")
	}

	researchTasks, err := f.taskTags.ListTaskIDsByTagID(ctx, research.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(researchTasks) != 2 {
		t.Fatalf("Research Task count = %d, want 2", len(researchTasks))
	}

	educationTasks, err := f.taskTags.ListTaskIDsByTagID(ctx, education.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(educationTasks) != 1 || educationTasks[0] != taskA.ID() {
		t.Fatal("Education reverse lookup returned unexpected results")
	}

	if err := f.taskTags.Delete(ctx, taskA.ID(), research.ID()); err != nil {
		t.Fatal(err)
	}

	taskATags, err = f.taskTags.ListTagsByTaskID(ctx, taskA.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(taskATags) != 1 || taskATags[0].ID() != education.ID() {
		t.Fatal("deleting one association removed another Tag")
	}

	if err := f.taskTags.Delete(ctx, taskA.ID(), research.ID()); !errors.Is(err, ports.ErrTaskTagNotFound) {
		t.Fatalf("repeated deletion returned %v", err)
	}
}

func TestTagSQLiteRepositoryRejectsDuplicateNames(t *testing.T) {
	f := newTagSQLiteFixture(t)
	ctx := context.Background()

	f.createTag(t, "Research", "#2563EB", time.Minute)

	now := f.now.Add(2 * time.Minute)
	tagID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	duplicate, err := domain.NewTag(
		tagID,
		domain.TagCreateParams{
			Name:  "Research",
			Color: "#16A34A",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.tags.Create(ctx, duplicate); !errors.Is(err, ports.ErrTagAlreadyExists) {
		t.Fatalf("duplicate Tag name returned %v", err)
	}
}

func TestTaskTagSQLiteRepositoryEnforcesForeignKeys(t *testing.T) {
	f := newTagSQLiteFixture(t)
	ctx := context.Background()

	task := f.createTask(t, "Foreign Key Task", time.Minute)
	tag := f.createTag(t, "Foreign Key Tag", "", 2*time.Minute)

	missingTaskID, err := id.NewUUIDv7At(f.now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	missingTaskLink, err := domain.NewTaskTagLink(
		missingTaskID,
		tag.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.taskTags.Create(ctx, missingTaskLink); err == nil {
		t.Fatal("Task-Tag repository accepted a missing Task foreign key")
	}

	missingTagID, err := id.NewUUIDv7At(f.now.Add(4 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	missingTagLink, err := domain.NewTaskTagLink(
		task.ID(),
		missingTagID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.taskTags.Create(ctx, missingTagLink); err == nil {
		t.Fatal("Task-Tag repository accepted a missing Tag foreign key")
	}
}

func TestTagSQLiteRepositoriesRespectContextCancellation(t *testing.T) {
	f := newTagSQLiteFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := f.tags.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Tag repository returned %v for cancelled context", err)
	}

	if _, err := f.taskTags.ListTaskIDsByTagID(
		ctx,
		id.UUID{},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("Task-Tag repository returned %v for cancelled context", err)
	}
}
