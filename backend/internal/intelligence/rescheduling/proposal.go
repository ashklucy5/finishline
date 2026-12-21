package rescheduling

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/roadmap"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const ProposalFormat = 1

var (
	ErrInvalidProposal = errors.New(
		"invalid rescheduling proposal",
	)

	ErrStaleProposal = errors.New(
		"rescheduling proposal source changed",
	)

	ErrProposalNotFound = errors.New(
		"rescheduling proposal not found",
	)

	ErrAlreadyApproved = errors.New(
		"rescheduling proposal already approved differently",
	)

	ErrIncompletePlan = errors.New(
		"incomplete rescheduling plan requires explicit acknowledgement",
	)

	ErrExpiredPlan = errors.New(
		"rescheduling plan contains elapsed reservations or expired horizon",
	)
)

// SourceStamp is captured by trusted storage before gathering
// the planning inputs.
//
// The caller must gather a coherent input view. Storage must
// recheck the stamp when saving and approving the proposal.
type SourceStamp struct {
	Key scheduling.SchedulePlanKey

	ProjectRevision int64
	GraphRevision   int64
	LatestVersion   int64

	BaselineDigest string
	Fingerprint    string
}

func Digest(value string) string {
	sum := sha256.Sum256([]byte(value))

	return hex.EncodeToString(sum[:])
}

func validDigest(value string) bool {
	b, err := hex.DecodeString(value)

	return err == nil &&
		len(b) == sha256.Size &&
		value == strings.ToLower(value)
}

func (s SourceStamp) Validate() error {
	if err := s.Key.Validate(); err != nil {
		return err
	}

	if s.ProjectRevision < 1 ||
		s.GraphRevision < 1 ||
		s.LatestVersion < 1 ||
		s.LatestVersion == math.MaxInt64 ||
		!validDigest(s.BaselineDigest) ||
		!validDigest(s.Fingerprint) {

		return ErrInvalidProposal
	}

	return nil
}

type ProposalCandidate struct {
	Alternative ReplanAlternative

	// TargetVersion is prospective until the
	// approval transaction commits.
	Comparison scheduling.ScheduleComparison
}

type ProposalDocument struct {
	Format    int
	ID        id.UUID
	CreatedAt time.Time

	Source SourceStamp
	Impact MissedWorkImpact

	DeadlineRisk *DeadlineRiskReport

	MissingRiskEstimates []roadmap.MissingDurationEstimate

	Candidates []ProposalCandidate
}

// Proposal owns its immutable review document.
//
// Decode returns a fresh copy.
//
// A digest identifies exactly what the user reviewed.
// It is not a digital signature.
type Proposal struct {
	raw string
}

func (p Proposal) JSON() string {
	return p.raw
}

func (p Proposal) Digest() string {
	return Digest(p.raw)
}

func (p Proposal) Document() (ProposalDocument, error) {
	return decodeProposal(p.raw)
}

// BuildProposal combines the existing rescheduling,
// deadline-risk and schedule-comparison engines.
//
// The baseline must be the latest version represented
// by the captured source stamp.
//
// No persistence or approval occurs here.
func BuildProposal(
	ctx context.Context,
	baseline scheduling.SchedulePlanVersion,
	source SourceStamp,
	in ReplanInput,
	createdAt time.Time,
) (Proposal, error) {
	if err := source.Validate(); err != nil {
		return Proposal{}, err
	}

	if in.Current == nil ||
		source.Key != baseline.Key() ||
		source.LatestVersion != baseline.Version() ||
		source.BaselineDigest != Digest(baseline.SnapshotJSON()) ||
		source.GraphRevision != in.Current.GraphRevision {

		return Proposal{}, ErrStaleProposal
	}

	if !validRiskTime(createdAt) ||
		createdAt.Before(in.Observation.ObservedAt) {

		return Proposal{}, ErrInvalidProposal
	}

	replanned, err := BuildReplanAlternatives(
		ctx,
		baseline,
		in,
	)
	if err != nil {
		return Proposal{}, err
	}

	proposalID, err := id.NewUUIDv7At(createdAt)
	if err != nil {
		return Proposal{}, err
	}

	d := ProposalDocument{
		Format:    ProposalFormat,
		ID:        proposalID,
		CreatedAt: createdAt.UTC(),
		Source:    source,
		Impact:    replanned.Impact,
	}

	// Use the resolved remaining-work evidence from
	// the normal alternative.
	//
	// Missing effort leaves the CPM report explicitly
	// unavailable rather than assuming zero duration.
	inputs := make(
		map[id.UUID]RemainingTaskInput,
	)

	for _, item := range replanned.Alternatives[0].Snapshot.Tasks {
		n, _ := in.Current.Graph.Node(item.TaskID)

		if n.State == graph.NodeCompleted ||
			n.State == graph.NodeSkipped {

			continue
		}

		r := RemainingTaskInput{
			EffectiveDeadline: item.EffectiveDeadline,
		}

		if item.Estimate != nil &&
			item.Estimate.LikelyMinutes != nil {

			n := int64(*item.Estimate.LikelyMinutes)

			r.RemainingMinutes = &n
		}

		inputs[item.TaskID] = r
	}

	risk, err := AnalyzeDeadlineRisk(
		baseline,
		in.Current,
		in.Observation,
		inputs,
	)
	if err != nil {
		var missing *roadmap.MissingDurationEstimatesError

		if !errors.As(err, &missing) {
			return Proposal{}, err
		}

		d.MissingRiskEstimates = missing.Tasks

	} else {
		d.DeadlineRisk = &risk
	}

	for _, a := range replanned.Alternatives {
		candidate, err := scheduling.NewSchedulePlanVersion(
			source.Key,
			source.LatestVersion+1,
			createdAt,
			a.Snapshot,
		)
		if err != nil {
			return Proposal{}, err
		}

		comparison, err := scheduling.CompareScheduleVersions(
			baseline,
			candidate,
		)
		if err != nil {
			return Proposal{}, err
		}

		d.Candidates = append(
			d.Candidates,
			ProposalCandidate{
				Alternative: a,
				Comparison:  comparison,
			},
		)
	}

	raw, err := json.Marshal(d)
	if err != nil {
		return Proposal{}, err
	}

	return RestoreProposal(string(raw))
}

// RestoreProposal is the trusted persistence read boundary.
//
// It validates structural compatibility and candidate snapshots.
// It does not independently prove the provenance of arbitrary
// externally supplied JSON.
func RestoreProposal(raw string) (Proposal, error) {
	if _, err := decodeProposal(raw); err != nil {
		return Proposal{}, err
	}

	return Proposal{
		raw: raw,
	}, nil
}

func decodeProposal(
	raw string,
) (ProposalDocument, error) {
	var d ProposalDocument

	decoder := json.NewDecoder(
		strings.NewReader(raw),
	)

	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&d); err != nil {
		return ProposalDocument{}, err
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return ProposalDocument{}, ErrInvalidProposal
	}

	if err := d.Source.Validate(); err != nil {
		return ProposalDocument{}, err
	}

	if d.Format != ProposalFormat ||
		d.ID.IsZero() ||
		!validRiskTime(d.CreatedAt) ||
		d.CreatedAt.Before(d.Impact.Observation.ObservedAt) ||
		d.Impact.Key != d.Source.Key ||
		d.Impact.BaselineVersion != d.Source.LatestVersion ||
		d.Impact.SourceGraphRevision != d.Source.GraphRevision ||
		len(d.Candidates) != 3 ||
		(d.DeadlineRisk == nil) != (len(d.MissingRiskEstimates) > 0) {

		return ProposalDocument{}, ErrInvalidProposal
	}

	for i, strategy := range []ReplanStrategy{
		StrategyPriority,
		StrategyDeadlineFirst,
		StrategyAffectedFirst,
	} {
		c := d.Candidates[i]

		s := c.Alternative.Snapshot

		if c.Alternative.Strategy != strategy ||
			s.GraphRevision != d.Source.GraphRevision ||
			s.Horizon.Start.Before(d.Impact.Observation.ObservedAt) ||
			c.Comparison.Key != d.Source.Key ||
			c.Comparison.BaselineVersion != d.Source.LatestVersion ||
			c.Comparison.TargetVersion != d.Source.LatestVersion+1 {

			return ProposalDocument{}, ErrInvalidProposal
		}

		if err := s.Validate(d.Source.Key); err != nil {
			return ProposalDocument{}, err
		}
	}

	return d, nil
}

type ApprovalCommand struct {
	ProposalID     id.UUID
	ExpectedDigest string

	Strategy ReplanStrategy

	Actor  string
	Reason string

	ApprovedAt time.Time

	// Incomplete plans require additional explicit consent.
	AcceptIncomplete bool
}

// SelectForApproval checks explicit consent and elapsed
// reservations.
//
// Storage must load the persisted proposal and revalidate
// its source in the same transaction as the version append
// and approval history event.
//
// This method does not persist approval.
func (p Proposal) SelectForApproval(
	c ApprovalCommand,
) (
	ProposalDocument,
	scheduling.ScheduleSnapshot,
	error,
) {
	var empty scheduling.ScheduleSnapshot

	d, err := p.Document()
	if err != nil {
		return d, empty, err
	}

	if c.ProposalID != d.ID ||
		c.ExpectedDigest != p.Digest() {

		return d, empty, ErrStaleProposal
	}

	if !validRiskTime(c.ApprovedAt) ||
		c.ApprovedAt.Before(d.CreatedAt) ||
		!validApprovalText(c.Actor, 128) ||
		!validApprovalText(c.Reason, 2000) {

		return d, empty, ErrInvalidProposal
	}

	for _, candidate := range d.Candidates {
		if candidate.Alternative.Strategy != c.Strategy {
			continue
		}

		s := candidate.Alternative.Snapshot

		if (s.Feasibility.Unscheduled > 0 ||
			!candidate.Alternative.MissedTaskScheduled) &&
			!c.AcceptIncomplete {

			return d, empty, ErrIncompletePlan
		}

		if !c.ApprovedAt.Before(s.Horizon.End) {
			return d, empty, ErrExpiredPlan
		}

		for _, decision := range s.Decisions {
			for _, w := range []*scheduling.Interval{
				decision.Preparation,
				decision.Block,
				decision.Recovery,
			} {
				if w != nil &&
					w.Start.Before(c.ApprovedAt) {

					return d, empty, ErrExpiredPlan
				}
			}
		}

		return d, s, nil
	}

	return d, empty, ErrInvalidProposal
}

func validApprovalText(
	s string,
	limit int,
) bool {
	return s != "" &&
		strings.TrimSpace(s) == s &&
		len([]rune(s)) <= limit
}

type ApprovalResult struct {
	Command ApprovalCommand

	Key     scheduling.SchedulePlanKey
	Version int64

	AlreadyApproved bool
}

// ProposalRepository separates proposal review from
// transactional persistence.
type ProposalRepository interface {
	CaptureSource(
		context.Context,
		scheduling.SchedulePlanKey,
	) (SourceStamp, error)

	SaveProposal(
		context.Context,
		Proposal,
	) error

	GetProposal(
		context.Context,
		id.UUID,
	) (Proposal, error)

	Approve(
		context.Context,
		ApprovalCommand,
	) (ApprovalResult, error)
}
