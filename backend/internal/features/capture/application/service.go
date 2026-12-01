package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/capture/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPageSize = 50
	maximumPageSize = 200
)

type Service struct {
	repository ports.Repository
	clock      sharedclock.Clock
}

func NewService(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New(
			"capture repository is required",
		)
	}

	if clock == nil {
		return nil, errors.New(
			"application clock is required",
		)
	}

	return &Service{
		repository: repository,
		clock:      clock,
	}, nil
}

// CreateCaptureItem preserves the submitted text and records its source.
func (s *Service) CreateCaptureItem(
	ctx context.Context,
	command CreateCaptureItemCommand,
) (*domain.CaptureItem, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	now := s.clock.Now()

	captureID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf(
			"generate capture item identifier: %w",
			err,
		)
	}

	item, err := domain.NewCaptureItem(
		captureID,
		domain.CreateParams{
			RawText: command.RawText,
			Source:  command.Source,
		},
		now,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create capture item: %w",
			err,
		)
	}

	if err := s.repository.Create(ctx, item); err != nil {
		return nil, fmt.Errorf(
			"persist capture item: %w",
			err,
		)
	}

	return item, nil
}

// GetCaptureItem retrieves a capture item by identifier.
func (s *Service) GetCaptureItem(
	ctx context.Context,
	captureID id.UUID,
) (*domain.CaptureItem, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if captureID.IsZero() {
		return nil, domain.ErrInvalidCaptureItemID
	}

	item, err := s.repository.FindByID(ctx, captureID)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve capture item: %w",
			err,
		)
	}

	return item, nil
}

// ListCaptureItems returns a filtered, paginated inbox view.
func (s *Service) ListCaptureItems(
	ctx context.Context,
	query ListCaptureItemsQuery,
) ([]*domain.CaptureItem, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if query.Limit == 0 {
		query.Limit = defaultPageSize
	}

	if query.Limit < 1 || query.Limit > maximumPageSize {
		return nil, errors.New(
			"capture page size must be between 1 and 200",
		)
	}

	if query.Offset < 0 {
		return nil, errors.New(
			"capture offset cannot be negative",
		)
	}

	if query.Status != nil && !query.Status.IsValid() {
		return nil, domain.ErrInvalidCaptureStatus
	}

	if query.Source != nil && !query.Source.IsValid() {
		return nil, domain.ErrInvalidCaptureSource
	}

	items, err := s.repository.List(
		ctx,
		ports.ListOptions{
			Status:          query.Status,
			Source:          query.Source,
			IncludeArchived: query.IncludeArchived,
			Limit:           query.Limit,
			Offset:          query.Offset,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list capture items: %w",
			err,
		)
	}

	return items, nil
}

// ProcessCaptureItem marks an inbox item as processed.
func (s *Service) ProcessCaptureItem(
	ctx context.Context,
	query CaptureItemIDQuery,
) (*domain.CaptureItem, error) {
	return s.changeStatus(ctx, query.CaptureItemID, domain.StatusProcessed)
}

// ArchiveCaptureItem archives an inbox item without deleting its history.
func (s *Service) ArchiveCaptureItem(
	ctx context.Context,
	query CaptureItemIDQuery,
) (*domain.CaptureItem, error) {
	return s.changeStatus(ctx, query.CaptureItemID, domain.StatusArchived)
}

func (s *Service) changeStatus(
	ctx context.Context,
	captureID id.UUID,
	next domain.Status,
) (*domain.CaptureItem, error) {
	item, err := s.GetCaptureItem(ctx, captureID)
	if err != nil {
		return nil, err
	}

	previousUpdatedAt := item.UpdatedAt()

	if err := item.ChangeStatus(next, s.clock.Now()); err != nil {
		return nil, fmt.Errorf(
			"change capture item status: %w",
			err,
		)
	}

	if item.UpdatedAt().Equal(previousUpdatedAt) {
		return item, nil
	}

	if err := s.repository.Save(
		ctx,
		item,
		previousUpdatedAt,
	); err != nil {
		return nil, fmt.Errorf(
			"persist capture item status: %w",
			err,
		)
	}

	return item, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New(
			"application context cannot be nil",
		)
	}

	return ctx.Err()
}
