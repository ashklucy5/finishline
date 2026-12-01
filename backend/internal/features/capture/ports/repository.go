package ports

import (
	"context"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrCaptureItemNotFound = errors.New(
		"capture item not found",
	)

	ErrCaptureItemConflict = errors.New(
		"capture item changed concurrently",
	)
)

type ListOptions struct {
	Status          *domain.Status
	Source          *domain.Source
	IncludeArchived bool
	Limit           int
	Offset          int
}

// Repository defines persistence operations for the capture inbox.
type Repository interface {
	Create(
		ctx context.Context,
		item *domain.CaptureItem,
	) error

	FindByID(
		ctx context.Context,
		captureID id.UUID,
	) (*domain.CaptureItem, error)

	List(
		ctx context.Context,
		options ListOptions,
	) ([]*domain.CaptureItem, error)

	// Save uses the previous updated_at value as a compare-and-swap guard.
	Save(
		ctx context.Context,
		item *domain.CaptureItem,
		expectedUpdatedAt time.Time,
	) error
}
