package proposals

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func reviewBatch410Time() time.Time {
	return time.Date(
		2026, time.December, 8,
		10, 0, 0, 0, time.UTC,
	)
}

func reviewBatch410String(value string) *string {
	return &value
}

func reviewBatch410Proposal(t *testing.T) *Proposal {
	t.Helper()

	now := reviewBatch410Time()

	proposalID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	draft, err := decomposition.NewDecomposer().DecomposeFromOutline(
		decomposition.Objective{
			Title:       "Prepare a community workshop",
			Description: "Plan and deliver a practical community workshop.",
		},
		decomposition.Outline{
			WorkItems: []templates.WorkItemTemplate{
				{
					ID:       "planning",
					Kind:     templates.WorkItemKindMilestone,
					Title:    "Planning",
					Position: 0,
				},
				{
					ID:            "define-topic",
					Kind:          templates.WorkItemKindTask,
					Title:         "Define the workshop topic",
					ParentID:      "planning",
					Position:      0,
					ActivityLevel: templates.ActivityLevelRecommended,
				},
			},
		},
		nil,
	)
	if err != nil {
		t.Fatalf("DecomposeFromOutline() error: %v", err)
	}

	proposal, err := NewProposal(ProposalParams{
		ID:        proposalID,
		CreatedAt: now,
		Draft:     draft,
	})
	if err != nil {
		t.Fatalf("NewProposal() error: %v", err)
	}

	return proposal
}

func reviewBatch410Session(t *testing.T) *ProposalReview {
	t.Helper()

	review, err := NewProposalReview(
		reviewBatch410Proposal(t),
		StartReviewParams{
			StartedAt: reviewBatch410Time().Add(time.Minute),
			Actor:     "user",
		},
	)
	if err != nil {
		t.Fatalf("NewProposalReview() error: %v", err)
	}

	return review
}

func TestProposalReviewInspectReturnsProposalAndHistory(t *testing.T) {
	view := reviewBatch410Session(t).Inspect()

	if view.Status != ReviewStatusPending ||
		view.Proposal.Revision != 1 {
		t.Fatalf("unexpected review state: %#v", view)
	}

	if len(view.Proposal.Milestones) != 1 ||
		len(view.Proposal.Tasks) != 1 {
		t.Fatal("inspection did not return the full proposal")
	}

	if len(view.Events) != 1 ||
		view.Events[0].Kind != ReviewEventStarted {
		t.Fatalf("unexpected review events: %#v", view.Events)
	}
}

func TestProposalReviewEditCreatesNewImmutableRevision(t *testing.T) {
	review := reviewBatch410Session(t)
	original := review.Inspect()

	next, err := review.Edit(EditProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       reviewBatch410Time().Add(2 * time.Minute),
		Actor:            "user",

		Objective: &ObjectivePatch{
			Title: reviewBatch410String(
				"Prepare a public learning workshop",
			),
		},

		AddMilestones: []Milestone{
			{
				LocalID:  "delivery",
				Title:    "Delivery",
				Sequence: 1,
			},
		},

		UpdateTasks: []TaskPatch{
			{
				LocalID: "define-topic",
				Title: reviewBatch410String(
					"Confirm the workshop topic",
				),
				MilestoneLocalID: reviewBatch410String("delivery"),
			},
		},

		AddTasks: []Task{
			{
				LocalID:          "prepare-materials",
				Title:            "Prepare workshop materials",
				MilestoneLocalID: "delivery",
				Position:         1,
				ActivityLevel:    templates.ActivityLevelOptional,
			},
		},
	})
	if err != nil {
		t.Fatalf("Edit() error: %v", err)
	}

	view := next.Inspect()

	if view.Status != ReviewStatusPending ||
		view.Proposal.Revision != 2 {
		t.Fatalf("unexpected edited review state: %#v", view)
	}

	if view.Proposal.Objective.Title !=
		"Prepare a public learning workshop" ||
		len(view.Proposal.Milestones) != 2 ||
		len(view.Proposal.Tasks) != 2 {
		t.Fatal("proposal changes were not applied")
	}

	if view.Proposal.Tasks[0].MilestoneLocalID != "delivery" {
		t.Fatal("task milestone assignment was not updated")
	}

	if len(view.Events) != 2 ||
		view.Events[1].Kind != ReviewEventEdited ||
		view.Events[1].ProposalRevision != 2 ||
		len(view.Events[1].ChangedItemIDs) != 4 {
		t.Fatalf(
			"edit history was not recorded correctly: %#v",
			view.Events,
		)
	}

	if original.Proposal.Revision != 1 ||
		original.Proposal.Objective.Title !=
			"Prepare a community workshop" ||
		len(original.Proposal.Milestones) != 1 ||
		len(original.Proposal.Tasks) != 1 {
		t.Fatal("editing changed the original review snapshot")
	}
}

func TestProposalReviewEditRejectsStaleNoOpAndInvalidChanges(t *testing.T) {
	review := reviewBatch410Session(t)

	base := EditProposalCommand{
		OccurredAt: reviewBatch410Time().Add(2 * time.Minute),
		Actor:      "user",
		Objective: &ObjectivePatch{
			Title: reviewBatch410String("Updated title"),
		},
	}

	stale := base
	stale.ExpectedRevision = 2

	if _, err := review.Edit(stale); !errors.Is(
		err,
		ErrStaleProposalRevision,
	) {
		t.Fatalf("stale edit error = %v", err)
	}

	empty := EditProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       base.OccurredAt,
		Actor:            "user",
	}

	if _, err := review.Edit(empty); !errors.Is(
		err,
		ErrEmptyProposalEdit,
	) {
		t.Fatalf("empty edit error = %v", err)
	}

	noOp := base
	noOp.ExpectedRevision = 1
	noOp.Objective = &ObjectivePatch{
		Title: reviewBatch410String(
			"Prepare a community workshop",
		),
	}

	if _, err := review.Edit(noOp); !errors.Is(
		err,
		ErrEmptyProposalEdit,
	) {
		t.Fatalf("no-op edit error = %v", err)
	}

	unknownFact := []string{"unknown.fact"}

	invalid := EditProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       base.OccurredAt,
		Actor:            "user",
		UpdateTasks: []TaskPatch{
			{
				LocalID:  "define-topic",
				FactKeys: &unknownFact,
			},
		},
	}

	if _, err := review.Edit(invalid); !errors.Is(
		err,
		ErrInvalidProposalEdit,
	) {
		t.Fatalf("invalid fact reference error = %v", err)
	}
}

func TestProposalReviewCanReassignTaskBeforeRemovingMilestone(t *testing.T) {
	review := reviewBatch410Session(t)

	next, err := review.Edit(EditProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       reviewBatch410Time().Add(2 * time.Minute),
		Actor:            "user",

		AddMilestones: []Milestone{
			{
				LocalID:  "delivery",
				Title:    "Delivery",
				Sequence: 0,
			},
		},

		UpdateTasks: []TaskPatch{
			{
				LocalID:          "define-topic",
				MilestoneLocalID: reviewBatch410String("delivery"),
			},
		},

		RemoveMilestoneIDs: []string{"planning"},
	})
	if err != nil {
		t.Fatalf("Edit() error: %v", err)
	}

	view := next.Inspect()

	if len(view.Proposal.Milestones) != 1 ||
		view.Proposal.Milestones[0].LocalID != "delivery" ||
		view.Proposal.Tasks[0].MilestoneLocalID != "delivery" {
		t.Fatal("milestone replacement did not preserve task relationships")
	}
}

func TestProposalReviewRejectsOrphanedTasksAndDuplicatePositions(t *testing.T) {
	review := reviewBatch410Session(t)

	removeParent := EditProposalCommand{
		ExpectedRevision:   1,
		OccurredAt:         reviewBatch410Time().Add(2 * time.Minute),
		Actor:              "user",
		RemoveMilestoneIDs: []string{"planning"},
	}

	if _, err := review.Edit(removeParent); !errors.Is(
		err,
		ErrInvalidProposalEdit,
	) {
		t.Fatalf("orphaned task error = %v", err)
	}

	duplicatePosition := EditProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       removeParent.OccurredAt,
		Actor:            "user",
		AddTasks: []Task{
			{
				LocalID:          "second-task",
				Title:            "Second task",
				MilestoneLocalID: "planning",
				Position:         0,
				ActivityLevel:    templates.ActivityLevelOptional,
			},
		},
	}

	if _, err := review.Edit(duplicatePosition); !errors.Is(
		err,
		ErrInvalidProposalEdit,
	) {
		t.Fatalf("duplicate task position error = %v", err)
	}
}

func TestProposalReviewRejectIsTerminal(t *testing.T) {
	review := reviewBatch410Session(t)

	rejected, err := review.Reject(RejectProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       reviewBatch410Time().Add(2 * time.Minute),
		Actor:            "user",
		Reason:           "The proposed scope does not match the intended outcome.",
	})
	if err != nil {
		t.Fatalf("Reject() error: %v", err)
	}

	if rejected.Status() != ReviewStatusRejected ||
		review.Status() != ReviewStatusPending {
		t.Fatal("rejection changed the wrong review session")
	}

	_, err = rejected.Edit(EditProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       reviewBatch410Time().Add(3 * time.Minute),
		Actor:            "user",
		Objective: &ObjectivePatch{
			Title: reviewBatch410String("Changed"),
		},
	})

	if !errors.Is(err, ErrReviewClosed) {
		t.Fatalf("edit after rejection error = %v", err)
	}
}

func TestProposalReviewReadyForApprovalDoesNotCommitCanonicalData(t *testing.T) {
	proposal := reviewBatch410Proposal(t)

	review, err := NewProposalReview(
		proposal,
		StartReviewParams{
			StartedAt: reviewBatch410Time().Add(time.Minute),
			Actor:     "user",
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	ready, err := review.MarkReadyForApproval(
		ReadyForApprovalCommand{
			ExpectedRevision: 1,
			OccurredAt:       reviewBatch410Time().Add(2 * time.Minute),
			Actor:            "user",
		},
	)
	if err != nil {
		t.Fatalf("MarkReadyForApproval() error: %v", err)
	}

	if ready.Status() != ReviewStatusReadyForApproval ||
		ready.Proposal().Revision() != 1 {
		t.Fatal("review completion returned an unexpected state")
	}

	if review.Status() != ReviewStatusPending ||
		proposal.Document().Revision != 1 {
		t.Fatal("review completion changed the original review or proposal")
	}
}

func TestProposalReviewInspectionReturnsDefensiveCopies(t *testing.T) {
	review := reviewBatch410Session(t)

	view := review.Inspect()
	view.Proposal.Objective.Title = "Tampered"
	view.Proposal.Tasks[0].Title = "Tampered"
	view.Events[0].Summary = "Tampered"

	again := review.Inspect()

	if again.Proposal.Objective.Title !=
		"Prepare a community workshop" ||
		again.Proposal.Tasks[0].Title !=
			"Define the workshop topic" ||
		again.Events[0].Summary != "Proposal review started" {
		t.Fatal("inspection returned mutable internal state")
	}
}

func TestProposalReviewValidatesActorAndTimestamp(t *testing.T) {
	review := reviewBatch410Session(t)

	command := EditProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       reviewBatch410Time().Add(2 * time.Minute),
		Actor:            " ",
		Objective: &ObjectivePatch{
			Title: reviewBatch410String("Updated title"),
		},
	}

	if _, err := review.Edit(command); !errors.Is(
		err,
		ErrInvalidReviewActor,
	) {
		t.Fatalf("invalid actor error = %v", err)
	}

	command.Actor = "user"
	command.OccurredAt = reviewBatch410Time()

	if _, err := review.Edit(command); !errors.Is(
		err,
		ErrInvalidReviewTimestamp,
	) {
		t.Fatalf("out-of-order timestamp error = %v", err)
	}
}

func TestProposalReviewRejectRequiresReason(t *testing.T) {
	review := reviewBatch410Session(t)

	_, err := review.Reject(RejectProposalCommand{
		ExpectedRevision: 1,
		OccurredAt:       reviewBatch410Time().Add(2 * time.Minute),
		Actor:            "user",
	})

	if !errors.Is(err, ErrInvalidRejectionReason) {
		t.Fatalf("missing rejection reason error = %v", err)
	}
}
