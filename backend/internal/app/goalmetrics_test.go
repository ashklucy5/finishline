package app

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/config"
	goalmetricsmodule "github.com/ashklucy5/finishline/backend/internal/features/goalmetrics"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type goalMetricsServiceStub struct{}

func (goalMetricsServiceStub) CreateGoalMetric(
	context.Context,
	goalmetricsmodule.CreateGoalMetricCommand,
) (*goalmetricsmodule.GoalMetric, error) {
	return nil, nil
}

func (goalMetricsServiceStub) GetGoalMetric(
	context.Context,
	id.UUID,
) (*goalmetricsmodule.GoalMetric, error) {
	return nil, nil
}

func (goalMetricsServiceStub) ListGoalMetrics(
	context.Context,
	goalmetricsmodule.ListGoalMetricsQuery,
) ([]*goalmetricsmodule.GoalMetric, error) {
	return nil, nil
}

func (goalMetricsServiceStub) UpdateGoalMetric(
	context.Context,
	goalmetricsmodule.UpdateGoalMetricCommand,
) (*goalmetricsmodule.GoalMetric, error) {
	return nil, nil
}

func (goalMetricsServiceStub) RecordGoalMetricMeasurement(
	context.Context,
	goalmetricsmodule.RecordGoalMetricMeasurementCommand,
) (*goalmetricsmodule.GoalMetric, error) {
	return nil, nil
}

var _ goalmetricsmodule.Service = goalMetricsServiceStub{}

func TestNewWithGoalMetricsRequiresService(t *testing.T) {
	_, err := NewWithGoalMetrics(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
		nil,
	)

	if !errors.Is(err, errors.New("goal metrics service is required")) &&
		(err == nil || err.Error() != "goal metrics service is required") {
		t.Fatalf(
			"got %v, want goal metrics service validation error",
			err,
		)
	}
}

func TestNewWithGoalMetricsExposesInjectedService(t *testing.T) {
	service := goalMetricsServiceStub{}

	application, err := NewWithGoalMetrics(
		config.Config{
			DataDir: t.TempDir(),
		},
		slog.Default(),
		&testCloser{},
		projectServiceStub{},
		captureServiceStub{},
		lifeAreasServiceStub{},
		goalsServiceStub{},
		service,
	)
	if err != nil {
		t.Fatalf("construct application: %v", err)
	}

	if application.GoalMetrics() != service {
		t.Fatal("application did not expose injected Goal Metrics service")
	}

	if err := application.Close(); err != nil {
		t.Fatalf("close application: %v", err)
	}
}
