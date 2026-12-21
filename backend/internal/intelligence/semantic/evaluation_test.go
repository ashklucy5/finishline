package semantic

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

type fixedEvaluationProvider struct {
	calls    int
	response func(EvaluationRequest) EvaluationResponse
	err      error
}

func (p *fixedEvaluationProvider) Evaluate(
	ctx context.Context,
	request EvaluationRequest,
) (EvaluationResponse, error) {
	p.calls++

	if err := ctx.Err(); err != nil {
		return EvaluationResponse{}, err
	}

	if p.err != nil {
		return EvaluationResponse{}, p.err
	}

	return p.response(request), nil
}

func sampleEvaluation(request EvaluationRequest) EvaluationResponse {
	return EvaluationResponse{
		RequestDigest: request.Digest(),
		Findings:      findings(false),
		Plan: EvaluationPlan{
			Outcome:  "Find new clients among real estate developers and design studios before 31 December.",
			Evidence: "A qualified prospect list exists, outreach has been sent, and interested calls are scheduled.",
			Actions: []PlanAction{
				{Title: "Identify relevant LinkedIn groups and hashtags", After: []int{}, Minutes: 30},
				{Title: "Create a targeted outreach post", After: []int{1}, Minutes: 45},
				{Title: "Schedule daily posts and engagement", After: []int{2}, Minutes: 20},
				{Title: "Compile 20 prospects and send connection requests", After: []int{3}, Minutes: 60},
				{Title: "Send value-add follow-ups", After: []int{4}, Minutes: 45},
				{Title: "Track replies and schedule interested calls", After: []int{5}, Minutes: 30},
			},
		},
	}
}

func newEvaluationDriverForTest(
	t *testing.T,
	provider EvaluationProvider,
) *EvaluationDriver {
	t.Helper()

	driver, err := NewEvaluationDriver(provider, time.Second)
	if err != nil {
		t.Fatal(err)
	}

	return driver
}

func TestEvaluationPreviewUsesOneCallAndWritesNothing(t *testing.T) {
	state := rootFixture(
		t,
		"Find new clients before 31 December",
		"Generate qualified sales opportunities",
		"Use targeted LinkedIn outreach and follow-up",
	)

	provider := &fixedEvaluationProvider{
		response: sampleEvaluation,
	}

	driver := newEvaluationDriverForTest(t, provider)
	beforeSequence := state.Sequence()

	preview, err := driver.EvaluateRoot(
		context.Background(),
		state,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want exactly 1", provider.calls)
	}

	if state.Sequence() != beforeSequence {
		t.Fatalf(
			"preview mutated journal sequence: %d -> %d",
			beforeSequence,
			state.Sequence(),
		)
	}

	if len(preview.Plan.Actions) != 6 {
		t.Fatalf("actions = %d, want 6", len(preview.Plan.Actions))
	}

	if preview.DependencyCount != 5 {
		t.Fatalf("dependencies = %d, want 5", preview.DependencyCount)
	}

	if preview.ActiveMinutes != 230 {
		t.Fatalf("active minutes = %d, want 230", preview.ActiveMinutes)
	}

	if preview.HasUnknownEffort {
		t.Fatal("known-duration fixture unexpectedly contains unknown effort")
	}

	if preview.Assessment.ScoreBasisPoints != 10000 ||
		preview.Assessment.Decision != objective.Dormant {
		t.Fatalf("Go clarity assessment = %+v", preview.Assessment)
	}

	if err := preview.ValidateAgainst(state); err != nil {
		t.Fatalf("fresh preview rejected: %v", err)
	}
}

func TestEvaluationRequestDoesNotExposeLocalTaskIdentity(t *testing.T) {
	state := rootFixture(
		t,
		"Complete a report",
		"Submit it",
		"Write and review",
	)

	request, err := newEvaluationRequest(state)
	if err != nil {
		t.Fatal(err)
	}

	if got := request.JSON(); got == "" {
		t.Fatal("empty request JSON")
	}

	if strings.Contains(
		request.JSON(),
		"01000000-0000-0000-0000-000000000000",
	) {
		t.Fatal("local Task ID leaked into provider request")
	}
}

func TestEvaluationPreviewBecomesStaleAfterObjectiveCorrection(t *testing.T) {
	state := rootFixture(
		t,
		"Complete the original report",
		"Submit it",
		"Write and review",
	)

	provider := &fixedEvaluationProvider{
		response: sampleEvaluation,
	}

	driver := newEvaluationDriverForTest(t, provider)

	preview, err := driver.EvaluateRoot(
		context.Background(),
		state,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	corrected := rootChange(t, state, objective.Change{
		Kind: objective.SubmitObjectiveAnswer,
		At:   now.Add(time.Minute),
		Answer: &objective.AnswerChange{
			Question: objective.What,
			Text:     "Complete the corrected report",
		},
	})

	if err := preview.ValidateAgainst(corrected); !errors.Is(
		err,
		ErrStaleEvaluationPreview,
	) {
		t.Fatalf("stale preview error = %v", err)
	}
}

func TestEvaluationPreviewRejectsMalformedPlan(t *testing.T) {
	tests := map[string]func(*EvaluationResponse){
		"forward dependency or cycle": func(r *EvaluationResponse) {
			r.Plan.Actions[0].After = []int{2}
		},
		"self dependency": func(r *EvaluationResponse) {
			r.Plan.Actions[0].After = []int{1}
		},
		"duplicate dependency": func(r *EvaluationResponse) {
			r.Plan.Actions[1].After = []int{1, 1}
		},
		"duplicate action title": func(r *EvaluationResponse) {
			r.Plan.Actions[1].Title = r.Plan.Actions[0].Title
		},
		"negative effort": func(r *EvaluationResponse) {
			r.Plan.Actions[0].Minutes = -1
		},
		"missing outcome": func(r *EvaluationResponse) {
			r.Plan.Outcome = ""
		},
		"missing evidence": func(r *EvaluationResponse) {
			r.Plan.Evidence = ""
		},
		"too many actions": func(r *EvaluationResponse) {
			r.Plan.Actions = append(
				r.Plan.Actions,
				PlanAction{Title: "Seventh action"},
			)
		},
		"too many questions": func(r *EvaluationResponse) {
			r.Questions = []objective.QuestionSpec{
				{Key: "q1"},
				{Key: "q2"},
			}
		},
		"wrong request digest": func(r *EvaluationResponse) {
			r.RequestDigest = [32]byte{9}
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			state := rootFixture(
				t,
				"Complete a report",
				"Submit it",
				"Write and review",
			)

			provider := &fixedEvaluationProvider{
				response: func(request EvaluationRequest) EvaluationResponse {
					response := sampleEvaluation(request)
					mutate(&response)
					return response
				},
			}

			driver := newEvaluationDriverForTest(t, provider)

			_, err := driver.EvaluateRoot(
				context.Background(),
				state,
				now,
			)

			want := ErrInvalidEvaluation
			if name == "wrong request digest" {
				want = ErrEvaluationDigest
			}

			if !errors.Is(err, want) {
				t.Fatalf("error = %v, want %v", err, want)
			}
		})
	}
}

func TestEvaluationPreviewAllowsClarificationOnly(t *testing.T) {
	state := rootFixture(
		t,
		"Improve a website",
		"Increase registrations",
		"Review the site and improve it",
	)

	provider := &fixedEvaluationProvider{
		response: func(request EvaluationRequest) EvaluationResponse {
			return EvaluationResponse{
				RequestDigest: request.Digest(),
				Findings:      findings(true),
				Questions: []objective.QuestionSpec{
					{
						Key:       "publication_scope",
						Criterion: objective.Method,
						Prompt:    "Which page must be ready first?",
						Reason:    "This determines the smallest useful first release.",
						Suggestions: []string{
							"Landing page",
							"Full website",
						},
					},
				},
				Plan: EvaluationPlan{
					Outcome:  "Improve website registrations",
					Evidence: "The selected page works and the registration flow can be completed.",
				},
			}
		},
	}

	driver := newEvaluationDriverForTest(t, provider)

	preview, err := driver.EvaluateRoot(
		context.Background(),
		state,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want exactly 1", provider.calls)
	}

	if preview.NextQuestion == nil {
		t.Fatal("expected one clarification question")
	}

	if len(preview.Plan.Actions) != 0 {
		t.Fatal("expected no actions while clarification blocks progress")
	}

	if preview.Assessment.Decision != objective.Clarify {
		t.Fatalf("decision = %s, want clarify", preview.Assessment.Decision)
	}
}

func TestEvaluationPreviewMarksUnknownDuration(t *testing.T) {
	state := rootFixture(
		t,
		"Complete a report",
		"Submit it",
		"Write and review",
	)

	provider := &fixedEvaluationProvider{
		response: func(request EvaluationRequest) EvaluationResponse {
			response := sampleEvaluation(request)
			response.Plan.Actions[0].Minutes = 0
			return response
		},
	}

	driver := newEvaluationDriverForTest(t, provider)

	preview, err := driver.EvaluateRoot(
		context.Background(),
		state,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !preview.HasUnknownEffort {
		t.Fatal("zero-minute action must be marked unknown")
	}

	if preview.ActiveMinutes != 200 {
		t.Fatalf("active minutes = %d, want 200 known minutes", preview.ActiveMinutes)
	}
}

func TestEvaluationPlanHowSuggestionValidation(t *testing.T) {
	assessment := objective.Assessment{
		Decision: objective.Dormant,
	}

	base := EvaluationPlan{
		Outcome:  "Complete the objective",
		Evidence: "Completion is verified",
		Actions: []PlanAction{
			{
				Title:   "Complete the first action",
				Minutes: 30,
			},
		},
	}

	tests := []struct {
		name    string
		plan    EvaluationPlan
		wantErr bool
	}{
		{
			name: "no suggestion",
			plan: base,
		},
		{
			name: "complete suggestion",
			plan: func() EvaluationPlan {
				p := base
				p.HowSuggestion = "Use a simpler implementation"
				p.HowSuggestionReason = "Reduces unnecessary work"
				return p
			}(),
		},
		{
			name: "missing explanation",
			plan: func() EvaluationPlan {
				p := base
				p.HowSuggestion = "Use a simpler implementation"
				return p
			}(),
			wantErr: true,
		},
		{
			name: "missing suggestion",
			plan: func() EvaluationPlan {
				p := base
				p.HowSuggestionReason = "Reduces unnecessary work"
				return p
			}(),
			wantErr: true,
		},
		{
			name: "whitespace suggestion",
			plan: func() EvaluationPlan {
				p := base
				p.HowSuggestion = " "
				p.HowSuggestionReason = " "
				return p
			}(),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateEvaluationPlan(
				tc.plan,
				assessment,
				false,
			)

			if (err != nil) != tc.wantErr {
				t.Fatalf(
					"error = %v, wantErr = %t",
					err,
					tc.wantErr,
				)
			}
		})
	}
}
