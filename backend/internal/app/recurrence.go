package app

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/config"

	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	recurrencymodule "github.com/ashklucy5/finishline/backend/internal/features/recurrence"
	recurrencescheduler "github.com/ashklucy5/finishline/backend/internal/features/recurrence/scheduler"
	tagsmodule "github.com/ashklucy5/finishline/backend/internal/features/tags"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"

	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
)

func NewWithTaskEngineAndTagsAndRecurrence(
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
	recurrenceService recurrencymodule.Service,
) (*Application, error) {
	if recurrenceService == nil {
		return nil, errors.New("recurrence service is required")
	}

	application, err := NewWithTaskEngineAndTags(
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
		tagsService,
	)
	if err != nil {
		return nil, err
	}

	application.recurrenceService = recurrenceService

	scheduler, err := recurrencescheduler.New(
		recurrenceService,
		sharedclock.SystemClock{},
		logger,
		recurrencescheduler.Config{
			PollInterval:                  30 * time.Second,
			MaxOccurrencesPerSeriesPerRun: 10,
		},
	)
	if err != nil {
		_ = application.Close()
		return nil, fmt.Errorf("initialize recurrence scheduler: %w", err)
	}

	if err := application.SetRecurrenceScheduler(scheduler); err != nil {
		_ = application.Close()
		return nil, err
	}

	return application, nil
}
