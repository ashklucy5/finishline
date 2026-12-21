package reuse

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

// ProposeBinding converts a displayed discovery result
// into an immutable proposal.
//
// The database must recheck the resource at both save
// and decision time.
func ProposeBinding(
	root objective.JournalState,
	h cognitive.History,
	c Candidate,
	reason string,
	now time.Time,
) (cognitive.Proposal, error) {
	sel, err := selectNode(root, h, c.TargetNode)
	if err != nil {
		return cognitive.Proposal{}, err
	}

	if sel.base.Root != c.Root ||
		sel.base.HistorySequence != c.HistorySequence ||
		sel.base.NetworkDigest != c.NetworkDigest {
		return cognitive.Proposal{}, ErrStaleCandidate
	}

	if sel.kind != c.Reference.Kind ||
		c.UpdatedAt.IsZero() {
		return cognitive.Proposal{}, ErrInvalidRequest
	}

	if !sel.bindings[c.Reference].IsZero() {
		return cognitive.Proposal{}, cognitive.ErrResourceAlreadyLinked
	}

	if !c.ExistingNode.IsZero() {
		return cognitive.Proposal{}, ErrStaleCandidate
	}

	return cognitive.ProposeResourceBinding(
		root,
		h,
		cognitive.ResourceBinding{
			NodeID: c.TargetNode,
			Resource: cognitive.ResourceStamp{
				Reference:   c.Reference,
				Revision:    c.Revision,
				Title:       c.Title,
				TaskStatus:  string(c.TaskStatus),
				UpdatedAtMS: c.UpdatedAt.UnixMilli(),
			},
		},
		reason,
		now,
	)
}
