package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newMilestoneTestIDs(t *testing.T) (id.UUID, id.UUID) {
	t.Helper()

	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	milestoneID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	projectID, err := id.NewUUIDv7At(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	return milestoneID, projectID
}

func TestNewMilestone(t *testing.T) {
	milestoneID, projectID := newMilestoneTestIDs(t)

	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	target := time.Date(2027, 1, 15, 18, 0, 0, 0, time.FixedZone("UTC+6", 6*3600))

	milestone, err := NewMilestone(
		milestoneID,
		MilestoneCreateParams{
			ProjectID:   projectID,
			Title:       "  First milestone  ",
			Description: "  Initial project checkpoint  ",
			TargetAt:    &target,
			Sequence:    1,
		},
		now,
	)
	if err != nil {
		t.Fatalf("create milestone: %v", err)
	}

	if milestone.ID() != milestoneID || milestone.ProjectID() != projectID {
		t.Fatal("milestone identifiers were not preserved")
	}
	if milestone.Title() != "First milestone" {
		t.Fatalf("title = %q", milestone.Title())
	}
	if milestone.Description() != "Initial project checkpoint" {
		t.Fatalf("description = %q", milestone.Description())
	}
	if milestone.Sequence() != 1 {
		t.Fatalf("sequence = %d, want 1", milestone.Sequence())
	}
	if milestone.Status() != MilestoneStatusPlanned {
		t.Fatalf("status = %q, want planned", milestone.Status())
	}
	if milestone.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", milestone.Revision())
	}
	if milestone.TargetAt() == nil ||
		!milestone.TargetAt().Equal(target.UTC()) {
		t.Fatal("target timestamp was not normalized to UTC")
	}
}

func TestNewMilestoneRejectsInvalidInputs(t *testing.T) {
	milestoneID, projectID := newMilestoneTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		id     id.UUID
		params MilestoneCreateParams
		now    time.Time
		want   error
	}{
		{
			name: "invalid milestone ID",
			id:   id.UUID{},
			params: MilestoneCreateParams{
				ProjectID: projectID,
				Title:     "Milestone",
			},
			now:  now,
			want: ErrInvalidMilestoneID,
		},
		{
			name: "invalid project ID",
			id:   milestoneID,
			params: MilestoneCreateParams{
				Title: "Milestone",
			},
			now:  now,
			want: ErrInvalidMilestoneProjectID,
		},
		{
			name: "empty title",
			id:   milestoneID,
			params: MilestoneCreateParams{
				ProjectID: projectID,
				Title:     "   ",
			},
			now:  now,
			want: ErrMilestoneTitleRequired,
		},
		{
			name: "zero timestamp",
			id:   milestoneID,
			params: MilestoneCreateParams{
				ProjectID: projectID,
				Title:     "Milestone",
			},
			want: ErrInvalidMilestoneTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewMilestone(
				test.id,
				test.params,
				test.now,
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestMilestoneUpdateDetailsAndRevision(t *testing.T) {
	milestoneID, projectID := newMilestoneTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	milestone, err := NewMilestone(
		milestoneID,
		MilestoneCreateParams{
			ProjectID: projectID,
			Title:     "Initial milestone",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := milestone.UpdateDetails(
		MilestoneUpdateParams{
			Title:       "  Updated milestone  ",
			Description: "  Updated description  ",
			Sequence:    2,
		},
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if milestone.Title() != "Updated milestone" ||
		milestone.Description() != "Updated description" ||
		milestone.Sequence() != 2 {
		t.Fatal("milestone details were not updated")
	}
	if milestone.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", milestone.Revision())
	}

	if err := milestone.UpdateDetails(
		MilestoneUpdateParams{
			Title:       "Updated milestone",
			Description: "Updated description",
			Sequence:    2,
		},
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if milestone.Revision() != 2 {
		t.Fatal("no-op update should not increment revision")
	}
}

func TestMilestoneStatusTransitions(t *testing.T) {
	tests := []struct {
		from MilestoneStatus
		to   MilestoneStatus
		want bool
	}{
		{MilestoneStatusPlanned, MilestoneStatusInProgress, true},
		{MilestoneStatusPlanned, MilestoneStatusCompleted, true},
		{MilestoneStatusPlanned, MilestoneStatusMissed, true},
		{MilestoneStatusPlanned, MilestoneStatusCancelled, true},
		{MilestoneStatusInProgress, MilestoneStatusCompleted, true},
		{MilestoneStatusCompleted, MilestoneStatusInProgress, true},
		{MilestoneStatusMissed, MilestoneStatusPlanned, true},
		{MilestoneStatusCancelled, MilestoneStatusPlanned, true},
		{MilestoneStatusCancelled, MilestoneStatusCompleted, false},
		{"unknown", MilestoneStatusPlanned, false},
	}

	for _, test := range tests {
		if got := CanTransitionMilestone(test.from, test.to); got != test.want {
			t.Errorf(
				"CanTransitionMilestone(%q, %q) = %t, want %t",
				test.from,
				test.to,
				got,
				test.want,
			)
		}
	}
}

func TestMilestoneChangeStatus(t *testing.T) {
	milestoneID, projectID := newMilestoneTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	milestone, err := NewMilestone(
		milestoneID,
		MilestoneCreateParams{
			ProjectID: projectID,
			Title:     "Status test",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := milestone.ChangeStatus(
		MilestoneStatusInProgress,
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := milestone.ChangeStatus(
		MilestoneStatusCompleted,
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if milestone.Status() != MilestoneStatusCompleted {
		t.Fatalf("status = %q, want completed", milestone.Status())
	}
	if milestone.Revision() != 3 {
		t.Fatalf("revision = %d, want 3", milestone.Revision())
	}

	if err := milestone.ChangeStatus(
		MilestoneStatusCancelled,
		now.Add(3*time.Minute),
	); !errors.Is(err, ErrInvalidMilestoneTransition) {
		t.Fatalf("got %v, want invalid transition", err)
	}
}

func TestMilestoneArchiveAndRestore(t *testing.T) {
	milestoneID, projectID := newMilestoneTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	milestone, err := NewMilestone(
		milestoneID,
		MilestoneCreateParams{
			ProjectID: projectID,
			Title:     "Archive test",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := milestone.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if !milestone.IsArchived() || milestone.Revision() != 2 {
		t.Fatal("milestone archive state or revision is incorrect")
	}

	if err := milestone.ChangeStatus(
		MilestoneStatusCompleted,
		now.Add(2*time.Minute),
	); !errors.Is(err, ErrMilestoneArchived) {
		t.Fatalf("got %v, want ErrMilestoneArchived", err)
	}

	if err := milestone.Restore(now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if milestone.IsArchived() || milestone.Revision() != 3 {
		t.Fatal("milestone restore state or revision is incorrect")
	}
}

func TestMilestoneSnapshotReconstitution(t *testing.T) {
	milestoneID, projectID := newMilestoneTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	original, err := NewMilestone(
		milestoneID,
		MilestoneCreateParams{
			ProjectID:   projectID,
			Title:       "Snapshot test",
			Description: "Snapshot description",
			Sequence:    4,
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteMilestone(original.Snapshot())
	if err != nil {
		t.Fatalf("reconstitute milestone: %v", err)
	}

	if restored.ID() != original.ID() ||
		restored.ProjectID() != original.ProjectID() ||
		restored.Title() != original.Title() ||
		restored.Revision() != original.Revision() {
		t.Fatal("reconstituted milestone differs from original")
	}

	snapshot := original.Snapshot()
	snapshot.Status = "invalid"

	if _, err := ReconstituteMilestone(snapshot); !errors.Is(
		err,
		ErrInvalidMilestoneStatus,
	) {
		t.Fatalf("got %v, want ErrInvalidMilestoneStatus", err)
	}
}
