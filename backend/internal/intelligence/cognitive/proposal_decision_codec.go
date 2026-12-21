package cognitive

import (
	"encoding/json"
	"errors"
	"math"
	"time"
)

const DecisionReceiptFormat = 1

var ErrInvalidDecisionReceipt = errors.New(
	"invalid cognitive proposal decision receipt",
)

type decisionReceiptDocument struct {
	Format          int            `json:"format"`
	ProposalDigest  [32]byte       `json:"proposal_digest"`
	Source          ProposalSource `json:"source"`
	Action          ProposalAction `json:"action"`
	Actor           string         `json:"actor"`
	Reason          string         `json:"reason"`
	At              time.Time      `json:"at"`
	HistorySequence int64          `json:"history_sequence"`
}

// MarshalDecisionReceipt returns the canonical, versioned representation
// used by the durable decision audit log.
func MarshalDecisionReceipt(
	receipt DecisionReceipt,
) (string, error) {
	document := decisionReceiptDocument{
		Format:          DecisionReceiptFormat,
		ProposalDigest:  receipt.ProposalDigest,
		Source:          receipt.Source,
		Action:          receipt.Action,
		Actor:           receipt.Actor,
		Reason:          receipt.Reason,
		At:              receipt.At.UTC(),
		HistorySequence: receipt.HistorySequence,
	}

	if !validDecisionReceipt(document) {
		return "", ErrInvalidDecisionReceipt
	}

	raw, err := json.Marshal(document)
	if err != nil {
		return "", err
	}

	return string(raw), nil
}

// RestoreDecisionReceipt validates both the receipt fields and its canonical
// JSON encoding. It does not authenticate the actor; the application boundary
// must supply an authorized actor identity.
func RestoreDecisionReceipt(
	raw string,
) (DecisionReceipt, error) {
	if len(raw) == 0 || len(raw) > 64*1024 {
		return DecisionReceipt{}, ErrInvalidDecisionReceipt
	}

	var document decisionReceiptDocument
	if err := json.Unmarshal([]byte(raw), &document); err != nil {
		return DecisionReceipt{}, ErrInvalidDecisionReceipt
	}

	if !validDecisionReceipt(document) {
		return DecisionReceipt{}, ErrInvalidDecisionReceipt
	}

	canonical, err := json.Marshal(document)
	if err != nil {
		return DecisionReceipt{}, err
	}
	if string(canonical) != raw {
		return DecisionReceipt{}, ErrInvalidDecisionReceipt
	}

	return DecisionReceipt{
		ProposalDigest:  document.ProposalDigest,
		Source:          document.Source,
		Action:          document.Action,
		Actor:           document.Actor,
		Reason:          document.Reason,
		At:              document.At,
		HistorySequence: document.HistorySequence,
	}, nil
}

func validDecisionReceipt(
	d decisionReceiptDocument,
) bool {
	if d.Format != DecisionReceiptFormat ||
		d.ProposalDigest == ([32]byte{}) ||
		d.Source.Root.Source.TaskID.IsZero() ||
		d.Source.Root.Source.Revision < 1 ||
		d.Source.Root.Sequence < 1 ||
		d.Source.HistorySequence < 0 ||
		!validText(d.Actor, 128, true) ||
		!validText(d.Reason, 2048, true) ||
		d.At.IsZero() ||
		d.HistorySequence < 0 {
		return false
	}

	switch d.Action {
	case RejectProposal:
		return d.HistorySequence == d.Source.HistorySequence

	case ApproveProposal:
		return d.Source.HistorySequence < math.MaxInt64 &&
			d.HistorySequence == d.Source.HistorySequence+1

	default:
		return false
	}
}
