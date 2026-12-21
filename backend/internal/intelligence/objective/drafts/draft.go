// Package drafts models pre-task planning drafts independently of canonical tasks.
package drafts

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	MaxInputBytes    = 16 << 20
	MaxProposalBytes = 8 << 20
)

var (
	ErrInvalid            = errors.New("invalid planning draft")
	ErrNotFound           = errors.New("planning draft not found")
	ErrStale              = errors.New("stale planning draft revision")
	ErrResolved           = errors.New("planning draft already resolved")
	ErrNoChange           = errors.New("planning draft unchanged")
	ErrProposalMismatch   = errors.New("approved proposal does not match current revision")
	ErrOperationActive    = errors.New("planning draft has an active AI operation")
	ErrProjectUnavailable = errors.New("approved project unavailable")
)

type Status string

const (
	Open     Status = "open"
	Approved Status = "approved"
	Rejected Status = "rejected"
)

type ChangeKind string

const (
	Created            ChangeKind = "created"
	InputEdited        ChangeKind = "input_edited"
	ProposalEdited     ChangeKind = "proposal_edited"
	ManualChange       ChangeKind = "manual_change"
	InitialAIEvaluated ChangeKind = "initial_ai_evaluated"
	DailyAIUpdated     ChangeKind = "daily_ai_updated"
	DeadlineSuggestion ChangeKind = "deadline_suggestion"
	CombinedUpdate     ChangeKind = "combined_update"
)

type Digest [32]byte

func HashJSON(value string) Digest {
	return sha256.Sum256([]byte(value))
}

type Draft struct {
	ID               id.UUID
	CurrentRevision  int64
	Status           Status
	Timezone         string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ResolvedAt       time.Time
	ResolvedBy       string
	ResolutionReason string
}

type Revision struct {
	DraftID        id.UUID
	Number         int64
	Parent         int64 // zero represents NULL for the first revision
	Kind           ChangeKind
	Actor          string
	Summary        string
	InputJSON      string
	InputDigest    Digest
	ProposalJSON   string // empty represents NULL
	ProposalDigest *Digest
	CreatedAt      time.Time
}

type Approval struct {
	DraftID          id.UUID
	ApprovedRevision int64
	ProposalDigest   Digest
	ProjectID        id.UUID
	Actor            string
	At               time.Time
}

type Aggregate struct {
	Draft     Draft
	Revisions []Revision
	Approval  *Approval
}

type CreateCommand struct {
	ID        id.UUID
	Timezone  string
	Actor     string
	InputJSON string
	At        time.Time
}

type EditCommand struct {
	ID               id.UUID
	ExpectedRevision int64
	Kind             ChangeKind
	Actor            string
	Summary          string
	InputJSON        string
	ProposalJSON     string
	At               time.Time
}

type ResolveCommand struct {
	ID               id.UUID
	ExpectedRevision int64
	Actor            string
	Reason           string
	At               time.Time
}

type ApprovalCommand struct {
	ResolveCommand
	ProposalDigest Digest
}

func validText(value string, max int, required bool) bool {
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) ||
		utf8.RuneCountInString(value) > max {
		return false
	}
	return !required || strings.TrimSpace(value) != ""
}

func validJSON(value string, max int) bool {
	trimmed := strings.TrimSpace(value)
	return len(value) <= max && utf8.ValidString(value) &&
		strings.HasPrefix(trimmed, "{") && json.Valid([]byte(value))
}

func validTime(value time.Time) bool {
	return !value.IsZero() && value.UnixMilli() >= 0
}

func millis(value time.Time) time.Time {
	return time.UnixMilli(value.UnixMilli()).UTC()
}

func validKind(kind ChangeKind) bool {
	switch kind {
	case Created, InputEdited, ProposalEdited, ManualChange,
		InitialAIEvaluated, DailyAIUpdated, DeadlineSuggestion, CombinedUpdate:
		return true
	default:
		return false
	}
}

func New(command CreateCommand) (Aggregate, error) {
	if command.ID.IsZero() || !validTime(command.At) ||
		!validText(command.Timezone, 64, true) ||
		command.Timezone == "Local" ||
		!validText(command.Actor, 128, true) ||
		!validJSON(command.InputJSON, MaxInputBytes) {
		return Aggregate{}, ErrInvalid
	}
	if _, err := time.LoadLocation(command.Timezone); err != nil {
		return Aggregate{}, ErrInvalid
	}

	at := millis(command.At)
	result := Aggregate{
		Draft: Draft{
			ID: command.ID, CurrentRevision: 1, Status: Open,
			Timezone: command.Timezone, CreatedAt: at, UpdatedAt: at,
		},
		Revisions: []Revision{{
			DraftID: command.ID, Number: 1, Kind: Created,
			Actor: command.Actor, InputJSON: command.InputJSON,
			InputDigest: HashJSON(command.InputJSON), CreatedAt: at,
		}},
	}
	return result, result.Validate()
}

// Validate detects corrupted revision history, payloads and resolution binding.
func (a Aggregate) Validate() error {
	d := a.Draft
	if d.ID.IsZero() || d.CurrentRevision < 1 ||
		int64(len(a.Revisions)) != d.CurrentRevision ||
		!validText(d.Timezone, 64, true) || d.Timezone == "Local" ||
		!validTime(d.CreatedAt) || !validTime(d.UpdatedAt) ||
		d.UpdatedAt.Before(d.CreatedAt) {
		return ErrInvalid
	}
	if _, err := time.LoadLocation(d.Timezone); err != nil {
		return ErrInvalid
	}
	for i, r := range a.Revisions {
		if r.DraftID != d.ID || r.Number != int64(i)+1 || r.Parent != int64(i) ||
			!validKind(r.Kind) || !validText(r.Actor, 128, true) ||
			!validText(r.Summary, 1024, false) || !validTime(r.CreatedAt) ||
			!validJSON(r.InputJSON, MaxInputBytes) || r.InputDigest != HashJSON(r.InputJSON) {
			return ErrInvalid
		}
		if i == 0 {
			if r.Kind != Created || !r.CreatedAt.Equal(d.CreatedAt) || r.ProposalJSON != "" {
				return ErrInvalid
			}
		} else {
			previous := a.Revisions[i-1]
			if r.Kind == Created || r.CreatedAt.Before(previous.CreatedAt) {
				return ErrInvalid
			}
			switch r.Kind {
			case InputEdited, ManualChange:
				if r.InputJSON == previous.InputJSON || r.ProposalJSON != "" {
					return ErrInvalid
				}
			case ProposalEdited:
				if r.InputJSON != previous.InputJSON || r.ProposalJSON == "" ||
					r.ProposalJSON == previous.ProposalJSON {
					return ErrInvalid
				}
			}
		}
		if r.ProposalJSON == "" {
			if r.ProposalDigest != nil {
				return ErrInvalid
			}
		} else if !validJSON(r.ProposalJSON, MaxProposalBytes) ||
			r.ProposalDigest == nil || *r.ProposalDigest != HashJSON(r.ProposalJSON) {
			return ErrInvalid
		}
	}
	current := a.Revisions[len(a.Revisions)-1]
	if d.UpdatedAt.Before(current.CreatedAt) {
		return ErrInvalid
	}
	switch d.Status {
	case Open:
		if a.Approval != nil || !d.ResolvedAt.IsZero() || d.ResolvedBy != "" ||
			d.ResolutionReason != "" || !d.UpdatedAt.Equal(current.CreatedAt) {
			return ErrInvalid
		}
	case Approved, Rejected:
		if !validTime(d.ResolvedAt) ||
			!validText(d.ResolvedBy, 128, true) ||
			!validText(d.ResolutionReason, 2048, d.Status == Rejected) ||
			d.UpdatedAt.Before(d.ResolvedAt) {
			return ErrInvalid
		}
		if d.Status == Rejected {
			if a.Approval != nil || !d.UpdatedAt.Equal(d.ResolvedAt) {
				return ErrInvalid
			}
		} else {
			p := a.Approval
			if p == nil || p.DraftID != d.ID || p.ApprovedRevision < 1 ||
				p.ApprovedRevision > d.CurrentRevision || p.ProjectID.IsZero() ||
				p.Actor != d.ResolvedBy || !p.At.Equal(d.ResolvedAt) {
				return ErrInvalid
			}
			approved := a.Revisions[p.ApprovedRevision-1]
			if approved.ProposalDigest == nil ||
				p.ProposalDigest != *approved.ProposalDigest ||
				d.ResolvedAt.Before(approved.CreatedAt) {
				return ErrInvalid
			}
			if d.CurrentRevision == p.ApprovedRevision {
				if !d.UpdatedAt.Equal(d.ResolvedAt) {
					return ErrInvalid
				}
			} else {
				if a.Revisions[p.ApprovedRevision].CreatedAt.Before(d.ResolvedAt) ||
					!d.UpdatedAt.Equal(current.CreatedAt) {
					return ErrInvalid
				}
			}
		}
	default:
		return ErrInvalid
	}
	return nil
}

func (a Aggregate) check(id id.UUID, expected int64, actor string, at time.Time) error {
	if err := a.Validate(); err != nil {
		return err
	}
	if id != a.Draft.ID || !validText(actor, 128, true) ||
		!validTime(at) || millis(at).Before(a.Draft.UpdatedAt) {
		return ErrInvalid
	}
	if expected != a.Draft.CurrentRevision {
		return ErrStale
	}
	if a.Draft.Status != Open {
		return ErrResolved
	}
	return nil
}

// AppendManual deliberately cannot create AI-origin revisions. Those must be
// committed by the durable operation transaction in the next implementation batch.
func (a Aggregate) AppendManual(command EditCommand) (Aggregate, error) {
	if err := a.check(command.ID, command.ExpectedRevision, command.Actor, command.At); err != nil {
		return Aggregate{}, err
	}
	if !validText(command.Summary, 1024, false) ||
		!validJSON(command.InputJSON, MaxInputBytes) ||
		a.Draft.CurrentRevision == math.MaxInt64 {
		return Aggregate{}, ErrInvalid
	}
	current := a.Revisions[len(a.Revisions)-1]
	switch command.Kind {
	case InputEdited, ManualChange:
		// Changed input cannot retain a previous proposal as current.
		if command.InputJSON == current.InputJSON {
			return Aggregate{}, ErrNoChange
		}
		if command.ProposalJSON != "" {
			return Aggregate{}, ErrInvalid
		}
	case ProposalEdited:
		if command.InputJSON != current.InputJSON ||
			!validJSON(command.ProposalJSON, MaxProposalBytes) {
			return Aggregate{}, ErrInvalid
		}
		if command.ProposalJSON == current.ProposalJSON {
			return Aggregate{}, ErrNoChange
		}
	default:
		return Aggregate{}, ErrInvalid
	}
	next := a
	next.Revisions = append([]Revision(nil), a.Revisions...)
	for i := range next.Revisions {
		if next.Revisions[i].ProposalDigest != nil {
			digest := *next.Revisions[i].ProposalDigest
			next.Revisions[i].ProposalDigest = &digest
		}
	}
	at := millis(command.At)
	r := Revision{
		DraftID: command.ID, Number: current.Number + 1, Parent: current.Number,
		Kind: command.Kind, Actor: command.Actor, Summary: command.Summary,
		InputJSON: command.InputJSON, InputDigest: HashJSON(command.InputJSON),
		ProposalJSON: command.ProposalJSON, CreatedAt: at,
	}
	if r.ProposalJSON != "" {
		digest := HashJSON(r.ProposalJSON)
		r.ProposalDigest = &digest
	}
	next.Revisions = append(next.Revisions, r)
	next.Draft.CurrentRevision = r.Number
	next.Draft.UpdatedAt = at
	return next, next.Validate()
}

func (a Aggregate) Reject(command ResolveCommand) (Aggregate, error) {
	if err := a.check(command.ID, command.ExpectedRevision, command.Actor, command.At); err != nil {
		return Aggregate{}, err
	}
	if !validText(command.Reason, 2048, true) {
		return Aggregate{}, ErrInvalid
	}
	a.Draft.Status = Rejected
	a.Draft.ResolvedBy = command.Actor
	a.Draft.ResolutionReason = command.Reason
	a.Draft.ResolvedAt = millis(command.At)
	a.Draft.UpdatedAt = a.Draft.ResolvedAt
	return a, a.Validate()
}

func (a Aggregate) CheckApproval(command ApprovalCommand) (Revision, error) {
	if err := a.check(command.ID, command.ExpectedRevision, command.Actor, command.At); err != nil {
		return Revision{}, err
	}
	if !validText(command.Reason, 2048, false) {
		return Revision{}, ErrInvalid
	}
	r := a.Revisions[len(a.Revisions)-1]
	if r.ProposalDigest == nil || *r.ProposalDigest != command.ProposalDigest {
		return Revision{}, ErrProposalMismatch
	}
	// Do not share an aggregate's mutable pointer with the approval materializer.
	digest := *r.ProposalDigest
	r.ProposalDigest = &digest
	return r, nil
}

func (a Aggregate) Approve(command ApprovalCommand, projectID id.UUID) (Aggregate, error) {
	if _, err := a.CheckApproval(command); err != nil {
		return Aggregate{}, err
	}
	if projectID.IsZero() {
		return Aggregate{}, ErrProjectUnavailable
	}
	a.Draft.Status = Approved
	a.Draft.ResolvedBy = command.Actor
	a.Draft.ResolutionReason = command.Reason
	a.Draft.ResolvedAt = millis(command.At)
	a.Draft.UpdatedAt = a.Draft.ResolvedAt
	a.Approval = &Approval{
		DraftID: command.ID, ApprovedRevision: command.ExpectedRevision,
		ProposalDigest: command.ProposalDigest, ProjectID: projectID,
		Actor: command.Actor, At: a.Draft.ResolvedAt,
	}
	return a, a.Validate()
}
