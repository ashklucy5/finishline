package scheduler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
)

func TestRunDueOnceReturnsGeneratedTaskCount(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	service := newSchedulerFakeService(now)

	series := newSchedulerTestSeries(
		t,
		time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		"2026-12-01",
		2,
	)
	service.series[series.ID()] = series

	scheduler := newTestScheduler(t, service, now, 10)

	generated, err := scheduler.RunDueOnce(ctx)
	if err != nil {
		t.Fatalf("run due once: %v", err)
	}
	if generated != 2 {
		t.Fatalf("generated = %d, want 2", generated)
	}
	if series.Status() != domain.SeriesCompleted {
		t.Fatalf("status = %q, want completed", series.Status())
	}
}

type schedulerNilSeriesService struct {
	*schedulerFakeService
}

func (s schedulerNilSeriesService) ListSeries(
	ctx context.Context,
) ([]*domain.RecurrenceSeries, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []*domain.RecurrenceSeries{nil}, nil
}

func TestRunDueOnceReturnsErrorForSeriesFailure(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	base := newSchedulerFakeService(now)

	scheduler, err := New(
		schedulerNilSeriesService{
			schedulerFakeService: base,
		},
		schedulerTestClock{now: now},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		Config{},
	)
	if err != nil {
		t.Fatal(err)
	}

	generated, err := scheduler.RunDueOnce(context.Background())
	if err == nil {
		t.Fatal("expected a scheduling error for the nil series")
	}
	if generated != 0 {
		t.Fatalf("generated = %d, want 0", generated)
	}
}

func TestRunDueOncePropagatesContextCancellation(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	service := newSchedulerFakeService(now)
	scheduler := newTestScheduler(t, service, now, 10)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	generated, err := scheduler.RunDueOnce(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if generated != 0 {
		t.Fatalf("generated = %d, want 0", generated)
	}
}
