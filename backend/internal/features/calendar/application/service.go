package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/calendar/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultCalendarBlockPageSize = 50
	maximumCalendarBlockPageSize = 200
)

var (
	ErrCalendarBlockPageSize = errors.New(
		"calendar block page size must be between 1 and 200",
	)

	ErrCalendarBlockOffset = errors.New(
		"calendar block offset cannot be negative",
	)

	ErrExpectedCalendarBlockRevision = errors.New(
		"expected calendar block revision must be positive",
	)

	ErrInvalidCalendarBlockQueryWindow = errors.New(
		"calendar block query requires a valid start and end window",
	)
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
		return nil, errors.New("calendar block repository is required")
	}
	if clock == nil {
		return nil, errors.New("calendar block clock is required")
	}

	return &Service{
		repository: repository,
		clock:      clock,
	}, nil
}

func (s *Service) CreateCalendarBlock(
	ctx context.Context,
	command CreateCalendarBlockCommand,
) (*domain.CalendarBlock, error) {
	if err := validateCalendarContext(ctx); err != nil {
		return nil, err
	}

	now := s.clock.Now()
	if now.IsZero() {
		return nil, domain.ErrInvalidCalendarBlockTimestamp
	}

	blockID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf("generate calendar block ID: %w", err)
	}

	block, err := domain.NewCalendarBlock(
		blockID,
		command.Params(),
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("create calendar block: %w", err)
	}

	if err := s.repository.Create(ctx, block); err != nil {
		return nil, fmt.Errorf("persist calendar block: %w", err)
	}

	return block, nil
}

func (s *Service) GetCalendarBlock(
	ctx context.Context,
	blockID id.UUID,
) (*domain.CalendarBlock, error) {
	if err := validateCalendarContext(ctx); err != nil {
		return nil, err
	}
	if blockID.IsZero() {
		return nil, domain.ErrInvalidCalendarBlockID
	}

	block, err := s.repository.FindByID(ctx, blockID)
	if err != nil {
		return nil, fmt.Errorf("retrieve calendar block: %w", err)
	}

	return block, nil
}

func (s *Service) ListCalendarBlocks(
	ctx context.Context,
	query ListCalendarBlocksQuery,
) ([]*domain.CalendarBlock, error) {
	if err := validateCalendarContext(ctx); err != nil {
		return nil, err
	}

	if query.Limit == 0 {
		query.Limit = defaultCalendarBlockPageSize
	}
	if query.Limit < 1 || query.Limit > maximumCalendarBlockPageSize {
		return nil, ErrCalendarBlockPageSize
	}
	if query.Offset < 0 {
		return nil, ErrCalendarBlockOffset
	}

	if (query.WindowStart == nil) != (query.WindowEnd == nil) {
		return nil, ErrInvalidCalendarBlockQueryWindow
	}

	if query.WindowStart != nil {
		if query.WindowStart.IsZero() ||
			query.WindowEnd.IsZero() ||
			!query.WindowEnd.After(*query.WindowStart) {
			return nil, ErrInvalidCalendarBlockQueryWindow
		}
	}

	if query.BlockType != nil && !query.BlockType.IsValid() {
		return nil, domain.ErrInvalidCalendarBlockType
	}

	blocks, err := s.repository.List(ctx, ports.ListOptions{
		WindowStart:     query.WindowStart,
		WindowEnd:       query.WindowEnd,
		BlockType:       query.BlockType,
		IncludeArchived: query.IncludeArchived,
		Limit:           query.Limit,
		Offset:          query.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list calendar blocks: %w", err)
	}

	return blocks, nil
}

func (s *Service) UpdateCalendarBlock(
	ctx context.Context,
	command UpdateCalendarBlockCommand,
) (*domain.CalendarBlock, error) {
	block, err := s.loadForUpdate(
		ctx,
		command.BlockID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := block.Revision()

	if err := block.UpdateDetails(
		command.Params(),
		s.clock.Now(),
	); err != nil {
		return nil, fmt.Errorf("update calendar block: %w", err)
	}

	if block.Revision() == previousRevision {
		return block, nil
	}

	if err := s.repository.Save(
		ctx,
		block,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist calendar block update: %w", err)
	}

	return block, nil
}

func (s *Service) ArchiveCalendarBlock(
	ctx context.Context,
	command ArchiveCalendarBlockCommand,
) (*domain.CalendarBlock, error) {
	block, err := s.loadForUpdate(
		ctx,
		command.BlockID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := block.Revision()

	if err := block.Archive(s.clock.Now()); err != nil {
		return nil, fmt.Errorf("archive calendar block: %w", err)
	}

	if block.Revision() == previousRevision {
		return block, nil
	}

	if err := s.repository.Save(
		ctx,
		block,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist archived calendar block: %w", err)
	}

	return block, nil
}

func (s *Service) RestoreCalendarBlock(
	ctx context.Context,
	command RestoreCalendarBlockCommand,
) (*domain.CalendarBlock, error) {
	block, err := s.loadForUpdate(
		ctx,
		command.BlockID,
		command.ExpectedRevision,
	)
	if err != nil {
		return nil, err
	}

	previousRevision := block.Revision()

	if err := block.Restore(s.clock.Now()); err != nil {
		return nil, fmt.Errorf("restore calendar block: %w", err)
	}

	if block.Revision() == previousRevision {
		return block, nil
	}

	if err := s.repository.Save(
		ctx,
		block,
		previousRevision,
	); err != nil {
		return nil, fmt.Errorf("persist restored calendar block: %w", err)
	}

	return block, nil
}

func (s *Service) loadForUpdate(
	ctx context.Context,
	blockID id.UUID,
	expectedRevision int64,
) (*domain.CalendarBlock, error) {
	if err := validateCalendarContext(ctx); err != nil {
		return nil, err
	}
	if blockID.IsZero() {
		return nil, domain.ErrInvalidCalendarBlockID
	}
	if expectedRevision < 1 {
		return nil, ErrExpectedCalendarBlockRevision
	}

	block, err := s.repository.FindByID(ctx, blockID)
	if err != nil {
		return nil, fmt.Errorf("retrieve calendar block for update: %w", err)
	}

	if block.Revision() != expectedRevision {
		return nil, fmt.Errorf(
			"%w: expected %d, actual %d",
			ports.ErrCalendarBlockRevisionConflict,
			expectedRevision,
			block.Revision(),
		)
	}

	return block, nil
}

func validateCalendarContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("calendar context cannot be nil")
	}
	return ctx.Err()
}

// Ensure time remains part of the application service contract.
var _ = time.Time{}
