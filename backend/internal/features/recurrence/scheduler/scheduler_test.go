package scheduler

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/application"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type schedulerTestClock struct {
	now time.Time
}

func (c schedulerTestClock) Now() time.Time {
	return c.now
}

var _ sharedclock.Clock = schedulerTestClock{}

type schedulerFakeService struct {
	series      map[id.UUID]*domain.RecurrenceSeries
	occurrences map[string]*domain.Occurrence
	now         time.Time
}

func newSchedulerFakeService(now time.Time) *schedulerFakeService {
	return &schedulerFakeService{
		series:      make(map[id.UUID]*domain.RecurrenceSeries),
		occurrences: make(map[string]*domain.Occurrence),
		now:         now,
	}
}

func (f *schedulerFakeService) ListSeries(
	ctx context.Context,
) ([]*domain.RecurrenceSeries, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := make([]*domain.RecurrenceSeries, 0, len(f.series))

	for _, series := range f.series {
		result = append(result, series)
	}

	return result, nil
}

func (f *schedulerFakeService) GetSeries(
	ctx context.Context,
	seriesID id.UUID,
) (*domain.RecurrenceSeries, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	series, ok := f.series[seriesID]
	if !ok {
		return nil, ports.ErrSeriesNotFound
	}

	return series, nil
}

func (f *schedulerFakeService) GenerateOccurrence(
	ctx context.Context,
	command application.GenerateOccurrenceCommand,
) (*domain.Occurrence, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}

	key := occurrenceMapKey(command.SeriesID, command.OccurrenceKey)

	if existing, ok := f.occurrences[key]; ok {
		return existing, false, nil
	}

	series, ok := f.series[command.SeriesID]
	if !ok {
		return nil, false, ports.ErrSeriesNotFound
	}

	if series.Revision() != command.ExpectedRevision {
		return nil, false, ports.ErrSeriesRevisionConflict
	}

	slot, err := series.NextOccurrence()
	if err != nil {
		return nil, false, err
	}

	if slot.Key != command.OccurrenceKey {
		return nil, false, domain.ErrInvalidOccurrenceKey
	}

	taskID, err := id.NewUUIDv7()
	if err != nil {
		return nil, false, err
	}

	occurrence, err := series.RecordOccurrence(
		taskID,
		f.now,
	)
	if err != nil {
		return nil, false, err
	}

	f.occurrences[key] = occurrence

	return occurrence, true, nil
}

func occurrenceMapKey(seriesID id.UUID, key string) string {
	return seriesID.String() + "|" + key
}

func newSchedulerTestSeries(
	t *testing.T,
	createdAt time.Time,
	startDate string,
	maxOccurrences int,
) *domain.RecurrenceSeries {
	t.Helper()

	seriesID, err := id.NewUUIDv7At(createdAt)
	if err != nil {
		t.Fatal(err)
	}

	series, err := domain.NewRecurrenceSeries(
		seriesID,
		domain.SeriesCreateParams{
			TemplateTaskID: mustSchedulerUUID(t, createdAt.Add(time.Millisecond)),
			Rule: domain.RecurrenceRule{
				Frequency: domain.RecurrenceDaily,
				Interval:  1,
			},
			Schedule: domain.RecurrenceSchedule{
				StartDate:      startDate,
				LocalTime:      "09:00",
				TimeZone:       "UTC",
				MaxOccurrences: &maxOccurrences,
			},
		},
		createdAt,
	)
	if err != nil {
		t.Fatalf("create scheduler test series: %v", err)
	}

	return series
}

func mustSchedulerUUID(
	t *testing.T,
	now time.Time,
) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func newTestScheduler(
	t *testing.T,
	service Service,
	now time.Time,
	maxPerCycle int,
) *Scheduler {
	t.Helper()

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	scheduler, err := New(
		service,
		schedulerTestClock{now: now},
		logger,
		Config{
			PollInterval:                  time.Second,
			MaxOccurrencesPerSeriesPerRun: maxPerCycle,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return scheduler
}

func TestRunOnceCatchesUpAllDueOccurrences(t *testing.T) {
	ctx := context.Background()

	now := time.Date(
		2026, 12, 4, 10, 0, 0, 0, time.UTC,
	)

	service := newSchedulerFakeService(now)

	series := newSchedulerTestSeries(
		t,
		time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		"2026-12-01",
		3,
	)

	service.series[series.ID()] = series

	scheduler := newTestScheduler(t, service, now, 10)

	report, err := scheduler.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if report.SeriesExamined != 1 {
		t.Fatalf("series examined = %d, want 1", report.SeriesExamined)
	}

	if report.OccurrencesGenerated != 3 {
		t.Fatalf(
			"generated = %d, want 3",
			report.OccurrencesGenerated,
		)
	}

	if report.OccurrencesAlreadyPresent != 0 {
		t.Fatal("unexpected pre-existing occurrences")
	}

	if len(report.Failures) != 0 {
		t.Fatalf("unexpected failures: %+v", report.Failures)
	}

	if series.Status() != domain.SeriesCompleted {
		t.Fatalf(
			"status = %q, want completed",
			series.Status(),
		)
	}

	if series.GeneratedCount() != 3 {
		t.Fatalf("generated count = %d, want 3", series.GeneratedCount())
	}

	if series.Revision() != 4 {
		t.Fatalf("revision = %d, want 4", series.Revision())
	}

	if len(service.occurrences) != 3 {
		t.Fatalf(
			"persisted occurrences = %d, want 3",
			len(service.occurrences),
		)
	}
}

func TestRunOnceDoesNotGenerateFutureOccurrences(t *testing.T) {
	ctx := context.Background()

	now := time.Date(
		2026, 12, 4, 10, 0, 0, 0, time.UTC,
	)

	service := newSchedulerFakeService(now)

	series := newSchedulerTestSeries(
		t,
		time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC),
		"2026-12-05",
		3,
	)

	service.series[series.ID()] = series

	scheduler := newTestScheduler(t, service, now, 10)

	report, err := scheduler.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if report.OccurrencesGenerated != 0 {
		t.Fatal("scheduler generated a future occurrence")
	}

	if series.GeneratedCount() != 0 {
		t.Fatal("future series cursor changed")
	}
}

func TestRunOnceSkipsPausedSeries(t *testing.T) {
	ctx := context.Background()

	now := time.Date(
		2026, 12, 4, 10, 0, 0, 0, time.UTC,
	)

	service := newSchedulerFakeService(now)

	series := newSchedulerTestSeries(
		t,
		time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		"2026-12-01",
		5,
	)

	if err := series.Pause(now); err != nil {
		t.Fatal(err)
	}

	service.series[series.ID()] = series

	scheduler := newTestScheduler(t, service, now, 10)

	report, err := scheduler.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if report.OccurrencesGenerated != 0 {
		t.Fatal("paused series generated an occurrence")
	}

	if series.GeneratedCount() != 0 {
		t.Fatal("paused series cursor changed")
	}

	if series.Status() != domain.SeriesPaused {
		t.Fatalf("status = %q, want paused", series.Status())
	}
}

func TestRunOnceBoundsCatchUpAndContinuesNextCycle(t *testing.T) {
	ctx := context.Background()

	now := time.Date(
		2026, 12, 4, 10, 0, 0, 0, time.UTC,
	)

	service := newSchedulerFakeService(now)

	series := newSchedulerTestSeries(
		t,
		time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		"2026-12-01",
		10,
	)

	service.series[series.ID()] = series

	scheduler := newTestScheduler(t, service, now, 2)

	first, err := scheduler.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if first.OccurrencesGenerated != 2 {
		t.Fatalf(
			"first cycle generated %d, want 2",
			first.OccurrencesGenerated,
		)
	}

	if first.DeferredSeries != 1 {
		t.Fatalf(
			"deferred series = %d, want 1",
			first.DeferredSeries,
		)
	}

	if series.GeneratedCount() != 2 {
		t.Fatal("first cycle did not preserve the correct cursor")
	}

	second, err := scheduler.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if second.OccurrencesGenerated != 2 {
		t.Fatalf(
			"second cycle generated %d, want 2",
			second.OccurrencesGenerated,
		)
	}

	if second.DeferredSeries != 0 {
		t.Fatal("scheduler reported a future occurrence as overdue")
	}

	if series.GeneratedCount() != 4 {
		t.Fatalf(
			"generated count = %d, want 4",
			series.GeneratedCount(),
		)
	}

	if series.NextOccurrenceKey() != "2026-12-05T09:00" {
		t.Fatalf(
			"next occurrence = %q",
			series.NextOccurrenceKey(),
		)
	}
}

func TestRunOnceHandlesMultipleSeries(t *testing.T) {
	ctx := context.Background()

	now := time.Date(
		2026, 12, 4, 10, 0, 0, 0, time.UTC,
	)

	service := newSchedulerFakeService(now)

	first := newSchedulerTestSeries(
		t,
		time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		"2026-12-01",
		2,
	)

	second := newSchedulerTestSeries(
		t,
		time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC),
		"2026-12-02",
		2,
	)

	service.series[first.ID()] = first
	service.series[second.ID()] = second

	scheduler := newTestScheduler(t, service, now, 10)

	report, err := scheduler.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if report.SeriesExamined != 2 {
		t.Fatalf("series examined = %d, want 2", report.SeriesExamined)
	}

	if report.OccurrencesGenerated != 4 {
		t.Fatalf(
			"generated = %d, want 4",
			report.OccurrencesGenerated,
		)
	}

	if first.Status() != domain.SeriesCompleted ||
		second.Status() != domain.SeriesCompleted {
		t.Fatal("both series should have completed")
	}
}

func TestRunOnceRejectsCancelledContext(t *testing.T) {
	now := time.Date(
		2026, 12, 4, 10, 0, 0, 0, time.UTC,
	)

	service := newSchedulerFakeService(now)
	scheduler := newTestScheduler(t, service, now, 10)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := scheduler.RunOnce(ctx)

	if err == nil {
		t.Fatal("expected cancelled context error")
	}
}
