package app

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	execsqlite "github.com/ashklucy5/finishline/backend/internal/features/execution/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestPhase8AExecutionInsights(t *testing.T) {
	ctx := context.Background()
	_, db, now := durableFixture(t)

	*now = time.Date(
		2026, 12, 20, 23, 58, 30, 0, time.UTC,
	)

	repo, err := execsqlite.NewRepository(
		db.Writer(),
		db.Reader(),
		executionTestClock{now},
	)
	if err != nil {
		t.Fatal(err)
	}

	a := &Application{
		execution: &executionService{
			repo: repo,
			zone: "UTC",
		},
	}

	p, other, task, otherTask :=
		id.UUID{11}, id.UUID{12}, id.UUID{13}, id.UUID{14}

	for _, project := range []id.UUID{p, other} {
		if _, err := db.Writer().ExecContext(
			ctx,
			"INSERT INTO projects(id,title,created_at_ms,updated_at_ms) VALUES(?,?,?,?)",
			project.Bytes(),
			"Analytics fixture",
			now.UnixMilli(),
			now.UnixMilli(),
		); err != nil {
			t.Fatal(err)
		}
	}

	for _, pair := range [][2]id.UUID{
		{task, p},
		{otherTask, other},
	} {
		if _, err := db.Writer().ExecContext(
			ctx,
			"INSERT INTO tasks(id,project_id,title,created_at_ms,updated_at_ms) VALUES(?,?,?,?,?)",
			pair[0].Bytes(),
			pair[1].Bytes(),
			"Work",
			now.UnixMilli(),
			now.UnixMilli(),
		); err != nil {
			t.Fatal(err)
		}
	}

	commit, err := repo.CreateCommitment(ctx, execution.CommitCommand{
		TaskID:       task,
		TaskRevision: 1,
		Zone:         "UTC",
		Start:        now.Add(time.Minute),
		End:          now.Add(2 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		commit, err = repo.PostponeCommitment(
			ctx,
			execution.PostponeCommand{
				ID:           commit.ID,
				Revision:     commit.Revision,
				TaskRevision: 1,
				Zone:         "UTC",
				Start:        commit.End,
				End:          commit.End.Add(time.Minute),
				Reason:       "Review capacity",
			},
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	session, err := repo.StartFocus(ctx, execution.StartFocusCommand{
		TaskID:       task,
		TaskRevision: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	change := func(delta time.Duration, action string) {
		t.Helper()

		*now = now.Add(delta)
		token := *session.LeaseToken

		session, err = repo.ChangeFocus(ctx, execution.FocusCommand{
			ID:       session.ID,
			Token:    token,
			Revision: session.Revision,
			Action:   action,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	change(time.Minute, "heartbeat")
	change(30*time.Second, "pause")
	change(30*time.Second, "resume")
	change(30*time.Second, "heartbeat")
	change(30*time.Second, "end")

	if _, err := repo.ReviewFocus(ctx, execution.ReviewCommand{
		SessionID:       session.ID,
		Outcome:         "progressed",
		ConfirmedMillis: 150000,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.ReviewFocus(ctx, execution.ReviewCommand{
		SessionID:       session.ID,
		ExpectedVersion: 1,
		Outcome:         "blocked",
		ConfirmedMillis: 120000,
	}); err != nil {
		t.Fatal(err)
	}

	*now = commit.End.Add(time.Second)

	if n, err := repo.ResolveExpiredCommitments(ctx); err != nil || n != 1 {
		t.Fatalf("expire: %d %v", n, err)
	}

	shortSession := func(taskID id.UUID, outcome string) {
		t.Helper()

		session, err = repo.StartFocus(ctx, execution.StartFocusCommand{
			TaskID:       taskID,
			TaskRevision: 1,
		})
		if err != nil {
			t.Fatal(err)
		}

		change(30*time.Second, "end")

		if outcome != "" {
			if _, err := repo.ReviewFocus(ctx, execution.ReviewCommand{
				SessionID:       session.ID,
				Outcome:         outcome,
				ConfirmedMillis: 10000,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}

	shortSession(task, "blocked")
	shortSession(task, "")
	shortSession(otherTask, "progressed")

	open, err := repo.CreateCommitment(ctx, execution.CommitCommand{
		TaskID:       task,
		TaskRevision: 1,
		Zone:         "UTC",
		Start:        now.Add(time.Minute),
		End:          now.Add(2 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}

	*now = open.End.Add(time.Second)

	q := execution.AnalyticsQuery{
		From:      "2026-12-20",
		Until:     "2026-12-22",
		ProjectID: &p,
	}

	report, err := a.ExecutionInsights(ctx, q)
	if err != nil {
		t.Fatal(err)
	}

	m := report.Total

	if len(report.Daily) != 2 ||
		len(report.Weekly) != 2 ||
		report.Daily[0].Metrics.ObservedFocusMillis != 90000 ||
		report.Daily[1].Metrics.ObservedFocusMillis != 120000 ||
		m.ObservedFocusMillis != 210000 ||
		m.ConfirmedSessionMillis != 130000 ||
		m.EndedSessions != 3 ||
		m.ReviewedSessions != 2 ||
		m.BlockedSessions != 2 ||
		m.CommitmentsDue != 4 ||
		m.Postponed != 2 ||
		m.Missed != 1 ||
		m.OverdueOpen != 1 {
		t.Fatalf("incorrect execution metrics: %+v", report)
	}

	if len(report.Guidance) != 4 ||
		report.Guidance[0].RuleID != "execution.overdue_unresolved" ||
		report.Guidance[1].RuleID != "execution.review_gap" ||
		report.Guidance[2].RuleID != "execution.repeated_setbacks" ||
		report.Guidance[2].TaskID == nil ||
		*report.Guidance[2].TaskID != task ||
		report.Guidance[3].RuleID != "execution.repeated_obstacles" {
		t.Fatalf("incorrect guidance: %+v", report.Guidance)
	}

	again, err := a.ExecutionInsights(ctx, q)
	if err != nil || !reflect.DeepEqual(report, again) {
		t.Fatalf("non-deterministic snapshot: %v", err)
	}

	current, err := repo.GetCommitment(ctx, open.ID)
	if err != nil ||
		current.Status != "committed" ||
		current.Revision != open.Revision {
		t.Fatalf("analytics mutated commitment: %+v %v", current, err)
	}

	all, err := a.ExecutionInsights(ctx, execution.AnalyticsQuery{
		From:  q.From,
		Until: q.Until,
	})
	if err != nil ||
		all.Total.ObservedFocusMillis != 240000 ||
		all.Total.EndedSessions != 4 {
		t.Fatalf("scope: %+v %v", all, err)
	}

	unknown := id.UUID{99}
	q.ProjectID = &unknown

	if _, err = a.ExecutionInsights(ctx, q); !errors.Is(err, execution.ErrNotFound) {
		t.Fatalf("unknown project: %v", err)
	}

	*now = now.Add(time.Second)

	if _, err := repo.AddAccountability(
		ctx,
		execution.AccountabilityCommand{
			TaskID:   task,
			Decision: "revise_plan",
			Reason:   "Review completed",
		},
	); err != nil {
		t.Fatal(err)
	}

	q.ProjectID = &p

	after, err := a.ExecutionInsights(ctx, q)
	if err != nil ||
		len(after.Guidance) != 3 ||
		after.Total.Missed != 1 ||
		after.Total.Postponed != 2 {
		t.Fatalf(
			"review should suppress repeated setback advice, not history: %+v %v",
			after,
			err,
		)
	}

	t.Log("PHASE8A_CIVIL_DAY_FOCUS_REVIEW_COMMITMENTS_GUIDANCE=PASS")
}

func TestPhase8AAnalyticsWindow(t *testing.T) {
	now := time.Date(
		2026, 11, 3, 12, 0, 0, 0, time.UTC,
	)

	q := execution.AnalyticsQuery{
		From:  "2026-11-01",
		Until: "2026-11-02",
		Zone:  "America/New_York",
	}

	s, err := execution.NewAnalyticsSnapshot(q, now)
	if err != nil ||
		len(s.Days) != 1 ||
		s.Days[0].End.Sub(s.Days[0].Start) != 25*time.Hour {
		t.Fatalf("DST day: %+v %v", s, err)
	}

	for _, invalid := range []execution.AnalyticsQuery{
		{From: "2026-11-01", Until: "2026-11-01", Zone: "UTC"},
		{From: "2026-11-04", Until: "2026-11-05", Zone: "UTC"},
		{From: "2026-01-01", Until: "2026-11-01", Zone: "UTC"},
		{From: "2026-11-01", Until: "2026-11-02", Zone: "Local"},
	} {
		if _, err := execution.NewAnalyticsSnapshot(
			invalid,
			now,
		); !errors.Is(err, execution.ErrInvalid) {
			t.Fatalf("accepted invalid window: %+v %v", invalid, err)
		}
	}

	t.Log("PHASE8A_CIVIL_WINDOW_VALIDATION=PASS")
}
