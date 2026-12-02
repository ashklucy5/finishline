package application

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type metricFixedClock struct{ now time.Time }

func (c metricFixedClock) Now() time.Time { return c.now }

type metricMemoryRepository struct {
	items map[id.UUID]*domain.GoalMetric
}

func newMetricMemoryRepository() *metricMemoryRepository {
	return &metricMemoryRepository{items: make(map[id.UUID]*domain.GoalMetric)}
}

func cloneGoalMetric(metric *domain.GoalMetric) (*domain.GoalMetric, error) {
	return domain.ReconstituteGoalMetric(metric.Snapshot())
}

func (r *metricMemoryRepository) Create(
	_ context.Context,
	metric *domain.GoalMetric,
) error {
	if _, exists := r.items[metric.ID()]; exists {
		return errors.New("duplicate goal metric")
	}

	copy, err := cloneGoalMetric(metric)
	if err != nil {
		return err
	}
	r.items[metric.ID()] = copy
	return nil
}

func (r *metricMemoryRepository) FindByID(
	_ context.Context,
	metricID id.UUID,
) (*domain.GoalMetric, error) {
	metric, exists := r.items[metricID]
	if !exists {
		return nil, ports.ErrGoalMetricNotFound
	}
	return cloneGoalMetric(metric)
}

func (r *metricMemoryRepository) ListByGoalID(
	_ context.Context,
	goalID id.UUID,
	options ports.ListOptions,
) ([]*domain.GoalMetric, error) {
	metrics := make([]*domain.GoalMetric, 0)
	for _, stored := range r.items {
		if stored.GoalID() != goalID {
			continue
		}
		copy, err := cloneGoalMetric(stored)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, copy)
	}

	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].UpdatedAt().Equal(metrics[j].UpdatedAt()) {
			return metrics[i].ID().String() < metrics[j].ID().String()
		}
		return metrics[i].UpdatedAt().After(metrics[j].UpdatedAt())
	})

	if options.Offset >= len(metrics) {
		return []*domain.GoalMetric{}, nil
	}
	end := options.Offset + options.Limit
	if end > len(metrics) {
		end = len(metrics)
	}
	return metrics[options.Offset:end], nil
}

func (r *metricMemoryRepository) Save(
	_ context.Context,
	metric *domain.GoalMetric,
	expectedRevision int64,
) error {
	stored, exists := r.items[metric.ID()]
	if !exists {
		return ports.ErrGoalMetricNotFound
	}
	if stored.Revision() != expectedRevision {
		return ports.ErrGoalMetricRevisionConflict
	}
	if metric.Revision() <= expectedRevision {
		return errors.New("updated metric revision must exceed expected revision")
	}

	copy, err := cloneGoalMetric(metric)
	if err != nil {
		return err
	}
	r.items[metric.ID()] = copy
	return nil
}

type metricGoalReaderStub struct {
	goals map[id.UUID]ports.GoalReference
	err   error
}

func newMetricGoalReaderStub() *metricGoalReaderStub {
	return &metricGoalReaderStub{goals: make(map[id.UUID]ports.GoalReference)}
}

func (s *metricGoalReaderStub) FindGoal(
	_ context.Context,
	goalID id.UUID,
) (ports.GoalReference, error) {
	if s.err != nil {
		return ports.GoalReference{}, s.err
	}
	goal, exists := s.goals[goalID]
	if !exists {
		return ports.GoalReference{}, ports.ErrGoalNotFound
	}
	return goal, nil
}

var _ ports.Repository = (*metricMemoryRepository)(nil)
var _ ports.GoalReader = (*metricGoalReaderStub)(nil)
var _ sharedclock.Clock = metricFixedClock{}

func metricApplicationTestTime() time.Time {
	return time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)
}

func newGoalMetricTestService(
	t *testing.T,
) (*Service, *metricMemoryRepository, *metricGoalReaderStub, id.UUID) {
	t.Helper()
	now := metricApplicationTestTime()
	goalID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	repository := newMetricMemoryRepository()
	goals := newMetricGoalReaderStub()
	goals.goals[goalID] = ports.GoalReference{ID: goalID}

	service, err := NewService(
		repository,
		goals,
		metricFixedClock{now: now},
	)
	if err != nil {
		t.Fatalf("construct Goal Metrics service: %v", err)
	}
	return service, repository, goals, goalID
}

func createTestIncreaseMetric(
	t *testing.T,
	service *Service,
	goalID id.UUID,
) *domain.GoalMetric {
	t.Helper()
	baseline := 0.0
	current := 2.0
	metric, err := service.CreateGoalMetric(
		context.Background(),
		CreateGoalMetricCommand{
			GoalID:        goalID,
			Name:          "Completed credits",
			TargetValue:   10,
			CurrentValue:  &current,
			BaselineValue: &baseline,
			Unit:          "credits",
			Direction:     domain.DirectionIncrease,
		},
	)
	if err != nil {
		t.Fatalf("create goal metric: %v", err)
	}
	return metric
}

func TestNewGoalMetricServiceRequiresDependencies(t *testing.T) {
	repository := newMetricMemoryRepository()
	goals := newMetricGoalReaderStub()
	clock := metricFixedClock{now: metricApplicationTestTime()}

	if _, err := NewService(nil, goals, clock); err == nil {
		t.Fatal("expected repository validation error")
	}
	if _, err := NewService(repository, nil, clock); err == nil {
		t.Fatal("expected goal reader validation error")
	}
	if _, err := NewService(repository, goals, nil); err == nil {
		t.Fatal("expected clock validation error")
	}
}

func TestCreateRetrieveAndListGoalMetrics(t *testing.T) {
	service, _, _, goalID := newGoalMetricTestService(t)
	first := createTestIncreaseMetric(t, service, goalID)
	second := createTestIncreaseMetric(t, service, goalID)

	loaded, err := service.GetGoalMetric(context.Background(), first.ID())
	if err != nil {
		t.Fatalf("retrieve metric: %v", err)
	}
	if loaded.ID() != first.ID() || loaded.GoalID() != goalID {
		t.Fatal("retrieved metric does not match created metric")
	}

	metrics, err := service.ListGoalMetrics(
		context.Background(),
		ListGoalMetricsQuery{GoalID: goalID},
	)
	if err != nil {
		t.Fatalf("list metrics: %v", err)
	}
	if len(metrics) != 2 {
		t.Fatalf("listed %d metrics, want 2", len(metrics))
	}
	if first.ID() == second.ID() {
		t.Fatal("created metrics must have distinct identifiers")
	}
}

func TestCreateGoalMetricRequiresExistingActiveGoal(t *testing.T) {
	service, _, goals, goalID := newGoalMetricTestService(t)
	baseline := 0.0
	command := CreateGoalMetricCommand{
		GoalID:        goalID,
		Name:          "Completed credits",
		TargetValue:   10,
		BaselineValue: &baseline,
		Direction:     domain.DirectionIncrease,
	}

	goals.err = ports.ErrGoalNotFound
	if _, err := service.CreateGoalMetric(context.Background(), command); !errors.Is(err, ErrGoalMetricGoalNotFound) {
		t.Fatalf("got %v, want ErrGoalMetricGoalNotFound", err)
	}

	goals.err = nil
	goals.goals[goalID] = ports.GoalReference{ID: goalID, Archived: true}
	if _, err := service.CreateGoalMetric(context.Background(), command); !errors.Is(err, ErrGoalMetricGoalArchived) {
		t.Fatalf("got %v, want ErrGoalMetricGoalArchived", err)
	}
}

func TestUpdateGoalMetricUsesRevisionConcurrency(t *testing.T) {
	service, _, _, goalID := newGoalMetricTestService(t)
	metric := createTestIncreaseMetric(t, service, goalID)
	baseline := 0.0

	updated, err := service.UpdateGoalMetric(
		context.Background(),
		UpdateGoalMetricCommand{
			MetricID:         metric.ID(),
			ExpectedRevision: 1,
			Name:             "Credits completed",
			TargetValue:      12,
			BaselineValue:    &baseline,
			Unit:             "credits",
			Direction:        domain.DirectionIncrease,
		},
	)
	if err != nil {
		t.Fatalf("update metric: %v", err)
	}
	if updated.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision())
	}

	_, err = service.UpdateGoalMetric(
		context.Background(),
		UpdateGoalMetricCommand{
			MetricID:         metric.ID(),
			ExpectedRevision: 1,
			Name:             "Stale update",
			TargetValue:      12,
			BaselineValue:    &baseline,
			Unit:             "credits",
			Direction:        domain.DirectionIncrease,
		},
	)
	if !errors.Is(err, ports.ErrGoalMetricRevisionConflict) {
		t.Fatalf("got %v, want ErrGoalMetricRevisionConflict", err)
	}
}

func TestRecordMeasurementUpdatesProgressAndRevision(t *testing.T) {
	service, _, _, goalID := newGoalMetricTestService(t)
	metric := createTestIncreaseMetric(t, service, goalID)

	updated, err := service.RecordGoalMetricMeasurement(
		context.Background(),
		RecordGoalMetricMeasurementCommand{
			MetricID:         metric.ID(),
			ExpectedRevision: metric.Revision(),
			Value:            5,
		},
	)
	if err != nil {
		t.Fatalf("record measurement: %v", err)
	}
	if updated.CurrentValue() != 5 || updated.Revision() != 2 {
		t.Fatalf("current=%v revision=%d, want current=5 revision=2", updated.CurrentValue(), updated.Revision())
	}
	progress := updated.Progress()
	if progress.Percentage == nil || *progress.Percentage != 50 {
		t.Fatalf("progress = %v, want 50%%", progress.Percentage)
	}
}

func TestArchivedParentGoalAllowsReadsButRejectsMutations(t *testing.T) {
	service, _, goals, goalID := newGoalMetricTestService(t)
	metric := createTestIncreaseMetric(t, service, goalID)
	goals.goals[goalID] = ports.GoalReference{ID: goalID, Archived: true}

	if _, err := service.GetGoalMetric(context.Background(), metric.ID()); err != nil {
		t.Fatalf("read metric for archived goal: %v", err)
	}
	if _, err := service.ListGoalMetrics(context.Background(), ListGoalMetricsQuery{GoalID: goalID}); err != nil {
		t.Fatalf("list metrics for archived goal: %v", err)
	}

	baseline := 0.0
	_, err := service.UpdateGoalMetric(
		context.Background(),
		UpdateGoalMetricCommand{
			MetricID:         metric.ID(),
			ExpectedRevision: metric.Revision(),
			Name:             "Credits completed",
			TargetValue:      10,
			BaselineValue:    &baseline,
			Unit:             "credits",
			Direction:        domain.DirectionIncrease,
		},
	)
	if !errors.Is(err, ErrGoalMetricGoalArchived) {
		t.Fatalf("update error = %v, want ErrGoalMetricGoalArchived", err)
	}

	_, err = service.RecordGoalMetricMeasurement(
		context.Background(),
		RecordGoalMetricMeasurementCommand{
			MetricID:         metric.ID(),
			ExpectedRevision: metric.Revision(),
			Value:            3,
		},
	)
	if !errors.Is(err, ErrGoalMetricGoalArchived) {
		t.Fatalf("measurement error = %v, want ErrGoalMetricGoalArchived", err)
	}
}

func TestListGoalMetricsValidatesPaginationAndContext(t *testing.T) {
	service, _, _, goalID := newGoalMetricTestService(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := service.ListGoalMetrics(
		ctx,
		ListGoalMetricsQuery{GoalID: goalID},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if _, err := service.ListGoalMetrics(
		context.Background(),
		ListGoalMetricsQuery{GoalID: goalID, Limit: 201},
	); !errors.Is(err, ErrGoalMetricPageSize) {
		t.Fatalf("expected ErrGoalMetricPageSize, got %v", err)
	}

	if _, err := service.ListGoalMetrics(
		context.Background(),
		ListGoalMetricsQuery{GoalID: goalID, Offset: -1},
	); !errors.Is(err, ErrGoalMetricOffset) {
		t.Fatalf("expected ErrGoalMetricOffset, got %v", err)
	}
}

func TestRecordMeasurementRequiresPositiveExpectedRevision(t *testing.T) {
	service, _, _, goalID := newGoalMetricTestService(t)
	metric := createTestIncreaseMetric(t, service, goalID)

	_, err := service.RecordGoalMetricMeasurement(
		context.Background(),
		RecordGoalMetricMeasurementCommand{
			MetricID:         metric.ID(),
			ExpectedRevision: 0,
			Value:            3,
		},
	)
	if !errors.Is(err, ErrInvalidExpectedGoalMetricRevision) {
		t.Fatalf("got %v, want ErrInvalidExpectedGoalMetricRevision", err)
	}
}
