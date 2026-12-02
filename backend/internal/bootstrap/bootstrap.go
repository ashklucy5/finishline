package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/config"
	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	capturesqlite "github.com/ashklucy5/finishline/backend/internal/features/capture/infrastructure/sqlite"
	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	goalmetricssqlite "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/infrastructure/sqlite"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	goalssqlite "github.com/ashklucy5/finishline/backend/internal/features/goals/infrastructure/sqlite"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	lifeareassqlite "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/infrastructure/sqlite"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/logging"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
)

// New constructs the application using default configuration.
func New() (*app.Application, error) {
	return NewWithContext(context.Background())
}

// NewWithContext constructs the application using the supplied context.
func NewWithContext(
	ctx context.Context,
) (*app.Application, error) {
	return NewWithOptions(
		ctx,
		config.Options{},
	)
}

// NewWithOptions initializes all application dependencies
// and constructs the FINISHLINE application.
func NewWithOptions(
	ctx context.Context,
	options config.Options,
) (*app.Application, error) {
	return NewWithOptionsAndKeyProvider(
		ctx,
		options,
		nil,
	)
}

func NewWithOptionsAndKeyProvider(
	ctx context.Context,
	options config.Options,
	keyProvider security.KeyProvider,
) (*app.Application, error) {
	if ctx == nil {
		return nil, errors.New(
			"bootstrap context cannot be nil",
		)
	}

	// 1. Load application configuration.
	cfg, err := config.Load(options)
	if err != nil {
		return nil, fmt.Errorf(
			"load application configuration: %w",
			err,
		)
	}

	// 2. Initialize structured logging.
	logger := logging.New(cfg.LogLevel)

	startupCtx, cancel := context.WithTimeout(
		ctx,
		30*time.Second,
	)
	defer cancel()

	// 3. Initialize secure key management.
	if keyProvider == nil {
		keyProvider, err = security.NewKeyProvider(
			cfg.DataDir,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"initialize secure key provider: %w",
				err,
			)
		}
	}

	databasePath := filepath.Join(
		cfg.DataDir,
		"finishline.db",
	)

	// 4. Load or create the protected database key.
	databaseKey, err := keyProvider.LoadOrCreate(
		startupCtx,
		databasePath,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"load database encryption key: %w",
			err,
		)
	}

	defer clear(databaseKey)

	// 5. Open the encrypted SQLCipher database.
	database, err := sqlite.Open(
		startupCtx,
		sqlite.Config{
			Path:           databasePath,
			Key:            databaseKey,
			ReaderPoolSize: 4,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize encrypted database: %w",
			err,
		)
	}

	closeDatabaseOnError := true

	defer func() {
		if closeDatabaseOnError {
			_ = database.Close()
		}
	}()

	// 6. Apply pending Atlas migrations.
	migrationResult, err := migrator.Apply(
		startupCtx,
		database.Writer(),
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"synchronize database schema: %w",
			err,
		)
	}

	// 7. Initialize the Projects SQLite repository.
	projectRepository, err := projectsqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize project repository: %w",
			err,
		)
	}

	// 8. Initialize the Capture SQLite repository.
	captureRepository, err := capturesqlite.NewRepository(
		database.Writer(),
		database.Reader(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize capture repository: %w",
			err,
		)
	}

	// 9. Construct the Capture module.
	captureModule, err := capturemodule.NewModule(
		captureRepository,
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize capture module: %w",
			err,
		)
	}

	// 10. Initialize the Life Areas SQLite repository.
	lifeAreasRepository, err := lifeareassqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize life areas repository: %w",
			err,
		)
	}

	// 11. Construct the Life Areas module.
	lifeAreasModule, err := lifeareasmodule.NewModule(
		lifeAreasRepository,
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize life areas module: %w",
			err,
		)
	}

	// 12. Initialize the Goals SQLite repository.
	goalsRepository, err := goalssqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goals repository: %w",
			err,
		)
	}

	// 13. Construct Goals using the public Life Areas contract.
	goalsModule, err := goalsmodule.NewModule(
		goalsRepository,
		lifeAreaReaderAdapter{
			service: lifeAreasModule.Service(),
		},
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goals module: %w",
			err,
		)
	}

	// 14. Initialize the Goal-Project association repository.
	goalProjectRepository, err := projectsqlite.NewGoalProjectLinkRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goal-project association repository: %w",
			err,
		)
	}

	// 15. Construct Projects with its Goal-Project association service.
	projectModule, err := projectmodule.NewModuleWithGoalProjects(
		projectRepository,
		goalProjectRepository,
		projectGoalReaderAdapter{
			service: goalsModule.Service(),
		},
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize projects module: %w",
			err,
		)
	}

	// 16. Initialize the Goal Metrics SQLite repository.
	goalMetricsRepository, err := goalmetricssqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goal metrics repository: %w",
			err,
		)
	}

	// 17. Construct Goal Metrics using the public Goals contract.
	goalMetricsModule, err := goalmetricsmodule.NewModule(
		goalMetricsRepository,
		goalReaderAdapter{
			service: goalsModule.Service(),
		},
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goal metrics module: %w",
			err,
		)
	}

	// 18. Construct the application using public module contracts.
	application, err := app.NewWithGoalProjects(
		cfg,
		logger,
		database,
		projectModule.Service(),
		captureModule.Service(),
		lifeAreasModule.Service(),
		goalsModule.Service(),
		goalMetricsModule.Service(),
		projectModule.GoalProjects(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"construct application: %w",
			err,
		)
	}

	// Ownership of the database is now transferred to Application.
	closeDatabaseOnError = false

	// 19. Record successful initialization.
	logger.Info(
		"FINISHLINE database ready",
		"cipher_version", database.CipherVersion(),
		"schema_version", migrationResult.LatestVersion,
		"migration_revisions", migrationResult.RevisionCount,
		"writer_connections", 1,
		"reader_connections", 4,
		"project_engine", "initialized",
		"capture_engine", "initialized",
		"life_areas_engine", "initialized",
		"goals_engine", "initialized",
		"goal_metrics_engine", "initialized",
		"goal_project_associations", "initialized",
	)

	return application, nil
}
