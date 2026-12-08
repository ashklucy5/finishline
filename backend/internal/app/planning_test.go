package app

import (
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/config"
)

func TestNewWithPlanningRequiresService(t *testing.T) {
	_, err := NewWithPlanningAndGoalProjects(
		config.Config{},
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)

	if err == nil || err.Error() != "planning service is required" {
		t.Fatalf(
			"got %v, want planning service validation error",
			err,
		)
	}
}
