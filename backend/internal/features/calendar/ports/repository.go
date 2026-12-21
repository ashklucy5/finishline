package ports

import (
	"context"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrCalendarBlockNotFound = errors.New(
		"calendar block not found",
	)

	ErrCalendarBlockRevisionConflict = errors.New(
		"calendar block revision conflict",
	)
)

// ListOptions supports deterministic listing and overlap queries.
//
// A window query returns blocks that overlap [WindowStart, WindowEnd).
// Both window boundaries must be supplied together.
type ListOptions struct {
	WindowStart     *time.Time
	WindowEnd       *time.Time
	BlockType       *domain.CalendarBlockType
	IncludeArchived bool
	Limit           int
	Offset          int
}

type Repository interface {
	Create(
		context.Context,
		*domain.CalendarBlock,
	) error

	FindByID(
		context.Context,
		id.UUID,
	) (*domain.CalendarBlock, error)

	List(
		context.Context,
		ListOptions,
	) ([]*domain.CalendarBlock, error)

	Save(
		context.Context,
		*domain.CalendarBlock,
		int64,
	) error
}
