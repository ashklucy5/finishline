package app

import (
	"errors"
	"io"
	"log/slog"

	"github.com/ashklucy5/finishline/backend/internal/config"
	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
)

// NewWithTaskEngine constructs the application with the existing modules
// and the complete Task Engine application services.
func NewWithTaskEngine(
	cfg config.Config,
	logger *slog.Logger,
	database io.Closer,
	projectService projectmodule.Service,
	captureService capturemodule.Service,
	lifeAreasService lifeareasmodule.Service,
	goalsService goalsmodule.Service,
	goalMetricsService goalmetricsmodule.Service,
	goalProjectService projectmodule.GoalProjectService,
	planningService projectmodule.PlanningService,
	taskService taskmodule.Service,
	taskRelationships taskmodule.RelationshipService,
	taskDefinition taskmodule.DefinitionOfDoneService,
	taskCompletion taskmodule.CompletionService,
) (*Application, error) {
	if taskService == nil {
		return nil, errors.New("task service is required")
	}
	if taskRelationships == nil {
		return nil, errors.New("task relationship service is required")
	}
	if taskDefinition == nil {
		return nil, errors.New("task Definition of Done service is required")
	}
	if taskCompletion == nil {
		return nil, errors.New("task completion service is required")
	}

	application, err := NewWithPlanningAndGoalProjects(
		cfg,
		logger,
		database,
		projectService,
		captureService,
		lifeAreasService,
		goalsService,
		goalMetricsService,
		goalProjectService,
		planningService,
	)
	if err != nil {
		return nil, err
	}

	application.taskService = taskService
	application.taskRelationships = taskRelationships
	application.taskDefinition = taskDefinition
	application.taskCompletion = taskCompletion

	return application, nil
}
