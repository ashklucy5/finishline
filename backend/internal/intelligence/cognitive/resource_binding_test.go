package cognitive

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

func TestBindingProposalRequiresResourceObservation(t *testing.T) {
	root, _, h, _ := historyWithScope(t)

	n, err := h.Current(root)
	if err != nil {
		t.Fatal(err)
	}

	b := ResourceBinding{
		NodeID: uid(13),
		Resource: ResourceStamp{
			Reference: Reference{
				Kind: TaskReference,
				ID:   uid(99),
			},
			Revision:    1,
			Title:       "Existing preparation",
			TaskStatus:  "completed",
			UpdatedAtMS: now.UnixMilli(),
		},
	}

	p, err := ProposeResourceBinding(
		root, h, b, "Reuse my existing work", now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err = ValidateProposal(
		root, h, p,
	); !errors.Is(err, ErrReferenceApprovalRequired) {
		t.Fatal(err)
	}

	cmd := proposalDecision(p, ApproveProposal)

	if _, err = ResolveProposal(
		root, h, p, cmd,
	); !errors.Is(err, ErrReferenceApprovalRequired) {
		t.Fatal(err)
	}

	stale := b.Resource
	stale.Revision++

	if _, err = ResolveResourceProposal(
		root, h, p, cmd, stale,
	); !errors.Is(err, ErrStaleResource) {
		t.Fatal(err)
	}

	result, err := ResolveResourceProposal(
		root, h, p, cmd, b.Resource,
	)
	if err != nil {
		t.Fatal(err)
	}

	next, err := h.Apply(root, *result.Entry)
	if err != nil {
		t.Fatal(err)
	}

	current, err := next.Current(root)
	if err != nil {
		t.Fatal(err)
	}

	want := n.Snapshot()

	for i := range want.Nodes {
		if want.Nodes[i].ID == b.NodeID {
			want.Nodes[i].Reference = b.Resource.Reference
		}
	}

	if !reflect.DeepEqual(current.Snapshot(), want) {
		t.Fatal("binding changed more than the reference")
	}
}

func TestBindingProposalDuplicateAndTampering(t *testing.T) {
	root, _, h, _ := historyWithScope(t)

	b := ResourceBinding{
		NodeID: uid(13),
		Resource: ResourceStamp{
			Reference: Reference{
				Kind: TaskReference,
				ID:   uid(2),
			},
			Revision:    1,
			Title:       "Existing",
			TaskStatus:  "ready",
			UpdatedAtMS: now.UnixMilli(),
		},
	}

	if _, err := ProposeResourceBinding(
		root, h, b, "Reuse", now,
	); !errors.Is(err, ErrResourceAlreadyLinked) {
		t.Fatal(err)
	}

	b.Resource.Reference.ID = uid(99)

	p, err := ProposeResourceBinding(
		root, h, b, "Reuse", now,
	)
	if err != nil {
		t.Fatal(err)
	}

	d, err := p.Document()
	if err != nil {
		t.Fatal(err)
	}

	d.Candidate.Nodes[0].Title = "Changed"

	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}

	tampered, err := RestoreProposal(string(raw))
	if err != nil {
		t.Fatal(err)
	}

	if err = ValidateResourceProposal(
		root, h, tampered, b.Resource,
	); !errors.Is(err, ErrInvalidProposal) {
		t.Fatal(err)
	}
}

func TestLegacyProposalEncodingUnchanged(t *testing.T) {
	root, h, expansion := reviewedProposalFixture(t)

	p, err := ProposeNodeExpansion(
		root, h, expansion, now,
	)
	if err != nil {
		t.Fatal(err)
	}

	d, err := p.Document()
	if err != nil {
		t.Fatal(err)
	}

	// Reconstruct the exact previous document layout.
	legacy := struct {
		Format    int                 `json:"format"`
		Kind      ProposalKind        `json:"kind"`
		Source    ProposalSource      `json:"source"`
		Scope     ScopeStamp          `json:"scope"`
		Criterion objective.Criterion `json:"criterion"`
		CreatedAt time.Time           `json:"created_at"`
		Reason    string              `json:"reason"`
		Candidate Snapshot            `json:"candidate"`
	}{
		d.Format,
		d.Kind,
		d.Source,
		d.Scope,
		d.Criterion,
		d.CreatedAt,
		d.Reason,
		d.Candidate,
	}

	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}

	if string(raw) != p.JSON() {
		t.Fatal("legacy encoding changed")
	}
}
