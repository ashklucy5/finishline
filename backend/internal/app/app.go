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

	availabilitymodule "github.com/ashklucy5/finishline/backend/internal/features/availability"
	calendarmodule "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	historymodule "github.com/ashklucy5/finishline/backend/internal/features/history"
	knowledgemodule "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	recurrencymodule "github.com/ashklucy5/finishline/backend/internal/features/recurrence"
	searchmodule "github.com/ashklucy5/finishline/backend/internal/features/search"
	tagsmodule "github.com/ashklucy5/finishline/backend/internal/features/tags"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"

	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	proposalapproval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"

	cognitiveapplication "github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive/application"
)

type Application struct {
	config config.Config
	logger *slog.Logger

	database io.Closer

	projectService     projectmodule.Service
	goalProjectService projectmodule.GoalProjectService
	planningService    projectmodule.PlanningService
	proposalApproval   *proposalapproval.Service

	cognitiveProposals *cognitiveapplication.Service

	captureService     capturemodule.Service
	lifeAreasService   lifeareasmodule.Service
	goalsService       goalsmodule.Service
	goalMetricsService goalmetricsmodule.Service

	taskService       taskmodule.Service
	taskRelationships taskmodule.RelationshipService
	taskDefinition    taskmodule.DefinitionOfDoneService
	taskCompletion    taskmodule.CompletionService

	tagsService         tagsmodule.Service
	recurrenceService   recurrencymodule.Service
	availabilityService availabilitymodule.Service
	calendarService     calendarmodule.Service
	knowledgeService    knowledgemodule.Service
	historyService      historymodule.Service
	searchService       searchmodule.Service
	graphReadModel      *graphreadmodel.Service
	attachmentStore     io.Closer
	scheduleVersions    *scheduleVersionService

	aiProviderCredentials AIProviderCredentialStore
	aiObjectivePreview    *AIObjectivePreviewService
	savedAIObjective      *SavedAIObjectivePreviewService
	durableObjectives     *DurableObjectiveService

	recurrenceScheduler RecurrenceScheduler
	execution           *executionService
	localJobs           *localJobService
	automaticBackup     AutomaticBackupService

	backgroundMu      sync.Mutex
	backgroundStarted bool
	backgroundClosed  bool
	backgroundCancel  context.CancelFunc
	backgroundDone    chan error

	closeOnce sync.Once
	closeErr  error
}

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

func (a *Application) Projects() projectmodule.Service {
	return a.projectService
}

func (a *Application) GoalProjects() projectmodule.GoalProjectService {
	return a.goalProjectService
}

func (a *Application) Planning() projectmodule.PlanningService {
	if a == nil {
		return nil
	}

	return a.planningService
}

func (a *Application) Capture() capturemodule.Service {
	return a.captureService
}

func (a *Application) LifeAreas() lifeareasmodule.Service {
	return a.lifeAreasService
}

func (a *Application) Goals() goalsmodule.Service {
	return a.goalsService
}

func (a *Application) GoalMetrics() goalmetricsmodule.Service {
	return a.goalMetricsService
}

func (a *Application) Tasks() taskmodule.Service {
	if a == nil {
		return nil
	}

	return a.taskService
}

func (a *Application) TaskRelationships() taskmodule.RelationshipService {
	if a == nil {
		return nil
	}

	return a.taskRelationships
}

func (a *Application) TaskDefinitionOfDone() taskmodule.DefinitionOfDoneService {
	if a == nil {
		return nil
	}

	return a.taskDefinition
}

func (a *Application) TaskCompletion() taskmodule.CompletionService {
	if a == nil {
		return nil
	}

	return a.taskCompletion
}

func (a *Application) Tags() tagsmodule.Service {
	if a == nil {
		return nil
	}

	return a.tagsService
}

func (a *Application) Recurrence() recurrencymodule.Service {
	if a == nil {
		return nil
	}

	return a.recurrenceService
}

func (a *Application) Close() error {
	if a == nil {
		return nil
	}

	a.closeOnce.Do(func() {
		if err := a.stopBackgroundServices(); err != nil {
			a.closeErr = errors.Join(
				a.closeErr,
				err,
			)
		}
		if a.automaticBackup != nil {
			if err := a.automaticBackup.Close(); err != nil {
				a.closeErr = errors.Join(
					a.closeErr,
					fmt.Errorf(
						"close automatic backup service: %w",
						err,
					),
				)
			}
		}

		if a.attachmentStore != nil {
			if err := a.attachmentStore.Close(); err != nil {
				a.closeErr = errors.Join(
					a.closeErr,
					fmt.Errorf(
						"close encrypted attachment store: %w",
						err,
					),
				)
			}
		}

		if a.aiProviderCredentials != nil {
			if err := a.aiProviderCredentials.Close(); err != nil {
				a.closeErr = errors.Join(
					a.closeErr,
					fmt.Errorf(
						"close encrypted AI provider credentials: %w",
						err,
					),
				)
			}
		}

		if a.database != nil {
			if err := a.database.Close(); err != nil {
				a.closeErr = errors.Join(
					a.closeErr,
					fmt.Errorf(
						"close application database: %w",
						err,
					),
				)
			}
		}
	})

	return a.closeErr
}

func (a *Application) Run(ctx context.Context) (runErr error) {
	if a == nil {
		return errors.New(
			"application is required",
		)
	}

	if ctx == nil {
		return errors.New(
			"application context cannot be nil",
		)
	}

	defer func() {
		if err := a.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				err,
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

	if err := a.StartBackgroundServices(ctx); err != nil {
		return fmt.Errorf(
			"start application background services: %w",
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
		features = append(
			features,
			"goal_metrics",
		)
	}

	if a.goalProjectService != nil {
		features = append(
			features,
			"goal_project_associations",
		)
	}

	if a.planningService != nil {
		features = append(
			features,
			"milestones",
			"deliverables",
		)
	}

	if a.taskService != nil {
		features = append(
			features,
			"tasks",
			"task_relationships",
			"definition_of_done",
			"task_completion_history",
		)
	}

	if a.tagsService != nil {
		features = append(
			features,
			"tags",
			"task_tag_classification",
		)
	}

	if a.recurrenceService != nil {
		features = append(
			features,
			"recurrence",
		)
	}

	if a.availabilityService != nil {
		features = append(
			features,
			"availability_rules",
		)
	}

	if a.calendarService != nil {
		features = append(
			features,
			"calendar_blocks",
		)
	}

	if a.recurrenceScheduler != nil {
		features = append(
			features,
			"recurrence_scheduler",
		)
	}

	if a.knowledgeService != nil {
		features = append(
			features,
			"knowledge_management",
			"encrypted_attachments",
		)
	}

	if a.historyService != nil {
		features = append(
			features,
			"task_project_history",
		)
	}

	if a.searchService != nil {
		features = append(
			features,
			"fts5_search",
			"duplicate_suggestions",
		)
	}

	if a.graphReadModel != nil {
		features = append(
			features,
			"project_graph_read_model",
			"graph_layouts",
		)
	}

	if a.scheduleVersions != nil {
		features = append(
			features,
			"schedule_plan_versions",
		)
	}

	if a.proposalApproval != nil {
		features = append(
			features,
			"deterministic_proposals",
			"proposal_approval",
		)
	}

	if a.aiProviderCredentials != nil {
		features = append(
			features,
			"encrypted_ai_provider_credentials",
		)
	}

	if a.aiObjectivePreview != nil {
		features = append(
			features,
			"ai_objective_preview",
		)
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

	a.logger.Info("FINISHLINE application stopped")

	return nil
}

func (a *Application) initialize(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.MkdirAll(a.config.DataDir, 0700); err != nil {
		return fmt.Errorf(
			"create application data directory: %w",
			err,
		)
	}

	return nil
}
