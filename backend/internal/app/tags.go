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
	tagsmodule "github.com/ashklucy5/finishline/backend/internal/features/tags"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
)

// NewWithTaskEngineAndTags constructs the application with the
// previously accepted modules and the Classification service.
func NewWithTaskEngineAndTags(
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
	tagsService tagsmodule.Service,
) (*Application, error) {
	if tagsService == nil {
		return nil, errors.New("tags service is required")
	}

	application, err := NewWithTaskEngine(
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
		taskService,
		taskRelationships,
		taskDefinition,
		taskCompletion,
	)
	if err != nil {
		return nil, err
	}

	application.tagsService = tagsService

	return application, nil
}
