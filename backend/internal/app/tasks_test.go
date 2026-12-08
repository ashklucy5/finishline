package app

import (
	"io"
	"log/slog"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/config"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
)

type taskServiceStub struct{ taskmodule.Service }
type taskRelationshipsStub struct{ taskmodule.RelationshipService }
type taskDefinitionStub struct {
	taskmodule.DefinitionOfDoneService
}
type taskCompletionStub struct{ taskmodule.CompletionService }
type planningServiceStub struct{ projectmodule.PlanningService }

func TestNewWithTaskEngineRequiresAllTaskServices(t *testing.T) {
	base := func() []any {
		return []any{
			config.Config{DataDir: t.TempDir()},
			slog.New(slog.NewTextHandler(io.Discard, nil)),
			&testCloser{},
			projectServiceStub{},
			captureServiceStub{},
			lifeAreasServiceStub{},
			goalsServiceStub{},
			goalMetricsServiceStub{},
			goalProjectServiceStub{},
			planningServiceStub{},
		}
	}

	args := base()
	_, err := NewWithTaskEngine(
		args[0].(config.Config),
		args[1].(*slog.Logger),
		args[2].(*testCloser),
		args[3].(projectmodule.Service),
		args[4].(captureServiceStub),
		args[5].(lifeAreasServiceStub),
		args[6].(goalsServiceStub),
		args[7].(goalMetricsServiceStub),
		args[8].(projectmodule.GoalProjectService),
		args[9].(projectmodule.PlanningService),
		nil,
		taskRelationshipsStub{},
		taskDefinitionStub{},
		taskCompletionStub{},
	)
	if err == nil || err.Error() != "task service is required" {
		t.Fatalf("got %v, want Task service validation error", err)
	}

	args = base()
	_, err = NewWithTaskEngine(
		args[0].(config.Config),
		args[1].(*slog.Logger),
		args[2].(*testCloser),
		args[3].(projectmodule.Service),
		args[4].(captureServiceStub),
		args[5].(lifeAreasServiceStub),
		args[6].(goalsServiceStub),
		args[7].(goalMetricsServiceStub),
		args[8].(projectmodule.GoalProjectService),
		args[9].(projectmodule.PlanningService),
		taskServiceStub{},
		nil,
		taskDefinitionStub{},
		taskCompletionStub{},
	)
	if err == nil || err.Error() != "task relationship service is required" {
		t.Fatalf("got %v, want Task relationship service validation error", err)
	}
}

func TestNewWithTaskEngineExposesAllTaskServices(t *testing.T) {
	taskService := taskServiceStub{}
	relationships := taskRelationshipsStub{}
	definition := taskDefinitionStub{}
	completion := taskCompletionStub{}

	application, err := NewWithTaskEngine(
		config.Config{DataDir: t.TempDir()},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
		goalMetricsServiceStub{},
		goalProjectServiceStub{},
		planningServiceStub{},
		taskService,
		relationships,
		definition,
		completion,
	)
	if err != nil {
		t.Fatalf("construct application with Task Engine: %v", err)
	}

	if application.Tasks() != taskService {
		t.Fatal("application did not expose Task service")
	}
	if application.TaskRelationships() != relationships {
		t.Fatal("application did not expose Task relationship service")
	}
	if application.TaskDefinitionOfDone() != definition {
		t.Fatal("application did not expose Definition of Done service")
	}
	if application.TaskCompletion() != completion {
		t.Fatal("application did not expose Task completion service")
	}
	if application.GoalMetrics() == nil || application.GoalProjects() == nil || application.Planning() == nil {
		t.Fatal("existing application services were not preserved")
	}

	if err := application.Close(); err != nil {
		t.Fatalf("close application: %v", err)
	}
}

var (
	_ taskmodule.Service                 = taskServiceStub{}
	_ taskmodule.RelationshipService     = taskRelationshipsStub{}
	_ taskmodule.DefinitionOfDoneService = taskDefinitionStub{}
	_ taskmodule.CompletionService       = taskCompletionStub{}
	_ projectmodule.PlanningService      = planningServiceStub{}
)
