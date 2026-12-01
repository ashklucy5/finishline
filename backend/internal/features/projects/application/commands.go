package application

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateProjectCommand struct {
	Title       string
	Description string
	Priority    domain.Priority
	StartDate   *time.Time
	TargetDate  *time.Time
	Timezone    string
}

type UpdateProjectCommand struct {
	ProjectID        id.UUID
	ExpectedRevision int64

	Title       string
	Description string
	Priority    domain.Priority
	StartDate   *time.Time
	TargetDate  *time.Time
	Timezone    string
}

type ChangeProjectStatusCommand struct {
	ProjectID        id.UUID
	ExpectedRevision int64
	Status           domain.Status
}

type ArchiveProjectCommand struct {
	ProjectID        id.UUID
	ExpectedRevision int64
}

type RestoreProjectCommand struct {
	ProjectID        id.UUID
	ExpectedRevision int64
}

type ListProjectsQuery struct {
	Status          *domain.Status
	Priority        *domain.Priority
	IncludeArchived bool
	Limit           int
	Offset          int
}
