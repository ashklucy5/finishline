package cognitive

import (
	"errors"
	"reflect"
	"testing"
)

func TestDecisionReceiptCanonicalRoundTrip(
	t *testing.T,
) {
	root, nodes, _ := fixture(t)
	h, err := NewHistory(uid(1))
	if err != nil {
		t.Fatal(err)
	}

	network, err := NewNetwork(
		root,
		nodes[0].ID,
		nodes[:1],
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	proposal, err := ProposeManualNetwork(
		root,
		h,
		network.Snapshot(),
		"Create objective network",
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	resolution, err := ResolveProposal(
		root,
		h,
		proposal,
		proposalDecision(proposal, RejectProposal),
	)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := MarshalDecisionReceipt(resolution.Receipt)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := RestoreDecisionReceipt(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(restored, resolution.Receipt) {
		t.Fatalf("receipt round trip mismatch:\nwant %#v\n got %#v", resolution.Receipt, restored)
	}
}

func TestDecisionReceiptRejectsNonCanonicalAndInvalidData(
	t *testing.T,
) {
	if _, err := RestoreDecisionReceipt(`{"format":1}`); !errors.Is(
		err,
		ErrInvalidDecisionReceipt,
	) {
		t.Fatalf("invalid receipt returned %v", err)
	}

	if _, err := RestoreDecisionReceipt(" "); !errors.Is(
		err,
		ErrInvalidDecisionReceipt,
	) {
		t.Fatalf("blank receipt returned %v", err)
	}
}
