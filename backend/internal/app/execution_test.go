package app

import (
	"context"
	"errors"
	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	execsqlite "github.com/ashklucy5/finishline/backend/internal/features/execution/infrastructure/sqlite"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"testing"
	"time"
)

type executionTestClock struct{ now *time.Time }

func (c executionTestClock) Now() time.Time { return *c.now }

func TestExecutionLifecycle(t *testing.T) {
	ctx := context.Background()
	_, db, now := durableFixture(t) // disposable encrypted DB; normal migration runner
	repo, err := execsqlite.NewRepository(db.Writer(), db.Reader(), executionTestClock{now})
	if err != nil {
		t.Fatal(err)
	}
	a := &Application{execution: &executionService{repo: repo, zone: "UTC"}}
	area, root, child := id.UUID{1}, id.UUID{2}, id.UUID{3}
	sql := func(q string, args ...any) {
		t.Helper()
		if _, e := db.Writer().ExecContext(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	sql(`INSERT INTO life_areas(id,name,created_at_ms,updated_at_ms) VALUES(?,?,?,?)`, area.Bytes(), "Execution test", now.UnixMilli(), now.UnixMilli())
	due := now.Add(4 * time.Hour)
	sql(`INSERT INTO tasks(id,life_area_id,title,deadline_kind,due_at_ms,created_at_ms,updated_at_ms) VALUES(?,?,?,?,?,?,?)`, root.Bytes(), area.Bytes(), "Root", "hard", due.UnixMilli(), now.UnixMilli(), now.UnixMilli())
	sql(`INSERT INTO tasks(id,life_area_id,parent_task_id,title,deadline_kind,due_at_ms,created_at_ms,updated_at_ms) VALUES(?,?,?,?,?,?,?,?)`, child.Bytes(), area.Bytes(), root.Bytes(), "Child", "hard", due.UnixMilli(), now.UnixMilli(), now.UnixMilli())

	start, end := now.Add(time.Minute), now.Add(5*time.Minute)
	c, err := repo.CreateCommitment(ctx, d.CommitCommand{TaskID: root, TaskRevision: 1, Zone: "UTC", Start: start, End: end})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateCommitment(ctx, d.CommitCommand{TaskID: child, TaskRevision: 1, Zone: "UTC", Start: start, End: end}); !errors.Is(err, d.ErrConflict) {
		t.Fatalf("overlap: %v", err)
	}
	if _, err := repo.CreateCommitment(ctx, d.CommitCommand{TaskID: child, TaskRevision: 2, Zone: "UTC", Start: end, End: end.Add(time.Minute)}); !errors.Is(err, d.ErrStale) {
		t.Fatalf("stale task revision: %v", err)
	}
	horizon := scheduling.Interval{Start: *now, End: now.Add(time.Hour)}
	free, skip, err := a.executionCapacity(ctx, horizon, []scheduling.Interval{horizon})
	if err != nil || len(free) != 2 || !skip[root] || !free[0].End.Equal(start) || !free[1].Start.Equal(end) {
		t.Fatalf("reserved capacity: %#v %v", free, err)
	}
	c2, err := repo.PostponeCommitment(ctx, d.PostponeCommand{ID: c.ID, Revision: 1, TaskRevision: 1, Zone: "UTC", Start: end, End: end.Add(time.Minute), Reason: "User moved work"})
	if err != nil || c2.Supersedes == nil || *c2.Supersedes != c.ID {
		t.Fatalf("postpone: %+v %v", c2, err)
	}
	old, err := repo.GetCommitment(ctx, c.ID)
	if err != nil || old.Status != "postponed" {
		t.Fatalf("history: %+v %v", old, err)
	}
	*now = c2.End.Add(time.Second)
	if n, e := repo.ResolveExpiredCommitments(ctx); e != nil || n != 1 {
		t.Fatalf("missed: %d %v", n, e)
	}
	missed, err := repo.GetCommitment(ctx, c2.ID)
	if err != nil || missed.Status != "missed" || missed.RemainingMinutes != nil {
		t.Fatalf("invented effort: %+v %v", missed, err)
	}
	if _, err := repo.AddAccountability(ctx, d.AccountabilityCommand{TaskID: root, CommitmentID: &c2.ID, Decision: "revise_plan", Reason: "Review scope", NextAction: "Estimate remaining work"}); err != nil {
		t.Fatal(err)
	}
	summary, err := repo.Accountability(ctx, root)
	if err != nil || summary.Postponed != 1 || summary.Missed != 1 || len(summary.Reviews) != 1 {
		t.Fatalf("summary: %+v %v", summary, err)
	}

	session, err := repo.StartFocus(ctx, d.StartFocusCommand{TaskID: root, TaskRevision: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.StartFocus(ctx, d.StartFocusCommand{TaskID: child, TaskRevision: 1}); !errors.Is(err, d.ErrState) {
		t.Fatalf("parallel session: %v", err)
	}
	token := *session.LeaseToken
	if _, err := repo.ChangeFocus(ctx, d.FocusCommand{ID: session.ID, Token: id.UUID{123}, Revision: session.Revision, Action: "heartbeat"}); !errors.Is(err, d.ErrLease) {
		t.Fatalf("foreign lease: %v", err)
	}
	step := func(delta time.Duration, action string) {
		t.Helper()
		*now = now.Add(delta)
		v, e := repo.ChangeFocus(ctx, d.FocusCommand{ID: session.ID, Token: token, Revision: session.Revision, Action: action})
		if e != nil {
			t.Fatal(e)
		}
		session = v
	}
	step(40*time.Second, "heartbeat")
	step(20*time.Second, "pause")
	step(45*time.Second, "resume")
	step(30*time.Second, "heartbeat")
	observed := session.Observed
	*now = now.Add(3 * time.Minute)
	if n, e := repo.RecoverExpiredFocus(ctx); n != 1 || e != nil {
		t.Fatalf("recover: %d %v", n, e)
	}
	session, err = repo.GetFocus(ctx, session.ID)
	if err != nil || session.Status != "interrupted" || session.ActiveMillis != 90000 || session.Ended == nil || !session.Ended.Equal(observed) {
		t.Fatalf("focus downtime counted: %+v %v", session, err)
	}
	if _, err := repo.ReviewFocus(ctx, d.ReviewCommand{SessionID: session.ID, Outcome: "progressed", ConfirmedMillis: 90001}); !errors.Is(err, d.ErrEvidence) {
		t.Fatalf("overstated effort: %v", err)
	}
	if _, err := repo.ReviewFocus(ctx, d.ReviewCommand{SessionID: session.ID, Outcome: "progressed", ConfirmedMillis: 90000}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ReviewFocus(ctx, d.ReviewCommand{SessionID: session.ID, ExpectedVersion: 0, Outcome: "progressed", ConfirmedMillis: 90000}); !errors.Is(err, d.ErrStale) {
		t.Fatalf("stale review: %v", err)
	}
	if _, err := repo.ReviewFocus(ctx, d.ReviewCommand{SessionID: session.ID, ExpectedVersion: 1, Outcome: "finished_work", ConfirmedMillis: 90000}); err != nil {
		t.Fatal(err)
	}
	reviews, err := repo.ListReviews(ctx, session.ID)
	if err != nil || len(reviews) != 2 {
		t.Fatalf("append-only reviews: %+v %v", reviews, err)
	}
	history, err := repo.CompletedEffort(ctx)
	if err != nil || len(history) != 0 {
		t.Fatalf("noncompleted history: %+v %v", history, err)
	}
	t.Log("PHASE7B_COMMITMENTS_FOCUS_ACCOUNTABILITY=PASS")

	if _, err := a.RunExecutionOnce(ctx); err != nil {
		t.Fatal(err)
	}
	rules, err := repo.ListRules(ctx, &root, 20)
	if err != nil || len(rules) != 2 {
		t.Fatalf("mandatory root rules: %+v %v", rules, err)
	}
	childRules, err := repo.ListRules(ctx, &child, 20)
	if err != nil || len(childRules) != 0 {
		t.Fatalf("subtask opt-in: %+v %v", childRules, err)
	}
	items, err := repo.ListReminders(ctx, &root, "", 20)
	if err != nil || len(items) != 2 || !items[0].Due.Equal(due.Add(-10*time.Minute)) || !items[1].Due.Equal(due.AddDate(0, 0, 1)) {
		t.Fatalf("mandatory times: %+v %v", items, err)
	}
	if _, err := repo.SetRuleEnabled(ctx, rules[0].ID, rules[0].Revision, false); !errors.Is(err, d.ErrState) {
		t.Fatalf("mandatory disabled: %v", err)
	}
	if n, e := repo.ReconcileReminders(ctx, "UTC"); n != 0 || e != nil {
		t.Fatalf("duplicate reminders: %d %v", n, e)
	}
	customDue := now.Add(time.Minute)
	delay := 1
	custom, err := repo.AddReminderRules(ctx, d.ReminderRuleCommand{TaskID: root, DescendantsOnly: true, Kind: "custom", Zone: "UTC", DueAt: &customDue, MaxRetries: 2, MaxEscalations: 1, EscalationMinutes: &delay})
	if err != nil || len(custom) != 1 || custom[0].TaskID != child {
		t.Fatalf("descendant rules: %+v %v", custom, err)
	}
	claimed, err := repo.ClaimReminders(ctx, customDue, 20)
	if err != nil || len(claimed) != 1 || claimed[0].TaskID != child {
		t.Fatalf("claim: %+v %v", claimed, err)
	}
	v := claimed[0]
	if other, e := repo.ClaimReminders(ctx, customDue, 20); e != nil || len(other) != 0 {
		t.Fatalf("duplicate claim: %+v %v", other, e)
	}
	registered, err := repo.ChangeReminder(ctx, d.ReminderCommand{ID: v.ID, Revision: v.Revision, Token: v.LeaseToken, Action: "registered"})
	if err != nil {
		t.Fatal(err)
	}
	*now = customDue
	delivered, err := repo.ChangeReminder(ctx, d.ReminderCommand{ID: v.ID, Revision: registered.Revision, Action: "delivered"})
	if err != nil {
		t.Fatal(err)
	}
	snooze := now.Add(time.Minute)
	snoozed, err := repo.ChangeReminder(ctx, d.ReminderCommand{ID: v.ID, Revision: delivered.Revision, Action: "snooze", Until: &snooze})
	if err != nil || !snoozed.Available.Equal(snooze) {
		t.Fatalf("snooze: %+v %v", snoozed, err)
	}
	*now = snooze
	claimed, err = repo.ClaimReminders(ctx, *now, 20)
	if err != nil || len(claimed) != 1 || claimed[0].ID != v.ID {
		t.Fatalf("same occurrence: %+v %v", claimed, err)
	}
	// Simulate process death after a claim, and recover the persisted lease.
	*now = now.Add(3 * time.Minute)
	if _, err := repo.ReconcileReminders(ctx, "UTC"); err != nil {
		t.Fatal(err)
	}
	retried, err := repo.GetReminder(ctx, v.ID)
	if err != nil || retried.Status != "retry" {
		t.Fatalf("retry: %+v %v", retried, err)
	}
	*now = retried.Available
	claimed, err = repo.ClaimReminders(ctx, *now, 20)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("retry claim: %+v %v", claimed, err)
	}
	v = claimed[0]
	delivered, err = repo.ChangeReminder(ctx, d.ReminderCommand{ID: v.ID, Revision: v.Revision, Token: v.LeaseToken, Action: "delivered"})
	if err != nil {
		t.Fatal(err)
	}
	*now = now.Add(time.Minute)
	if _, err := repo.ReconcileReminders(ctx, "UTC"); err != nil {
		t.Fatal(err)
	}
	escalated, err := repo.ListReminders(ctx, &child, "pending", 20)
	if err != nil || len(escalated) != 1 || escalated[0].Escalation != 1 {
		t.Fatalf("escalation: %+v %v", escalated, err)
	}
	if _, err := repo.ChangeReminder(ctx, d.ReminderCommand{ID: v.ID, Revision: delivered.Revision, Action: "acknowledge"}); err != nil {
		t.Fatal(err)
	}
	escalated, err = repo.ListReminders(ctx, &child, "cancelled", 20)
	if err != nil || len(escalated) != 1 {
		t.Fatalf("ack canceled escalation: %+v %v", escalated, err)
	}
	t.Log("PHASE7B_LOCAL_REMINDER_LIFECYCLE=PASS")

	// Emulate the canonical completion decision as test-fixture data, not application behavior.
	sql(`UPDATE tasks SET status='completed',revision=2,updated_at_ms=? WHERE id=?`, now.UnixMilli(), root.Bytes())
	decisionID := id.UUID{4}
	sql(`INSERT INTO task_completion_decisions(id,task_id,mode,decided_at_ms,task_revision) VALUES(?,?,'normal',?,2)`, decisionID.Bytes(), root.Bytes(), now.UnixMilli())
	evidence, err := a.executionHistory(ctx, nil)
	if err != nil || len(evidence) != 1 || evidence[0].TaskID != root || evidence[0].ActiveMinutes != 2 {
		t.Fatalf("reviewed evidence: %+v %v", evidence, err)
	}
	// Generate two more genuinely reviewed completed work records.
	for _, key := range []id.UUID{{5}, {6}} {
		sql(`INSERT INTO tasks(id,life_area_id,title,created_at_ms,updated_at_ms) VALUES(?,?,?,?,?)`, key.Bytes(), area.Bytes(), "Comparable work", now.UnixMilli(), now.UnixMilli())
		f, e := repo.StartFocus(ctx, d.StartFocusCommand{TaskID: key, TaskRevision: 1})
		if e != nil {
			t.Fatal(e)
		}
		*now = now.Add(time.Minute)
		f, e = repo.ChangeFocus(ctx, d.FocusCommand{ID: f.ID, Token: *f.LeaseToken, Revision: f.Revision, Action: "end"})
		if e != nil {
			t.Fatal(e)
		}
		if _, e := repo.ReviewFocus(ctx, d.ReviewCommand{SessionID: f.ID, Outcome: "finished_work", ConfirmedMillis: 60000}); e != nil {
			t.Fatal(e)
		}
		sql(`UPDATE tasks SET status='completed',revision=2,updated_at_ms=? WHERE id=?`, now.UnixMilli(), key.Bytes())
		decision, e := id.NewUUIDv7At(*now)
		if e != nil {
			t.Fatal(e)
		}
		sql(`INSERT INTO task_completion_decisions(id,task_id,mode,decided_at_ms,task_revision) VALUES(?,?,'normal',?,2)`, decision.Bytes(), key.Bytes(), now.UnixMilli())
	}
	historyAll, err := a.executionHistory(ctx, nil)
	if err != nil || len(historyAll) != 3 {
		t.Fatalf("comparable work: %+v %v", historyAll, err)
	}
	future, err := taskdomain.NewTask(id.UUID{7}, taskdomain.TaskCreateParams{Title: "Comparable new work", LifeAreaID: &area}, *now)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := estimation.Resolve(future, historyAll)
	if err != nil {
		t.Fatal(err)
	}

	if baseline.Source != estimation.SourceHistory ||
		baseline.Reason != estimation.ReasonHistoricalAdaptive ||
		baseline.HistoryPolicy != estimation.AdaptivePolicyVersion ||
		baseline.HistoryTasks != 3 {
		t.Fatalf("unexpected adaptive evidence: %+v", baseline)
	}

	if baseline.HistoryMedianMins == nil ||
		*baseline.HistoryMedianMins != 1 {
		t.Fatal("incorrect historical median")
	}

	if baseline.HistoryP75Mins == nil ||
		*baseline.HistoryP75Mins != 2 {
		t.Fatal("incorrect historical P75")
	}

	if baseline.HistoryEWMAMins == nil ||
		*baseline.HistoryEWMAMins != 2 {
		t.Fatal("incorrect exponentially weighted estimate")
	}

	if baseline.Estimate == nil ||
		baseline.Estimate.MinimumMinutes == nil ||
		baseline.Estimate.LikelyMinutes == nil ||
		baseline.Estimate.MaximumMinutes == nil ||
		*baseline.Estimate.MinimumMinutes != 1 ||
		*baseline.Estimate.LikelyMinutes != 2 ||
		*baseline.Estimate.MaximumMinutes != 2 {
		t.Fatalf("incorrect adaptive estimate: %+v", baseline.Estimate)
	}

	if baseline.HistoryLatestCompletedAt == nil ||
		!baseline.HistoryLatestCompletedAt.Equal(
			now.Truncate(time.Millisecond),
		) {
		t.Fatal("incorrect completion timestamp provenance")
	}

	if future.Estimate() != nil {
		t.Fatal("adaptive estimation modified the canonical Task")
	}
	t.Log("PHASE7B_ESTIMATION_FEEDBACK=PASS")
	if _, err := a.RunExecutionOnce(ctx); err != nil {
		t.Fatal(err)
	}
	cancelled, err := repo.ListReminders(ctx, &root, "cancelled", 20)
	if err != nil || len(cancelled) != 2 {
		t.Fatalf("root completion cancellation: %+v %v", cancelled, err)
	}
	var integrity string
	if err := db.Reader().QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("integrity %q %v", integrity, err)
	}
	rows, err := db.Reader().QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("foreign key violation")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	t.Log("PHASE7B_REVIEWED_EFFORT_AND_INTEGRITY=PASS")
}
