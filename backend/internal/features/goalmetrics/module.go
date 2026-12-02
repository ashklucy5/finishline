package goalmetrics

import (
	"context"

	goalmetricsapplication "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/application"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Public domain contract.
type GoalMetric = domain.GoalMetric
type Direction = domain.Direction
type Progress = domain.Progress
type MaintainState = domain.MaintainState

const (
	DirectionIncrease = domain.DirectionIncrease
	DirectionDecrease = domain.DirectionDecrease
	DirectionMaintain = domain.DirectionMaintain

	MaintainStateWithinRange        = domain.MaintainStateWithinRange
	MaintainStateBelowRange         = domain.MaintainStateBelowRange
	MaintainStateAboveRange         = domain.MaintainStateAboveRange
	MaintainStateNeedsConfiguration = domain.MaintainStateNeedsConfiguration
)

// Public application commands and queries.
type CreateGoalMetricCommand = goalmetricsapplication.CreateGoalMetricCommand
type UpdateGoalMetricCommand = goalmetricsapplication.UpdateGoalMetricCommand
type RecordGoalMetricMeasurementCommand = goalmetricsapplication.RecordGoalMetricMeasurementCommand
type ListGoalMetricsQuery = goalmetricsapplication.ListGoalMetricsQuery

// Service defines the public application contract of Goal Metrics.
type Service interface {
	CreateGoalMetric(
		ctx context.Context,
		command CreateGoalMetricCommand,
	) (*GoalMetric, error)

	GetGoalMetric(
		ctx context.Context,
		metricID id.UUID,
	) (*GoalMetric, error)

	ListGoalMetrics(
		ctx context.Context,
		query ListGoalMetricsQuery,
	) ([]*GoalMetric, error)

	UpdateGoalMetric(
		ctx context.Context,
		command UpdateGoalMetricCommand,
	) (*GoalMetric, error)

	RecordGoalMetricMeasurement(
		ctx context.Context,
		command RecordGoalMetricMeasurementCommand,
	) (*GoalMetric, error)
}

type Module struct {
	service Service
}

var _ Service = (*goalmetricsapplication.Service)(nil)

// NewModule constructs Goal Metrics using injected ports.
func NewModule(
	repository ports.Repository,
	goals ports.GoalReader,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := goalmetricsapplication.NewService(
		repository,
		goals,
		clock,
	)
	if err != nil {
		return nil, err
	}

	return &Module{
		service: service,
	}, nil
}

// Service exposes the public application contract.
func (m *Module) Service() Service {
	if m == nil {
		return nil
	}

	return m.service
}
