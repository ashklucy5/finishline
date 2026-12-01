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

	"github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var _ ports.Repository = (*Repository)(nil)

func newGoalContractRepository(t *testing.T) *Repository {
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
				"goal-contract.db",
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
		t.Fatalf("construct goal repository: %v", err)
	}

	return repository
}

// insertGoalLifeArea creates a real parent row for foreign-key tests.
func insertGoalLifeArea(
	t *testing.T,
	repository *Repository,
	name string,
	now time.Time,
) id.UUID {
	t.Helper()

	areaID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate life area ID: %v", err)
	}

	const query = `
        INSERT INTO life_areas (
            id,
            name,
            description,
            color,
            sort_order,
            archived_at_ms,
            created_at_ms,
            updated_at_ms,
            revision
        )
        VALUES (?, ?, '', '', 0, NULL, ?, ?, 1);
    `

	_, err = repository.db.ExecContext(
		context.Background(),
		query,
		areaID.Bytes(),
		name,
		now.UnixMilli(),
		now.UnixMilli(),
	)
	if err != nil {
		t.Fatalf("insert test life area: %v", err)
	}

	return areaID
}

func newContractGoal(
	t *testing.T,
	areaID id.UUID,
	title string,
	createdAt time.Time,
	priority domain.Priority,
	targetDate *time.Time,
) *domain.Goal {
	t.Helper()

	goalID, err := id.NewUUIDv7At(createdAt)
	if err != nil {
		t.Fatalf("generate goal ID: %v", err)
	}

	goal, err := domain.NewGoal(
		goalID,
		domain.CreateParams{
			AreaID:          areaID,
			Title:           title,
			Outcome:         "Repository contract outcome",
			SuccessCriteria: "Repository contract success criteria",
			TargetDate:      targetDate,
			Priority:        priority,
		},
		createdAt,
	)
	if err != nil {
		t.Fatalf("construct goal: %v", err)
	}

	return goal
}

func TestNewGoalRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected error for nil database")
	}

	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestGoalRepositoryCreateAndFindRoundTrip(t *testing.T) {
	repository := newGoalContractRepository(t)
	ctx := context.Background()

	createdAt := time.Date(
		2026,
		time.December,
		2,
		10,
		15,
		30,
		123_000_000,
		time.UTC,
	)

	areaID := insertGoalLifeArea(
		t,
		repository,
		"Education",
		createdAt.Add(-time.Hour),
	)

	targetDate := time.Date(
		2027,
		time.January,
		15,
		23,
		30,
		0,
		0,
		time.FixedZone("UTC+9", 9*60*60),
	)

	expected := newContractGoal(
		t,
		areaID,
		"Complete degree",
		createdAt,
		domain.PriorityP2,
		&targetDate,
	)

	if err := repository.Create(ctx, expected); err != nil {
		t.Fatalf("create goal: %v", err)
	}

	actual, err := repository.FindByID(
		ctx,
		expected.ID(),
	)
	if err != nil {
		t.Fatalf("find goal: %v", err)
	}

	want := expected.Snapshot()
	got := actual.Snapshot()

	if got.ID != want.ID {
		t.Fatal("goal ID mismatch")
	}

	if got.AreaID != want.AreaID {
		t.Fatal("goal life area ID mismatch")
	}

	if got.Title != want.Title {
		t.Fatalf("title = %q, want %q", got.Title, want.Title)
	}

	if got.Outcome != want.Outcome {
		t.Fatal("goal outcome mismatch")
	}

	if got.SuccessCriteria != want.SuccessCriteria {
		t.Fatal("goal success criteria mismatch")
	}

	if got.Status != domain.StatusDraft {
		t.Fatalf("status = %q, want draft", got.Status)
	}

	if got.Priority != domain.PriorityP2 {
		t.Fatalf("priority = %d, want P2", got.Priority)
	}

	if got.Revision != 1 {
		t.Fatalf("revision = %d, want 1", got.Revision)
	}

	if !got.CreatedAt.Equal(
		time.UnixMilli(want.CreatedAt.UnixMilli()).UTC(),
	) {
		t.Fatal("created timestamp mismatch")
	}

	if !got.UpdatedAt.Equal(
		time.UnixMilli(want.UpdatedAt.UnixMilli()).UTC(),
	) {
		t.Fatal("updated timestamp mismatch")
	}

	if got.TargetDate == nil {
		t.Fatal("target date was not persisted")
	}

	if got.TargetDate.Format("2006-01-02") != "2027-01-15" {
		t.Fatalf(
			"target date = %s, want 2027-01-15",
			got.TargetDate.Format("2006-01-02"),
		)
	}

	if actual.IsArchived() {
		t.Fatal("new goal should not be archived")
	}
}

func TestGoalRepositoryCreateRejectsNil(t *testing.T) {
	repository := newGoalContractRepository(t)

	err := repository.Create(
		context.Background(),
		nil,
	)

	if err == nil {
		t.Fatal("expected error for nil goal")
	}
}

func TestGoalRepositoryEnforcesLifeAreaForeignKey(t *testing.T) {
	repository := newGoalContractRepository(t)

	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	missingAreaID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	goal := newContractGoal(
		t,
		missingAreaID,
		"Goal without a parent",
		now,
		domain.PriorityP3,
		nil,
	)

	if err := repository.Create(
		context.Background(),
		goal,
	); err == nil {
		t.Fatal("expected foreign-key constraint error")
	}
}

func TestGoalRepositoryFindReturnsNotFound(t *testing.T) {
	repository := newGoalContractRepository(t)

	goalID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	_, err = repository.FindByID(
		context.Background(),
		goalID,
	)

	if !errors.Is(err, ports.ErrGoalNotFound) {
		t.Fatalf(
			"got %v, want ErrGoalNotFound",
			err,
		)
	}
}

func TestGoalRepositoryListFiltersAndArchivedVisibility(t *testing.T) {
	repository := newGoalContractRepository(t)
	ctx := context.Background()

	base := time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		0,
		time.UTC,
	)

	areaA := insertGoalLifeArea(
		t,
		repository,
		"Education",
		base.Add(-2*time.Hour),
	)

	areaB := insertGoalLifeArea(
		t,
		repository,
		"Career",
		base.Add(-time.Hour),
	)

	activeGoal := newContractGoal(
		t,
		areaA,
		"Complete degree",
		base,
		domain.PriorityP1,
		nil,
	)

	draftGoal := newContractGoal(
		t,
		areaA,
		"Learn another language",
		base.Add(time.Minute),
		domain.PriorityP2,
		nil,
	)

	otherAreaGoal := newContractGoal(
		t,
		areaB,
		"Find a new position",
		base.Add(2*time.Minute),
		domain.PriorityP1,
		nil,
	)

	for _, goal := range []*domain.Goal{
		activeGoal,
		draftGoal,
		otherAreaGoal,
	} {
		if err := repository.Create(ctx, goal); err != nil {
			t.Fatalf("create test goal: %v", err)
		}
	}

	if err := activeGoal.ChangeStatus(
		domain.StatusActive,
		base.Add(3*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		activeGoal,
		1,
	); err != nil {
		t.Fatalf("save active goal: %v", err)
	}

	if err := draftGoal.Archive(
		base.Add(4 * time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		draftGoal,
		1,
	); err != nil {
		t.Fatalf("archive draft goal: %v", err)
	}

	status := domain.StatusActive
	priority := domain.PriorityP1

	filtered, err := repository.List(
		ctx,
		ports.ListOptions{
			AreaID:   &areaA,
			Status:   &status,
			Priority: &priority,
			Limit:    10,
		},
	)
	if err != nil {
		t.Fatalf("list filtered goals: %v", err)
	}

	if len(filtered) != 1 {
		t.Fatalf("filtered goals = %d, want 1", len(filtered))
	}

	if filtered[0].ID() != activeGoal.ID() {
		t.Fatal("unexpected filtered goal")
	}

	visible, err := repository.List(
		ctx,
		ports.ListOptions{
			AreaID: &areaA,
			Limit:  10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(visible) != 1 {
		t.Fatalf("active goals = %d, want 1", len(visible))
	}

	all, err := repository.List(
		ctx,
		ports.ListOptions{
			AreaID:          &areaA,
			IncludeArchived: true,
			Limit:           10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(all) != 2 {
		t.Fatalf("all area goals = %d, want 2", len(all))
	}

	if all[0].ID() != draftGoal.ID() {
		t.Fatal("goal ordering should use updated_at_ms descending")
	}

	if !all[0].IsArchived() {
		t.Fatal("archived goal was not restored in archived-inclusive query")
	}

	otherArea, err := repository.List(
		ctx,
		ports.ListOptions{
			AreaID: &areaB,
			Limit:  10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(otherArea) != 1 ||
		otherArea[0].ID() != otherAreaGoal.ID() {
		t.Fatal("life area filtering returned incorrect goals")
	}
}

func TestGoalRepositorySaveUsesOptimisticConcurrency(t *testing.T) {
	repository := newGoalContractRepository(t)
	ctx := context.Background()

	now := time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		0,
		time.UTC,
	)

	areaID := insertGoalLifeArea(
		t,
		repository,
		"Education",
		now.Add(-time.Hour),
	)

	created := newContractGoal(
		t,
		areaID,
		"Complete degree",
		now,
		domain.PriorityP2,
		nil,
	)

	if err := repository.Create(ctx, created); err != nil {
		t.Fatal(err)
	}

	first, err := repository.FindByID(ctx, created.ID())
	if err != nil {
		t.Fatal(err)
	}

	second, err := repository.FindByID(ctx, created.ID())
	if err != nil {
		t.Fatal(err)
	}

	expectedRevision := first.Revision()

	if err := first.UpdateDetails(
		domain.UpdateParams{
			AreaID:          first.AreaID(),
			Title:           "Complete master's degree",
			Outcome:         first.Outcome(),
			SuccessCriteria: first.SuccessCriteria(),
			TargetDate:      first.TargetDate(),
			Priority:        first.Priority(),
		},
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := repository.Save(
		ctx,
		first,
		expectedRevision,
	); err != nil {
		t.Fatalf("save first update: %v", err)
	}

	if err := second.UpdateDetails(
		domain.UpdateParams{
			AreaID:          second.AreaID(),
			Title:           "Complete another degree",
			Outcome:         second.Outcome(),
			SuccessCriteria: second.SuccessCriteria(),
			TargetDate:      second.TargetDate(),
			Priority:        second.Priority(),
		},
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	err = repository.Save(
		ctx,
		second,
		expectedRevision,
	)

	if !errors.Is(err, ports.ErrGoalRevisionConflict) {
		t.Fatalf(
			"got %v, want ErrGoalRevisionConflict",
			err,
		)
	}

	stored, err := repository.FindByID(ctx, created.ID())
	if err != nil {
		t.Fatal(err)
	}

	if stored.Title() != "Complete master's degree" {
		t.Fatal("stale update overwrote the newer goal")
	}
}

func TestGoalRepositorySaveRejectsNil(t *testing.T) {
	repository := newGoalContractRepository(t)

	err := repository.Save(
		context.Background(),
		nil,
		1,
	)

	if err == nil {
		t.Fatal("expected error for nil goal")
	}
}

func TestGoalRepositorySaveRejectsInvalidExpectedRevision(t *testing.T) {
	repository := newGoalContractRepository(t)

	now := time.Date(
		2026, time.December, 2,
		10, 0, 0, 0, time.UTC,
	)

	areaID := insertGoalLifeArea(
		t,
		repository,
		"Education",
		now.Add(-time.Hour),
	)

	goal := newContractGoal(
		t,
		areaID,
		"Complete degree",
		now,
		domain.PriorityP2,
		nil,
	)

	err := repository.Save(
		context.Background(),
		goal,
		0,
	)

	if err == nil {
		t.Fatal("expected invalid revision error")
	}
}
