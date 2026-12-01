package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPageSize = 50
	maximumPageSize = 200
)

// Service contains the Life Areas application use cases.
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
			"life area repository is required",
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

// CreateLifeArea creates and persists a new life area.
func (s *Service) CreateLifeArea(
	ctx context.Context,
	command CreateLifeAreaCommand,
) (*domain.LifeArea, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	now := s.clock.Now()

	if now.IsZero() {
		return nil, domain.ErrInvalidLifeAreaTimestamp
	}

	areaID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf(
			"generate life area identifier: %w",
			err,
		)
	}

	area, err := domain.NewLifeArea(
		areaID,
		domain.CreateParams{
			Name:        command.Name,
			Description: command.Description,
			Color:       command.Color,
			SortOrder:   command.SortOrder,
		},
		now,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create life area: %w",
			err,
		)
	}

	if err := s.repository.Create(ctx, area); err != nil {
		return nil, fmt.Errorf(
			"persist life area: %w",
			err,
		)
	}

	return area, nil
}

// GetLifeArea retrieves a life area by identifier.
func (s *Service) GetLifeArea(
	ctx context.Context,
	areaID id.UUID,
) (*domain.LifeArea, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if areaID.IsZero() {
		return nil, domain.ErrInvalidLifeAreaID
	}

	area, err := s.repository.FindByID(ctx, areaID)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve life area: %w",
			err,
		)
	}

	return area, nil
}

// ListLifeAreas returns life areas with optional archived records.
func (s *Service) ListLifeAreas(
	ctx context.Context,
	query ListLifeAreasQuery,
) ([]*domain.LifeArea, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if query.Limit == 0 {
		query.Limit = defaultPageSize
	}

	if query.Limit < 1 || query.Limit > maximumPageSize {
		return nil, errors.New(
			"life area page size must be between 1 and 200",
		)
	}

	if query.Offset < 0 {
		return nil, errors.New(
			"life area offset cannot be negative",
		)
	}

	areas, err := s.repository.List(
		ctx,
		ports.ListOptions{
			IncludeArchived: query.IncludeArchived,
			Limit:           query.Limit,
			Offset:          query.Offset,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list life areas: %w",
			err,
		)
	}

	return areas, nil
}

// UpdateLifeArea updates mutable life area details.
func (s *Service) UpdateLifeArea(
	ctx context.Context,
	command UpdateLifeAreaCommand,
) (*domain.LifeArea, error) {
	area, err := s.loadForUpdate(
		ctx,
		command.LifeAreaID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := area.Revision()

	err = area.UpdateDetails(
		domain.UpdateParams{
			Name:        command.Name,
			Description: command.Description,
			Color:       command.Color,
			SortOrder:   command.SortOrder,
		},
		s.clock.Now(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"update life area details: %w",
			err,
		)
	}

	if area.Revision() == previousRevision {
		return area, nil
	}

	if err := s.repository.Save(
		ctx,
		area,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist life area update: %w",
			err,
		)
	}

	return area, nil
}

// ArchiveLifeArea performs a soft archive.
func (s *Service) ArchiveLifeArea(
	ctx context.Context,
	command ArchiveLifeAreaCommand,
) (*domain.LifeArea, error) {
	area, err := s.loadForUpdate(
		ctx,
		command.LifeAreaID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := area.Revision()

	if err := area.Archive(s.clock.Now()); err != nil {
		return nil, fmt.Errorf(
			"archive life area: %w",
			err,
		)
	}

	if area.Revision() == previousRevision {
		return area, nil
	}

	if err := s.repository.Save(
		ctx,
		area,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist archived life area: %w",
			err,
		)
	}

	return area, nil
}

// RestoreLifeArea restores an archived life area.
func (s *Service) RestoreLifeArea(
	ctx context.Context,
	command RestoreLifeAreaCommand,
) (*domain.LifeArea, error) {
	area, err := s.loadForUpdate(
		ctx,
		command.LifeAreaID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := area.Revision()

	if err := area.Restore(s.clock.Now()); err != nil {
		return nil, fmt.Errorf(
			"restore life area: %w",
			err,
		)
	}

	if area.Revision() == previousRevision {
		return area, nil
	}

	if err := s.repository.Save(
		ctx,
		area,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf(
			"persist restored life area: %w",
			err,
		)
	}

	return area, nil
}

func (s *Service) loadForUpdate(
	ctx context.Context,
	areaID id.UUID,
	expectedRevision int64,
) (*domain.LifeArea, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if areaID.IsZero() {
		return nil, domain.ErrInvalidLifeAreaID
	}

	if expectedRevision < 1 {
		return nil, errors.New(
			"expected life area revision must be positive",
		)
	}

	area, err := s.repository.FindByID(ctx, areaID)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieve life area for update: %w",
			err,
		)
	}

	if area.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrLifeAreaRevisionConflict,
			expectedRevision,
			area.Revision(),
		)
	}

	return area, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New(
			"application context cannot be nil",
		)
	}

	return ctx.Err()
}
