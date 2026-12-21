// Package semantic coordinates read-only semantic assistance. Providers supply
// judgments, never canonical facts, mutations, scores or authorization.
package semantic

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const (
	ProtocolVersion    = 1
	MaxRequestBytes    = 8 * 1024 * 1024
	MaxProviderTimeout = 2 * time.Minute
)

var (
	ErrInvalidDriver       = errors.New("invalid semantic driver configuration")
	ErrAssistanceNotNeeded = errors.New("session does not currently need assessment")
	ErrInvalidRequest      = errors.New("invalid semantic request")
	ErrInvalidResponse     = errors.New("invalid semantic provider response")
	ErrProviderFailure     = errors.New("semantic provider failed")
)

type Stage string

const (
	AssessStage   Stage = "assess"
	QuestionStage Stage = "questions"
)

// Statement is a human statement, not verified external evidence.
type Statement struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type RequestDocument struct {
	Version              int                       `json:"version"`
	Stage                Stage                     `json:"stage"`
	Policy               string                    `json:"policy"`
	ThresholdBasisPoints int                       `json:"threshold_basis_points"`
	Rubric               []objective.CriterionRule `json:"rubric"`
	Root                 objective.JournalStamp    `json:"root"`
	Scope                *cognitive.ScopeStamp     `json:"scope,omitempty"`
	HistorySequence      int64                     `json:"history_sequence"`
	Node                 *cognitive.Node           `json:"node,omitempty"`
	Statements           []Statement               `json:"statements"`
	PriorResponses       []objective.Response      `json:"prior_responses"`
	InheritedAnswers     []objective.Response      `json:"inherited_answers,omitempty"`
	Assessment           *objective.Assessment     `json:"assessment,omitempty"`
}

// Request is immutable; decoding returns detached data. The digest binds a
// response to one exact stage and context, not to a trusted provider identity.
type Request struct {
	raw string
}

func (r Request) JSON() string {
	return r.raw
}

func (r Request) Digest() [32]byte {
	return sha256.Sum256([]byte(r.raw))
}

func (r Request) Document() (RequestDocument, error) {
	var d RequestDocument

	if len(r.raw) == 0 || len(r.raw) > MaxRequestBytes {
		return d, ErrInvalidRequest
	}

	if err := json.Unmarshal([]byte(r.raw), &d); err != nil {
		return RequestDocument{}, ErrInvalidRequest
	}

	return d, nil
}

func newRequest(d RequestDocument) (Request, error) {
	d.Version = ProtocolVersion
	d.Policy = objective.RubricV1
	d.ThresholdBasisPoints = objective.ThresholdBasisPoints
	d.Rubric = objective.Rubric()

	raw, err := json.Marshal(d)
	if err != nil {
		return Request{}, err
	}

	if len(raw) > MaxRequestBytes {
		return Request{}, ErrInvalidRequest
	}

	return Request{raw: string(raw)}, nil
}

func statements(input rules.RuleInput) ([]Statement, error) {
	out := make([]Statement, 0, input.Len())

	for _, f := range input.Facts() {
		value, ok := f.Value().StringValue()
		if !ok {
			return nil, ErrInvalidRequest
		}

		out = append(out, Statement{
			Key:  f.Key(),
			Text: value,
		})
	}

	return out, nil
}

type AssessmentResponse struct {
	RequestDigest [32]byte
	Findings      []objective.Finding
}

type QuestionResponse struct {
	RequestDigest [32]byte
	Questions     []objective.QuestionSpec
}

// Provider is explicitly supplied by the application. It must honor context
// cancellation, return owned response slices, and never write to FINISHLINE.
// Network transport, external disclosure consent and raw JSON decoding belong
// to a later adapter. This interface grants none of those permissions.
type Provider interface {
	Assess(context.Context, Request) (AssessmentResponse, error)
	Questions(context.Context, Request) (QuestionResponse, error)
}
