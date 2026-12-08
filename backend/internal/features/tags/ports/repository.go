package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/tags/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TagRepository interface {
	Create(
		ctx context.Context,
		tag *domain.Tag,
	) error

	FindByID(
		ctx context.Context,
		tagID id.UUID,
	) (*domain.Tag, error)

	List(
		ctx context.Context,
	) ([]*domain.Tag, error)
}

type TaskTagRepository interface {
	Create(
		ctx context.Context,
		link *domain.TaskTagLink,
	) error

	Delete(
		ctx context.Context,
		taskID id.UUID,
		tagID id.UUID,
	) error

	ListTagsByTaskID(
		ctx context.Context,
		taskID id.UUID,
	) ([]*domain.Tag, error)

	ListTaskIDsByTagID(
		ctx context.Context,
		tagID id.UUID,
	) ([]id.UUID, error)
}
