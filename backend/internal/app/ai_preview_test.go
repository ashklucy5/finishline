package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var aiPreviewTestTime = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

type fixedAIReviewProvider struct {
	calls int
	err   error

	partialCriterion    objective.Criterion
	unresolvedCriterion objective.Criterion
	unassessedCriterion objective.Criterion
	criticalGap         bool
	taskQuestion        bool
}

func (p *fixedAIReviewProvider) Evaluate(
	ctx context.Context,
	request semantic.EvaluationRequest,
) (semantic.EvaluationResponse, error) {
	p.calls++

	if err := ctx.Err(); err != nil {
		return semantic.EvaluationResponse{}, err
	}

	if p.err != nil {
		return semantic.EvaluationResponse{}, p.err
	}

	findings := make([]objective.Finding, 0, len(objective.Rubric()))

	for _, rule := range objective.Rubric() {
		f := objective.Finding{
			Criterion:   rule.Criterion,
			Coverage:    objective.Resolved,
			Reason:      "Supported by the supplied objective.",
			EvidenceRef: objective.HowFactKey,
		}

		if rule.Criterion == objective.Outcome {
			f.EvidenceRef = objective.WhatFactKey
		}

		if rule.Criterion == p.partialCriterion {
			f.Coverage, f.CriticalGap = objective.Partial, p.criticalGap
			f.Reason = "Some information remains incomplete."
		}

		if rule.Criterion == p.unresolvedCriterion {
			f.Coverage, f.CriticalGap = objective.Unresolved, p.criticalGap
			f.Reason = "This criterion is not yet resolved."
		}

		if rule.Criterion == p.unassessedCriterion {
			f.Coverage, f.EvidenceRef = objective.Unassessed, ""
			f.Reason = "The supplied information does not support an assessment."
		}

		findings = append(findings, f)
	}

	questions := []objective.QuestionSpec{}

	questionCriterion := p.partialCriterion
	if questionCriterion == "" {
		questionCriterion = p.unresolvedCriterion
	}

	if p.taskQuestion && questionCriterion != "" {
		questions = append(questions, objective.QuestionSpec{
			Key:       "missing_detail",
			Criterion: questionCriterion,
			Prompt:    "Which detail should be confirmed before this step?",
			Reason:    "The answer could change the relevant execution step.",
			Suggestions: []string{
				"Confirm the required detail",
				"Use a provisional choice",
			},
		})
	}

	return semantic.EvaluationResponse{
		RequestDigest: request.Digest(),
		Findings:      findings,
		Questions:     questions,
		Plan: semantic.EvaluationPlan{
			Outcome:  "One print-ready exhibition poster PDF",
			Evidence: "The exported PDF opens as one page at the confirmed size with no clipping.",
			Actions: []semantic.PlanAction{
				{Title: "Collect the approved artwork and text in the editor", After: []int{}, Minutes: 10},
				{Title: "Lay out the poster at the confirmed print size", After: []int{1}, Minutes: 35, WaitFor: "Print dimensions confirmed"},
				{Title: "Export the one-page PDF", After: []int{2}, Minutes: 5},
				{Title: "Reopen the PDF and inspect the page edges", After: []int{3}, Minutes: 5},
			},
		},
	}, nil
}

func newAIReviewTestState(t *testing.T) objective.JournalState {
	t.Helper()

	state, err := objective.NewJournal(id.UUID{1})
	if err != nil {
		t.Fatal(err)
	}

	state, _, err = state.Prepare(0, objective.Change{
		Kind: objective.BeginObjective,
		At:   aiPreviewTestTime,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, answer := range []objective.AnswerChange{
		{Question: objective.What, Text: "Produce a one-page PDF poster for the campus exhibition."},
		{Question: objective.Why, Text: "The organizer will print it for visitors."},
		{Question: objective.How, Text: "Use approved artwork and copy, lay out the poster, export the PDF and inspect it. The print size is not yet confirmed."},
	} {
		state, _, err = state.Prepare(state.Sequence(), objective.Change{
			Kind:   objective.SubmitObjectiveAnswer,
			At:     aiPreviewTestTime,
			Answer: &answer,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	return state
}

func newAIReviewTestService(t *testing.T, provider *fixedAIReviewProvider) *AIObjectivePreviewService {
	t.Helper()

	driver, err := semantic.NewEvaluationDriver(provider, time.Second)
	if err != nil {
		t.Fatal(err)
	}

	service, err := NewAIObjectivePreviewService(map[AIProviderChoice]AIObjectiveEvaluator{
		AIProviderFixture: driver,
	})
	if err != nil {
		t.Fatal(err)
	}

	return service
}

func makeAIReviewTestRequest(state objective.JournalState, action AIReviewAction) AIObjectivePreviewRequest {
	draft, _ := state.Draft()

	return AIObjectivePreviewRequest{
		State:                   state,
		ExpectedJournalSequence: state.Sequence(),
		ExpectedDraftRevision:   draft.Snapshot().Revision,
		Provider:                AIProviderFixture,
		Action:                  action,
		At:                      aiPreviewTestTime,
	}
}

func TestAIObjectivePreviewClarityIsGuidanceNotGate(t *testing.T) {
	tests := []struct {
		name          string
		provider      fixedAIReviewProvider
		known         bool
		score         int
		targetReached bool
		criticalGap   bool
		question      bool
		openCriteria  int
	}{
		{
			name:     "85 percent still returns a reviewable plan",
			provider: fixedAIReviewProvider{partialCriterion: objective.Method, criticalGap: true, taskQuestion: true},
			known:    true, score: 8500, criticalGap: true, question: true, openCriteria: 1,
		},
		{
			name:     "95 percent target is informational",
			provider: fixedAIReviewProvider{unresolvedCriterion: objective.Verification},
			known:    true, score: 9500, targetReached: true, openCriteria: 1,
		},
		{
			name:     "unknown clarity does not block the plan or invent a score",
			provider: fixedAIReviewProvider{unassessedCriterion: objective.Resources},
			known:    false, openCriteria: 1,
		},
		{
			name:     "high score does not hide a critical gap",
			provider: fixedAIReviewProvider{partialCriterion: objective.Verification, criticalGap: true, taskQuestion: true},
			known:    true, score: 9750, targetReached: true, criticalGap: true, question: true, openCriteria: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := newAIReviewTestState(t)
			provider := tc.provider
			service := newAIReviewTestService(t, &provider)
			before := state.Sequence()

			result, err := service.Preview(
				context.Background(),
				makeAIReviewTestRequest(state, AIReviewActionPreview),
			)
			if err != nil {
				t.Fatal(err)
			}

			if result.Status != AIReviewStatusReady ||
				result.Assessment == nil ||
				result.Plan == nil {
				t.Fatalf("preview was blocked: %+v", result)
			}

			a := result.Assessment
			if a.ScoreKnown != tc.known ||
				a.ScoreBasisPoints != tc.score ||
				a.QualityTargetReached != tc.targetReached ||
				a.HasCriticalGap != tc.criticalGap ||
				len(a.OpenCriteria) != tc.openCriteria {
				t.Fatalf("unexpected assessment: %+v", a)
			}

			if (result.NextQuestion != nil) != tc.question {
				t.Fatalf("question = %+v, want question %t", result.NextQuestion, tc.question)
			}

			if len(result.Plan.Actions) != 4 ||
				result.ActiveMinutes != 55 ||
				result.DependencyCount != 3 {
				t.Fatalf("unexpected plan totals: %+v", result)
			}

			if state.Sequence() != before {
				t.Fatal("read-only preview modified the source journal")
			}

			if err := result.ValidateAgainst(state); err != nil {
				t.Fatalf("fresh preview rejected: %v", err)
			}

			changed, _, err := state.Prepare(state.Sequence(), objective.Change{
				Kind: objective.SubmitObjectiveAnswer,
				At:   aiPreviewTestTime.Add(time.Minute),
				Answer: &objective.AnswerChange{
					Question: objective.What,
					Text:     "Produce the revised campus exhibition poster.",
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			if !errors.Is(result.ValidateAgainst(changed), ErrStaleAIObjectivePreview) {
				t.Fatal("preview was accepted after the objective changed")
			}
		})
	}
}

func TestAIObjectivePreviewDeclineAndStaleInput(t *testing.T) {
	state := newAIReviewTestState(t)
	provider := &fixedAIReviewProvider{}
	service := newAIReviewTestService(t, provider)

	result, err := service.Preview(
		context.Background(),
		makeAIReviewTestRequest(state, AIReviewActionDecline),
	)
	if err != nil || result.Status != AIReviewStatusDeclined || provider.calls != 0 {
		t.Fatalf("decline result=%+v err=%v calls=%d", result, err, provider.calls)
	}

	request := makeAIReviewTestRequest(state, AIReviewActionPreview)
	request.ExpectedJournalSequence++

	if _, err := service.Preview(context.Background(), request); !errors.Is(err, ErrStaleAIObjectivePreview) {
		t.Fatalf("stale input error = %v", err)
	}

	if provider.calls != 0 {
		t.Fatal("provider called for stale input")
	}
}

func TestAIObjectivePreviewSanitizesProviderFailure(t *testing.T) {
	state := newAIReviewTestState(t)
	provider := &fixedAIReviewProvider{err: errors.New("secret-token=private raw provider response")}
	service := newAIReviewTestService(t, provider)

	result, err := service.Preview(
		context.Background(),
		makeAIReviewTestRequest(state, AIReviewActionPreview),
	)
	if err != nil || result.Status != AIReviewStatusFailed || result.Failure == nil {
		t.Fatalf("failure result=%+v err=%v", result, err)
	}

	if result.Failure.Code != "provider_failure" ||
		strings.Contains(result.Failure.Message, "secret-token") {
		t.Fatalf("unsafe failure: %+v", result.Failure)
	}
}
