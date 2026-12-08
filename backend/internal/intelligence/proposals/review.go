package proposals

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidReview          = errors.New("invalid proposal review")
	ErrInvalidReviewTimestamp = errors.New("invalid proposal review timestamp")
	ErrInvalidReviewActor     = errors.New("invalid proposal review actor")
	ErrStaleProposalRevision  = errors.New("proposal revision is stale")
	ErrReviewClosed           = errors.New("proposal review is closed")
	ErrEmptyProposalEdit      = errors.New("proposal edit contains no changes")
	ErrInvalidProposalEdit    = errors.New("invalid proposal edit")
	ErrInvalidRejectionReason = errors.New("invalid proposal rejection reason")
)

type ReviewStatus string

const (
	ReviewStatusPending          ReviewStatus = "pending_review"
	ReviewStatusReadyForApproval ReviewStatus = "ready_for_approval"
	ReviewStatusRejected         ReviewStatus = "rejected"
)

type ReviewEventKind string

const (
	ReviewEventStarted          ReviewEventKind = "review_started"
	ReviewEventEdited           ReviewEventKind = "proposal_edited"
	ReviewEventReadyForApproval ReviewEventKind = "ready_for_approval"
	ReviewEventRejected         ReviewEventKind = "proposal_rejected"
)

type ReviewEvent struct {
	Sequence         int64           `json:"sequence"`
	Kind             ReviewEventKind `json:"kind"`
	ProposalRevision int64           `json:"proposal_revision"`
	OccurredAt       time.Time       `json:"occurred_at"`
	Actor            string          `json:"actor"`
	Summary          string          `json:"summary"`
	Reason           string          `json:"reason,omitempty"`
	ChangedItemIDs   []string        `json:"changed_item_ids,omitempty"`
}

type ReviewView struct {
	Status   ReviewStatus     `json:"status"`
	Proposal ProposalDocument `json:"proposal"`
	Events   []ReviewEvent    `json:"events"`
}

type StartReviewParams struct {
	StartedAt time.Time
	Actor     string
}

// ProposalReview is an immutable, in-memory review session.
// Each operation returns a new session and preserves the previous one.
// Persistence is deliberately deferred to the proposal repository batch.
type ProposalReview struct {
	proposal *Proposal
	status   ReviewStatus
	events   []ReviewEvent
}

func NewProposalReview(
	proposal *Proposal,
	params StartReviewParams,
) (*ProposalReview, error) {
	if proposal == nil {
		return nil, ErrInvalidReview
	}

	if params.StartedAt.IsZero() {
		return nil, ErrInvalidReviewTimestamp
	}

	actor, err := normalizeReviewActor(params.Actor)
	if err != nil {
		return nil, err
	}

	document := proposal.Document()

	if params.StartedAt.Before(document.CreatedAt) {
		return nil, ErrInvalidReviewTimestamp
	}

	if err := validateReviewDocument(document); err != nil {
		return nil, err
	}

	snapshot := &Proposal{
		document: cloneDocument(document),
	}

	return &ProposalReview{
		proposal: snapshot,
		status:   ReviewStatusPending,
		events: []ReviewEvent{
			{
				Sequence:         1,
				Kind:             ReviewEventStarted,
				ProposalRevision: document.Revision,
				OccurredAt:       params.StartedAt.UTC(),
				Actor:            actor,
				Summary:          "Proposal review started",
			},
		},
	}, nil
}

// Inspect returns a defensive copy of the proposal and review history.
func (review *ProposalReview) Inspect() ReviewView {
	if review == nil || review.proposal == nil {
		return ReviewView{}
	}

	return ReviewView{
		Status:   review.status,
		Proposal: review.proposal.Document(),
		Events:   cloneReviewEvents(review.events),
	}
}

// Proposal returns a defensive copy of the current proposal.
func (review *ProposalReview) Proposal() *Proposal {
	if review == nil || review.proposal == nil {
		return nil
	}

	return &Proposal{
		document: review.proposal.Document(),
	}
}

func (review *ProposalReview) Status() ReviewStatus {
	if review == nil {
		return ""
	}

	return review.status
}

// Reject records a terminal rejection without modifying the original proposal.
func (review *ProposalReview) Reject(
	command RejectProposalCommand,
) (*ProposalReview, error) {
	if err := review.ensurePending(command.ExpectedRevision); err != nil {
		return nil, err
	}

	actor, occurredAt, err := review.validateEventInput(
		command.Actor,
		command.OccurredAt,
	)
	if err != nil {
		return nil, err
	}

	reason := strings.TrimSpace(command.Reason)

	if reason == "" || len([]rune(reason)) > 1000 {
		return nil, ErrInvalidRejectionReason
	}

	next := review.clone()
	next.status = ReviewStatusRejected

	next.events = append(next.events, ReviewEvent{
		Sequence:         int64(len(next.events) + 1),
		Kind:             ReviewEventRejected,
		ProposalRevision: review.proposal.Revision(),
		OccurredAt:       occurredAt,
		Actor:            actor,
		Summary:          "Proposal rejected during review",
		Reason:           reason,
	})

	return next, nil
}

// MarkReadyForApproval completes review but does not approve or persist
// canonical records. Batch 4.11 owns the actual approval and commit.
func (review *ProposalReview) MarkReadyForApproval(
	command ReadyForApprovalCommand,
) (*ProposalReview, error) {
	if err := review.ensurePending(command.ExpectedRevision); err != nil {
		return nil, err
	}

	actor, occurredAt, err := review.validateEventInput(
		command.Actor,
		command.OccurredAt,
	)
	if err != nil {
		return nil, err
	}

	next := review.clone()
	next.status = ReviewStatusReadyForApproval

	next.events = append(next.events, ReviewEvent{
		Sequence:         int64(len(next.events) + 1),
		Kind:             ReviewEventReadyForApproval,
		ProposalRevision: review.proposal.Revision(),
		OccurredAt:       occurredAt,
		Actor:            actor,
		Summary:          "Proposal review completed; ready for approval workflow",
	})

	return next, nil
}

func (review *ProposalReview) ensurePending(
	expectedRevision int64,
) error {
	if review == nil || review.proposal == nil || review.status == "" {
		return ErrInvalidReview
	}

	if review.status != ReviewStatusPending {
		return ErrReviewClosed
	}

	if expectedRevision < 1 ||
		expectedRevision != review.proposal.Revision() {
		return ErrStaleProposalRevision
	}

	return nil
}

func (review *ProposalReview) validateEventInput(
	actor string,
	occurredAt time.Time,
) (string, time.Time, error) {
	actor, err := normalizeReviewActor(actor)
	if err != nil {
		return "", time.Time{}, err
	}

	if occurredAt.IsZero() {
		return "", time.Time{}, ErrInvalidReviewTimestamp
	}

	if len(review.events) > 0 &&
		occurredAt.Before(review.events[len(review.events)-1].OccurredAt) {
		return "", time.Time{}, ErrInvalidReviewTimestamp
	}

	return actor, occurredAt.UTC(), nil
}

func normalizeReviewActor(actor string) (string, error) {
	actor = strings.TrimSpace(actor)

	if actor == "" || len([]rune(actor)) > 128 {
		return "", ErrInvalidReviewActor
	}

	return actor, nil
}

func (review *ProposalReview) clone() *ProposalReview {
	return &ProposalReview{
		proposal: &Proposal{
			document: review.proposal.Document(),
		},
		status: review.status,
		events: cloneReviewEvents(review.events),
	}
}

func cloneReviewEvents(events []ReviewEvent) []ReviewEvent {
	result := append([]ReviewEvent(nil), events...)

	for i := range result {
		result[i].ChangedItemIDs = append(
			[]string(nil),
			events[i].ChangedItemIDs...,
		)
	}

	return result
}
