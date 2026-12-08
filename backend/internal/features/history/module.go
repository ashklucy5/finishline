package history

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/history/application"
	"github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/history/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Event = domain.Event
type AggregateType = domain.AggregateType

const (
	AggregateProject = domain.AggregateProject
	AggregateTask    = domain.AggregateTask
)

type Service interface {
	ListTaskHistory(
		context.Context,
		id.UUID,
		int,
		int,
	) ([]*Event, error)

	ListProjectHistory(
		context.Context,
		id.UUID,
		int,
		int,
	) ([]*Event, error)
}

type Module struct {
	service Service
}

var _ Service = (*application.Service)(nil)

func NewModule(
	repository ports.Repository,
	projects ports.ProjectReader,
	tasks ports.TaskReader,
) (*Module, error) {
	service, err := application.NewService(
		repository,
		projects,
		tasks,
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
