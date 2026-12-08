package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrHistoryNotFound = errors.New("history event not found")

type Repository interface {
	ListTaskEvents(
		context.Context,
		id.UUID,
		int,
		int,
	) ([]*domain.Event, error)

	ListProjectEvents(
		context.Context,
		id.UUID,
		int,
		int,
	) ([]*domain.Event, error)
}

type ProjectReader interface {
	ValidateProject(context.Context, id.UUID) error
}

type TaskReader interface {
	ValidateTask(context.Context, id.UUID) error
}
