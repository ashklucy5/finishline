package cognitive

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

func proposalDecision(
	p Proposal,
	action ProposalAction,
) DecisionCommand {
	return DecisionCommand{
		ExpectedDigest: p.Digest(),
		Action:         action,
		Actor:          "local-user",
		Reason:         "My reviewed decision",
		At:             now.Add(time.Second),
	}
}

func TestManualProposalApprovalAndRejection(
	t *testing.T,
) {
	root, nodes, _ := fixture(t)

	h, err := NewHistory(uid(1))
	if err != nil {
		t.Fatal(err)
	}

	n, err := NewNetwork(
		root,
		uid(10),
		nodes[:1],
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	p, err := ProposeManualNetwork(
		root,
		h,
		n.Snapshot(),
		"Create my objective workspace",
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := RestoreProposal(p.JSON())

	if err != nil ||
		restored.Digest() != p.Digest() {

		t.Fatal(err)
	}

	rejection, err := ResolveProposal(
		root,
		h,
		p,
		proposalDecision(p, RejectProposal),
	)

	if err != nil ||
		rejection.Entry != nil ||
		rejection.Receipt.Action != RejectProposal ||
		rejection.Receipt.HistorySequence != 0 {

		t.Fatal(rejection, err)
	}

	if h.Sequence() != 0 {
		t.Fatal("rejection mutated history")
	}

	approval, err := ResolveProposal(
		root,
		h,
		p,
		proposalDecision(p, ApproveProposal),
	)

	if err != nil ||
		approval.Entry == nil ||
		approval.Receipt.Action != ApproveProposal ||
		approval.Receipt.HistorySequence != 1 {

		t.Fatal(approval, err)
	}

	if h.Sequence() != 0 {
		t.Fatal("approval prematurely published state")
	}

	next, err := h.Apply(
		root,
		*approval.Entry,
	)
	if err != nil {
		t.Fatal(err)
	}

	current, err := next.Current(root)

	if err != nil ||
		!reflect.DeepEqual(
			current.Snapshot(),
			n.Snapshot(),
		) {

		t.Fatal(err)
	}

	// Once the approved history is committed, the
	// original proposal cannot be approved again.
	if _, err := ResolveProposal(
		root,
		next,
		p,
		proposalDecision(p, ApproveProposal),
	); !errors.Is(err, ErrStaleProposal) {

		t.Fatal(err)
	}
}

func TestManualProposalEditingAndReferenceProtection(
	t *testing.T,
) {
	root, _, h, _ := historyWithScope(t)

	n, err := h.Current(root)
	if err != nil {
		t.Fatal(err)
	}

	original := n.Snapshot()
	edited := n.Snapshot()

	edited.Nodes[1].Title =
		"Use my existing resume"

	edited.Nodes = append(
		edited.Nodes,
		Node{
			ID:    uid(30),
			Kind:  Decision,
			Title: "Select my target industry",
		},
	)

	edited.Links = append(
		edited.Links,
		Link{
			From:     uid(30),
			To:       uid(10),
			Relation: Supports,
		},
	)

	p, err := ProposeManualNetwork(
		root,
		h,
		edited,
		"My preferred approach",
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	d, err := p.Document()
	if err != nil {
		t.Fatal(err)
	}

	// The caller cannot mutate the immutable proposal
	// through either the original or decoded slices.
	d.Candidate.Nodes[0].Title = "changed"
	edited.Nodes[0].Title = "changed"

	again, err := p.Document()
	if err != nil {
		t.Fatal(err)
	}

	if again.Candidate.Nodes[0].Title == "changed" {
		t.Fatal("proposal mutated")
	}

	result, err := ResolveProposal(
		root,
		h,
		p,
		proposalDecision(p, ApproveProposal),
	)
	if err != nil {
		t.Fatal(err)
	}

	next, err := h.Apply(
		root,
		*result.Entry,
	)
	if err != nil {
		t.Fatal(err)
	}

	current, err := next.Current(root)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := current.Node(uid(30)); !ok {
		t.Fatal("manual Node missing")
	}

	if !reflect.DeepEqual(
		original,
		n.Snapshot(),
	) {
		t.Fatal("original network modified")
	}

	bound := n.Snapshot()

	for i := range bound.Nodes {
		if bound.Nodes[i].ID == uid(11) {
			bound.Nodes[i].Reference = Reference{
				Kind: TaskReference,
				ID:   uid(99),
			}
		}
	}

	if _, err := ProposeManualNetwork(
		root,
		h,
		bound,
		"Bind unverified Task",
		now,
	); !errors.Is(
		err,
		ErrReferenceApprovalRequired,
	) {
		t.Fatal(err)
	}
}

func reviewedProposalFixture(
	t *testing.T,
) (
	objective.JournalState,
	History,
	Expansion,
) {
	t.Helper()

	root, _, h, entries :=
		historyWithScope(t)

	s, err := h.CurrentScope(
		root,
		uid(11),
	)
	if err != nil {
		t.Fatal(err)
	}

	source, err := s.ReviewSource()
	if err != nil {
		t.Fatal(err)
	}

	review := ScopedReview{
		Source: s.Stamp(),
		Review: scopeReview(source, true),
	}

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: RecordNodeReview,
			At:   now,

			Scope: &ScopeChange{
				NodeID:   uid(11),
				Expected: s.Stamp(),
				Review:   &review,
			},
		},
	)

	s, err = h.CurrentScope(
		root,
		uid(11),
	)
	if err != nil {
		t.Fatal(err)
	}

	n, err := h.Current(root)
	if err != nil {
		t.Fatal(err)
	}

	expansion, err := s.ProposeExpansion(
		root,
		n,
		s.Stamp(),
		objective.Method,
		"Missing preparation detail",

		[]Node{
			{
				ID:    uid(31),
				Kind:  Preparation,
				Title: "Collect achievements",
			},
		},

		[]Link{
			{
				From:     uid(11),
				To:       uid(31),
				Relation: Requires,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return root, h, expansion
}

func TestExpansionProposalApprovalAndTampering(
	t *testing.T,
) {
	root, h, expansion :=
		reviewedProposalFixture(t)

	p, err := ProposeNodeExpansion(
		root,
		h,
		expansion,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	n, err := h.Current(root)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := n.Node(uid(31)); ok {
		t.Fatal("unapproved Node was created")
	}

	result, err := ResolveProposal(
		root,
		h,
		p,
		proposalDecision(p, ApproveProposal),
	)
	if err != nil {
		t.Fatal(err)
	}

	next, err := h.Apply(
		root,
		*result.Entry,
	)
	if err != nil {
		t.Fatal(err)
	}

	current, err := next.Current(root)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := current.Node(uid(31)); !ok {
		t.Fatal("approved Node missing")
	}

	for _, mutate := range []func(*Expansion){
		func(e *Expansion) {
			for i := range e.Candidate.Nodes {
				if e.Candidate.Nodes[i].ID == uid(11) {
					e.Candidate.Nodes[i].Title =
						"Silently rewritten Node"
				}
			}
		},

		func(e *Expansion) {
			e.Candidate.Links =
				e.Candidate.Links[1:]
		},

		func(e *Expansion) {
			e.Source.Revision++
		},

		func(e *Expansion) {
			e.Criterion = objective.Outcome
		},
	} {
		bad := expansion

		bad.Candidate.Nodes = append(
			[]Node(nil),
			expansion.Candidate.Nodes...,
		)

		bad.Candidate.Links = append(
			[]Link(nil),
			expansion.Candidate.Links...,
		)

		mutate(&bad)

		if _, err := ProposeNodeExpansion(
			root,
			h,
			bad,
			now,
		); err == nil {

			t.Fatal("tampered expansion accepted")
		}
	}

	// An old approval digest cannot approve changed
	// proposal content.
	doc, err := p.Document()
	if err != nil {
		t.Fatal(err)
	}

	doc.Reason = "Changed after review"

	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}

	tampered, err := RestoreProposal(
		string(raw),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ResolveProposal(
		root,
		h,
		tampered,
		proposalDecision(p, ApproveProposal),
	); !errors.Is(err, ErrProposalDigest) {

		t.Fatal(err)
	}
}

func TestProposalStaleScopeAndRoot(
	t *testing.T,
) {
	root, h, expansion :=
		reviewedProposalFixture(t)

	p, err := ProposeNodeExpansion(
		root,
		h,
		expansion,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	s, err := h.CurrentScope(
		root,
		uid(11),
	)
	if err != nil {
		t.Fatal(err)
	}

	method := "My different preparation method"

	changed, _, err := h.Prepare(
		root,
		h.Sequence(),
		HistoryChange{
			Kind: RecordNodeMethod,
			At:   now,

			Scope: &ScopeChange{
				NodeID:   uid(11),
				Expected: s.Stamp(),
				Method:   &method,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ResolveProposal(
		root,
		changed,
		p,
		proposalDecision(p, ApproveProposal),
	); !errors.Is(err, ErrStaleProposal) {

		t.Fatal(err)
	}

	newRoot, _, err := root.Prepare(
		root.Sequence(),
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   now,

			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Use a different route",
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ResolveProposal(
		newRoot,
		h,
		p,
		proposalDecision(p, ApproveProposal),
	); !errors.Is(err, ErrStaleNetwork) {

		t.Fatal(err)
	}
}

func TestProposalRejectsInvalidDecisionsAndEncoding(
	t *testing.T,
) {
	root, h, expansion :=
		reviewedProposalFixture(t)

	p, err := ProposeNodeExpansion(
		root,
		h,
		expansion,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, mutate := range []func(*DecisionCommand){
		func(c *DecisionCommand) {
			c.Action = "unknown"
		},
		func(c *DecisionCommand) {
			c.Actor = " "
		},
		func(c *DecisionCommand) {
			c.Reason = ""
		},
		func(c *DecisionCommand) {
			c.At = time.Time{}
		},
		func(c *DecisionCommand) {
			c.At = now.Add(-time.Second)
		},
	} {
		cmd := proposalDecision(
			p,
			ApproveProposal,
		)

		mutate(&cmd)

		if _, err := ResolveProposal(
			root,
			h,
			p,
			cmd,
		); !errors.Is(err, ErrInvalidDecision) {

			t.Fatal(err)
		}
	}

	for _, raw := range []string{
		"",
		"{}",
		p.JSON() + " ",
		p.JSON() + "{}",
	} {
		if _, err := RestoreProposal(
			raw,
		); !errors.Is(err, ErrInvalidProposal) {

			t.Fatal(err)
		}
	}
}
