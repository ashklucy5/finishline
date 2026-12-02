package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPageSize = 50
	maximumPageSize = 200
)

// Service contains the Goal Metrics application use cases.
type Service struct {
	repository ports.Repository
	goals      ports.GoalReader
	clock      sharedclock.Clock
}

// NewService constructs Goal Metrics with explicitly injected dependencies.
func NewService(
	repository ports.Repository,
	goals ports.GoalReader,
	clock sharedclock.Clock,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("goal metric repository is required")
	}

	if goals == nil {
		return nil, errors.New("goal reader is required")
	}

	if clock == nil {
		return nil, errors.New("application clock is required")
	}

	return &Service{
		repository: repository,
		goals:      goals,
		clock:      clock,
	}, nil
}

// CreateGoalMetric creates a metric under an existing, active goal.
func (s *Service) CreateGoalMetric(
	ctx context.Context,
	command CreateGoalMetricCommand,
) (*domain.GoalMetric, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if err := s.validateGoal(ctx, command.GoalID, true); err != nil {
		return nil, err
	}

	now := s.clock.Now()
	if now.IsZero() {
		return nil, domain.ErrInvalidGoalMetricTimestamp
	}

	metricID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf(
			"generate goal metric identifier: %w",
			err,
		)
	}

	metric, err := domain.NewGoalMetric(
		metricID,
		domain.CreateParams{
			GoalID:           command.GoalID,
			Name:             command.Name,
			TargetValue:      command.TargetValue,
			CurrentValue:     command.CurrentValue,
			BaselineValue:    command.BaselineValue,
			Unit:             command.Unit,
			Direction:        command.Direction,
			MaintainMinValue: command.MaintainMinValue,
			MaintainMaxValue: command.MaintainMaxValue,
		},
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("create goal metric: %w", err)
	}

	if err := s.repository.Create(ctx, metric); err != nil {
		return nil, fmt.Errorf("persist goal metric: %w", err)
	}

	return metric, nil
}

// GetGoalMetric retrieves a metric by identifier.
func (s *Service) GetGoalMetric(
	ctx context.Context,
	metricID id.UUID,
) (*domain.GoalMetric, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if metricID.IsZero() {
		return nil, domain.ErrInvalidGoalMetricID
	}

	metric, err := s.repository.FindByID(ctx, metricID)
	if err != nil {
		return nil, fmt.Errorf("retrieve goal metric: %w", err)
	}

	return metric, nil
}

// ListGoalMetrics returns metrics belonging to an existing goal.
// Metrics remain readable when their parent goal is archived.
func (s *Service) ListGoalMetrics(
	ctx context.Context,
	query ListGoalMetricsQuery,
) ([]*domain.GoalMetric, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if query.GoalID.IsZero() {
		return nil, domain.ErrInvalidGoalMetricGoalID
	}

	if query.Limit == 0 {
		query.Limit = defaultPageSize
	}

	if query.Limit < 1 || query.Limit > maximumPageSize {
		return nil, ErrGoalMetricPageSize
	}

	if query.Offset < 0 {
		return nil, ErrGoalMetricOffset
	}

	if err := s.validateGoal(ctx, query.GoalID, false); err != nil {
		return nil, err
	}

	metrics, err := s.repository.ListByGoalID(
		ctx,
		query.GoalID,
		ports.ListOptions{
			Limit:  query.Limit,
			Offset: query.Offset,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list goal metrics: %w", err)
	}

	return metrics, nil
}

// UpdateGoalMetric changes a metric definition using optimistic concurrency.
func (s *Service) UpdateGoalMetric(
	ctx context.Context,
	command UpdateGoalMetricCommand,
) (*domain.GoalMetric, error) {
	metric, err := s.loadForUpdate(
		ctx,
		command.MetricID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if err := s.validateGoal(ctx, metric.GoalID(), true); err != nil {
		return nil, err
	}

	previousRevision := metric.Revision()

	if err := metric.UpdateDetails(
		domain.UpdateParams{
			Name:             command.Name,
			TargetValue:      command.TargetValue,
			BaselineValue:    command.BaselineValue,
			Unit:             command.Unit,
			Direction:        command.Direction,
			MaintainMinValue: command.MaintainMinValue,
			MaintainMaxValue: command.MaintainMaxValue,
		},
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("update goal metric details: %w", err)
	}

	if metric.Revision() == previousRevision {
		return metric, nil
	}

	if err := s.repository.Save(ctx, metric, previousRevision); err != nil {
		return nil, fmt.Errorf("persist goal metric update: %w", err)
	}

	return metric, nil
}

// RecordGoalMetricMeasurement updates the latest measurement using optimistic concurrency.
func (s *Service) RecordGoalMetricMeasurement(
	ctx context.Context,
	command RecordGoalMetricMeasurementCommand,
) (*domain.GoalMetric, error) {
	metric, err := s.loadForUpdate(
		ctx,
		command.MetricID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	if err := s.validateGoal(ctx, metric.GoalID(), true); err != nil {
		return nil, err
	}

	previousRevision := metric.Revision()

	if err := metric.RecordMeasurement(
		command.Value,
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("record goal metric measurement: %w", err)
	}

	if metric.Revision() == previousRevision {
		return metric, nil
	}

	if err := s.repository.Save(ctx, metric, previousRevision); err != nil {
		return nil, fmt.Errorf("persist goal metric measurement: %w", err)
	}

	return metric, nil
}

func (s *Service) loadForUpdate(
	ctx context.Context,
	metricID id.UUID,
	expectedRevision int64,
) (*domain.GoalMetric, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if metricID.IsZero() {
		return nil, domain.ErrInvalidGoalMetricID
	}

	if expectedRevision < 1 {
		return nil, ErrInvalidExpectedGoalMetricRevision
	}

	metric, err := s.repository.FindByID(ctx, metricID)
	if err != nil {
		return nil, fmt.Errorf("retrieve goal metric for update: %w", err)
	}

	if metric.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrGoalMetricRevisionConflict,
			expectedRevision,
			metric.Revision(),
		)
	}

	return metric, nil
}

func (s *Service) validateGoal(
	ctx context.Context,
	goalID id.UUID,
	requireActive bool,
) error {
	if goalID.IsZero() {
		return domain.ErrInvalidGoalMetricGoalID
	}

	goal, err := s.goals.FindGoal(ctx, goalID)
	if errors.Is(err, ports.ErrGoalNotFound) {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalMetricGoalNotFound,
			goalID.String(),
		)
	}

	if err != nil {
		return fmt.Errorf("validate parent goal: %w", err)
	}

	if goal.ID.IsZero() || goal.ID != goalID {
		return ErrInvalidGoalServiceResult
	}

	if requireActive && goal.Archived {
		return fmt.Errorf(
			"%w: %s",
			ErrGoalMetricGoalArchived,
			goalID.String(),
		)
	}

	return nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("application context cannot be nil")
	}

	return ctx.Err()
}
