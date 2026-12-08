package application

import (
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type ListTasksQuery struct {
	ProjectID       *id.UUID
	LifeAreaID      *id.UUID
	ParentTaskID    *id.UUID
	Status          *domain.TaskStatus
	Type            *domain.TaskType
	IncludeArchived bool
	Limit           int
	Offset          int
}
