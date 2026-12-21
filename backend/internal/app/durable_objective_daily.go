package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
)

type ObjectiveFreePolicy struct {
	AutoDaily bool                         `json:"auto_daily"`
	Grants    []draftsqlite.FreeAllocation `json:"grants"`
}

// The policy file contains no provider credential. Its grant records must be
// based on the user's actual current free-account quota/model eligibility.
func ReadObjectiveFreePolicy(path string) (ObjectiveFreePolicy, error) {
	var p ObjectiveFreePolicy
	f, err := os.Open(path)
	if err != nil {
		return p, err
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 256*1024))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return p, errors.New("invalid objective free policy")
	}
	if len(p.Grants) > 16 {
		return p, drafts.ErrInvalid
	}
	return p, nil
}

type DailyObjectiveResult struct {
	Checked   int `json:"checked"`
	Eligible  int `json:"eligible"`
	Evaluated int `json:"evaluated"`
	Deferred  int `json:"deferred"`
}

func (s *DurableObjectiveService) RunDailyOnce(ctx context.Context, p ObjectiveFreePolicy) (DailyObjectiveResult, error) {
	var result DailyObjectiveResult
	ids, err := s.repo.ListObjectives(ctx)
	if err != nil {
		return result, err
	}
	var failures error
	for _, draftID := range ids {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		claimed, err := s.repo.ClaimDailyCheck(ctx, draftID, s.now())
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		if !claimed {
			continue
		}
		result.Checked++
		eligible, err := s.Eligibility(ctx, draftID)
		if errors.Is(err, drafts.ErrOperationActive) || errors.Is(err, drafts.ErrStale) {
			result.Deferred++
			continue
		}
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		if !eligible.ManualReassessment {
			continue
		}
		result.Eligible++
		// A deadline state never enables or invokes this path.
		if !p.AutoDaily || s.credentials == nil {
			result.Deferred++
			continue
		}
		_, err = s.Evaluate(ctx, DurableEvaluationCommand{
			DraftID: draftID, ExpectedRevision: eligible.Revision, Kind: "manual_change", Actor: "user", Grants: p.Grants,
		})
		if errors.Is(err, draftsqlite.ErrFreeAllocation) || errors.Is(err, draftsqlite.ErrBudgetExhausted) ||
			errors.Is(err, drafts.ErrOperationActive) || errors.Is(err, drafts.ErrStale) {
			result.Deferred++
			continue
		}
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		result.Evaluated++
	}
	return result, failures
}

func (a *Application) runDurableObjectiveDaily(ctx context.Context) {
	s, err := a.DurableObjectives()
	if err != nil {
		return
	}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		// Only expired leases are recovered here. Other processes may be
		// using the database, so an unexpired request must not be stolen.
		if _, err := s.repo.RecoverExpired(ctx, s.now()); err != nil && ctx.Err() == nil {
			a.logger.Warn("durable AI lease recovery deferred")
		}
		p, err := ReadObjectiveFreePolicy(filepath.Join(a.config.DataDir, "ai-free-allowances.json"))
		if err != nil {
			p = ObjectiveFreePolicy{}
		}
		if _, err := s.RunDailyOnce(ctx, p); err != nil && ctx.Err() == nil {
			a.logger.Warn("durable objective daily check deferred")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
