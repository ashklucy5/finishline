package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	tasksqlite "github.com/ashklucy5/finishline/backend/internal/features/tasks/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func durableFixture(t *testing.T) (*DurableObjectiveService, *platformsqlite.Database, *time.Time) {
	t.Helper()
	ctx := context.Background()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	db, err := platformsqlite.Open(ctx, platformsqlite.Config{
		Path: filepath.Join(t.TempDir(), "objective.db"), Key: key, ReaderPoolSize: 2, BusyTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
		clear(key)
	})
	if _, err := migrator.Apply(ctx, db.Writer(), slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	repo, err := draftsqlite.NewRepository(db.Writer(), db.Reader())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	s := &DurableObjectiveService{repo: repo, now: func() time.Time { return now },
		credentials: &evaluationV2CredentialStore{order: []string{"openrouter", "groq"},
			credentials: map[string][]byte{"groq": []byte("fixture"), "openrouter": []byte("fixture")}},
	}
	return s, db, &now
}

func completeDurableResponse(t *testing.T, r semantic.EvaluationRequestV2) semantic.EvaluationResponseV2 {
	t.Helper()
	doc, err := r.Document()
	if err != nil {
		t.Fatal(err)
	}
	findings := []semantic.EvaluationFindingV2{}
	for _, rule := range objective.Rubric() {
		f := semantic.EvaluationFindingV2{Criterion: rule.Criterion, Coverage: objective.Unassessed, Reason: "Not established by supplied information."}
		if rule.Criterion == objective.Outcome {
			f.Coverage = objective.Resolved
			f.EvidenceRef = "objective.what"
			f.Reason = "The intended outcome is stated."
		}
		findings = append(findings, f)
	}
	goals := []semantic.EvaluationGoalAssessmentV2{}
	refs := []string{}
	for _, g := range doc.Goals {
		refs = append(refs, g.Alias)
		goals = append(goals, semantic.EvaluationGoalAssessmentV2{
			GoalRef: g.Alias, Coverage: objective.Resolved, Reason: "The goal is stated.", EvidenceRefs: []string{g.Alias},
		})
	}
	first := semantic.EvaluationActionV2{ID: "action_001", Title: "Prepare registration page", GoalRefs: refs, After: []string{},
		Cost:          semantic.EvaluationCostEstimateV2{State: semantic.EvaluationCostUnknownV2},
		ExternalWaits: []semantic.EvaluationExternalWaitV2{}, CompletionEvidence: "The registration page is ready."}
	second := first
	second.ID = "action_002"
	second.Title = "Verify registration flow"
	second.After = []string{"action_001"}
	second.CompletionEvidence = "A test registration succeeds."
	alternative := first
	alternative.ID = "action_003"
	alternative.Title = "Use coordinated registration setup"
	response := semantic.EvaluationResponseDocumentV2{
		Version: 2, RequestDigest: r.DigestHex(), Findings: findings, GoalAssessments: goals, Questions: []semantic.EvaluationQuestionV2{},
		Plan: semantic.EvaluationPlanV2{Outcome: "Registration is available.", Evidence: "The registration flow works.",
			Assumptions: []string{}, Risks: []semantic.EvaluationRiskV2{},
			Actions: []semantic.EvaluationActionV2{first, second, alternative},
			Routes: []semantic.EvaluationRouteV2{
				{ID: "route_001", Kind: semantic.EvaluationRoutePrimaryV2, Label: "Sequential preparation", Rationale: "Prepare before validating.", ActionIDs: []string{"action_001", "action_002"}},
				{ID: "route_002", Kind: semantic.EvaluationRouteAlternativeV2, Label: "Coordinated setup", Rationale: "Combine preparation and checking.", Tradeoffs: semantic.EvaluationRouteTradeoffsV2{Time: "Combined setup may reduce handoffs."}, ActionIDs: []string{"action_003"}},
			},
		},
	}
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	result, err := semantic.DecodeEvaluationV2(r, raw)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func grantFixtures(now time.Time, remaining int64) []draftsqlite.FreeAllocation {
	return []draftsqlite.FreeAllocation{
		{Provider: "groq", Model: "fixture", VerifiedFree: true, CheckedAt: now.Add(-time.Minute), ValidUntil: now.Add(10 * time.Minute), Remaining: remaining},
		{Provider: "openrouter", Model: "fixture:free", VerifiedFree: true, CheckedAt: now.Add(-time.Minute), ValidUntil: now.Add(10 * time.Minute), Remaining: remaining},
	}
}

func TestDurableObjectiveLifecycle(t *testing.T) {
	ctx := context.Background()
	s, db, now := durableFixture(t)
	calls := []string{}
	s.factory = func(g draftsqlite.FreeAllocation, key []byte) (semantic.EvaluationProviderV2, func() error, error) {
		return evaluationV2ProviderFunc(func(ctx context.Context, r semantic.EvaluationRequestV2) (semantic.EvaluationResponseV2, error) {
			calls = append(calls, g.Provider)
			if g.Provider == "groq" {
				return semantic.EvaluationResponseV2{}, semantic.ProviderError{
					Kind: semantic.ProviderFailureRateLimited, StatusCode: 429, FallbackSafe: true,
				}
			}
			return completeDurableResponse(t, r), nil
		}), nil, nil
	}
	areaID := id.UUID{9}
	if _, err := db.Writer().ExecContext(ctx, `
		INSERT INTO life_areas(id,name,created_at_ms,updated_at_ms) VALUES(?,?,?,?)`,
		areaID.Bytes(), "Work", now.UnixMilli(), now.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	input := evaluationV2InputForAppTest()
	input.Goals = []semantic.EvaluationGoalInputV2{
		{Title: "Publish registration", Outcome: "Page available", SuccessCriteria: []string{"Page loads"}, ShareWithProvider: true},
		{Title: "Accept registrations", Outcome: "Registration works", SuccessCriteria: []string{"Test registration recorded"}, ShareWithProvider: true},
	}
	due := now.Add(2 * time.Hour)
	i := ObjectiveIntake{Evaluation: input, LifeAreaID: areaID.String(), ShareTaskChanges: true, ShareDeadline: true,
		Deadline: &taskdomain.Deadline{Kind: taskdomain.DeadlineHard, DueAt: &due}}
	a, err := s.Create(ctx, i, "Asia/Tokyo", "user")
	if err != nil {
		t.Fatal(err)
	}
	draftID := a.Draft.ID
	count := func(query string) int {
		t.Helper()
		var n int
		if err := db.Reader().QueryRowContext(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count("SELECT count(*) FROM tasks") != 0 || len(calls) != 0 {
		t.Fatal("creation was not local-only")
	}
	c := DurableEvaluationCommand{DraftID: draftID, ExpectedRevision: 1, Kind: "initial_evaluation", Actor: "user"}
	if _, err := s.Evaluate(ctx, c); !errors.Is(err, draftsqlite.ErrFreeAllocation) {
		t.Fatalf("missing quota allowed: %v", err)
	}
	if len(calls) != 0 {
		t.Fatal("provider called without a verified allocation")
	}
	c.Grants = grantFixtures(*now, 10)
	a, err = s.Evaluate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0] != "groq" || calls[1] != "openrouter" || a.Draft.CurrentRevision != 2 ||
		count("SELECT count(*) FROM projects") != 0 {
		t.Fatal("creation routing or read-only result invalid")
	}
	approve := ObjectiveApprovalCommand{DraftID: draftID, ExpectedRevision: 2, RouteID: "route_001", Actor: "user"}
	if _, err := s.Approve(ctx, approve); !errors.Is(err, drafts.ErrProposalMismatch) {
		t.Fatalf("wrong digest approval: %v", err)
	}
	approve.ProposalDigest = *a.Revisions[1].ProposalDigest
	a, err = s.Approve(ctx, approve)
	if err != nil {
		t.Fatal(err)
	}
	if count("SELECT count(*) FROM projects") != 1 || count("SELECT count(*) FROM tasks") != 3 ||
		count("SELECT count(*) FROM goals") != 2 || count("SELECT count(*) FROM task_dependencies") != 1 ||
		count("SELECT count(*) FROM task_definition_items") != 3 {
		t.Fatal("selected route was not canonically materialized")
	}
	originalApproval := *a.Approval
	eligible, err := s.Eligibility(ctx, draftID)
	if err != nil {
		t.Fatal(err)
	}
	if eligible.ManualReassessment || !eligible.DeadlineSuggestion || len(calls) != 2 {
		t.Fatal("deadline triggered automatic AI")
	}
	// A generic repository write is deliberately not a manual-origin event.
	tr, err := tasksqlite.NewRepository(db.Writer())
	if err != nil {
		t.Fatal(err)
	}
	root, err := tr.FindByID(ctx, draftID)
	if err != nil {
		t.Fatal(err)
	}
	edit := func(title string, manual bool) {
		t.Helper()
		before := root.Snapshot()
		*now = now.Add(time.Second)
		if err := root.UpdateDetails(taskdomain.TaskUpdateParams{
			ProjectID: before.ProjectID, LifeAreaID: before.LifeAreaID, MilestoneID: before.MilestoneID,
			ParentTaskID: before.ParentTaskID, Title: title, Description: before.Description, Type: before.Type,
			Priority: before.Priority, Estimate: before.Estimate, Deadline: before.Deadline,
		}, *now); err != nil {
			t.Fatal(err)
		}
		if manual {
			err = tr.SaveManual(ctx, root, before.Revision)
		} else {
			err = tr.Save(ctx, root, before.Revision)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	edit("System-maintained title", false)
	eligible, err = s.Eligibility(ctx, draftID)
	if err != nil || eligible.ManualReassessment {
		t.Fatalf("system edit triggered AI: %v", err)
	}
	edit("User revised objective", true)
	eligible, err = s.Eligibility(ctx, draftID)
	if err != nil || !eligible.ManualReassessment {
		t.Fatalf("manual edit not detected: %v", err)
	}
	if len(calls) != 2 {
		t.Fatal("detector dispatched a request")
	}
	result, err := s.RunDailyOnce(ctx, ObjectiveFreePolicy{})
	if err != nil || result.Checked != 1 || result.Eligible != 1 || len(calls) != 2 {
		t.Fatalf("local daily check: %+v %v", result, err)
	}
	result, err = s.RunDailyOnce(ctx, ObjectiveFreePolicy{})
	if err != nil || result.Checked != 0 {
		t.Fatalf("daily check repeated: %+v %v", result, err)
	}
	a, err = s.Evaluate(ctx, DurableEvaluationCommand{DraftID: draftID, ExpectedRevision: eligible.Revision,
		Kind: "manual_change", Actor: "user", Grants: grantFixtures(*now, 10)})
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 || calls[2] != "openrouter" || *a.Approval != originalApproval ||
		count("SELECT count(*) FROM tasks") != 3 {
		t.Fatal("daily result modified canonical approval or used Groq")
	}
	eligible, err = s.Eligibility(ctx, draftID)
	if err != nil || eligible.ManualReassessment {
		t.Fatalf("unchanged objective eligible: %v", err)
	}
	if _, err = s.Evaluate(ctx, DurableEvaluationCommand{DraftID: draftID, ExpectedRevision: eligible.Revision,
		Kind: "deadline_suggestion", Actor: "user", Grants: grantFixtures(*now, 10)}); !errors.Is(err, draftsqlite.ErrBudgetExhausted) {
		t.Fatalf("deadline bypassed daily budget: %v", err)
	}
	*now = now.Add(24 * time.Hour)
	eligible, err = s.Eligibility(ctx, draftID)
	if err != nil || !eligible.DeadlineSuggestion {
		t.Fatalf("explicit deadline unavailable: %v", err)
	}
	a, err = s.Evaluate(ctx, DurableEvaluationCommand{DraftID: draftID, ExpectedRevision: eligible.Revision,
		Kind: "deadline_suggestion", Actor: "user", Grants: grantFixtures(*now, 10)})
	if err != nil {
		t.Fatal(err)
	}
	eligible, err = s.Eligibility(ctx, draftID)
	if err != nil || eligible.DeadlineSuggestion || eligible.ManualReassessment {
		t.Fatalf("successful suggestion remained eligible: %v", err)
	}
	if len(calls) != 4 || *a.Approval != originalApproval {
		t.Fatal("deadline changed historical approval")
	}
	t.Log("DURABLE_CREATION_APPROVAL_MANUAL_DAILY_DEADLINE=PASS")
}

func TestDurableFreeProviderAllocationAcrossObjectives(t *testing.T) {
	ctx := context.Background()
	s, _, now := durableFixture(t)
	calls := 0
	s.factory = func(g draftsqlite.FreeAllocation, key []byte) (semantic.EvaluationProviderV2, func() error, error) {
		return evaluationV2ProviderFunc(func(ctx context.Context, r semantic.EvaluationRequestV2) (semantic.EvaluationResponseV2, error) {
			calls++
			return completeDurableResponse(t, r), nil
		}), nil, nil
	}
	first, err := s.Create(ctx, ObjectiveIntake{Evaluation: evaluationV2InputForAppTest()}, "UTC", "user")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Create(ctx, ObjectiveIntake{Evaluation: evaluationV2InputForAppTest()}, "UTC", "user")
	if err != nil {
		t.Fatal(err)
	}
	grant := grantFixtures(*now, 1)[:1]
	evaluate := func(a drafts.Aggregate) error {
		_, err := s.Evaluate(ctx, DurableEvaluationCommand{DraftID: a.Draft.ID, ExpectedRevision: 1, Kind: "initial_evaluation", Actor: "user", Grants: grant})
		return err
	}
	if err := evaluate(first); err != nil {
		t.Fatal(err)
	}
	if err := evaluate(second); !errors.Is(err, draftsqlite.ErrFreeAllocation) {
		t.Fatalf("account allowance exceeded: %v", err)
	}
	if calls != 1 {
		t.Fatal("invalid number of physical provider calls")
	}
	t.Log("FREE_ACCOUNT_ALLOWANCE_SHARED_ACROSS_OBJECTIVES=PASS")
}
