package semantic

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type evaluationFindingWire struct {
	Criterion   objective.Criterion `json:"criterion"`
	Coverage    objective.Coverage  `json:"coverage"`
	CriticalGap bool                `json:"critical_gap"`
	Reason      string              `json:"reason"`
	EvidenceRef string              `json:"evidence_ref"`
}

type evaluationQuestionWire struct {
	Key         string              `json:"key"`
	Criterion   objective.Criterion `json:"criterion"`
	Prompt      string              `json:"prompt"`
	Reason      string              `json:"reason"`
	Suggestions []string            `json:"suggestions"`
}

type evaluationResponseWire struct {
	Version       int                      `json:"version"`
	RequestDigest string                   `json:"request_digest"`
	Findings      []evaluationFindingWire  `json:"findings"`
	Questions     []evaluationQuestionWire `json:"questions"`
	Plan          EvaluationPlan           `json:"plan"`
}

func combinedEvaluationFindings(mode string) []evaluationFindingWire {
	findings := make(
		[]evaluationFindingWire,
		0,
		len(objective.Rubric()),
	)

	for _, rule := range objective.Rubric() {
		finding := evaluationFindingWire{
			Criterion:   rule.Criterion,
			Coverage:    objective.Resolved,
			Reason:      "Supported by the supplied objective.",
			EvidenceRef: objective.HowFactKey,
		}

		if rule.Criterion == objective.Outcome {
			finding.EvidenceRef = objective.WhatFactKey
			finding.Reason = "The requested outcome is explicitly stated."
		}

		if mode == "partial" && rule.Criterion == objective.Method {
			finding.Coverage = objective.Partial
			finding.CriticalGap = true
			finding.Reason = "The implementation scope needs one consequential clarification."
		}

		if mode == "unknown" && rule.Criterion == objective.Resources {
			finding.Coverage = objective.Unassessed
			finding.EvidenceRef = ""
			finding.Reason = "The supplied information does not establish available resources."
		}

		findings = append(findings, finding)
	}

	return findings
}

func combinedEvaluationPlan() EvaluationPlan {
	return EvaluationPlan{
		Outcome:  "A completed, verified objective",
		Evidence: "The requested result is available and the stated completion check passes.",
		Actions: []PlanAction{
			{Title: "Collect the supplied materials", After: []int{}, Minutes: 30},
			{Title: "Prepare the first working version", After: []int{1}, Minutes: 45},
			{Title: "Review the result against the requirements", After: []int{2}, Minutes: 20},
			{Title: "Correct the identified issues", After: []int{3}, Minutes: 60},
			{Title: "Complete the final verification", After: []int{4}, Minutes: 45},
			{Title: "Record the verified outcome", After: []int{5}, Minutes: 30},
		},
	}
}

func TestEvaluationJSONProviderUsesOneCombinedHTTPCall(t *testing.T) {
	tests := []struct {
		name           string
		mode           string
		wantScoreKnown bool
		wantScore      int
		wantDecision   objective.Decision
		wantQuestion   bool
	}{
		{
			name:           "fully clear objective",
			mode:           "clear",
			wantScoreKnown: true,
			wantScore:      10000,
			wantDecision:   objective.Dormant,
		},
		{
			name:           "one consequential clarification",
			mode:           "partial",
			wantScoreKnown: true,
			wantScore:      8500,
			wantDecision:   objective.Clarify,
			wantQuestion:   true,
		},
		{
			name:           "honest unknown remains reviewable",
			mode:           "unknown",
			wantScoreKnown: false,
			wantDecision:   objective.AwaitAssessment,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := rootFixture(
				t,
				"Find new clients among real estate developers and design studios before 31 December",
				"Generate qualified sales opportunities for the company",
				"Use targeted LinkedIn outreach, follow up and track replies",
			)

			calls := 0

			transport := providerRoundTripFunc(
				func(request *http.Request) (*http.Response, error) {
					calls++

					if request.Header.Get("Authorization") !=
						"Bearer synthetic-test-key-never-valid" {
						t.Fatal("missing synthetic authorization header")
					}

					var payload struct {
						Messages []struct {
							Role    string `json:"role"`
							Content string `json:"content"`
						} `json:"messages"`
					}

					if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
						t.Fatal(err)
					}

					if len(payload.Messages) != 2 ||
						payload.Messages[0].Role != "system" ||
						payload.Messages[1].Role != "user" {
						t.Fatalf(
							"trusted instructions and user data were not separated: %+v",
							payload.Messages,
						)
					}

					var userData struct {
						RequestDigest string          `json:"request_digest"`
						Request       json.RawMessage `json:"request"`
					}

					if err := json.Unmarshal(
						[]byte(payload.Messages[1].Content),
						&userData,
					); err != nil {
						t.Fatalf("user data message invalid: %v", err)
					}

					var document EvaluationRequestDocument

					if err := json.Unmarshal(
						userData.Request,
						&document,
					); err != nil {
						t.Fatalf("evaluation request invalid: %v", err)
					}

					localTaskID := id.UUID{1}.String()

					if len(document.EvidenceRefs) != 3 ||
						!strings.Contains(
							string(userData.Request),
							"objective.what",
						) ||
						strings.Contains(
							string(userData.Request),
							localTaskID,
						) {
						t.Fatalf(
							"unexpected evidence allowlist or local identity disclosure: %s",
							userData.Request,
						)
					}

					response := evaluationResponseWire{
						Version:       EvaluationProtocolVersion,
						RequestDigest: userData.RequestDigest,
						Findings:      combinedEvaluationFindings(test.mode),
						Questions:     []evaluationQuestionWire{},
						Plan:          combinedEvaluationPlan(),
					}

					if test.mode == "partial" {
						response.Questions = []evaluationQuestionWire{
							{
								Key:       "completion_scope",
								Criterion: objective.Method,
								Prompt:    "What must be working by noon?",
								Reason:    "The answer changes the implementation scope.",
								Suggestions: []string{
									"A working prototype",
									"A fully functional website",
								},
							},
						}
					}

					content, err := json.Marshal(response)
					if err != nil {
						t.Fatal(err)
					}

					envelope, err := json.Marshal(struct {
						Choices []struct {
							Message struct {
								Content string `json:"content"`
							} `json:"message"`
							FinishReason string `json:"finish_reason"`
						} `json:"choices"`
					}{
						Choices: []struct {
							Message struct {
								Content string `json:"content"`
							} `json:"message"`
							FinishReason string `json:"finish_reason"`
						}{
							{
								Message: struct {
									Content string `json:"content"`
								}{
									Content: string(content),
								},
								FinishReason: "stop",
							},
						},
					})

					if err != nil {
						t.Fatal(err)
					}

					return providerHTTPResponse(
						request,
						http.StatusOK,
						string(envelope),
						nil,
					), nil
				},
			)

			generator := newTestGroqGenerator(t, transport)

			provider, err := NewJSONEvaluationProvider(generator)
			if err != nil {
				t.Fatal(err)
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

			if calls != 1 {
				t.Fatalf("HTTP transport calls = %d, want exactly one", calls)
			}

			if state.Sequence() != beforeSequence {
				t.Fatalf(
					"source journal changed: %d -> %d",
					beforeSequence,
					state.Sequence(),
				)
			}

			if preview.Assessment.ScoreKnown != test.wantScoreKnown ||
				preview.Assessment.ScoreBasisPoints != test.wantScore ||
				preview.Assessment.Decision != test.wantDecision {
				t.Fatalf("unexpected local assessment: %+v", preview.Assessment)
			}

			if (preview.NextQuestion != nil) != test.wantQuestion {
				t.Fatalf(
					"next question = %+v, want present %t",
					preview.NextQuestion,
					test.wantQuestion,
				)
			}

			if len(preview.Plan.Actions) != 6 ||
				preview.ActiveMinutes != 230 ||
				preview.DependencyCount != 5 {
				t.Fatalf(
					"unexpected plan totals: actions=%d minutes=%d links=%d",
					len(preview.Plan.Actions),
					preview.ActiveMinutes,
					preview.DependencyCount,
				)
			}

			if err := preview.ValidateAgainst(state); err != nil {
				t.Fatalf("fresh preview rejected: %v", err)
			}
		})
	}
}

func TestEvaluationRequestUsesLocalAliasesForAnsweredClarifications(t *testing.T) {
	state := rootFixture(
		t,
		"Complete the website",
		"Launch the service",
		"Build and verify the website",
	)

	session, ok := state.Session()
	if !ok {
		t.Fatal("fixture session missing")
	}

	reviewed, _, err := state.Prepare(
		state.Sequence(),
		objective.Change{
			Kind: objective.RecordObjectiveReview,
			At:   now,
			Review: &objective.ReviewChange{
				Policy: objective.RubricV1,
				Review: objective.Review{
					Source:   session.Source(),
					Findings: findings(true),
				},
				Questions: []objective.QuestionSpec{
					{
						Key:       "completion_scope",
						Criterion: objective.Method,
						Prompt:    "What must be working by noon?",
						Reason:    "This defines the implementation scope.",
					},
				},
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	reviewedSession, _ := reviewed.Session()

	question, ok := reviewedSession.NextQuestion()
	if !ok {
		t.Fatal("expected clarification question")
	}

	answered, _, err := reviewed.Prepare(
		reviewed.Sequence(),
		objective.Change{
			Kind: objective.RecordObjectiveResponse,
			At:   now.Add(time.Minute),
			Response: &objective.ResponseChange{
				QuestionID: question.Question.ID,
				Kind:       objective.Answered,
				Text:       "A working prototype by noon",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	request, err := newEvaluationRequest(answered)
	if err != nil {
		t.Fatal(err)
	}

	var document EvaluationRequestDocument

	if err := json.Unmarshal(
		[]byte(request.JSON()),
		&document,
	); err != nil {
		t.Fatal(err)
	}

	if len(document.PriorResponses) != 1 ||
		document.PriorResponses[0].EvidenceRef != "objective.answer.1" {
		t.Fatalf(
			"prior response alias missing: %+v",
			document.PriorResponses,
		)
	}

	if strings.Contains(
		request.JSON(),
		"objective.answer.completion_scope",
	) {
		t.Fatal("local clarification fact key leaked into provider request")
	}

	local, ok := request.resolveEvidenceRef("objective.answer.1")

	if !ok || local != "objective.answer.completion_scope" {
		t.Fatalf(
			"local alias mapping = %q, %t",
			local,
			ok,
		)
	}
}

func TestEvaluationDriverAllowsExplicitUnknownAssessmentWithoutInventingScore(t *testing.T) {
	state := rootFixture(
		t,
		"Prepare a workshop page",
		"Help people register",
		"Draft the page and verify it on a phone",
	)

	provider := &fixedEvaluationProvider{
		response: func(request EvaluationRequest) EvaluationResponse {
			findings := make(
				[]objective.Finding,
				0,
				len(objective.Rubric()),
			)

			for _, rule := range objective.Rubric() {
				finding := objective.Finding{
					Criterion:   rule.Criterion,
					Coverage:    objective.Resolved,
					Reason:      "Supported by the supplied objective.",
					EvidenceRef: objective.HowFactKey,
				}

				if rule.Criterion == objective.Outcome {
					finding.EvidenceRef = objective.WhatFactKey
				}

				if rule.Criterion == objective.Resources {
					finding.Coverage = objective.Unassessed
					finding.EvidenceRef = ""
					finding.Reason = "Available resources were not established."
				}

				findings = append(findings, finding)
			}

			return EvaluationResponse{
				RequestDigest: request.Digest(),
				Findings:      findings,
				Plan: EvaluationPlan{
					Outcome:  "A reviewed workshop page",
					Evidence: "The page opens and the registration link works.",
					Actions: []PlanAction{
						{
							Title:   "Draft the page",
							After:   []int{},
							Minutes: 30,
						},
					},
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

	if preview.Assessment.ScoreKnown ||
		preview.Assessment.Decision != objective.AwaitAssessment {
		t.Fatalf(
			"unknown assessment was assigned a score or wrong decision: %+v",
			preview.Assessment,
		)
	}

	if preview.NextQuestion != nil ||
		len(preview.Plan.Actions) != 1 {
		t.Fatalf(
			"unknown assessment should remain reviewable without an automatic question: %+v",
			preview,
		)
	}

	if provider.calls != 1 {
		t.Fatalf(
			"provider calls = %d, want one; no automatic retry is allowed",
			provider.calls,
		)
	}
}

func TestDecodeEvaluationRejectsUnsupportedEvidenceReference(t *testing.T) {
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

	findings := combinedEvaluationFindings("clear")
	findings[0].EvidenceRef = "objective.private_record"

	digest := request.Digest()

	wire := evaluationResponseWire{
		Version:       EvaluationProtocolVersion,
		RequestDigest: hex.EncodeToString(digest[:]),
		Findings:      findings,
		Questions:     []evaluationQuestionWire{},
		Plan:          combinedEvaluationPlan(),
	}

	raw, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := DecodeEvaluation(request, raw); err != ErrEvaluationEvidence {
		t.Fatalf("unsupported evidence error = %v", err)
	}
}
