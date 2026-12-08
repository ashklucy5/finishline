package proposals

import "time"

const (
	ReviewStatusApproved ReviewStatus    = "approved"
	ReviewEventApproved  ReviewEventKind = "proposal_approved"
)

type MarkApprovedCommand struct {
	ExpectedRevision int64
	OccurredAt       time.Time
	Actor            string
}

// MarkApproved creates a new immutable review snapshot after canonical
// approval has been successfully prepared by the approval workflow.
func (review *ProposalReview) MarkApproved(
	command MarkApprovedCommand,
) (*ProposalReview, error) {
	if review == nil || review.proposal == nil {
		return nil, ErrInvalidReview
	}

	if review.status != ReviewStatusReadyForApproval {
		return nil, ErrReviewClosed
	}

	if command.ExpectedRevision < 1 ||
		command.ExpectedRevision != review.proposal.Revision() {
		return nil, ErrStaleProposalRevision
	}

	actor, occurredAt, err := review.validateEventInput(
		command.Actor,
		command.OccurredAt,
	)
	if err != nil {
		return nil, err
	}

	next := review.clone()
	next.status = ReviewStatusApproved

	next.events = append(next.events, ReviewEvent{
		Sequence:         int64(len(next.events) + 1),
		Kind:             ReviewEventApproved,
		ProposalRevision: review.proposal.Revision(),
		OccurredAt:       occurredAt,
		Actor:            actor,
		Summary:          "Proposal approved and canonical records committed",
	})

	return next, nil
}
