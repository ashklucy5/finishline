package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrProjectNotFound = errors.New(
		"project not found",
	)

	ErrRevisionConflict = errors.New(
		"project revision conflict",
	)
)

type ListOptions struct {
	Status          *domain.Status
	Priority        *domain.Priority
	IncludeArchived bool
	Limit           int
	Offset          int
}

// Repository defines the persistence operations for projects.
type Repository interface {
	Create(
		ctx context.Context,
		project *domain.Project,
	) error

	FindByID(
		ctx context.Context,
		projectID id.UUID,
	) (*domain.Project, error)

	List(
		ctx context.Context,
		options ListOptions,
	) ([]*domain.Project, error)

	// Save persists a modified project only when its
	// current database revision equals expectedRevision.
	Save(
		ctx context.Context,
		project *domain.Project,
		expectedRevision int64,
	) error
}
