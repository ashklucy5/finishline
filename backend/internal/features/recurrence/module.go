package recurrence

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/application"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Series = domain.RecurrenceSeries
type Occurrence = domain.Occurrence

type CreateSeriesCommand = application.CreateSeriesCommand
type SeriesCommand = application.SeriesCommand
type RecordOccurrenceCommand = application.RecordOccurrenceCommand
type GenerateOccurrenceCommand = application.GenerateOccurrenceCommand

type Service interface {
	CreateSeries(context.Context, CreateSeriesCommand) (*Series, error)
	GetSeries(context.Context, id.UUID) (*Series, error)
	ListSeries(context.Context) ([]*Series, error)

	PauseSeries(context.Context, SeriesCommand) (*Series, error)
	ResumeSeries(context.Context, SeriesCommand) (*Series, error)
	StopSeries(context.Context, SeriesCommand) (*Series, error)

	GenerateOccurrence(
		context.Context,
		GenerateOccurrenceCommand,
	) (*Occurrence, bool, error)

	RecordOccurrence(
		context.Context,
		RecordOccurrenceCommand,
	) (*Occurrence, bool, error)

	FindOccurrence(context.Context, id.UUID, string) (*Occurrence, error)
	ListOccurrences(context.Context, id.UUID) ([]*Occurrence, error)
}

type Module struct {
	service Service
}

var _ Service = (*application.Service)(nil)

func NewModule(
	repository ports.Repository,
	taskReader ports.TaskReader,
	taskWriter ports.TaskTransactionalWriter,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := application.NewService(
		repository,
		taskReader,
		taskWriter,
		clock,
	)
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
