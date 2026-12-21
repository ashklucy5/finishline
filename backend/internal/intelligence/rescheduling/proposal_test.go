package rescheduling

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestProposalReviewAndConsent(
	t *testing.T,
) {
	v, in := replanFixture(t)

	in.Current.ReadModelVersion =
		readmodel.ReadModelVersion

	in.Current.Project.ID =
		in.Current.ProjectID

	for _, item := range in.Work {
		for i := range in.Current.Tasks {
			m := &in.Current.Tasks[i]

			if m.ID != item.Candidate.Task.ID() {
				continue
			}

			if d := item.Candidate.Task.Deadline(); d != nil {
				m.DeadlineKind = string(d.Kind)

				ms := d.DueAt.UnixMilli()

				m.DueAtMillis = &ms
			}
		}
	}

	for _, e := range in.Current.Graph.Dependencies() {
		in.Current.Dependencies = append(
			in.Current.Dependencies,
			readmodel.DependencyEdge{
				PredecessorTaskID: e.PredecessorTaskID(),
				SuccessorTaskID:   e.SuccessorTaskID(),
				Type:              string(e.Type()),
				LagMinutes:        e.LagMinutes(),
			},
		)
	}

	source := SourceStamp{
		Key:             v.Key(),
		ProjectRevision: 1,
		GraphRevision:   in.Current.GraphRevision,
		LatestVersion:   v.Version(),
		BaselineDigest:  Digest(v.SnapshotJSON()),
		Fingerprint:     Digest("fixture"),
	}

	p, err := BuildProposal(
		context.Background(),
		v,
		source,
		in,
		in.Observation.ObservedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	d, err := p.Document()
	if err != nil {
		t.Fatal(err)
	}

	if len(d.Candidates) != 3 ||
		d.DeadlineRisk != nil ||
		len(d.MissingRiskEstimates) != 1 ||
		d.MissingRiskEstimates[0].TaskID != (id.UUID{5}) ||
		d.Candidates[1].Comparison.TargetVersion != 2 {

		t.Fatalf(
			"bad proposal: %+v",
			d,
		)
	}

	c := ApprovalCommand{
		ProposalID:     d.ID,
		ExpectedDigest: p.Digest(),
		Strategy:       StrategyDeadlineFirst,
		Actor:          "local-user",
		Reason:         "recover deadline",
		ApprovedAt:     d.CreatedAt,
	}

	// The plan contains unfinished work.
	// It cannot be approved without acknowledgement.
	if _, _, err := p.SelectForApproval(c); !errors.Is(
		err,
		ErrIncompletePlan,
	) {
		t.Fatal(err)
	}

	c.AcceptIncomplete = true

	_, s, err := p.SelectForApproval(c)

	if err != nil ||
		s.Feasibility.Scheduled != 2 {

		t.Fatal(
			err,
			s.Feasibility,
		)
	}

	// Neither document access nor approval selection
	// may expose mutable internal proposal state.
	s.Free[0].Start = time.Time{}

	d.Candidates[1].Alternative.Snapshot.Free[0].Start =
		time.Time{}

	_, s, err = p.SelectForApproval(c)

	if err != nil ||
		s.Free[0].Start.IsZero() {

		t.Fatal(
			"mutation leaked",
			err,
		)
	}

	// Reject approval of a document other than
	// the one the user reviewed.
	bad := c

	bad.ExpectedDigest = Digest("different")

	if _, _, err := p.SelectForApproval(bad); !errors.Is(
		err,
		ErrStaleProposal,
	) {
		t.Fatal(err)
	}

	// The first proposed reservation has already begun.
	bad = c

	bad.ApprovedAt = c.ApprovedAt.Add(
		time.Minute,
	)

	if _, _, err := p.SelectForApproval(bad); !errors.Is(
		err,
		ErrExpiredPlan,
	) {
		t.Fatal(err)
	}

	bad = c

	bad.Reason = ""

	if _, _, err := p.SelectForApproval(bad); !errors.Is(
		err,
		ErrInvalidProposal,
	) {
		t.Fatal(err)
	}

	if _, err := RestoreProposal(
		p.JSON() + "{}",
	); err == nil {
		t.Fatal("trailing JSON accepted")
	}

	if _, err := RestoreProposal(
		strings.Replace(
			p.JSON(),
			`"Format":1`,
			`"Format":2`,
			1,
		),
	); err == nil {
		t.Fatal("unsupported format accepted")
	}

	// The proposal cannot be generated against
	// a superseded baseline version.
	source.LatestVersion++

	if _, err := BuildProposal(
		context.Background(),
		v,
		source,
		in,
		in.Observation.ObservedAt,
	); !errors.Is(
		err,
		ErrStaleProposal,
	) {
		t.Fatal(err)
	}
}
