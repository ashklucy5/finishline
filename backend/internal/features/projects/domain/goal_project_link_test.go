package domain

import (
	"math"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newGoalProjectTestIDs(t *testing.T) (id.UUID, id.UUID) {
	t.Helper()

	goalID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatalf("generate goal ID: %v", err)
	}

	projectID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatalf("generate project ID: %v", err)
	}

	return goalID, projectID
}

func TestNewGoalProjectLink(t *testing.T) {
	goalID, projectID := newGoalProjectTestIDs(t)

	link, err := NewGoalProjectLink(
		goalID,
		projectID,
		1.5,
	)
	if err != nil {
		t.Fatalf("create goal-project link: %v", err)
	}

	if link.GoalID() != goalID {
		t.Fatal("goal ID was not preserved")
	}

	if link.ProjectID() != projectID {
		t.Fatal("project ID was not preserved")
	}

	if link.ContributionWeight() != 1.5 {
		t.Fatalf(
			"weight = %v, want 1.5",
			link.ContributionWeight(),
		)
	}
}

func TestNewGoalProjectLinkAcceptsZeroWeight(t *testing.T) {
	goalID, projectID := newGoalProjectTestIDs(t)

	link, err := NewGoalProjectLink(
		goalID,
		projectID,
		0,
	)
	if err != nil {
		t.Fatalf("zero contribution weight should be valid: %v", err)
	}

	if link.ContributionWeight() != 0 {
		t.Fatalf(
			"weight = %v, want 0",
			link.ContributionWeight(),
		)
	}
}

func TestNewGoalProjectLinkRejectsInvalidGoalID(t *testing.T) {
	_, projectID := newGoalProjectTestIDs(t)

	_, err := NewGoalProjectLink(
		id.UUID{},
		projectID,
		1,
	)

	if err != ErrInvalidGoalProjectGoalID {
		t.Fatalf(
			"got %v, want ErrInvalidGoalProjectGoalID",
			err,
		)
	}
}

func TestNewGoalProjectLinkRejectsInvalidProjectID(t *testing.T) {
	goalID, _ := newGoalProjectTestIDs(t)

	_, err := NewGoalProjectLink(
		goalID,
		id.UUID{},
		1,
	)

	if err != ErrInvalidProjectID {
		t.Fatalf(
			"got %v, want ErrInvalidProjectID",
			err,
		)
	}
}

func TestNewGoalProjectLinkRejectsInvalidWeights(t *testing.T) {
	goalID, projectID := newGoalProjectTestIDs(t)

	tests := []struct {
		name   string
		weight float64
	}{
		{name: "negative", weight: -1},
		{name: "negative fraction", weight: -0.5},
		{name: "NaN", weight: math.NaN()},
		{name: "positive infinity", weight: math.Inf(1)},
		{name: "negative infinity", weight: math.Inf(-1)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewGoalProjectLink(
				goalID,
				projectID,
				test.weight,
			)

			if err != ErrInvalidGoalProjectWeight {
				t.Fatalf(
					"got %v, want ErrInvalidGoalProjectWeight",
					err,
				)
			}
		})
	}
}

func TestNewGoalProjectLinkAcceptsLargeFiniteWeight(t *testing.T) {
	goalID, projectID := newGoalProjectTestIDs(t)

	link, err := NewGoalProjectLink(
		goalID,
		projectID,
		math.MaxFloat64,
	)
	if err != nil {
		t.Fatalf("large finite weight should be valid: %v", err)
	}

	if link.ContributionWeight() != math.MaxFloat64 {
		t.Fatal("large contribution weight was not preserved")
	}
}
