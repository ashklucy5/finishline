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

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var _ ports.Repository = (*Repository)(nil)

// newContractRepository creates an isolated SQLCipher database,
// applies the real migrations and returns a repository.
func newContractRepository(t *testing.T) *Repository {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test encryption key: %v", err)
	}

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path: filepath.Join(
				t.TempDir(),
				"project-contract.db",
			),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)

	clear(key)

	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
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
		t.Fatalf("apply test migrations: %v", err)
	}

	repository, err := NewRepository(
		database.Writer(),
	)
	if err != nil {
		t.Fatalf("construct project repository: %v", err)
	}

	return repository
}

func newContractProject(
	t *testing.T,
	title string,
	createdAt time.Time,
	priority domain.Priority,
) *domain.Project {
	t.Helper()

	projectID, err := id.NewUUIDv7At(createdAt)
	if err != nil {
		t.Fatalf("generate project ID: %v", err)
	}

	startDate := time.Date(
		2026,
		time.December,
		1,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	targetDate := time.Date(
		2026,
		time.December,
		20,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	project, err := domain.NewProject(
		projectID,
		domain.CreateParams{
			Title:       title,
			Description: "Repository contract test",
			Priority:    priority,
			StartDate:   &startDate,
			TargetDate:  &targetDate,
			Timezone:    "UTC",
		},
		createdAt,
	)
	if err != nil {
		t.Fatalf("construct project: %v", err)
	}

	return project
}

func assertSameTime(
	t *testing.T,
	name string,
	expected time.Time,
	actual time.Time,
) {
	t.Helper()

	if !expected.Equal(actual) {
		t.Errorf(
			"%s = %v, want %v",
			name,
			actual,
			expected,
		)
	}
}

func TestNewRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected error for nil database")
	}

	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestRepositoryCreateAndFindRoundTrip(t *testing.T) {
	repository := newContractRepository(t)
	ctx := context.Background()

	createdAt := time.Date(
		2026,
		time.November,
		30,
		12,
		0,
		0,
		123_000_000,
		time.UTC,
	)

	expected := newContractProject(
		t,
		"Repository Round Trip",
		createdAt,
		domain.PriorityP1,
	)

	if err := repository.Create(ctx, expected); err != nil {
		t.Fatalf("create project: %v", err)
	}

	actual, err := repository.FindByID(
		ctx,
		expected.ID(),
	)
	if err != nil {
		t.Fatalf("find project: %v", err)
	}

	want := expected.Snapshot()
	got := actual.Snapshot()

	if got.ID != want.ID {
		t.Errorf("ID mismatch")
	}

	if got.Title != want.Title {
		t.Errorf("title = %q, want %q", got.Title, want.Title)
	}

	if got.Description != want.Description {
		t.Errorf("description mismatch")
	}

	if got.Status != want.Status {
		t.Errorf("status mismatch")
	}

	if got.Priority != want.Priority {
		t.Errorf("priority mismatch")
	}

	if got.Timezone != want.Timezone {
		t.Errorf("timezone mismatch")
	}

	if got.Revision != want.Revision {
		t.Errorf("revision mismatch")
	}

	if got.StartDate == nil ||
		want.StartDate == nil ||
		!got.StartDate.Equal(*want.StartDate) {
		t.Errorf("start date mismatch")
	}

	if got.TargetDate == nil ||
		want.TargetDate == nil ||
		!got.TargetDate.Equal(*want.TargetDate) {
		t.Errorf("target date mismatch")
	}

	assertSameTime(
		t,
		"created_at",
		want.CreatedAt,
		got.CreatedAt,
	)

	assertSameTime(
		t,
		"updated_at",
		want.UpdatedAt,
		got.UpdatedAt,
	)

	if actual.IsArchived() {
		t.Fatal("new project should not be archived")
	}
}

func TestRepositoryCreateRejectsNilProject(t *testing.T) {
	repository := newContractRepository(t)

	err := repository.Create(
		context.Background(),
		nil,
	)

	if err == nil {
		t.Fatal("expected error for nil project")
	}
}

func TestRepositoryFindByIDReturnsNotFound(t *testing.T) {
	repository := newContractRepository(t)

	projectID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.FindByID(
		context.Background(),
		projectID,
	)

	if !errors.Is(err, ports.ErrProjectNotFound) {
		t.Fatalf(
			"got %v, want ErrProjectNotFound",
			err,
		)
	}
}

func TestRepositoryListFiltersAndPagination(t *testing.T) {
	repository := newContractRepository(t)
	ctx := context.Background()

	baseTime := time.Date(
		2026,
		time.November,
		30,
		10,
		0,
		0,
		0,
		time.UTC,
	)

	activeProject := newContractProject(
		t,
		"Active Project",
		baseTime,
		domain.PriorityP1,
	)

	archivedProject := newContractProject(
		t,
		"Archived Project",
		baseTime.Add(time.Hour),
		domain.PriorityP2,
	)

	planningProject := newContractProject(
		t,
		"Planning Project",
		baseTime.Add(2*time.Hour),
		domain.PriorityP2,
	)

	for _, project := range []*domain.Project{
		activeProject,
		archivedProject,
		planningProject,
	} {
		if err := repository.Create(ctx, project); err != nil {
			t.Fatalf("create project: %v", err)
		}
	}

	// Activate the first project.
	if err := activeProject.ChangeStatus(
		domain.StatusActive,
		baseTime.Add(3*time.Hour),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		activeProject,
		1,
	); err != nil {
		t.Fatalf("save active project: %v", err)
	}

	// Archive the second project.
	if err := archivedProject.Archive(
		baseTime.Add(4 * time.Hour),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		archivedProject,
		1,
	); err != nil {
		t.Fatalf("save archived project: %v", err)
	}

	// Archived projects must be excluded by default.
	visible, err := repository.List(
		ctx,
		ports.ListOptions{
			Limit:  10,
			Offset: 0,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(visible) != 2 {
		t.Fatalf(
			"visible projects = %d, want 2",
			len(visible),
		)
	}

	// Including archived projects must return all three.
	all, err := repository.List(
		ctx,
		ports.ListOptions{
			IncludeArchived: true,
			Limit:           10,
			Offset:          0,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(all) != 3 {
		t.Fatalf(
			"all projects = %d, want 3",
			len(all),
		)
	}

	// Filter by status.
	activeStatus := domain.StatusActive

	filtered, err := repository.List(
		ctx,
		ports.ListOptions{
			Status:          &activeStatus,
			IncludeArchived: true,
			Limit:           10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(filtered) != 1 {
		t.Fatalf(
			"active projects = %d, want 1",
			len(filtered),
		)
	}

	// Filter by priority.
	priority := domain.PriorityP2

	filtered, err = repository.List(
		ctx,
		ports.ListOptions{
			Priority:        &priority,
			IncludeArchived: true,
			Limit:           10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(filtered) != 2 {
		t.Fatalf(
			"P2 projects = %d, want 2",
			len(filtered),
		)
	}

	// Verify pagination.
	page, err := repository.List(
		ctx,
		ports.ListOptions{
			IncludeArchived: true,
			Limit:           1,
			Offset:          1,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(page) != 1 {
		t.Fatalf(
			"page size = %d, want 1",
			len(page),
		)
	}
}

func TestRepositorySaveUsesOptimisticConcurrency(t *testing.T) {
	repository := newContractRepository(t)
	ctx := context.Background()

	createdAt := time.Date(
		2026,
		time.November,
		30,
		12,
		0,
		0,
		0,
		time.UTC,
	)

	original := newContractProject(
		t,
		"Original Project",
		createdAt,
		domain.PriorityP2,
	)

	if err := repository.Create(ctx, original); err != nil {
		t.Fatal(err)
	}

	// Simulate two independent readers.
	first, err := repository.FindByID(
		ctx,
		original.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	stale, err := repository.FindByID(
		ctx,
		original.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	// First reader updates and saves successfully.
	if err := first.UpdateDetails(
		domain.UpdateParams{
			Title:       "First Update",
			Description: first.Description(),
			Priority:    first.Priority(),
			StartDate:   first.StartDate(),
			TargetDate:  first.TargetDate(),
			Timezone:    first.Timezone(),
		},
		createdAt.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		first,
		1,
	); err != nil {
		t.Fatalf("first update should succeed: %v", err)
	}

	// Second reader tries to save using the stale revision.
	if err := stale.UpdateDetails(
		domain.UpdateParams{
			Title:       "Stale Update",
			Description: stale.Description(),
			Priority:    stale.Priority(),
			StartDate:   stale.StartDate(),
			TargetDate:  stale.TargetDate(),
			Timezone:    stale.Timezone(),
		},
		createdAt.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	err = repository.Save(
		ctx,
		stale,
		1,
	)

	if !errors.Is(err, ports.ErrRevisionConflict) {
		t.Fatalf(
			"got %v, want ErrRevisionConflict",
			err,
		)
	}

	// Confirm the first update was preserved.
	persisted, err := repository.FindByID(
		ctx,
		original.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.Title() != "First Update" {
		t.Fatalf(
			"persisted title = %q, want First Update",
			persisted.Title(),
		)
	}

	if persisted.Revision() != 2 {
		t.Fatalf(
			"persisted revision = %d, want 2",
			persisted.Revision(),
		)
	}
}

func TestRepositorySaveReturnsNotFound(t *testing.T) {
	repository := newContractRepository(t)
	ctx := context.Background()

	now := time.Date(
		2026,
		time.November,
		30,
		12,
		0,
		0,
		0,
		time.UTC,
	)

	project := newContractProject(
		t,
		"Unpersisted Project",
		now,
		domain.PriorityP2,
	)

	if err := project.UpdateDetails(
		domain.UpdateParams{
			Title:       "Updated Unpersisted Project",
			Description: project.Description(),
			Priority:    project.Priority(),
			StartDate:   project.StartDate(),
			TargetDate:  project.TargetDate(),
			Timezone:    project.Timezone(),
		},
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	err := repository.Save(
		ctx,
		project,
		1,
	)

	if !errors.Is(err, ports.ErrProjectNotFound) {
		t.Fatalf(
			"got %v, want ErrProjectNotFound",
			err,
		)
	}
}
