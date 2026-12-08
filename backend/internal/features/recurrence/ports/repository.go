package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/recurrence/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository interface {
	Create(context.Context, *domain.RecurrenceSeries) error

	FindByID(context.Context, id.UUID) (*domain.RecurrenceSeries, error)

	List(context.Context) ([]*domain.RecurrenceSeries, error)

	Save(
		context.Context,
		*domain.RecurrenceSeries,
		int64,
	) error

	RecordOccurrence(
		context.Context,
		*domain.RecurrenceSeries,
		*domain.Occurrence,
		int64,
	) (*domain.Occurrence, bool, error)

	GenerateOccurrence(
		context.Context,
		*domain.RecurrenceSeries,
		*domain.Occurrence,
		OccurrenceTask,
		TaskTransactionalWriter,
		int64,
	) (*domain.Occurrence, bool, error)

	FindOccurrence(
		context.Context,
		id.UUID,
		string,
	) (*domain.Occurrence, error)

	ListOccurrences(
		context.Context,
		id.UUID,
	) ([]*domain.Occurrence, error)
}
