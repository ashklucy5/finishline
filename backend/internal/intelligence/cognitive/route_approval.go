package cognitive

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	RouteApprovalFormat   = 1
	MaxRouteProposalBytes = 4 * 1024 * 1024
	MaxRouteReceiptBytes  = 64 * 1024
)

var (
	ErrInvalidRouteProposal  = errors.New("invalid cognitive route proposal")
	ErrRouteApprovalConflict = errors.New("route approval sequence changed")
	ErrRouteProposalNotFound = errors.New("route proposal not found")
	ErrRouteAlreadyDecided   = errors.New("route proposal already decided")
	ErrRouteLedgerCorrupt    = errors.New("invalid persisted route approval ledger")
)

type RouteProposalDocument struct {
	Format               int           `json:"format"`
	BaseApprovalSequence int64         `json:"base_approval_sequence"`
	Selection            RouteDocument `json:"selection"`
	CreatedAt            time.Time     `json:"created_at"`
	Reason               string        `json:"reason"`
}

type RouteProposal struct {
	raw string
}

func (p RouteProposal) JSON() string {
	return p.raw
}

func (p RouteProposal) Digest() [32]byte {
	return sha256.Sum256([]byte(p.raw))
}

func (p RouteProposal) Document() (RouteProposalDocument, error) {
	var d RouteProposalDocument

	if len(p.raw) == 0 || len(p.raw) > MaxRouteProposalBytes {
		return d, ErrInvalidRouteProposal
	}

	if err := json.Unmarshal([]byte(p.raw), &d); err != nil {
		return RouteProposalDocument{}, ErrInvalidRouteProposal
	}

	return d, nil
}

// RestoreRouteProposal checks the envelope only. Selection must also be
// reconstructed against the matching objective and cognitive journals.
func RestoreRouteProposal(raw string) (RouteProposal, error) {
	p := RouteProposal{raw: raw}

	d, err := p.Document()
	if err != nil {
		return RouteProposal{}, err
	}

	s := d.Selection.Source

	if d.Format != RouteApprovalFormat ||
		d.BaseApprovalSequence < 0 ||
		d.Selection.Format != RouteFormat ||
		s.Root.Source.TaskID.IsZero() ||
		s.Root.Sequence < 1 ||
		s.HistorySequence < 1 ||
		d.CreatedAt.IsZero() ||
		!validText(d.Reason, 2048, true) {
		return RouteProposal{}, ErrInvalidRouteProposal
	}

	canonical, err := json.Marshal(d)
	if err != nil || string(canonical) != raw {
		return RouteProposal{}, ErrInvalidRouteProposal
	}

	return p, nil
}

func NewRouteProposal(
	root objective.JournalState,
	h History,
	r Route,
	base int64,
	reason string,
	at time.Time,
) (RouteProposal, error) {
	if base < 0 ||
		at.IsZero() ||
		at.Before(root.UpdatedAt()) ||
		at.Before(h.updatedAt) ||
		!validText(reason, 2048, true) {
		return RouteProposal{}, ErrInvalidRouteProposal
	}

	r, err := RestoreRoute(root, h, r.JSON())
	if err != nil {
		return RouteProposal{}, err
	}

	selection, err := r.Document()
	if err != nil {
		return RouteProposal{}, err
	}

	raw, err := json.Marshal(RouteProposalDocument{
		Format:               RouteApprovalFormat,
		BaseApprovalSequence: base,
		Selection:            selection,
		CreatedAt:            at.UTC(),
		Reason:               reason,
	})
	if err != nil {
		return RouteProposal{}, err
	}

	return RestoreRouteProposal(string(raw))
}

// Route reconstructs the reviewed selection against the supplied journals.
// It does not grant execution or scheduling authorization.
func (p RouteProposal) Route(
	root objective.JournalState,
	h History,
) (Route, error) {
	verified, err := RestoreRouteProposal(p.JSON())
	if err != nil {
		return Route{}, err
	}

	d, err := verified.Document()
	if err != nil {
		return Route{}, err
	}

	raw, err := json.Marshal(d.Selection)
	if err != nil {
		return Route{}, err
	}

	r, err := RestoreRoute(root, h, string(raw))
	if err != nil {
		return Route{}, err
	}

	rebuilt, err := NewRouteProposal(
		root,
		h,
		r,
		d.BaseApprovalSequence,
		d.Reason,
		d.CreatedAt,
	)
	if err != nil {
		return Route{}, err
	}

	if rebuilt.JSON() != p.JSON() {
		return Route{}, ErrInvalidRouteProposal
	}

	return r, nil
}

func ValidateRouteProposal(
	root objective.JournalState,
	h History,
	p RouteProposal,
	base int64,
) error {
	d, err := p.Document()
	if err != nil {
		return err
	}

	if base < 0 || d.BaseApprovalSequence != base {
		return ErrRouteApprovalConflict
	}

	_, err = p.Route(root, h)
	return err
}

type RouteDecisionReceipt struct {
	Format               int            `json:"format"`
	ProposalDigest       [32]byte       `json:"proposal_digest"`
	Source               ProposalSource `json:"source"`
	BaseApprovalSequence int64          `json:"base_approval_sequence"`
	ApprovalSequence     int64          `json:"approval_sequence"`
	Action               ProposalAction `json:"action"`
	Actor                string         `json:"actor"`
	Reason               string         `json:"reason"`
	At                   time.Time      `json:"at"`
}

// ResolveRouteDecision is a pure decision preview. The repository must enforce
// terminal decisions and compare the latest approval sequence atomically.
func ResolveRouteDecision(
	root objective.JournalState,
	h History,
	p RouteProposal,
	base int64,
	cmd DecisionCommand,
) (RouteDecisionReceipt, error) {
	if cmd.ExpectedDigest != p.Digest() {
		return RouteDecisionReceipt{}, ErrProposalDigest
	}

	if (cmd.Action != ApproveProposal && cmd.Action != RejectProposal) ||
		!validText(cmd.Actor, 128, true) ||
		!validText(cmd.Reason, 2048, true) ||
		cmd.At.IsZero() {
		return RouteDecisionReceipt{}, ErrInvalidDecision
	}

	if err := ValidateRouteProposal(root, h, p, base); err != nil {
		return RouteDecisionReceipt{}, err
	}

	d, err := p.Document()
	if err != nil {
		return RouteDecisionReceipt{}, err
	}

	if cmd.At.Before(d.CreatedAt) {
		return RouteDecisionReceipt{}, ErrInvalidDecision
	}

	receipt := RouteDecisionReceipt{
		Format:               RouteApprovalFormat,
		ProposalDigest:       p.Digest(),
		Source:               d.Selection.Source,
		BaseApprovalSequence: base,
		Action:               cmd.Action,
		Actor:                cmd.Actor,
		Reason:               cmd.Reason,
		At:                   cmd.At.UTC(),
	}

	if cmd.Action == ApproveProposal {
		if base == math.MaxInt64 {
			return RouteDecisionReceipt{}, ErrRouteApprovalConflict
		}

		receipt.ApprovalSequence = base + 1
	}

	return receipt, nil
}

type RouteRecord struct {
	Proposal   RouteProposal
	Receipt    *RouteDecisionReceipt
	Stale      bool
	Superseded bool
}

type RouteApprovalState struct {
	LatestSequence int64
	Records        []RouteRecord
}

// LatestApproved never falls back to an older route, even if the latest
// approved route is stale. Callers must inspect Stale before using it.
func (s RouteApprovalState) LatestApproved() (RouteRecord, bool) {
	if s.LatestSequence < 1 {
		return RouteRecord{}, false
	}

	for _, r := range s.Records {
		if r.Receipt != nil &&
			r.Receipt.Action == ApproveProposal &&
			r.Receipt.ApprovalSequence == s.LatestSequence {
			return r, true
		}
	}

	return RouteRecord{}, false
}

type RouteDecisionResult struct {
	Receipt        RouteDecisionReceipt
	AlreadyDecided bool
}

type RouteApprovalRepository interface {
	SaveRouteProposal(
		context.Context,
		id.UUID,
		RouteProposal,
	) error

	LoadRouteApprovals(
		context.Context,
		id.UUID,
	) (RouteApprovalState, error)

	DecideRouteProposal(
		context.Context,
		id.UUID,
		[32]byte,
		DecisionCommand,
	) (RouteDecisionResult, error)
}
