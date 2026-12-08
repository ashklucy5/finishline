package tasks

import (
	"context"

	taskapplication "github.com/ashklucy5/finishline/backend/internal/features/tasks/application"
)

type UpdateTaskDependencyCommand = taskapplication.UpdateTaskDependencyCommand

// DependencyManagementService exposes dependency mutation capabilities
// that are additive to the original RelationshipService contract.
type DependencyManagementService interface {
	UpdateTaskDependency(
		context.Context,
		UpdateTaskDependencyCommand,
	) (*TaskDependency, error)
}

// DependencyManagement returns the extended dependency service.
func (m *Module) DependencyManagement() DependencyManagementService {
	if m == nil {
		return nil
	}

	service, ok := m.relationships.(DependencyManagementService)
	if !ok {
		return nil
	}

	return service
}
