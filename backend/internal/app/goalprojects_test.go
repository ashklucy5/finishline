package app

import (
	"context"
	"log/slog"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/config"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
)

type goalProjectServiceStub struct{}

func (goalProjectServiceStub) LinkProjectToGoal(
	context.Context,
	projectmodule.LinkProjectToGoalCommand,
) (*projectmodule.GoalProjectLink, error) {
	return nil, nil
}

func (goalProjectServiceStub) UnlinkProjectFromGoal(
	context.Context,
	projectmodule.UnlinkProjectFromGoalCommand,
) error {
	return nil
}

func (goalProjectServiceStub) UpdateContributionWeight(
	context.Context,
	projectmodule.UpdateGoalProjectWeightCommand,
) (*projectmodule.GoalProjectLink, error) {
	return nil, nil
}

func (goalProjectServiceStub) ListGoalProjectLinksByGoal(
	context.Context,
	projectmodule.ListGoalProjectLinksByGoalQuery,
) ([]*projectmodule.GoalProjectLink, error) {
	return nil, nil
}

func (goalProjectServiceStub) ListGoalProjectLinksByProject(
	context.Context,
	projectmodule.ListGoalProjectLinksByProjectQuery,
) ([]*projectmodule.GoalProjectLink, error) {
	return nil, nil
}

var _ projectmodule.GoalProjectService = goalProjectServiceStub{}

func TestNewWithGoalProjectsRequiresService(t *testing.T) {
	_, err := NewWithGoalProjects(
		config.Config{DataDir: t.TempDir()},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
		goalMetricsServiceStub{},
		nil,
	)

	if err == nil || err.Error() != "goal-project association service is required" {
		t.Fatalf(
			"got %v, want goal-project association service validation error",
			err,
		)
	}
}

func TestNewWithGoalProjectsExposesAssociationService(t *testing.T) {
	service := goalProjectServiceStub{}

	application, err := NewWithGoalProjects(
		config.Config{DataDir: t.TempDir()},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
		goalMetricsServiceStub{},
		service,
	)
	if err != nil {
		t.Fatalf("construct application: %v", err)
	}

	if application.GoalProjects() != service {
		t.Fatal("application did not expose Goal-Project service")
	}

	if application.GoalMetrics() == nil {
		t.Fatal("Goal Metrics service was not preserved")
	}

	if err := application.Close(); err != nil {
		t.Fatalf("close application: %v", err)
	}
}
