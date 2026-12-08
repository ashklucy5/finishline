package app

import taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"

// TaskDependencyManagement exposes the extended dependency mutation service.
func (a *Application) TaskDependencyManagement() taskmodule.DependencyManagementService {
	if a == nil || a.taskRelationships == nil {
		return nil
	}

	service, ok := a.taskRelationships.(taskmodule.DependencyManagementService)
	if !ok {
		return nil
	}

	return service
}
