package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newDependencyOperationsFixture(
	t *testing.T,
) (*platformsqlite.Database, *TaskDependencyRepository, []id.UUID) {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "dependencies.db"),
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

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	ids := make([]id.UUID, 3)

	for i := range ids {
		ids[i], err = id.NewUUIDv7At(
			now.Add(time.Duration(i+1) * time.Minute),
		)
		if err != nil {
			t.Fatal(err)
		}

		_, err = database.Writer().ExecContext(
			ctx,
			`
			INSERT INTO tasks (
				id, title, description, task_type, status, priority,
				created_at_ms, updated_at_ms, revision
			)
			VALUES (?, ?, '', 'task', 'ready', 3, ?, ?, 1);
			`,
			ids[i].Bytes(),
			"Dependency test task",
			now.UnixMilli(),
			now.UnixMilli(),
		)
		if err != nil {
			t.Fatalf("insert test Task %d: %v", i, err)
		}
	}

	repository, err := NewTaskDependencyRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	return database, repository, ids
}

func TestTaskDependencyRepositoryCreateAcyclicReturnsCyclePath(t *testing.T) {
	database, repository, ids := newDependencyOperationsFixture(t)
	ctx := context.Background()

	for _, edge := range [][2]int{{0, 1}, {1, 2}} {
		dependency, err := domain.NewTaskDependency(
			ids[edge[0]],
			ids[edge[1]],
			domain.DependencyFinishToStart,
			0,
		)
		if err != nil {
			t.Fatal(err)
		}

		if err := repository.CreateAcyclic(ctx, dependency); err != nil {
			t.Fatal(err)
		}
	}

	candidate, err := domain.NewTaskDependency(
		ids[2],
		ids[0],
		domain.DependencyStartToStart,
		15,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repository.CreateAcyclic(ctx, candidate)

	if !errors.Is(err, domain.ErrTaskDependencyCycle) {
		t.Fatalf("error = %v, want dependency cycle", err)
	}

	var cycleErr *domain.TaskDependencyCycleError

	if !errors.As(err, &cycleErr) {
		t.Fatalf("error %T does not include a cycle path", err)
	}

	want := []id.UUID{ids[2], ids[0], ids[1], ids[2]}

	if !reflect.DeepEqual(cycleErr.Path(), want) {
		t.Fatalf("cycle path = %v, want %v", cycleErr.Path(), want)
	}

	var count int

	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM task_dependencies",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 2 {
		t.Fatalf("dependency count = %d, want 2", count)
	}
}

func TestTaskDependencyRepositoryUpdateChangesTypeAndLag(t *testing.T) {
	_, repository, ids := newDependencyOperationsFixture(t)
	ctx := context.Background()

	dependency, err := domain.NewTaskDependency(
		ids[0],
		ids[1],
		domain.DependencyFinishToStart,
		5,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.CreateAcyclic(ctx, dependency); err != nil {
		t.Fatal(err)
	}

	updated, err := domain.NewTaskDependency(
		ids[0],
		ids[1],
		domain.DependencyFinishToFinish,
		90,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.Update(ctx, updated); err != nil {
		t.Fatal(err)
	}

	listed, err := repository.ListByTaskID(ctx, ids[0])
	if err != nil {
		t.Fatal(err)
	}

	if len(listed) != 1 ||
		listed[0].Type() != domain.DependencyFinishToFinish ||
		listed[0].LagMinutes() != 90 {
		t.Fatalf("updated dependency not persisted: %#v", listed)
	}
}

func TestTaskDependencyRepositoryConcurrentCycleCreationIsSerialized(t *testing.T) {
	database, repository, ids := newDependencyOperationsFixture(t)
	ctx := context.Background()

	candidates := make([]*domain.TaskDependency, 0, 2)

	for _, edge := range [][2]int{{0, 1}, {1, 0}} {
		dependency, err := domain.NewTaskDependency(
			ids[edge[0]],
			ids[edge[1]],
			domain.DependencyFinishToStart,
			0,
		)
		if err != nil {
			t.Fatal(err)
		}

		candidates = append(candidates, dependency)
	}

	results := make(chan error, 2)

	var wait sync.WaitGroup

	for _, candidate := range candidates {
		wait.Add(1)

		go func(value *domain.TaskDependency) {
			defer wait.Done()
			results <- repository.CreateAcyclic(ctx, value)
		}(candidate)
	}

	wait.Wait()
	close(results)

	successes := 0
	cycles := 0

	for err := range results {
		if err == nil {
			successes++
			continue
		}

		if errors.Is(err, domain.ErrTaskDependencyCycle) {
			cycles++
			continue
		}

		t.Fatalf("unexpected concurrent dependency result: %v", err)
	}

	if successes != 1 || cycles != 1 {
		t.Fatalf(
			"successful inserts = %d, cycle rejections = %d; want 1 and 1",
			successes,
			cycles,
		)
	}

	var count int

	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM task_dependencies",
	).Scan(&count); err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("stored dependency count = %d, want 1", count)
	}
}

func TestTaskDependencyRepositoryUpdateMissingEdge(t *testing.T) {
	_, repository, ids := newDependencyOperationsFixture(t)

	dependency, err := domain.NewTaskDependency(
		ids[0],
		ids[1],
		domain.DependencyFinishToStart,
		0,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repository.Update(context.Background(), dependency)

	if !errors.Is(err, ports.ErrTaskDependencyNotFound) {
		t.Fatalf("error = %v, want dependency not found", err)
	}
}
