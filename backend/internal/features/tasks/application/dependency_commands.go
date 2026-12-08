package application

import (
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type UpdateTaskDependencyCommand struct {
	PredecessorTaskID id.UUID
	SuccessorTaskID   id.UUID
	Type              *domain.DependencyType
	LagMinutes        *int
}
