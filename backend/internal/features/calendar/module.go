package calendar

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/calendar/application"
	"github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/calendar/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Block = domain.CalendarBlock
type BlockType = domain.CalendarBlockType
type BlockSource = domain.CalendarBlockSource

type CreateBlockCommand = application.CreateCalendarBlockCommand
type UpdateBlockCommand = application.UpdateCalendarBlockCommand
type BlockCommand = application.CalendarBlockCommand
type ArchiveBlockCommand = application.ArchiveCalendarBlockCommand
type RestoreBlockCommand = application.RestoreCalendarBlockCommand
type ListBlocksQuery = application.ListCalendarBlocksQuery

type Service interface {
	CreateCalendarBlock(
		context.Context,
		CreateBlockCommand,
	) (*Block, error)

	GetCalendarBlock(
		context.Context,
		id.UUID,
	) (*Block, error)

	ListCalendarBlocks(
		context.Context,
		ListBlocksQuery,
	) ([]*Block, error)

	UpdateCalendarBlock(
		context.Context,
		UpdateBlockCommand,
	) (*Block, error)

	ArchiveCalendarBlock(
		context.Context,
		ArchiveBlockCommand,
	) (*Block, error)

	RestoreCalendarBlock(
		context.Context,
		RestoreBlockCommand,
	) (*Block, error)
}

type Module struct {
	service Service
}

var _ Service = (*application.Service)(nil)

func NewModule(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := application.NewService(repository, clock)
	if err != nil {
		return nil, err
	}

	return &Module{service: service}, nil
}

func (m *Module) Service() Service {
	if m == nil {
		return nil
	}
	return m.service
}

var _ = time.Time{}
