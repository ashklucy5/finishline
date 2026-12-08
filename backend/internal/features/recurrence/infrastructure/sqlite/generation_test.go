package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func buildOccurrenceTask(
	t *testing.T,
	template *taskdomain.Task,
	taskID id.UUID,
	now time.Time,
) ports.OccurrenceTask {
	t.Helper()

	snapshot := template.Snapshot()

	var estimate *ports.TaskEstimate

	if snapshot.Estimate != nil {
		estimate = &ports.TaskEstimate{
			MinimumMinutes: snapshot.Estimate.MinimumMinutes,
			LikelyMinutes:  snapshot.Estimate.LikelyMinutes,
			MaximumMinutes: snapshot.Estimate.MaximumMinutes,
		}
	}

	return ports.OccurrenceTask{
		ID:           taskID,
		ProjectID:    snapshot.ProjectID,
		LifeAreaID:   snapshot.LifeAreaID,
		MilestoneID:  snapshot.MilestoneID,
		ParentTaskID: snapshot.ParentTaskID,
		Title:        snapshot.Title,
		Description:  snapshot.Description,
		Type:         string(snapshot.Type),
		Priority:     int(snapshot.Priority),
		Estimate:     estimate,
		CreatedAt:    now.UTC(),
		UpdatedAt:    now.UTC(),
	}
}

// ------------------------------------------------------------
// Test adapters
// ------------------------------------------------------------

type recurrenceSQLiteTaskReader struct {
	repository interface {
		FindByID(
			context.Context,
			id.UUID,
		) (*taskdomain.Task, error)
	}
}

func (r recurrenceSQLiteTaskReader) FindTask(
	ctx context.Context,
	taskID id.UUID,
) (ports.TaskTemplate, error) {
	task, err := r.repository.FindByID(ctx, taskID)

	if errors.Is(err, taskports.ErrTaskNotFound) {
		return ports.TaskTemplate{}, ports.ErrTaskNotFound
	}
	if err != nil {
		return ports.TaskTemplate{}, err
	}
	if task == nil {
		return ports.TaskTemplate{}, ports.ErrTaskNotFound
	}

	snapshot := task.Snapshot()

	var estimate *ports.TaskEstimate

	if snapshot.Estimate != nil {
		estimate = &ports.TaskEstimate{
			MinimumMinutes: snapshot.Estimate.MinimumMinutes,
			LikelyMinutes:  snapshot.Estimate.LikelyMinutes,
			MaximumMinutes: snapshot.Estimate.MaximumMinutes,
		}
	}

	return ports.TaskTemplate{
		ID:           snapshot.ID,
		ProjectID:    snapshot.ProjectID,
		LifeAreaID:   snapshot.LifeAreaID,
		MilestoneID:  snapshot.MilestoneID,
		ParentTaskID: snapshot.ParentTaskID,
		Title:        snapshot.Title,
		Description:  snapshot.Description,
		Type:         string(snapshot.Type),
		Priority:     int(snapshot.Priority),
		Estimate:     estimate,
		Archived:     task.IsArchived(),
	}, nil
}

type recurrenceSQLiteTaskWriter struct{}

func (recurrenceSQLiteTaskWriter) CreateInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	value ports.OccurrenceTask,
) error {
	if tx == nil {
		return errors.New("Task transaction is required")
	}

	var estimate *taskdomain.DurationEstimate

	if value.Estimate != nil {
		e := value.Estimate

		if e.MinimumMinutes != nil || e.MaximumMinutes != nil {
			if e.MinimumMinutes == nil ||
				e.LikelyMinutes == nil ||
				e.MaximumMinutes == nil {
				return taskdomain.ErrInvalidDurationEstimate
			}

			var err error

			estimate, err = taskdomain.NewDurationEstimate(
				*e.MinimumMinutes,
				*e.LikelyMinutes,
				*e.MaximumMinutes,
			)
			if err != nil {
				return err
			}
		} else if e.LikelyMinutes != nil {
			var err error

			estimate, err = taskdomain.NewLikelyDurationEstimate(
				*e.LikelyMinutes,
			)
			if err != nil {
				return err
			}
		} else {
			return taskdomain.ErrInvalidDurationEstimate
		}
	}

	task, err := taskdomain.NewTask(
		value.ID,
		taskdomain.TaskCreateParams{
			ProjectID:    value.ProjectID,
			LifeAreaID:   value.LifeAreaID,
			MilestoneID:  value.MilestoneID,
			ParentTaskID: value.ParentTaskID,
			Title:        value.Title,
			Description:  value.Description,
			Type:         taskdomain.TaskType(value.Type),
			Priority:     taskdomain.TaskPriority(value.Priority),
			Estimate:     estimate,
			Deadline:     nil,
		},
		value.CreatedAt,
	)
	if err != nil {
		return err
	}

	if !value.UpdatedAt.Equal(value.CreatedAt) {
		return errors.New(
			"new occurrence Task timestamps must match",
		)
	}

	return tasksqlite.CreateInTransaction(
		ctx,
		tx,
		task,
	)
}

type recurrenceFixedClock struct {
	now time.Time
}

func (c recurrenceFixedClock) Now() time.Time {
	return c.now
}

var (
	_ ports.TaskReader              = recurrenceSQLiteTaskReader{}
	_ ports.TaskTransactionalWriter = recurrenceSQLiteTaskWriter{}
)

// ------------------------------------------------------------
// Atomic generation tests
// ------------------------------------------------------------

func TestGenerateOccurrenceCreatesTaskAndAdvancesCursorAtomically(
	t *testing.T,
) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(
		t,
		"Daily research",
		time.Minute,
	)

	series := f.createSeries(
		t,
		template.ID(),
		2*time.Minute,
	)

	generatedAt := f.now.Add(4 * time.Minute)

	taskID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	generatedTask := buildOccurrenceTask(
		t,
		template,
		taskID,
		generatedAt,
	)

	occurrence, err := series.RecordOccurrence(
		taskID,
		generatedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	stored, created, err := f.repo.GenerateOccurrence(
		ctx,
		series,
		occurrence,
		generatedTask,
		recurrenceSQLiteTaskWriter{},
		1,
	)
	if err != nil {
		t.Fatalf("generate occurrence: %v", err)
	}

	if !created {
		t.Fatal("first generation was not marked as created")
	}

	if stored.Key != "2026-12-05T09:00" {
		t.Fatalf("occurrence key = %q", stored.Key)
	}

	if stored.TaskID != generatedTask.ID {
		t.Fatal("occurrence references an unexpected Task")
	}

	persistedTask, err := f.tasks.FindByID(
		ctx,
		generatedTask.ID,
	)
	if err != nil {
		t.Fatalf("read generated Task: %v", err)
	}

	if persistedTask.Title() != template.Title() {
		t.Fatal("generated Task did not preserve template title")
	}

	if persistedTask.Status() != taskdomain.TaskStatusReady {
		t.Fatal("generated Task did not start ready")
	}

	if persistedTask.Revision() != 1 {
		t.Fatal("generated Task did not start at revision 1")
	}

	persistedSeries, err := f.repo.FindByID(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persistedSeries.GeneratedCount() != 1 {
		t.Fatalf(
			"generated count = %d, want 1",
			persistedSeries.GeneratedCount(),
		)
	}

	if persistedSeries.Revision() != 2 {
		t.Fatalf(
			"series revision = %d, want 2",
			persistedSeries.Revision(),
		)
	}

	if persistedSeries.LastOccurrenceKey() != occurrence.Key {
		t.Fatal("last occurrence key was not persisted")
	}

	if persistedSeries.NextOccurrenceKey() != "2026-12-06T09:00" {
		t.Fatalf(
			"next key = %q",
			persistedSeries.NextOccurrenceKey(),
		)
	}

	occurrences, err := f.repo.ListOccurrences(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(occurrences) != 1 {
		t.Fatalf(
			"occurrence count = %d, want 1",
			len(occurrences),
		)
	}
}

func TestGenerateOccurrenceIsIdempotent(t *testing.T) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(
		t,
		"Daily reading",
		time.Minute,
	)

	series := f.createSeries(
		t,
		template.ID(),
		2*time.Minute,
	)

	generatedAt := f.now.Add(4 * time.Minute)

	firstID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	firstTask := buildOccurrenceTask(
		t,
		template,
		firstID,
		generatedAt,
	)

	occurrence, err := series.RecordOccurrence(
		firstID,
		generatedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	first, created, err := f.repo.GenerateOccurrence(
		ctx,
		series,
		occurrence,
		firstTask,
		recurrenceSQLiteTaskWriter{},
		1,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !created {
		t.Fatal("first generation was not created")
	}

	secondID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	secondTask := buildOccurrenceTask(
		t,
		template,
		secondID,
		generatedAt,
	)

	retried, created, err := f.repo.GenerateOccurrence(
		ctx,
		series,
		occurrence,
		secondTask,
		recurrenceSQLiteTaskWriter{},
		1,
	)
	if err != nil {
		t.Fatal(err)
	}

	if created {
		t.Fatal("retry created a duplicate occurrence")
	}

	if retried.TaskID != first.TaskID {
		t.Fatal("retry returned a different Task")
	}

	if _, err := f.tasks.FindByID(ctx, secondID); !errors.Is(
		err,
		taskports.ErrTaskNotFound,
	) {
		t.Fatalf("retry created a second Task: %v", err)
	}

	persistedSeries, err := f.repo.FindByID(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persistedSeries.GeneratedCount() != 1 ||
		persistedSeries.Revision() != 2 {
		t.Fatal("idempotent retry changed the recurrence cursor")
	}
}

func TestGenerateOccurrenceRollsBackTaskAndCursorOnOccurrenceFailure(
	t *testing.T,
) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(
		t,
		"Daily planning",
		time.Minute,
	)

	series := f.createSeries(
		t,
		template.ID(),
		2*time.Minute,
	)

	conflictTask := f.createTask(
		t,
		"Existing occurrence",
		3*time.Minute,
	)

	// Seed the unique sequence constraint with a different key.
	// Generation must roll back both the Task and series update.
	_, err := f.database.Writer().ExecContext(
		ctx,
		`INSERT INTO task_occurrences (
			series_id,
			occurrence_key,
			task_id,
			scheduled_at_ms,
			generated_at_ms,
			sequence
		) VALUES (?, ?, ?, ?, ?, ?);`,
		series.ID().Bytes(),
		"2026-12-05T10:00",
		conflictTask.ID().Bytes(),
		time.Date(
			2026, 12, 5, 10, 0, 0, 0, time.UTC,
		).UnixMilli(),
		f.now.Add(5*time.Minute).UnixMilli(),
		1,
	)
	if err != nil {
		t.Fatalf("seed sequence conflict: %v", err)
	}

	generatedAt := f.now.Add(6 * time.Minute)

	generatedID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	generatedTask := buildOccurrenceTask(
		t,
		template,
		generatedID,
		generatedAt,
	)

	occurrence, err := series.RecordOccurrence(
		generatedID,
		generatedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = f.repo.GenerateOccurrence(
		ctx,
		series,
		occurrence,
		generatedTask,
		recurrenceSQLiteTaskWriter{},
		1,
	)

	if !errors.Is(err, ports.ErrOccurrenceAlreadyExists) {
		t.Fatalf(
			"generation returned %v, want occurrence uniqueness failure",
			err,
		)
	}

	// The generated Task must have rolled back.
	if _, err := f.tasks.FindByID(
		ctx,
		generatedID,
	); !errors.Is(err, taskports.ErrTaskNotFound) {
		t.Fatalf("failed generation left a Task behind: %v", err)
	}

	// The recurrence cursor must also have rolled back.
	persistedSeries, err := f.repo.FindByID(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persistedSeries.GeneratedCount() != 0 {
		t.Fatal("failed generation advanced the recurrence cursor")
	}

	if persistedSeries.Revision() != 1 {
		t.Fatal("failed generation changed the series revision")
	}

	if persistedSeries.LastOccurrenceKey() != "" {
		t.Fatal("failed generation changed the last occurrence key")
	}

	occurrences, err := f.repo.ListOccurrences(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(occurrences) != 1 {
		t.Fatal("failed generation left an additional occurrence record")
	}
}

func TestGenerateOccurrenceConcurrentRequestsCreateOnlyOneTask(
	t *testing.T,
) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(
		t,
		"Daily exercise",
		time.Minute,
	)

	series := f.createSeries(
		t,
		template.ID(),
		2*time.Minute,
	)

	seriesA, err := domain.ReconstituteRecurrenceSeries(
		series.Snapshot(),
	)
	if err != nil {
		t.Fatal(err)
	}

	seriesB, err := domain.ReconstituteRecurrenceSeries(
		series.Snapshot(),
	)
	if err != nil {
		t.Fatal(err)
	}

	generatedAt := f.now.Add(5 * time.Minute)

	taskAID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	taskBID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	taskA := buildOccurrenceTask(
		t,
		template,
		taskAID,
		generatedAt,
	)

	taskB := buildOccurrenceTask(
		t,
		template,
		taskBID,
		generatedAt,
	)

	occurrenceA, err := seriesA.RecordOccurrence(
		taskAID,
		generatedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	occurrenceB, err := seriesB.RecordOccurrence(
		taskBID,
		generatedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		occurrence *domain.Occurrence
		created    bool
		err        error
	}

	results := make(chan result, 2)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		occurrence, created, err := f.repo.GenerateOccurrence(
			ctx,
			seriesA,
			occurrenceA,
			taskA,
			recurrenceSQLiteTaskWriter{},
			1,
		)

		results <- result{
			occurrence: occurrence,
			created:    created,
			err:        err,
		}
	}()

	go func() {
		defer wg.Done()

		occurrence, created, err := f.repo.GenerateOccurrence(
			ctx,
			seriesB,
			occurrenceB,
			taskB,
			recurrenceSQLiteTaskWriter{},
			1,
		)

		results <- result{
			occurrence: occurrence,
			created:    created,
			err:        err,
		}
	}()

	wg.Wait()
	close(results)

	createdCount := 0
	var winningTaskID id.UUID

	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent generation failed: %v", result.err)
		}

		if result.occurrence == nil {
			t.Fatal("concurrent generation returned nil occurrence")
		}

		if result.created {
			createdCount++
		}

		if winningTaskID.IsZero() {
			winningTaskID = result.occurrence.TaskID
		} else if winningTaskID != result.occurrence.TaskID {
			t.Fatal("concurrent requests returned different Tasks")
		}
	}

	if createdCount != 1 {
		t.Fatalf(
			"created results = %d, want exactly 1",
			createdCount,
		)
	}

	occurrences, err := f.repo.ListOccurrences(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(occurrences) != 1 {
		t.Fatalf(
			"occurrence count = %d, want 1",
			len(occurrences),
		)
	}

	persistedSeries, err := f.repo.FindByID(
		ctx,
		series.ID(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if persistedSeries.GeneratedCount() != 1 {
		t.Fatal("concurrent generation advanced the cursor more than once")
	}

	if _, err := f.tasks.FindByID(
		ctx,
		winningTaskID,
	); err != nil {
		t.Fatalf("winning Task was not persisted: %v", err)
	}

	losingTaskID := taskAID
	if winningTaskID == taskAID {
		losingTaskID = taskBID
	}

	if _, err := f.tasks.FindByID(
		ctx,
		losingTaskID,
	); !errors.Is(err, taskports.ErrTaskNotFound) {
		t.Fatalf("losing Task was also persisted: %v", err)
	}
}
