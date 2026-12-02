package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/ashklucy5/finishline/backend/internal/buildinfo"
	"github.com/ashklucy5/finishline/backend/internal/config"
	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
)

type Application struct {
	config config.Config
	logger *slog.Logger

	database           io.Closer
	projectService     projectmodule.Service
	goalProjectService projectmodule.GoalProjectService
	captureService     capturemodule.Service
	lifeAreasService   lifeareasmodule.Service
	goalsService       goalsmodule.Service
	goalMetricsService goalmetricsmodule.Service

	closeOnce sync.Once
	closeErr  error
}

// New constructs the application using its existing core dependencies.
func New(
	cfg config.Config,
	logger *slog.Logger,
	database io.Closer,
	projectService projectmodule.Service,
	captureService capturemodule.Service,
	lifeAreasService lifeareasmodule.Service,
	goalsService goalsmodule.Service,
) (*Application, error) {
	if strings.TrimSpace(cfg.DataDir) == "" {
		return nil, errors.New(
			"application data directory is required",
		)
	}

	if logger == nil {
		return nil, errors.New(
			"application logger is required",
		)
	}

	if database == nil {
		return nil, errors.New(
			"application database is required",
		)
	}

	if projectService == nil {
		return nil, errors.New(
			"project service is required",
		)
	}

	if captureService == nil {
		return nil, errors.New(
			"capture service is required",
		)
	}

	if lifeAreasService == nil {
		return nil, errors.New(
			"life areas service is required",
		)
	}

	if goalsService == nil {
		return nil, errors.New(
			"goals service is required",
		)
	}

	return &Application{
		config:           cfg,
		logger:           logger,
		database:         database,
		projectService:   projectService,
		captureService:   captureService,
		lifeAreasService: lifeAreasService,
		goalsService:     goalsService,
	}, nil
}

// Projects exposes the public Projects application contract.
func (a *Application) Projects() projectmodule.Service {
	return a.projectService
}

// GoalProjects exposes the Goal-Project association application contract.
func (a *Application) GoalProjects() projectmodule.GoalProjectService {
	return a.goalProjectService
}

// Capture exposes the public Capture application contract.
func (a *Application) Capture() capturemodule.Service {
	return a.captureService
}

// LifeAreas exposes the public Life Areas application contract.
func (a *Application) LifeAreas() lifeareasmodule.Service {
	return a.lifeAreasService
}

// Goals exposes the public Goals application contract.
func (a *Application) Goals() goalsmodule.Service {
	return a.goalsService
}

// GoalMetrics exposes the public Goal Metrics application contract.
func (a *Application) GoalMetrics() goalmetricsmodule.Service {
	return a.goalMetricsService
}

// Close releases application-owned resources.
// It is safe to call Close more than once.
func (a *Application) Close() error {
	if a == nil {
		return nil
	}

	a.closeOnce.Do(func() {
		if a.database != nil {
			a.closeErr = a.database.Close()
		}
	})

	return a.closeErr
}

// Run starts the application and manages its lifecycle.
func (a *Application) Run(
	ctx context.Context,
) (runErr error) {
	if ctx == nil {
		return errors.New(
			"application context cannot be nil",
		)
	}

	defer func() {
		if err := a.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf(
					"close application database: %w",
					err,
				),
			)
		}
	}()

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := a.initialize(ctx); err != nil {
		return fmt.Errorf(
			"initialize application: %w",
			err,
		)
	}

	features := []string{
		"capture",
		"projects",
		"life_areas",
		"goals",
	}

	if a.goalMetricsService != nil {
		features = append(features, "goal_metrics")
	}

	if a.goalProjectService != nil {
		features = append(features, "goal_project_associations")
	}

	a.logger.InfoContext(
		ctx,
		"FINISHLINE application started",
		"name", buildinfo.Name,
		"version", buildinfo.Version,
		"mode", "local-first",
		"storage", "encrypted-sqlite",
		"features", features,
	)

	<-ctx.Done()

	a.logger.Info(
		"FINISHLINE application stopped",
	)

	return nil
}

// initialize performs application-level initialization.
func (a *Application) initialize(
	ctx context.Context,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.MkdirAll(
		a.config.DataDir,
		0700,
	); err != nil {
		return fmt.Errorf(
			"create application data directory: %w",
			err,
		)
	}

	return nil
}
