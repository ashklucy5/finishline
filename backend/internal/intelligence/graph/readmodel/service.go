package readmodel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxGraphRevisionRetries = 3

type Service struct {
	repository Repository
	cache      *Cache
	layouts    LayoutRepository
}

func NewService(
	repository Repository,
	cache *Cache,
	layouts LayoutRepository,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("graph read-model repository is required")
	}

	if cache == nil {
		var err error

		cache, err = NewCache(DefaultCacheSize)
		if err != nil {
			return nil, err
		}
	}

	return &Service{
		repository: repository,
		cache:      cache,
		layouts:    layouts,
	}, nil
}

// GetProjectGraph returns a revision-consistent Project graph.
// Cache entries are isolated by Project ID and graph revision.
func (service *Service) GetProjectGraph(
	ctx context.Context,
	projectID id.UUID,
) (*Snapshot, error) {
	if ctx == nil {
		return nil, errors.New("graph context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if service == nil ||
		service.repository == nil ||
		service.cache == nil {
		return nil, ErrInvalidReadModel
	}

	if projectID.IsZero() {
		return nil, ErrProjectNotFound
	}

	for attempt := 0; attempt < maxGraphRevisionRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		revision, err := service.repository.GraphRevision(
			ctx,
			projectID,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"read Project graph revision: %w",
				err,
			)
		}

		if snapshot, found := service.cache.Get(
			projectID,
			revision,
		); found {
			return snapshot, nil
		}

		snapshot, err := service.repository.LoadProjectGraph(
			ctx,
			projectID,
			revision,
		)

		if errors.Is(err, ErrGraphRevisionChanged) {
			continue
		}

		if err != nil {
			return nil, fmt.Errorf(
				"load Project graph read model: %w",
				err,
			)
		}

		if snapshot == nil ||
			snapshot.ProjectID != projectID ||
			snapshot.GraphRevision != revision ||
			snapshot.ReadModelVersion != ReadModelVersion ||
			snapshot.Graph == nil {
			return nil, ErrInvalidReadModel
		}

		if err := service.cache.Put(snapshot); err != nil {
			return nil, err
		}

		return snapshot.Clone(), nil
	}

	return nil, ErrGraphRevisionChanged
}

func (service *Service) InvalidateProject(projectID id.UUID) {
	if service == nil || service.cache == nil {
		return
	}

	service.cache.InvalidateProject(projectID)
}

func (service *Service) CacheStats() CacheStats {
	if service == nil || service.cache == nil {
		return CacheStats{}
	}

	return service.cache.Stats()
}

func (service *Service) GetLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
) ([]LayoutPosition, error) {
	if ctx == nil {
		return nil, errors.New("layout context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if service == nil || service.layouts == nil {
		return nil, ErrLayoutRepositoryUnavailable
	}

	if projectID.IsZero() {
		return nil, ErrProjectNotFound
	}

	if !validViewID(viewID) {
		return nil, ErrInvalidViewID
	}

	return service.layouts.ListLayout(
		ctx,
		projectID,
		viewID,
	)
}

func (service *Service) SaveLayout(
	ctx context.Context,
	projectID id.UUID,
	viewID string,
	updates []LayoutUpdate,
	occurredAt time.Time,
) ([]LayoutPosition, error) {
	if ctx == nil {
		return nil, errors.New("layout context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if service == nil || service.layouts == nil {
		return nil, ErrLayoutRepositoryUnavailable
	}

	if projectID.IsZero() {
		return nil, ErrProjectNotFound
	}

	if occurredAt.IsZero() {
		return nil, ErrInvalidLayout
	}

	if err := ValidateLayoutUpdates(viewID, updates); err != nil {
		return nil, err
	}

	return service.layouts.SaveLayout(
		ctx,
		projectID,
		viewID,
		updates,
		occurredAt.UTC(),
	)
}
