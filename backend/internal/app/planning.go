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
)

// NewWithPlanningAndGoalProjects constructs the application with
// Projects, Goal-Project associations, Goal Metrics, and Planning.
func NewWithPlanningAndGoalProjects(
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
) (*Application, error) {
	if planningService == nil {
		return nil, errors.New(
			"planning service is required",
		)
	}

	application, err := NewWithGoalProjects(
		cfg,
		logger,
		database,
		projectService,
		captureService,
		lifeAreasService,
		goalsService,
		goalMetricsService,
		goalProjectService,
	)
	if err != nil {
		return nil, err
	}

	application.planningService = planningService

	return application, nil
}
