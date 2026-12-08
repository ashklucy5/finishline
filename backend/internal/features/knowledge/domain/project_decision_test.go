package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestProjectDecisionRequiresDecisionAndRationale(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	decisionID, _ := id.NewUUIDv7At(now)
	projectID, _ := id.NewUUIDv7At(now.Add(time.Second))

	_, err := NewProjectDecision(decisionID, ProjectDecisionCreateParams{
		ProjectID: projectID,
		Title:     "Storage choice",
	}, now)

	if !errors.Is(err, ErrInvalidDecision) {
		t.Fatalf("decision validation error = %v, want ErrInvalidDecision", err)
	}

	_, err = NewProjectDecision(decisionID, ProjectDecisionCreateParams{
		ProjectID: projectID,
		Title:     "Storage choice",
		Decision:  "Use SQLite",
	}, now)

	if !errors.Is(err, ErrInvalidRationale) {
		t.Fatalf("rationale validation error = %v, want ErrInvalidRationale", err)
	}
}

func TestProjectDecisionRevisionAndArchiveLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	decisionID, _ := id.NewUUIDv7At(now)
	projectID, _ := id.NewUUIDv7At(now.Add(time.Second))

	decision, err := NewProjectDecision(decisionID, ProjectDecisionCreateParams{
		ProjectID:    projectID,
		Title:        "Storage choice",
		Context:      "Local-first product",
		Decision:     "Use SQLite",
		Rationale:    "Reliable embedded storage",
		Consequences: "Each device owns its local database",
	}, now)

	if err != nil {
		t.Fatal(err)
	}

	if err := decision.Update(ProjectDecisionUpdateParams{
		Title:        "Storage choice",
		Context:      "Updated context",
		Decision:     "Use SQLCipher",
		Rationale:    "Protect local data",
		Consequences: "Key management is required",
	}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if decision.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", decision.Revision())
	}

	if err := decision.Archive(now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if !decision.IsArchived() || decision.Revision() != 3 {
		t.Fatal("Project decision archive state or revision was not updated")
	}

	if err := decision.Restore(now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if decision.IsArchived() || decision.Revision() != 4 {
		t.Fatal("Project decision restore state or revision was not updated")
	}
}
