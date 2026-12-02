package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrGoalMetricNotFound = errors.New(
		"goal metric not found",
	)

	ErrGoalMetricRevisionConflict = errors.New(
		"goal metric revision conflict",
	)
)

// ListOptions contains pagination options for a goal's metrics.
type ListOptions struct {
	Limit  int
	Offset int
}

// Repository defines persistence operations owned by Goal Metrics.
type Repository interface {
	Create(
		ctx context.Context,
		metric *domain.GoalMetric,
	) error

	FindByID(
		ctx context.Context,
		metricID id.UUID,
	) (*domain.GoalMetric, error)

	ListByGoalID(
		ctx context.Context,
		goalID id.UUID,
		options ListOptions,
	) ([]*domain.GoalMetric, error)

	// Save persists a changed metric only when the stored revision matches
	// expectedRevision.
	Save(
		ctx context.Context,
		metric *domain.GoalMetric,
		expectedRevision int64,
	) error
}
