package cognitive

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

const ProposalFormat = 1

var (
	ErrInvalidProposal = errors.New(
		"invalid cognitive network proposal",
	)

	ErrStaleProposal = errors.New(
		"stale cognitive network proposal",
	)

	ErrProposalDigest = errors.New(
		"cognitive proposal digest mismatch",
	)

	ErrInvalidDecision = errors.New(
		"invalid cognitive proposal decision",
	)

	ErrReferenceApprovalRequired = errors.New(
		"canonical reference requires separate approval",
	)
)

type ProposalKind string

const (
	ManualProposal    ProposalKind = "manual"
	ExpansionProposal ProposalKind = "expansion"
	BindingProposal   ProposalKind = "resource_binding"
)

// ProposalSource binds a proposal to both journals.
type ProposalSource struct {
	Root            objective.JournalStamp `json:"root"`
	HistorySequence int64                  `json:"history_sequence"`
	HistoryDigest   [32]byte               `json:"history_digest"`
}

type ProposalDocument struct {
	Format    int                 `json:"format"`
	Kind      ProposalKind        `json:"kind"`
	Source    ProposalSource      `json:"source"`
	Scope     ScopeStamp          `json:"scope"`
	Criterion objective.Criterion `json:"criterion"`
	CreatedAt time.Time           `json:"created_at"`
	Reason    string              `json:"reason"`
	Candidate Snapshot            `json:"candidate"`
	Binding   *ResourceBinding    `json:"binding,omitempty"`
}

// Proposal is immutable. Its digest identifies reviewed
// content, not the actor's identity or authorization.
type Proposal struct {
	raw string
}

func (p Proposal) JSON() string {
	return p.raw
}

func (p Proposal) Digest() [32]byte {
	return sha256.Sum256([]byte(p.raw))
}

func (p Proposal) Document() (ProposalDocument, error) {
	var d ProposalDocument

	if len(p.raw) == 0 ||
		len(p.raw) > MaxHistoryEntryBytes {
		return d, ErrInvalidProposal
	}

	if err := json.Unmarshal([]byte(p.raw), &d); err != nil {
		return ProposalDocument{}, ErrInvalidProposal
	}

	return d, nil
}

// RestoreProposal validates persisted encoding only.
func RestoreProposal(raw string) (Proposal, error) {
	p := Proposal{raw: raw}

	d, err := p.Document()
	if err != nil {
		return Proposal{}, err
	}

	if d.Format != ProposalFormat ||
		d.CreatedAt.IsZero() ||
		!validText(d.Reason, 2048, true) ||
		d.Source.HistorySequence < 0 ||
		d.Source.Root.Sequence < 1 {
		return Proposal{}, ErrInvalidProposal
	}

	switch d.Kind {
	case ManualProposal:
		if d.Binding != nil ||
			d.Scope != (ScopeStamp{}) ||
			d.Criterion != "" {
			return Proposal{}, ErrInvalidProposal
		}

	case ExpansionProposal:
		if d.Binding != nil ||
			d.Scope.Revision < 1 ||
			d.Scope.NodeID.IsZero() ||
			d.Criterion == "" {
			return Proposal{}, ErrInvalidProposal
		}

	case BindingProposal:
		if d.Binding == nil ||
			!d.Binding.valid() ||
			d.Scope != (ScopeStamp{}) ||
			d.Criterion != "" {
			return Proposal{}, ErrInvalidProposal
		}

	default:
		return Proposal{}, ErrInvalidProposal
	}

	canonical, err := json.Marshal(d)
	if err != nil {
		return Proposal{}, err
	}

	if string(canonical) != raw {
		return Proposal{}, ErrInvalidProposal
	}

	return p, nil
}

func proposalSource(
	root objective.JournalState,
	h History,
) (ProposalSource, error) {
	stamp, err := root.Stamp()
	if err != nil {
		return ProposalSource{}, err
	}

	if h.taskID.IsZero() ||
		h.taskID != stamp.Source.TaskID {
		return ProposalSource{}, ErrInvalidProposal
	}

	if h.network != nil {
		if _, err := h.Current(root); err != nil {
			return ProposalSource{}, err
		}
	}

	return ProposalSource{
		Root:            stamp,
		HistorySequence: h.sequence,
		HistoryDigest:   h.lastDigest,
	}, nil
}

func createProposal(
	root objective.JournalState,
	h History,
	d ProposalDocument,
) (Proposal, error) {
	if !validText(d.Reason, 2048, true) ||
		d.CreatedAt.IsZero() {
		return Proposal{}, ErrInvalidProposal
	}

	d.Format = ProposalFormat
	d.CreatedAt = d.CreatedAt.UTC()

	// Validate the prospective record without appending it.
	if _, _, err := h.Prepare(
		root,
		h.Sequence(),
		HistoryChange{
			Kind:    RecordNetwork,
			At:      d.CreatedAt,
			Network: &d.Candidate,
		},
	); err != nil {
		return Proposal{}, err
	}

	raw, err := json.Marshal(d)
	if err != nil {
		return Proposal{}, err
	}

	return RestoreProposal(string(raw))
}

// ProposeManualNetwork permits user-authored structural
// edits, but never introduces an unverified reference.
func ProposeManualNetwork(
	root objective.JournalState,
	h History,
	candidate Snapshot,
	reason string,
	now time.Time,
) (Proposal, error) {
	source, err := proposalSource(root, h)
	if err != nil {
		return Proposal{}, err
	}

	n, err := RestoreNetwork(root, candidate)
	if err != nil {
		return Proposal{}, err
	}

	if h.network != nil &&
		n.snapshot.Root != h.network.snapshot.Root {
		return Proposal{}, ErrInvalidProposal
	}

	for _, node := range n.snapshot.Nodes {
		if node.ID == n.snapshot.Root ||
			node.Reference == (Reference{}) {
			continue
		}

		if h.network == nil {
			return Proposal{}, ErrReferenceApprovalRequired
		}

		old, exists := h.network.Node(node.ID)

		if !exists || old.Reference != node.Reference {
			return Proposal{}, ErrReferenceApprovalRequired
		}
	}

	return createProposal(
		root,
		h,
		ProposalDocument{
			Kind:      ManualProposal,
			Source:    source,
			CreatedAt: now,
			Reason:    reason,
			Candidate: n.Snapshot(),
		},
	)
}

// ProposeNodeExpansion reconstructs permitted additions
// against the exact current network and Node assessment.
func ProposeNodeExpansion(
	root objective.JournalState,
	h History,
	expansion Expansion,
	now time.Time,
) (Proposal, error) {
	source, err := proposalSource(root, h)
	if err != nil {
		return Proposal{}, err
	}

	n, err := h.Current(root)
	if err != nil {
		return Proposal{}, err
	}

	scope, err := h.CurrentScope(
		root,
		expansion.Source.NodeID,
	)
	if err != nil {
		return Proposal{}, err
	}

	if scope.Stamp() != expansion.Source {
		return Proposal{}, ErrStaleProposal
	}

	candidate, err := RestoreNetwork(
		root,
		expansion.Candidate,
	)
	if err != nil {
		return Proposal{}, err
	}

	if candidate.snapshot.Root != n.snapshot.Root {
		return Proposal{}, ErrInvalidProposal
	}

	var newNodes []Node

	for _, old := range n.snapshot.Nodes {
		current, exists := candidate.Node(old.ID)

		if !exists || current != old {
			return Proposal{}, ErrInvalidProposal
		}
	}

	for _, node := range candidate.snapshot.Nodes {
		if _, exists := n.Node(node.ID); !exists {
			newNodes = append(newNodes, node)
		}
	}

	oldLinks := make(map[Link]bool, len(n.snapshot.Links))

	for _, link := range n.snapshot.Links {
		oldLinks[link] = true
	}

	var newLinks []Link

	for _, link := range candidate.snapshot.Links {
		if oldLinks[link] {
			delete(oldLinks, link)
		} else {
			newLinks = append(newLinks, link)
		}
	}

	if len(oldLinks) != 0 {
		return Proposal{}, ErrInvalidProposal
	}

	validated, err := scope.ProposeExpansion(
		root,
		n,
		expansion.Source,
		expansion.Criterion,
		expansion.Reason,
		newNodes,
		newLinks,
	)
	if err != nil {
		return Proposal{}, err
	}

	if !reflect.DeepEqual(
		validated.Candidate,
		candidate.Snapshot(),
	) {
		return Proposal{}, ErrInvalidProposal
	}

	return createProposal(
		root,
		h,
		ProposalDocument{
			Kind:      ExpansionProposal,
			Source:    source,
			Scope:     expansion.Source,
			Criterion: expansion.Criterion,
			CreatedAt: now,
			Reason:    expansion.Reason,
			Candidate: validated.Candidate,
		},
	)
}

type ProposalAction string

const (
	ApproveProposal ProposalAction = "approve"
	RejectProposal  ProposalAction = "reject"
)

type DecisionCommand struct {
	ExpectedDigest [32]byte
	Action         ProposalAction
	Actor          string
	Reason         string
	At             time.Time
}

// DecisionReceipt becomes durable only after the
// transactional repository commits it.
type DecisionReceipt struct {
	ProposalDigest  [32]byte
	Source          ProposalSource
	Action          ProposalAction
	Actor           string
	Reason          string
	At              time.Time
	HistorySequence int64
}

type Resolution struct {
	Receipt DecisionReceipt
	Entry   *HistoryEntry
}

// ResolveProposal is the ordinary non-binding decision path.
// Resource bindings require an explicit canonical observation.
func ResolveProposal(
	root objective.JournalState,
	h History,
	p Proposal,
	cmd DecisionCommand,
) (Resolution, error) {
	return resolveProposal(root, h, p, cmd, nil)
}

// ResolveResourceProposal requires a canonical observation
// obtained under the approval transaction.
//
// It does not itself establish human authorization.
func ResolveResourceProposal(
	root objective.JournalState,
	h History,
	p Proposal,
	cmd DecisionCommand,
	observed ResourceStamp,
) (Resolution, error) {
	return resolveProposal(root, h, p, cmd, &observed)
}

func resolveProposal(
	root objective.JournalState,
	h History,
	p Proposal,
	cmd DecisionCommand,
	observed *ResourceStamp,
) (Resolution, error) {
	if cmd.Action != ApproveProposal &&
		cmd.Action != RejectProposal {
		return Resolution{}, ErrInvalidDecision
	}

	if !validText(cmd.Actor, 128, true) ||
		!validText(cmd.Reason, 2048, true) ||
		cmd.At.IsZero() {
		return Resolution{}, ErrInvalidDecision
	}

	if p.Digest() != cmd.ExpectedDigest {
		return Resolution{}, ErrProposalDigest
	}

	restored, err := RestoreProposal(p.JSON())
	if err != nil {
		return Resolution{}, err
	}

	d, err := restored.Document()
	if err != nil {
		return Resolution{}, err
	}

	if cmd.At.Before(d.CreatedAt) ||
		cmd.At.Before(h.updatedAt) ||
		cmd.At.Before(root.UpdatedAt()) {
		return Resolution{}, ErrInvalidDecision
	}

	source, err := proposalSource(root, h)
	if err != nil {
		return Resolution{}, err
	}

	if source != d.Source {
		return Resolution{}, ErrStaleProposal
	}

	if err := verifyProposal(
		root, h, p, d, observed,
	); err != nil {
		return Resolution{}, err
	}

	result := Resolution{
		Receipt: DecisionReceipt{
			ProposalDigest:  p.Digest(),
			Source:          source,
			Action:          cmd.Action,
			Actor:           cmd.Actor,
			Reason:          cmd.Reason,
			At:              cmd.At.UTC(),
			HistorySequence: h.Sequence(),
		},
	}

	if cmd.Action == RejectProposal {
		return result, nil
	}

	next, entry, err := h.Prepare(
		root,
		h.Sequence(),
		HistoryChange{
			Kind:    RecordNetwork,
			At:      cmd.At,
			Network: &d.Candidate,
		},
	)
	if err != nil {
		return Resolution{}, err
	}

	result.Entry = &entry
	result.Receipt.HistorySequence = next.Sequence()

	return result, nil
}
