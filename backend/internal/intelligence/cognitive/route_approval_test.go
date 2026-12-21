package cognitive

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestRouteApprovalDomain(t *testing.T) {
	root, _, h, entries := historyWithScope(t)

	r, err := SelectRoute(
		root,
		h,
		[]id.UUID{uid(11)},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	p, err := NewRouteProposal(
		root, h, r, 3, "Choose this route", now,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := RestoreRouteProposal(p.JSON())
	if err != nil || restored.Digest() != p.Digest() {
		t.Fatal(err)
	}

	if _, err = RestoreRouteProposal(
		p.JSON() + " ",
	); !errors.Is(err, ErrInvalidRouteProposal) {
		t.Fatal(err)
	}

	cmd := DecisionCommand{
		ExpectedDigest: p.Digest(),
		Action:         ApproveProposal,
		Actor:          "local-user",
		Reason:         "Reviewed",
		At:             now.Add(time.Second),
	}

	receipt, err := ResolveRouteDecision(
		root, h, p, 3, cmd,
	)
	if err != nil ||
		receipt.ApprovalSequence != 4 ||
		receipt.Source.Root.Sequence != root.Sequence() {
		t.Fatal(receipt, err)
	}

	if _, err = ResolveRouteDecision(
		root, h, p, 4, cmd,
	); !errors.Is(err, ErrRouteApprovalConflict) {
		t.Fatal(err)
	}

	cmd.Action = RejectProposal

	receipt, err = ResolveRouteDecision(
		root, h, p, 3, cmd,
	)
	if err != nil || receipt.ApprovalSequence != 0 {
		t.Fatal(receipt, err)
	}

	cmd.ExpectedDigest = [32]byte{1}

	if _, err = ResolveRouteDecision(
		root, h, p, 3, cmd,
	); !errors.Is(err, ErrProposalDigest) {
		t.Fatal(err)
	}

	cmd.ExpectedDigest = p.Digest()
	cmd.At = now.Add(-time.Second)

	if _, err = ResolveRouteDecision(
		root, h, p, 3, cmd,
	); !errors.Is(err, ErrInvalidDecision) {
		t.Fatal(err)
	}

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: OpenNodeScope,
			At:   now,
			Scope: &ScopeChange{
				NodeID: uid(13),
			},
		},
	)

	if err = ValidateRouteProposal(
		root, h, p, 3,
	); !errors.Is(err, ErrStaleRoute) {
		t.Fatal(err)
	}
}
