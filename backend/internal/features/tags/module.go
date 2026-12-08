package tags

import (
	"context"

	tagapplication "github.com/ashklucy5/finishline/backend/internal/features/tags/application"
	"github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/tags/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Tag = domain.Tag
type TaskTagLink = domain.TaskTagLink

type CreateTagCommand = tagapplication.CreateTagCommand
type LinkTaskTagCommand = tagapplication.LinkTaskTagCommand
type UnlinkTaskTagCommand = tagapplication.UnlinkTaskTagCommand

type Service interface {
	CreateTag(context.Context, CreateTagCommand) (*Tag, error)
	GetTag(context.Context, id.UUID) (*Tag, error)
	ListTags(context.Context) ([]*Tag, error)

	LinkTaskTag(context.Context, LinkTaskTagCommand) (*TaskTagLink, error)
	UnlinkTaskTag(context.Context, UnlinkTaskTagCommand) error

	ListTaskTags(context.Context, id.UUID) ([]*Tag, error)
	ListTasksByTag(context.Context, id.UUID) ([]id.UUID, error)
}

type Module struct {
	service Service
}

var _ Service = (*tagapplication.Service)(nil)

func NewModule(
	tagRepository ports.TagRepository,
	taskTagRepository ports.TaskTagRepository,
	taskReader ports.TaskReader,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := tagapplication.NewService(
		tagRepository,
		taskTagRepository,
		taskReader,
		clock,
	)
	if err != nil {
		return nil, err
	}

	return &Module{
		service: service,
	}, nil
}

func (m *Module) Service() Service {
	if m == nil {
		return nil
	}
	return m.service
}
