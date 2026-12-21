package cognitive

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrProposalNotFound = errors.New(
		"cognitive proposal not found",
	)

	ErrProposalAlreadyDecided = errors.New(
		"cognitive proposal already has a different decision",
	)

	ErrProposalCorrupt = errors.New(
		"persisted cognitive proposal is corrupt",
	)

	ErrDecisionNotFound = errors.New(
		"cognitive proposal decision not found",
	)
)

// PendingProposal preserves stale proposals for inspection while preventing
// the UI from presenting them as actionable. DecideProposal closes a stale
// record so it no longer appears in the pending queue.
type PendingProposal struct {
	Proposal Proposal
	Stale    bool
}

// DecisionResult reports the durable receipt. AlreadyDecided is true only
// when an identical command is retried after its first transaction committed.
type DecisionResult struct {
	Receipt        DecisionReceipt
	AlreadyDecided bool
}

// ProposalRepository owns durable proposal state and human-decision commits.
// DecideProposal must atomically append an approved HistoryEntry (if any),
// insert its receipt and close the pending proposal.
type ProposalRepository interface {
	SaveProposal(
		ctx context.Context,
		taskID id.UUID,
		proposal Proposal,
	) error

	ListPendingProposals(
		ctx context.Context,
		taskID id.UUID,
	) ([]PendingProposal, error)

	LoadProposal(
		ctx context.Context,
		taskID id.UUID,
		digest [32]byte,
	) (Proposal, error)

	DecideProposal(
		ctx context.Context,
		taskID id.UUID,
		digest [32]byte,
		command DecisionCommand,
	) (DecisionResult, error)

	LoadDecision(
		ctx context.Context,
		taskID id.UUID,
		digest [32]byte,
	) (DecisionReceipt, error)

	ListDecisions(
		ctx context.Context,
		taskID id.UUID,
	) ([]DecisionReceipt, error)
}
