package application

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateCalendarBlockCommand struct {
	Title       string
	Description string
	BlockType   domain.CalendarBlockType
	Source      domain.CalendarBlockSource
	StartAt     time.Time
	EndAt       time.Time
	TimeZone    string
}

type UpdateCalendarBlockCommand struct {
	BlockID          id.UUID
	ExpectedRevision int64

	Title       string
	Description string
	BlockType   domain.CalendarBlockType
	Source      domain.CalendarBlockSource
	StartAt     time.Time
	EndAt       time.Time
	TimeZone    string
}

type CalendarBlockCommand struct {
	BlockID          id.UUID
	ExpectedRevision int64
}

type ArchiveCalendarBlockCommand = CalendarBlockCommand
type RestoreCalendarBlockCommand = CalendarBlockCommand

type ListCalendarBlocksQuery struct {
	WindowStart     *time.Time
	WindowEnd       *time.Time
	BlockType       *domain.CalendarBlockType
	IncludeArchived bool
	Limit           int
	Offset          int
}

func (c CreateCalendarBlockCommand) Params() domain.CreateParams {
	return domain.CreateParams{
		Title:       c.Title,
		Description: c.Description,
		BlockType:   c.BlockType,
		Source:      c.Source,
		StartAt:     c.StartAt,
		EndAt:       c.EndAt,
		TimeZone:    c.TimeZone,
	}
}

func (c UpdateCalendarBlockCommand) Params() domain.UpdateParams {
	return domain.UpdateParams{
		Title:       c.Title,
		Description: c.Description,
		BlockType:   c.BlockType,
		Source:      c.Source,
		StartAt:     c.StartAt,
		EndAt:       c.EndAt,
		TimeZone:    c.TimeZone,
	}
}
