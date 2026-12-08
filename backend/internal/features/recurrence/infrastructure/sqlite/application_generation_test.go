package sqlite

import (
	"context"
	"testing"
	"time"

	recurrenceapp "github.com/ashklucy5/finishline/backend/internal/features/recurrence/application"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

func TestApplicationGenerateOccurrenceServiceIdempotentRetry(t *testing.T) {
	f := newRecurrenceFixture(t)
	ctx := context.Background()

	template := f.createTask(
		t,
		"Prepare daily research notes",
		time.Minute,
	)

	service, err := recurrenceapp.NewService(
		f.repo,
		recurrenceSQLiteTaskReader{
			repository: f.tasks,
		},
		recurrenceSQLiteTaskWriter{},
		recurrenceFixedClock{
			now: f.now.Add(3 * time.Minute),
		},
	)
	if err != nil {
		t.Fatalf("create recurrence service: %v", err)
	}

	series, err := service.CreateSeries(
		ctx,
		recurrenceapp.CreateSeriesCommand{
			TemplateTaskID: template.ID(),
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
	)
	if err != nil {
		t.Fatalf("create recurrence series: %v", err)
	}

	command := recurrenceapp.GenerateOccurrenceCommand{
		SeriesID:         series.ID(),
		OccurrenceKey:    "2026-12-05T09:00",
		ExpectedRevision: 1,
	}

	first, created, err := service.GenerateOccurrence(ctx, command)
	if err != nil {
		t.Fatalf("generate first occurrence: %v", err)
	}

	if !created {
		t.Fatal("first occurrence was not marked as created")
	}

	if first == nil || first.TaskID.IsZero() {
		t.Fatal("generated occurrence has an invalid Task ID")
	}

	generatedTask, err := f.tasks.FindByID(ctx, first.TaskID)
	if err != nil {
		t.Fatalf("generated Task was not persisted: %v", err)
	}

	if generatedTask.Title() != template.Title() {
		t.Fatal("generated Task title differs from template")
	}

	if generatedTask.Status() != taskdomain.TaskStatusReady {
		t.Fatal("generated Task did not start in ready status")
	}

	// Retry with the original revision and occurrence key.
	// It must return the original Task without creating another one.
	retried, created, err := service.GenerateOccurrence(ctx, command)
	if err != nil {
		t.Fatalf("retry occurrence generation: %v", err)
	}

	if created {
		t.Fatal("retry incorrectly created another occurrence")
	}

	if retried == nil || retried.TaskID != first.TaskID {
		t.Fatal("retry did not return the original occurrence Task")
	}

	var taskCount int

	if err := f.database.Writer().QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM tasks;`,
	).Scan(&taskCount); err != nil {
		t.Fatalf("count persisted Tasks: %v", err)
	}

	if taskCount != 2 {
		t.Fatalf(
			"Task count = %d, want 2 (template + one occurrence)",
			taskCount,
		)
	}

	persistedSeries, err := service.GetSeries(ctx, series.ID())
	if err != nil {
		t.Fatalf("read persisted recurrence series: %v", err)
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
}
