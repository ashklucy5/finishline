package app

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type ObjectiveApprovalCommand struct {
	DraftID          id.UUID
	ExpectedRevision int64
	ProposalDigest   drafts.Digest
	RouteID          string
	Actor            string
}

func (s *DurableObjectiveService) Approve(ctx context.Context, c ObjectiveApprovalCommand) (drafts.Aggregate, error) {
	a, err := s.repo.Load(ctx, c.DraftID)
	if err != nil {
		return a, err
	}
	if a.Draft.CurrentRevision != c.ExpectedRevision {
		return a, drafts.ErrStale
	}
	at := s.now()
	command := drafts.ApprovalCommand{ResolveCommand: drafts.ResolveCommand{
		ID: c.DraftID, ExpectedRevision: c.ExpectedRevision, Actor: c.Actor, At: at,
	}, ProposalDigest: c.ProposalDigest}
	return s.repo.Approve(ctx, command, func(ctx context.Context, tx *sql.Tx, r drafts.Revision) (id.UUID, error) {
		var i ObjectiveIntake
		if err := json.Unmarshal([]byte(r.InputJSON), &i); err != nil {
			return id.UUID{}, err
		}
		i, err := normalizeIntake(i, a.Draft.Timezone)
		if err != nil {
			return id.UUID{}, err
		}
		request, err := objectiveRequest(i, r.Kind == drafts.DeadlineSuggestion)
		if err != nil {
			return id.UUID{}, err
		}
		proposal, err := semantic.DecodeEvaluationV2(request, []byte(r.ProposalJSON))
		if err != nil {
			return id.UUID{}, err
		}
		return draftsqlite.MaterializeObjective(ctx, tx, r, draftsqlite.MaterializationInput{
			Evaluation: i.Evaluation, LifeAreaID: i.LifeAreaID, Deadline: i.Deadline,
		}, request, proposal, c.RouteID, a.Draft.Timezone, at)
	})
}
