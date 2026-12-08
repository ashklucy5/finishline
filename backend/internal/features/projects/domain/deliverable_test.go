package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newDeliverableTestIDs(
	t *testing.T,
) (id.UUID, id.UUID, id.UUID) {
	t.Helper()

	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	deliverableID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	projectID, err := id.NewUUIDv7At(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	milestoneID, err := id.NewUUIDv7At(now.Add(2 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	return deliverableID, projectID, milestoneID
}

func TestNewDeliverableWithoutMilestone(t *testing.T) {
	deliverableID, projectID, _ := newDeliverableTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	deliverable, err := NewDeliverable(
		deliverableID,
		DeliverableCreateParams{
			ProjectID:          projectID,
			Title:              "  Final report  ",
			AcceptanceCriteria: "  Report reviewed and approved  ",
		},
		now,
	)
	if err != nil {
		t.Fatalf("create deliverable: %v", err)
	}

	if deliverable.ID() != deliverableID ||
		deliverable.ProjectID() != projectID {
		t.Fatal("deliverable identifiers were not preserved")
	}
	if deliverable.Title() != "Final report" {
		t.Fatalf("title = %q", deliverable.Title())
	}
	if deliverable.AcceptanceCriteria() != "Report reviewed and approved" {
		t.Fatalf("acceptance criteria = %q", deliverable.AcceptanceCriteria())
	}
	if deliverable.MilestoneID() != nil {
		t.Fatal("milestone should be optional")
	}
	if deliverable.Status() != DeliverableStatusPlanned {
		t.Fatalf("status = %q, want planned", deliverable.Status())
	}
	if deliverable.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", deliverable.Revision())
	}
}

func TestNewDeliverableWithMilestone(t *testing.T) {
	deliverableID, projectID, milestoneID := newDeliverableTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	deliverable, err := NewDeliverable(
		deliverableID,
		DeliverableCreateParams{
			ProjectID:          projectID,
			MilestoneID:        &milestoneID,
			Title:              "Research report",
			AcceptanceCriteria: "Contains methodology and results",
		},
		now,
	)
	if err != nil {
		t.Fatalf("create deliverable: %v", err)
	}

	if deliverable.MilestoneID() == nil ||
		*deliverable.MilestoneID() != milestoneID {
		t.Fatal("milestone association was not preserved")
	}
}

func TestNewDeliverableRejectsInvalidInputs(t *testing.T) {
	deliverableID, projectID, _ := newDeliverableTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	zeroMilestoneID := id.UUID{}

	tests := []struct {
		name   string
		id     id.UUID
		params DeliverableCreateParams
		now    time.Time
		want   error
	}{
		{
			name: "invalid deliverable ID",
			params: DeliverableCreateParams{
				ProjectID: projectID,
				Title:     "Deliverable",
			},
			now:  now,
			want: ErrInvalidDeliverableID,
		},
		{
			name: "invalid project ID",
			id:   deliverableID,
			params: DeliverableCreateParams{
				Title: "Deliverable",
			},
			now:  now,
			want: ErrInvalidDeliverableProjectID,
		},
		{
			name: "empty title",
			id:   deliverableID,
			params: DeliverableCreateParams{
				ProjectID: projectID,
				Title:     "  ",
			},
			now:  now,
			want: ErrDeliverableTitleRequired,
		},
		{
			name: "zero milestone ID",
			id:   deliverableID,
			params: DeliverableCreateParams{
				ProjectID:   projectID,
				Title:       "Deliverable",
				MilestoneID: &zeroMilestoneID,
			},
			now:  now,
			want: ErrInvalidDeliverableMilestoneID,
		},
		{
			name: "zero timestamp",
			id:   deliverableID,
			params: DeliverableCreateParams{
				ProjectID: projectID,
				Title:     "Deliverable",
			},
			want: ErrInvalidDeliverableTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewDeliverable(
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

func TestDeliverableUpdateDetails(t *testing.T) {
	deliverableID, projectID, milestoneID := newDeliverableTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	deliverable, err := NewDeliverable(
		deliverableID,
		DeliverableCreateParams{
			ProjectID: projectID,
			Title:     "Initial deliverable",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := deliverable.UpdateDetails(
		DeliverableUpdateParams{
			MilestoneID:        &milestoneID,
			Title:              "  Updated deliverable  ",
			AcceptanceCriteria: "  Final review completed  ",
		},
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if deliverable.Title() != "Updated deliverable" ||
		deliverable.AcceptanceCriteria() != "Final review completed" {
		t.Fatal("deliverable details were not updated")
	}
	if deliverable.MilestoneID() == nil ||
		*deliverable.MilestoneID() != milestoneID {
		t.Fatal("milestone association was not updated")
	}
	if deliverable.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", deliverable.Revision())
	}

	if err := deliverable.UpdateDetails(
		DeliverableUpdateParams{
			MilestoneID:        &milestoneID,
			Title:              "Updated deliverable",
			AcceptanceCriteria: "Final review completed",
		},
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if deliverable.Revision() != 2 {
		t.Fatal("no-op update should not increment revision")
	}
}

func TestDeliverableStatusTransitions(t *testing.T) {
	tests := []struct {
		from DeliverableStatus
		to   DeliverableStatus
		want bool
	}{
		{DeliverableStatusPlanned, DeliverableStatusInProgress, true},
		{DeliverableStatusPlanned, DeliverableStatusAccepted, true},
		{DeliverableStatusPlanned, DeliverableStatusRejected, true},
		{DeliverableStatusInProgress, DeliverableStatusAccepted, true},
		{DeliverableStatusAccepted, DeliverableStatusInProgress, true},
		{DeliverableStatusRejected, DeliverableStatusPlanned, true},
		{DeliverableStatusAccepted, DeliverableStatusRejected, false},
		{"invalid", DeliverableStatusPlanned, false},
	}

	for _, test := range tests {
		if got := CanTransitionDeliverable(test.from, test.to); got != test.want {
			t.Errorf(
				"CanTransitionDeliverable(%q, %q) = %t, want %t",
				test.from,
				test.to,
				got,
				test.want,
			)
		}
	}
}

func TestDeliverableAcceptanceIsExplicit(t *testing.T) {
	deliverableID, projectID, _ := newDeliverableTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	deliverable, err := NewDeliverable(
		deliverableID,
		DeliverableCreateParams{
			ProjectID:          projectID,
			Title:              "Final submission",
			AcceptanceCriteria: "All required sections submitted",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if deliverable.Status() != DeliverableStatusPlanned {
		t.Fatal("new deliverable should not be accepted automatically")
	}

	if err := deliverable.ChangeStatus(
		DeliverableStatusInProgress,
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if err := deliverable.ChangeStatus(
		DeliverableStatusAccepted,
		now.Add(2*time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if deliverable.Status() != DeliverableStatusAccepted {
		t.Fatal("explicit acceptance was not recorded")
	}
	if deliverable.Revision() != 3 {
		t.Fatalf("revision = %d, want 3", deliverable.Revision())
	}

	if err := deliverable.ChangeStatus(
		DeliverableStatusInProgress,
		now.Add(3*time.Minute),
	); err != nil {
		t.Fatalf("reopen accepted deliverable: %v", err)
	}
}

func TestDeliverableArchiveAndRestore(t *testing.T) {
	deliverableID, projectID, _ := newDeliverableTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	deliverable, err := NewDeliverable(
		deliverableID,
		DeliverableCreateParams{
			ProjectID: projectID,
			Title:     "Archive test",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := deliverable.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if !deliverable.IsArchived() || deliverable.Revision() != 2 {
		t.Fatal("deliverable archive state is incorrect")
	}

	if err := deliverable.ChangeStatus(
		DeliverableStatusAccepted,
		now.Add(2*time.Minute),
	); !errors.Is(err, ErrDeliverableArchived) {
		t.Fatalf("got %v, want ErrDeliverableArchived", err)
	}

	if err := deliverable.Restore(now.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if deliverable.IsArchived() || deliverable.Revision() != 3 {
		t.Fatal("deliverable restore state is incorrect")
	}
}

func TestDeliverableSnapshotReconstitution(t *testing.T) {
	deliverableID, projectID, milestoneID := newDeliverableTestIDs(t)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	original, err := NewDeliverable(
		deliverableID,
		DeliverableCreateParams{
			ProjectID:          projectID,
			MilestoneID:        &milestoneID,
			Title:              "Snapshot test",
			AcceptanceCriteria: "Snapshot criteria",
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := ReconstituteDeliverable(original.Snapshot())
	if err != nil {
		t.Fatalf("reconstitute deliverable: %v", err)
	}

	if restored.ID() != original.ID() ||
		restored.ProjectID() != original.ProjectID() ||
		restored.Title() != original.Title() ||
		restored.Revision() != original.Revision() {
		t.Fatal("reconstituted deliverable differs from original")
	}

	if restored.MilestoneID() == nil ||
		*restored.MilestoneID() != milestoneID {
		t.Fatal("reconstituted milestone ID was not preserved")
	}

	snapshot := original.Snapshot()
	snapshot.Status = "invalid"

	if _, err := ReconstituteDeliverable(snapshot); !errors.Is(
		err,
		ErrInvalidDeliverableStatus,
	) {
		t.Fatalf("got %v, want ErrInvalidDeliverableStatus", err)
	}
}
