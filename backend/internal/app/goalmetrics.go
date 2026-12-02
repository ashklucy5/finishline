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

// NewWithGoalMetrics constructs the application with all existing
// core modules and the Goal Metrics application service.
func NewWithGoalMetrics(
	cfg config.Config,
	logger *slog.Logger,
	database io.Closer,
	projectService projectmodule.Service,
	captureService capturemodule.Service,
	lifeAreasService lifeareasmodule.Service,
	goalsService goalsmodule.Service,
	goalMetricsService goalmetricsmodule.Service,
) (*Application, error) {
	if goalMetricsService == nil {
		return nil, errors.New(
			"goal metrics service is required",
		)
	}

	application, err := New(
		cfg,
		logger,
		database,
		projectService,
		captureService,
		lifeAreasService,
		goalsService,
	)
	if err != nil {
		return nil, err
	}

	application.goalMetricsService = goalMetricsService

	return application, nil
}
