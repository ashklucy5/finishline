package ports

import (
	"context"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrAvailabilityRuleNotFound = errors.New(
		"availability rule not found",
	)
	ErrAvailabilityRuleRevisionConflict = errors.New(
		"availability rule revision conflict",
	)
)

type ListOptions struct {
	Weekday         *time.Weekday
	IncludeArchived bool
	Limit           int
	Offset          int
}

// Repository defines persistence owned by the Availability feature.
type Repository interface {
	Create(context.Context, *domain.AvailabilityRule) error

	FindByID(
		context.Context,
		id.UUID,
	) (*domain.AvailabilityRule, error)

	List(
		context.Context,
		ListOptions,
	) ([]*domain.AvailabilityRule, error)

	Save(
		context.Context,
		*domain.AvailabilityRule,
		int64,
	) error
}
