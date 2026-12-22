package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/config"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"

	proposalapproval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	proposalapprovalsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval/sqlite"
	versionsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling/infrastructure/sqlite"

	availabilitymodule "github.com/ashklucy5/finishline/backend/internal/features/availability"
	availabilitysqlite "github.com/ashklucy5/finishline/backend/internal/features/availability/infrastructure/sqlite"

	calendarmodule "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	calendarsqlite "github.com/ashklucy5/finishline/backend/internal/features/calendar/infrastructure/sqlite"

	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	capturesqlite "github.com/ashklucy5/finishline/backend/internal/features/capture/infrastructure/sqlite"

	cognitiveapplication "github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive/application"
	cognitivesqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive/infrastructure/sqlite"

	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	goalssqlite "github.com/ashklucy5/finishline/backend/internal/features/goals/infrastructure/sqlite"

	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	goalmetricssqlite "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics/infrastructure/sqlite"

	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	lifeareassqlite "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/infrastructure/sqlite"

	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	projectsqlite "github.com/ashklucy5/finishline/backend/internal/features/projects/infrastructure/sqlite"

	recurrencefeature "github.com/ashklucy5/finishline/backend/internal/features/recurrence"
	recurrencesqlite "github.com/ashklucy5/finishline/backend/internal/features/recurrence/infrastructure/sqlite"
	reschedulingsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling/infrastructure/sqlite"

	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"

	tagsmodule "github.com/ashklucy5/finishline/backend/internal/features/tags"
	tagssqlite "github.com/ashklucy5/finishline/backend/internal/features/tags/infrastructure/sqlite"

	historymodule "github.com/ashklucy5/finishline/backend/internal/features/history"
	historysqlite "github.com/ashklucy5/finishline/backend/internal/features/history/infrastructure/sqlite"

	knowledgemodule "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	knowledgesqlite "github.com/ashklucy5/finishline/backend/internal/features/knowledge/infrastructure/sqlite"

	searchmodule "github.com/ashklucy5/finishline/backend/internal/features/search"
	searchsqlite "github.com/ashklucy5/finishline/backend/internal/features/search/infrastructure/sqlite"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/logging"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"

	execsqlite "github.com/ashklucy5/finishline/backend/internal/features/execution/infrastructure/sqlite"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
)

func New() (*app.Application, error) {
	return NewWithContext(
		context.Background(),
	)
}

func NewWithContext(
	ctx context.Context,
) (*app.Application, error) {
	return NewWithOptions(
		ctx,
		config.Options{},
	)
}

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
	return NewWithOptionsAndKeyProviderAndVaultSession(
		ctx,
		options,
		keyProvider,
		nil,
	)
}

// NewWithOptionsAndKeyProviderAndVaultSession allows a platform host such as
// Android to supply its already-unlocked vault session.
//
// The supplied session remains owned by its caller. Bootstrap derives
// purpose-specific attachment and AI credential keys. Each store retains
// its own protected in-memory copy.
func NewWithOptionsAndKeyProviderAndVaultSession(
	ctx context.Context,
	options config.Options,
	keyProvider security.KeyProvider,
	providedVaultSession *security.VaultSession,
) (*app.Application, error) {
	if ctx == nil {
		return nil, errors.New(
			"bootstrap context cannot be nil",
		)
	}

	cfg, err := config.Load(options)
	if err != nil {
		return nil, fmt.Errorf(
			"load application configuration: %w",
			err,
		)
	}

	logger := logging.New(cfg.LogLevel)

	startupCtx, cancel := context.WithTimeout(
		ctx,
		30*time.Second,
	)
	defer cancel()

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

	databaseExisted := false

	if info, statErr := os.Stat(databasePath); statErr == nil {
		databaseExisted = info.Mode().IsRegular()
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return nil, fmt.Errorf(
			"inspect existing database before vault initialization: %w",
			statErr,
		)
	}

	recoveryDirectory := filepath.Join(
		cfg.DataDir,
		".recovery",
	)

	// Never generate a replacement database key when recovery is pending.
	keyReferencePath := databasePath
	pendingMarkerPath := filepath.Join(
		recoveryDirectory,
		"migration.pending.json",
	)

	if _, markerErr := os.Lstat(pendingMarkerPath); markerErr == nil {
		keyReferencePath = pendingMarkerPath
	} else if !errors.Is(markerErr, os.ErrNotExist) {
		return nil, fmt.Errorf(
			"inspect pending migration recovery marker: %w",
			markerErr,
		)
	}

	databaseKey, err := keyProvider.LoadOrCreate(
		startupCtx,
		keyReferencePath,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"load database encryption key: %w",
			err,
		)
	}
	defer clear(databaseKey)

	recoveryCtx, cancelRecovery := context.WithTimeout(
		ctx,
		startupDatabaseRollbackTimeout,
	)
	defer cancelRecovery()

	// Recover an interrupted migration before opening SQLite.
	recoveredPendingMigration, err := migrator.RecoverPending(
		recoveryCtx,
		databasePath,
		databaseKey,
		recoveryDirectory,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"recover interrupted database initialization: %w",
			err,
		)
	}

	if recoveredPendingMigration {
		info, statErr := os.Stat(databasePath)
		if statErr != nil {
			return nil, fmt.Errorf(
				"verify database file after interrupted migration recovery: %w",
				statErr,
			)
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New(
				"database file after interrupted migration recovery is not a regular file",
			)
		}

		databaseExisted = true

		logger.WarnContext(
			startupCtx,
			"Interrupted database initialization was rolled back",
		)
	}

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

	// BEGIN: create and verify rollback point before database writes.
	recoveryPoint, err := migrator.Begin(
		recoveryCtx,
		database,
		recoveryDirectory,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"begin startup database recovery point: %w",
			err,
		)
	}

	migrationResult, err := migrator.Apply(
		startupCtx,
		database.Writer(),
		logger,
	)
	if err != nil {
		return nil, rollbackStartupDatabase(
			recoveryPoint,
			fmt.Errorf("synchronize database schema: %w", err),
		)
	}

	// Install History triggers after Atlas creates canonical tables.
	if err := historysqlite.EnsureTriggers(
		startupCtx,
		database.Writer(),
	); err != nil {
		return nil, rollbackStartupDatabase(
			recoveryPoint,
			fmt.Errorf(
				"initialize Task and Project history triggers: %w",
				err,
			),
		)
	}

	if err := projectsqlite.EnsureGraphRevisionTriggers(
		startupCtx,
		database.Writer(),
	); err != nil {
		return nil, rollbackStartupDatabase(
			recoveryPoint,
			fmt.Errorf(
				"initialize Project graph revision triggers: %w",
				err,
			),
		)
	}

	// Initialize the rebuildable FTS5 projection.
	if err := searchsqlite.EnsureSchema(
		startupCtx,
		database.Writer(),
	); err != nil {
		return nil, rollbackStartupDatabase(
			recoveryPoint,
			fmt.Errorf(
				"initialize FTS5 Search projection: %w",
				err,
			),
		)
	}

	// Validate the complete database before accepting the changes.
	if err := database.Validate(recoveryCtx); err != nil {
		return nil, rollbackStartupDatabase(
			recoveryPoint,
			fmt.Errorf("validate initialized database: %w", err),
		)
	}

	// COMMIT: retain the previous snapshot when schema changed.
	recoveryCommit, err := recoveryPoint.Commit(recoveryCtx)
	if err != nil {
		return nil, rollbackStartupDatabase(
			recoveryPoint,
			fmt.Errorf(
				"commit startup database recovery point: %w",
				err,
			),
		)
	}

	if recoveryCommit.SnapshotPath != "" {
		logger.InfoContext(
			startupCtx,
			"Startup database recovery snapshot retained",
			"path", recoveryCommit.SnapshotPath,
			"database_changed", recoveryCommit.DatabaseChanged,
		)
	}

	if recoveryCommit.CleanupWarning != nil {
		logger.WarnContext(
			startupCtx,
			"Unused startup recovery snapshot could not be removed",
			"path", recoveryCommit.SnapshotPath,
			"error", recoveryCommit.CleanupWarning,
		)
	}

	vaultSession := providedVaultSession
	ownedVaultSession := false

	if vaultSession == nil {
		vaultSession, err = openPlatformVaultSession(
			startupCtx,
			cfg.DataDir,
			databasePath,
			databaseExisted,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"open encrypted attachment vault: %w",
				err,
			)
		}

		ownedVaultSession = vaultSession != nil
	}

	if ownedVaultSession {
		defer vaultSession.Close()
	}

	var attachmentStore *security.AttachmentStore

	if vaultSession != nil {
		attachmentKey, keyErr := vaultSession.DeriveKey(
			security.KeyPurposeAttachment,
		)
		if keyErr != nil {
			return nil, fmt.Errorf(
				"derive encrypted attachment key: %w",
				keyErr,
			)
		}

		attachmentStore, err = security.NewAttachmentStore(
			filepath.Join(
				cfg.DataDir,
				"attachments",
			),
			attachmentKey,
		)

		clear(attachmentKey)

		if err != nil {
			return nil, fmt.Errorf(
				"initialize encrypted attachment store: %w",
				err,
			)
		}
	}

	closeAttachmentStoreOnError := true

	defer func() {
		if closeAttachmentStoreOnError && attachmentStore != nil {
			_ = attachmentStore.Close()
		}
	}()

	// --------------------------------------------------------
	// Existing feature repositories and modules
	// --------------------------------------------------------

	projectRepository, err := projectsqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize project repository: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Availability repository and module
	// --------------------------------------------------------

	availabilityRepository, err := availabilitysqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize availability repository: %w",
			err,
		)
	}

	availabilityModule, err := availabilitymodule.NewModule(
		availabilityRepository,
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Availability module: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Calendar block repository and module
	// --------------------------------------------------------

	calendarRepository, err := calendarsqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize calendar block repository: %w",
			err,
		)
	}

	calendarModule, err := calendarmodule.NewModule(
		calendarRepository,
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Calendar module: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Capture repository and module
	// --------------------------------------------------------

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

	// --------------------------------------------------------
	// Life Areas repository and module
	// --------------------------------------------------------

	lifeAreasRepository, err := lifeareassqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize life areas repository: %w",
			err,
		)
	}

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

	// --------------------------------------------------------
	// Goals repository and module
	// --------------------------------------------------------

	goalsRepository, err := goalssqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goals repository: %w",
			err,
		)
	}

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

	// --------------------------------------------------------
	// Project planning and Goal associations
	// --------------------------------------------------------

	goalProjectRepository, err := projectsqlite.NewGoalProjectLinkRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goal-project association repository: %w",
			err,
		)
	}

	milestoneRepository, err := projectsqlite.NewMilestoneRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize milestone repository: %w",
			err,
		)
	}

	deliverableRepository, err := projectsqlite.NewDeliverableRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize deliverable repository: %w",
			err,
		)
	}

	projectModule, err := projectmodule.NewModuleWithPlanningAndGoalProjects(
		projectRepository,
		goalProjectRepository,
		projectGoalReaderAdapter{
			service: goalsModule.Service(),
		},
		milestoneRepository,
		deliverableRepository,
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize projects planning module: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Goal metrics repository and module
	// --------------------------------------------------------

	goalMetricsRepository, err := goalmetricssqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize goal metrics repository: %w",
			err,
		)
	}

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

	// --------------------------------------------------------
	// Task Engine repositories and module
	// --------------------------------------------------------

	taskRepository, err := tasksqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task repository: %w",
			err,
		)
	}

	taskGoalLinks, err := tasksqlite.NewTaskGoalLinkRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task-Goal repository: %w",
			err,
		)
	}

	taskDeliverableLinks, err := tasksqlite.NewTaskDeliverableLinkRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task-Deliverable repository: %w",
			err,
		)
	}

	taskDependencies, err := tasksqlite.NewTaskDependencyRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task dependency repository: %w",
			err,
		)
	}

	taskDefinitionRepository, err := tasksqlite.NewDefinitionOfDoneRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Definition of Done repository: %w",
			err,
		)
	}

	taskCompletionRepository, err := tasksqlite.NewTaskCompletionRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task completion repository: %w",
			err,
		)
	}

	taskModule, err := taskmodule.NewModule(
		taskRepository,
		taskProjectReaderAdapter{
			service: projectModule.Service(),
		},
		taskLifeAreaReaderAdapter{
			service: lifeAreasModule.Service(),
		},
		taskMilestoneReaderAdapter{
			service: projectModule.Planning(),
		},
		taskGoalReaderAdapter{
			service: goalsModule.Service(),
		},
		taskDeliverableReaderAdapter{
			service: projectModule.Planning(),
		},
		taskGoalLinks,
		taskDeliverableLinks,
		taskDependencies,
		taskDefinitionRepository,
		taskCompletionRepository,
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task Engine: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Classification repositories and module
	// --------------------------------------------------------

	tagRepository, err := tagssqlite.NewTagRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Tag repository: %w",
			err,
		)
	}

	taskTagRepository, err := tagssqlite.NewTaskTagRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task-Tag repository: %w",
			err,
		)
	}

	tagsModule, err := tagsmodule.NewModule(
		tagRepository,
		taskTagRepository,
		taskTagReaderAdapter{
			service: taskModule.Service(),
		},
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Classification module: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Recurrence repository and module
	// --------------------------------------------------------

	recurrenceRepository, err := recurrencesqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize recurrence repository: %w",
			err,
		)
	}

	recurrenceModule, err := recurrencefeature.NewModule(
		recurrenceRepository,
		recurrenceTaskReaderAdapter{
			service: taskModule.Service(),
		},
		recurrenceTaskTransactionalWriterAdapter{},
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize recurrence module: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Knowledge repositories and module
	// --------------------------------------------------------

	knowledgeRepository, err := knowledgesqlite.NewRepository(
		database.Writer(),
		database.Reader(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Knowledge repository: %w",
			err,
		)
	}

	knowledgeModule, err := knowledgemodule.NewModule(
		knowledgeRepository,
		knowledgeProjectReaderAdapter{
			service: projectModule.Service(),
		},
		knowledgeTaskReaderAdapter{
			service: taskModule.Service(),
		},
		attachmentStore,
		sharedclock.SystemClock{},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Knowledge Management: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Encrypted attachment recovery
	// --------------------------------------------------------

	if attachmentStore != nil {
		recovery, err := knowledgeModule.Service().RecoverAttachments(
			startupCtx,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"recover encrypted Knowledge attachments: %w",
				err,
			)
		}

		logger.Info(
			"Knowledge attachment recovery completed",
			"completed_deletes", recovery.CompletedDeletes,
			"removed_orphan_files", recovery.RemovedOrphanFiles,
			"removed_staged_files", recovery.RemovedStagedFiles,
			"marked_missing", recovery.MarkedMissing,
			"restored_missing", recovery.RestoredMissing,
			"integrity_failures", recovery.IntegrityFailures,
		)
	}

	// --------------------------------------------------------
	// History repository and module
	// --------------------------------------------------------

	historyRepository, err := historysqlite.NewRepository(
		database.Reader(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize History repository: %w",
			err,
		)
	}

	historyModule, err := historymodule.NewModule(
		historyRepository,
		historyProjectReaderAdapter{
			service: projectModule.Service(),
		},
		historyTaskReaderAdapter{
			service: taskModule.Service(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Task and Project History: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Search repository and module
	// --------------------------------------------------------

	searchRepository, err := searchsqlite.NewRepository(
		database.Reader(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Search repository: %w",
			err,
		)
	}

	searchModule, err := searchmodule.NewModule(
		searchRepository,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize FTS5 Search: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Deterministic proposal approval service
	// --------------------------------------------------------

	proposalApprovalRepository, err := proposalapprovalsqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize proposal approval repository: %w",
			err,
		)
	}

	proposalApprovalService, err := proposalapproval.NewService(
		proposalApprovalRepository,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize proposal approval service: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Schedule version repository
	// --------------------------------------------------------

	// --------------------------------------------------------
	// Schedule version repository
	// --------------------------------------------------------

	scheduleVersionRepository, err := versionsqlite.NewRepository(
		database.Writer(),
		database.Reader(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize schedule version repository: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Rescheduling proposal repository
	// --------------------------------------------------------

	reschedulingRepository, err := reschedulingsqlite.NewRepository(
		database.Writer(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize rescheduling proposal repository: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Cognitive proposal persistence and human decisions
	// --------------------------------------------------------

	cognitiveProposalRepository, err := cognitivesqlite.NewRepository(
		database.Writer(),
		database.Reader(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize cognitive proposal repository: %w",
			err,
		)
	}

	cognitiveProposalService, err := cognitiveapplication.NewService(
		cognitiveProposalRepository,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize cognitive proposal service: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Complete application construction
	// --------------------------------------------------------

	application, err := app.NewWithTaskEngineAndTagsAndRecurrence(
		cfg,
		logger,
		database,
		projectModule.Service(),
		captureModule.Service(),
		lifeAreasModule.Service(),
		goalsModule.Service(),
		goalMetricsModule.Service(),
		projectModule.GoalProjects(),
		projectModule.Planning(),
		taskModule.Service(),
		taskModule.Relationships(),
		taskModule.DefinitionOfDone(),
		taskModule.Completion(),
		tagsModule.Service(),
		recurrenceModule.Service(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"construct application: %w",
			err,
		)
	}

	if err := application.SetAvailability(
		availabilityModule.Service(),
	); err != nil {
		_ = application.Close()
		closeDatabaseOnError = false

		return nil, fmt.Errorf(
			"install Availability: %w",
			err,
		)
	}

	if err := application.SetCalendar(
		calendarModule.Service(),
	); err != nil {
		_ = application.Close()
		closeDatabaseOnError = false

		return nil, fmt.Errorf(
			"install Calendar: %w",
			err,
		)
	}

	if err := installGraphReadModel(
		database,
		application,
	); err != nil {
		_ = application.Close()
		closeDatabaseOnError = false

		return nil, fmt.Errorf(
			"install Project graph read model: %w",
			err,
		)
	}

	if err := application.SetProposalApproval(
		proposalApprovalService,
	); err != nil {
		_ = application.Close()
		closeDatabaseOnError = false

		return nil, fmt.Errorf(
			"install deterministic proposal approval: %w",
			err,
		)
	}

	if err := application.SetCognitiveProposals(
		cognitiveProposalService,
	); err != nil {
		_ = application.Close()
		closeDatabaseOnError = false

		return nil, fmt.Errorf(
			"install cognitive proposal service: %w",
			err,
		)
	}

	if err := application.SetKnowledge(
		knowledgeModule.Service(),
		attachmentStore,
	); err != nil {
		_ = application.Close()
		closeDatabaseOnError = false

		return nil, fmt.Errorf(
			"install Knowledge Management: %w",
			err,
		)
	}

	// Application now owns the database and attachment store.
	closeAttachmentStoreOnError = false
	closeDatabaseOnError = false
	if err := installLocalJobs(
		application,
		database,
		knowledgeRepository,
	); err != nil {
		_ = application.Close()

		return nil, fmt.Errorf(
			"install local jobs: %w",
			err,
		)
	}

	if err := installAutomaticBackup(
		application,
		database,
		cfg.DataDir,
		vaultSession,
		databaseKey,
	); err != nil {
		logger.Warn(
			"Automatic backup service unavailable",
		)
	}

	if err := application.SetScheduleVersions(
		scheduleVersionRepository,
		sharedclock.SystemClock{},
	); err != nil {
		_ = application.Close()

		return nil, fmt.Errorf(
			"install schedule version service: %w",
			err,
		)
	}

	if err := application.SetReschedulingRepository(
		reschedulingRepository,
	); err != nil {
		_ = application.Close()

		return nil, fmt.Errorf(
			"install rescheduling proposal repository: %w",
			err,
		)
	}

	if err := application.SetHistory(
		historyModule.Service(),
	); err != nil {
		_ = application.Close()

		return nil, fmt.Errorf(
			"install Task and Project History: %w",
			err,
		)
	}

	if err := application.SetSearch(
		searchModule.Service(),
	); err != nil {
		_ = application.Close()

		return nil, fmt.Errorf(
			"install FTS5 Search: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// Multi-provider AI objective preview runtime
	// --------------------------------------------------------

	// AI is optional. A missing protected vault must not prevent
	// FINISHLINE from opening or using its deterministic features.
	//
	// The provider store derives and retains its own purpose-specific
	// key before an internally owned vault session is closed below.
	if vaultSession != nil {
		aiProviderRuntime, runtimeErr := NewAIProviderRuntime(
			cfg.DataDir,
			vaultSession,
			database,
			application.Tasks(),
		)

		if runtimeErr != nil {
			logger.Warn(
				"AI provider runtime unavailable; manual planning remains available",
				"error", runtimeErr,
			)
		} else {
			if installErr := aiProviderRuntime.Install(application); installErr != nil {
				closeErr := aiProviderRuntime.Close()
				if closeErr != nil {
					installErr = errors.Join(installErr, closeErr)
				}

				logger.Warn(
					"AI provider runtime installation failed; manual planning remains available",
					"error", installErr,
				)
			} else {
				logger.Info(
					"Multi-provider AI objective preview runtime initialized",
					"credential_storage", "encrypted-vault",
					"fallback", "enabled",
				)
			}
		}
	}

	durableRepo, err := draftsqlite.NewRepository(database.Writer(), database.Reader())
	if err != nil {
		_ = application.Close()
		return nil, fmt.Errorf("initialize durable AI repository: %w", err)
	}
	if err := application.SetDurableObjectives(durableRepo); err != nil {
		_ = application.Close()
		return nil, fmt.Errorf("initialize durable objectives: %w", err)
	}
	if err := application.RecoverExpiredAI(startupCtx); err != nil {
		_ = application.Close()
		return nil, fmt.Errorf("recover expired durable AI operations: %w", err)
	}

	executionRepo, err := execsqlite.NewRepository(database.Writer(), database.Reader(), sharedclock.SystemClock{})
	if err != nil {
		_ = application.Close()
		return nil, fmt.Errorf("initialize execution repository: %w", err)
	}
	if err := application.SetExecution(executionRepo); err != nil {
		_ = application.Close()
		return nil, fmt.Errorf("initialize execution service: %w", err)
	}
	// Recover persisted leases before publishing the app. The background worker
	// or explicit CLI tick handles deadline/commitment reconciliation.
	if _, err := executionRepo.RecoverExpiredFocus(startupCtx); err != nil {
		_ = application.Close()
		return nil, fmt.Errorf("recover focus sessions: %w", err)
	}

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
		"planning_engine", "initialized",
		"availability_rules", "initialized",
		"calendar_blocks", "initialized",
		"task_engine", "initialized",
		"task_relationships", "initialized",
		"definition_of_done", "initialized",
		"task_completion_history", "initialized",
		"classification", "initialized",
		"tags", "initialized",
		"task_tag_relationships", "initialized",
		"recurrence_engine", "initialized",
		"knowledge_management", "initialized",
		"task_project_history", "initialized",
		"fts5_search", "initialized",
		"duplicate_suggestions", "initialized",
		"project_graph_read_model", "initialized",
		"graph_layouts", "initialized",
		"schedule_plan_versions", "initialized",
		"cognitive_proposals", "initialized",
		"rescheduling_proposals", "initialized",
		"encrypted_attachment_store", attachmentStoreStatus(attachmentStore),
	)

	return application, nil
}
