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

// NewWithGoalProjects constructs the fully integrated application
// with both Goal Metrics and Goal-Project association services.
func NewWithGoalProjects(
	cfg config.Config,
	logger *slog.Logger,
	database io.Closer,
	projectService projectmodule.Service,
	captureService capturemodule.Service,
	lifeAreasService lifeareasmodule.Service,
	goalsService goalsmodule.Service,
	goalMetricsService goalmetricsmodule.Service,
	goalProjectService projectmodule.GoalProjectService,
) (*Application, error) {
	if goalProjectService == nil {
		return nil, errors.New(
			"goal-project association service is required",
		)
	}

	application, err := NewWithGoalMetrics(
		cfg,
		logger,
		database,
		projectService,
		captureService,
		lifeAreasService,
		goalsService,
		goalMetricsService,
	)
	if err != nil {
		return nil, err
	}

	application.goalProjectService = goalProjectService

	return application, nil
}
