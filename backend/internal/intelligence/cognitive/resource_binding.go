package cognitive

import (
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrResourceAlreadyLinked = errors.New(
		"canonical resource already has a Node in this network",
	)

	ErrStaleResource = errors.New(
		"canonical resource changed or became unavailable",
	)
)

// ResourceStamp describes the exact canonical record shown
// to the user. Revision is authoritative; the remaining
// fields also bind the displayed metadata.
type ResourceStamp struct {
	Reference   Reference `json:"reference"`
	Revision    int64     `json:"revision"`
	Title       string    `json:"title"`
	TaskStatus  string    `json:"task_status"`
	UpdatedAtMS int64     `json:"updated_at_ms"`
}

type ResourceBinding struct {
	NodeID   id.UUID       `json:"node_id"`
	Resource ResourceStamp `json:"resource"`
}

func (b ResourceBinding) valid() bool {
	r := b.Resource

	if b.NodeID.IsZero() ||
		r.Reference.ID.IsZero() ||
		r.Revision < 1 ||
		!validText(r.Title, 64*1024, true) {
		return false
	}

	switch r.Reference.Kind {
	case TaskReference:
		switch r.TaskStatus {
		case "ready", "in_progress", "on_hold", "completed":
			return true
		}

	case NoteReference:
		return r.TaskStatus == ""
	}

	return false
}

// ProposeResourceBinding changes only the reference of one
// conceptual Node. It neither reads nor changes canonical
// records.
//
// A repository must verify the reviewed ResourceStamp in
// the same transaction as the eventual decision.
func ProposeResourceBinding(
	root objective.JournalState,
	h History,
	b ResourceBinding,
	reason string,
	now time.Time,
) (Proposal, error) {
	if !b.valid() {
		return Proposal{}, ErrInvalidProposal
	}

	source, err := proposalSource(root, h)
	if err != nil {
		return Proposal{}, err
	}

	n, err := h.Current(root)
	if err != nil {
		return Proposal{}, err
	}

	snap := n.Snapshot()
	target, ok := n.Node(b.NodeID)

	if !ok ||
		target.ID == snap.Root ||
		target.Reference != (Reference{}) {
		return Proposal{}, ErrInvalidProposal
	}

	for _, node := range snap.Nodes {
		if node.Reference == b.Resource.Reference {
			return Proposal{}, ErrResourceAlreadyLinked
		}
	}

	for i := range snap.Nodes {
		if snap.Nodes[i].ID == b.NodeID {
			snap.Nodes[i].Reference = b.Resource.Reference
			break
		}
	}

	candidate, err := RestoreNetwork(root, snap)
	if err != nil {
		return Proposal{}, err
	}

	return createProposal(
		root,
		h,
		ProposalDocument{
			Kind:      BindingProposal,
			Source:    source,
			CreatedAt: now,
			Reason:    reason,
			Candidate: candidate.Snapshot(),
			Binding:   &b,
		},
	)
}
