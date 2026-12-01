package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrLifeAreaNotFound = errors.New(
		"life area not found",
	)

	ErrLifeAreaRevisionConflict = errors.New(
		"life area revision conflict",
	)
)

type ListOptions struct {
	IncludeArchived bool
	Limit           int
	Offset          int
}

// Repository defines persistence operations for life areas.
type Repository interface {
	Create(
		ctx context.Context,
		area *domain.LifeArea,
	) error

	FindByID(
		ctx context.Context,
		areaID id.UUID,
	) (*domain.LifeArea, error)

	List(
		ctx context.Context,
		options ListOptions,
	) ([]*domain.LifeArea, error)

	// Save persists changes only when the stored revision
	// matches expectedRevision.
	Save(
		ctx context.Context,
		area *domain.LifeArea,
		expectedRevision int64,
	) error
}
