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

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type recurrenceFixture struct {
	database *platformsqlite.Database
	repo     *Repository
	tasks    *tasksqlite.Repository
	key      []byte
	path     string
	now      time.Time
}

func newRecurrenceFixture(t *testing.T) *recurrenceFixture {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "recurrence.db")

	database, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           path,
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		clear(key)
		t.Fatalf("open recurrence database: %v", err)
	}

	t.Cleanup(func() {
		clear(key)
		if err := database.Close(); err != nil {
			t.Errorf("close recurrence database: %v", err)
		}
	})

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply recurrence migrations: %v", err)
	}

	repository, err := NewRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	taskRepository, err := tasksqlite.NewRepository(database.Writer())
	if err != nil {
		t.Fatal(err)
	}

	return &recurrenceFixture{
		database: database,
		repo:     repository,
		tasks:    taskRepository,
		key:      key,
		path:     path,
		now: time.Date(
			2026, 12, 4, 12, 0, 0, 0, time.UTC,
		),
	}
}

func (f *recurrenceFixture) createTask(
	t *testing.T,
	title string,
	offset time.Duration,
) *taskdomain.Task {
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

func (f *recurrenceFixture) createSeries(
	t *testing.T,
	templateTaskID id.UUID,
	offset time.Duration,
) *domain.RecurrenceSeries {
	t.Helper()

	now := f.now.Add(offset)

	seriesID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	series, err := domain.NewRecurrenceSeries(
		seriesID,
		domain.SeriesCreateParams{
			TemplateTaskID: templateTaskID,
			Rule: domain.RecurrenceRule{
				Frequency: domain.RecurrenceDaily,
				Interval:  1,
			},
			Schedule: domain.RecurrenceSchedule{
				StartDate: "2026-12-05",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Create(context.Background(), series); err != nil {
		t.Fatalf("persist recurrence series: %v", err)
	}

	return series
}

func TestNewRepositoryRequiresDatabase(t *testing.T) {
	repository, err := NewRepository(nil)

	if err == nil {
		t.Fatal("expected nil database error")
	}
	if repository != nil {
		t.Fatal("expected nil repository")
	}
}

func TestRepositoryCreateFindAndList(t *testing.T) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(t, "Daily review", time.Minute)
	series := f.createSeries(t, template.ID(), 2*time.Minute)

	stored, err := f.repo.FindByID(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}

	if stored.ID() != series.ID() {
		t.Fatal("series ID mismatch")
	}
	if stored.TemplateTaskID() != template.ID() {
		t.Fatal("template Task ID mismatch")
	}
	if stored.Rule().Frequency != domain.RecurrenceDaily {
		t.Fatal("recurrence frequency mismatch")
	}
	if stored.Schedule().TimeZone != "UTC" {
		t.Fatal("recurrence timezone mismatch")
	}
	if stored.NextOccurrenceKey() != "2026-12-05T09:00" {
		t.Fatalf("next key = %q", stored.NextOccurrenceKey())
	}
	if stored.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", stored.Revision())
	}

	seriesList, err := f.repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(seriesList) != 1 {
		t.Fatalf("series count = %d, want 1", len(seriesList))
	}
}

func TestRepositoryOptimisticRevisionControl(t *testing.T) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(t, "Weekly report", time.Minute)
	series := f.createSeries(t, template.ID(), 2*time.Minute)

	first, err := f.repo.FindByID(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}

	stale, err := f.repo.FindByID(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}

	if err := first.Pause(f.now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Save(ctx, first, 1); err != nil {
		t.Fatalf("save paused series: %v", err)
	}

	if err := stale.Stop(f.now.Add(4 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Save(ctx, stale, 1); !errors.Is(err, ports.ErrSeriesRevisionConflict) {
		t.Fatalf("stale save returned %v", err)
	}

	current, err := f.repo.FindByID(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}

	if current.Status() != domain.SeriesPaused {
		t.Fatalf("status = %q, want paused", current.Status())
	}
	if current.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", current.Revision())
	}
}

func TestRepositoryRecordOccurrenceAndIdempotentRetry(t *testing.T) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(t, "Daily exercise", time.Minute)
	series := f.createSeries(t, template.ID(), 2*time.Minute)

	occurrenceTask := f.createTask(
		t,
		"Daily exercise - 2026-12-05",
		3*time.Minute,
	)

	occurrence, err := series.RecordOccurrence(
		occurrenceTask.ID(),
		f.now.Add(4*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	stored, created, err := f.repo.RecordOccurrence(
		ctx,
		series,
		occurrence,
		1,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("first occurrence was not recorded as new")
	}
	if stored.TaskID != occurrenceTask.ID() {
		t.Fatal("occurrence Task ID mismatch")
	}

	// Same key and Task ID must not generate another record.
	retried, created, err := f.repo.RecordOccurrence(
		ctx,
		series,
		occurrence,
		1,
	)
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("idempotent retry must not create a second occurrence")
	}
	if retried.TaskID != occurrenceTask.ID() {
		t.Fatal("retry returned a different Task")
	}

	// A different Task cannot reuse the committed occurrence key.
	otherTask := f.createTask(
		t,
		"Duplicate occurrence attempt",
		5*time.Minute,
	)

	differentTaskOccurrence, err := domain.NewOccurrence(
		series.ID(),
		otherTask.ID(),
		occurrence.Key,
		occurrence.ScheduledAt,
		occurrence.GeneratedAt,
		occurrence.Sequence,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := f.repo.RecordOccurrence(
		ctx,
		series,
		differentTaskOccurrence,
		1,
	); !errors.Is(err, ports.ErrOccurrenceAlreadyExists) {
		t.Fatalf("duplicate key with another Task returned %v", err)
	}

	storedSeries, err := f.repo.FindByID(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}
	if storedSeries.GeneratedCount() != 1 {
		t.Fatal("duplicate attempt advanced the series more than once")
	}
	if storedSeries.Revision() != 2 {
		t.Fatal("duplicate attempt changed the series revision")
	}

	occurrences, err := f.repo.ListOccurrences(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(occurrences) != 1 {
		t.Fatalf("occurrence count = %d, want 1", len(occurrences))
	}
}

func TestRepositoryOccurrenceFailureRollsBackSeriesCursor(t *testing.T) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(t, "Daily reading", time.Minute)
	series := f.createSeries(t, template.ID(), 2*time.Minute)

	missingTaskID, err := id.NewUUIDv7At(f.now.Add(3 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	occurrence, err := series.RecordOccurrence(
		missingTaskID,
		f.now.Add(4*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := f.repo.RecordOccurrence(
		ctx,
		series,
		occurrence,
		1,
	); err == nil {
		t.Fatal("expected missing Task foreign-key failure")
	}

	stored, err := f.repo.FindByID(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}

	if stored.GeneratedCount() != 0 {
		t.Fatal("failed occurrence advanced the series cursor")
	}
	if stored.Revision() != 1 {
		t.Fatal("failed occurrence changed the series revision")
	}
	if stored.LastOccurrenceKey() != "" {
		t.Fatal("failed occurrence changed last occurrence key")
	}

	occurrences, err := f.repo.ListOccurrences(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(occurrences) != 0 {
		t.Fatal("failed occurrence left a persisted occurrence record")
	}
}

func TestRepositoryForeignKeyRejectsMissingTemplateTask(t *testing.T) {
	f := newRecurrenceFixture(t)
	now := f.now.Add(time.Minute)

	missingTaskID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	seriesID, err := id.NewUUIDv7At(now.Add(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}

	series, err := domain.NewRecurrenceSeries(
		seriesID,
		domain.SeriesCreateParams{
			TemplateTaskID: missingTaskID,
			Rule: domain.RecurrenceRule{
				Frequency: domain.RecurrenceDaily,
				Interval:  1,
			},
			Schedule: domain.RecurrenceSchedule{
				StartDate: "2026-12-05",
				LocalTime: "09:00",
				TimeZone:  "UTC",
			},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Create(context.Background(), series); err == nil {
		t.Fatal("repository accepted a missing template Task")
	}
}

func TestRepositoryPersistenceAfterDatabaseReopen(t *testing.T) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(t, "Monthly review", time.Minute)
	series := f.createSeries(t, template.ID(), 2*time.Minute)

	occurrenceTask := f.createTask(
		t,
		"Monthly review occurrence",
		3*time.Minute,
	)

	occurrence, err := series.RecordOccurrence(
		occurrenceTask.ID(),
		f.now.Add(4*time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := f.repo.RecordOccurrence(ctx, series, occurrence, 1); err != nil {
		t.Fatal(err)
	}

	if err := f.database.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := platformsqlite.Open(
		ctx,
		platformsqlite.Config{
			Path:           f.path,
			Key:            f.key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		t.Fatalf("reopen SQLCipher database: %v", err)
	}
	t.Cleanup(func() {
		if err := reopened.Close(); err != nil {
			t.Errorf("close reopened database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := migrator.Apply(ctx, reopened.Writer(), logger); err != nil {
		t.Fatal(err)
	}

	reopenedRepository, err := NewRepository(reopened.Writer())
	if err != nil {
		t.Fatal(err)
	}

	restored, err := reopenedRepository.FindByID(ctx, series.ID())
	if err != nil {
		t.Fatal(err)
	}

	if restored.GeneratedCount() != 1 {
		t.Fatal("generated occurrence count did not survive reopening")
	}
	if restored.LastOccurrenceKey() != occurrence.Key {
		t.Fatal("last occurrence key did not survive reopening")
	}
	if restored.NextOccurrenceKey() != "2026-12-06T09:00" {
		t.Fatalf("restored next key = %q", restored.NextOccurrenceKey())
	}

	restoredOccurrences, err := reopenedRepository.ListOccurrences(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(restoredOccurrences) != 1 {
		t.Fatal("occurrence history did not survive reopening")
	}
}

func TestRepositoryRejectsCancelledContext(t *testing.T) {
	f := newRecurrenceFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := f.repo.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List returned %v for cancelled context", err)
	}
}
