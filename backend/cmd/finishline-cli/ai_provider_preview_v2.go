package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

// The CLI exposes the existing application contract. It does not own
// scheduling decisions, canonical work creation or approval policy.
type aiProviderPreviewV2Output struct {
	Version          int                                    `json:"version"`
	Status           app.AIObjectiveEvaluationV2Status      `json:"status"`
	Provider         app.AIProviderChoice                   `json:"provider"`
	RequestDigest    string                                 `json:"request_digest"`
	ReadOnly         bool                                   `json:"read_only"`
	ProviderAttempts []app.AIProviderAttempt                `json:"provider_attempts"`
	Failure          *app.AIReviewFailure                   `json:"failure,omitempty"`
	Proposal         *semantic.EvaluationResponseDocumentV2 `json:"proposal,omitempty"`
}

func executeAIProviderPreviewV2(
	args []string,
	_ cliOptions,
	stdout io.Writer,
	_ io.Writer,
) error {
	if stdout == nil {
		stdout = io.Discard
	}

	if len(args) == 0 ||
		(len(args) == 1 &&
			(args[0] == "help" ||
				args[0] == "--help" ||
				args[0] == "-h")) {
		printAIProviderPreviewV2Help(stdout)
		return nil
	}

	if len(args) == 1 && args[0] == "--fixture" {
		return runAIProviderPreviewV2Fixture(stdout)
	}

	for _, argument := range args {
		if argument == "--fixture" ||
			argument == "-fixture" {
			return errors.New(
				"--fixture cannot be combined with live provider options",
			)
		}
	}

	if _, err := parseAIProviderPreviewArgs(args); err != nil {
		return err
	}

	return app.ErrAIBudgetedEvaluationRequired
}

func printAIProviderPreviewV2Help(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE — V2 Multi-Goal Evaluation")
	fmt.Fprintln(output, "Usage: finishline ai-provider preview v2 --fixture")
	fmt.Fprintln(output, "Fixture mode requires no API credentials, database or network access.")
	fmt.Fprintln(output, "Legacy --provider and --confirm-api-request options cannot enable live previews.")
	fmt.Fprintln(output, "Use objective-draft evaluate with a current free-allocation policy for live requests.")
	fmt.Fprintln(output, "Results are returned as structured JSON.")
	fmt.Fprintln(output, "No proposed work is committed to canonical records.")
}

// newAIProviderPreviewV2Input is deliberately synthetic.
//
// Arbitrary user objectives and saved-objective V2 evaluation will be
// connected through the revisioned draft and approval lifecycle, rather
// than adding an untracked personal-data submission path here.
func newAIProviderPreviewV2Input() semantic.EvaluationInputV2 {
	return semantic.EvaluationInputV2{
		TaskTitle: "Launch workshop registration and obtain 40 confirmed attendees",

		Context: semantic.EvaluationOptionalInputV2{
			State: semantic.EvaluationFieldProvidedV2,
			Text: "A workshop organizer needs one public registration page " +
				"and at least 40 confirmed attendees. Existing communication " +
				"channels are available. Paid advertising is not permitted.",
			ShareWithProvider: true,
		},

		How: semantic.EvaluationOptionalInputV2{
			State: semantic.EvaluationFieldUnknownV2,
		},

		Goals: []semantic.EvaluationGoalInputV2{
			{
				Title:   "Publish workshop registration",
				Outcome: "A functioning public registration page is available.",
				SuccessCriteria: []string{
					"The registration page loads successfully.",
					"A valid test registration is recorded.",
				},
				ShareWithProvider: true,
			},
			{
				Title:   "Obtain 40 confirmed attendees",
				Outcome: "At least 40 eligible attendees confirm registration.",
				SuccessCriteria: []string{
					"At least 40 unique confirmed registrations are recorded.",
				},
				ShareWithProvider: true,
			},
		},

		Constraints: []semantic.EvaluationConstraintInputV2{
			{
				Kind:              semantic.EvaluationConstraintBudgetV2,
				Value:             "Do not use paid advertising or authorize spending.",
				ShareWithProvider: true,
			},
			{
				Kind:              semantic.EvaluationConstraintScopeV2,
				Value:             "Use one canonical registration link.",
				ShareWithProvider: true,
			},
		},
	}
}

func runAIProviderPreviewV2Fixture(
	stdout io.Writer,
) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		aiProviderPreviewTimeout,
	)
	defer cancel()

	service, err := app.NewAIObjectiveEvaluationV2Service(
		aiProviderPreviewV2FixtureEvaluator{},
	)
	if err != nil {
		return err
	}

	result, err := service.Evaluate(
		ctx,
		app.AIObjectiveEvaluationV2Request{
			Input:    newAIProviderPreviewV2Input(),
			Provider: app.AIProviderAuto,
		},
	)
	if err != nil {
		return err
	}

	return printAIProviderPreviewV2Result(stdout, result)
}

type aiProviderPreviewV2FixtureEvaluator struct{}

var _ app.AIObjectiveEvaluationV2FallbackEvaluator = aiProviderPreviewV2FixtureEvaluator{}

func (aiProviderPreviewV2FixtureEvaluator) EvaluateV2WithFallback(
	ctx context.Context,
	request semantic.EvaluationRequestV2,
	preferred app.AIProviderChoice,
) (
	semantic.EvaluationResponseV2,
	app.AIProviderChoice,
	[]app.AIProviderAttempt,
	error,
) {
	if ctx == nil {
		return semantic.EvaluationResponseV2{}, "", nil,
			app.ErrInvalidAIObjectiveEvaluationV2Request
	}

	if err := ctx.Err(); err != nil {
		return semantic.EvaluationResponseV2{}, "", nil, err
	}

	if preferred != app.AIProviderAuto {
		return semantic.EvaluationResponseV2{}, "", nil,
			app.ErrUnsupportedAIProvider
	}

	expected, err := semantic.NewEvaluationRequestV2(
		newAIProviderPreviewV2Input(),
	)
	if err != nil {
		return semantic.EvaluationResponseV2{}, "", nil, err
	}

	if request.Digest() != expected.Digest() ||
		request.JSON() != expected.JSON() {
		return semantic.EvaluationResponseV2{}, "", nil,
			semantic.ErrInvalidEvaluationRequestV2
	}

	generator := &aiProviderPreviewV2FixtureGenerator{
		request: request,
	}

	provider, err := semantic.NewJSONEvaluationProviderV2(generator)
	if err != nil {
		return semantic.EvaluationResponseV2{}, "", nil, err
	}

	response, err := provider.Evaluate(ctx, request)

	attempt := app.AIProviderAttempt{
		Provider: app.AIProviderFixture,
		Outcome:  "success",
	}

	if err != nil {
		attempt.Outcome = "fixture_failed"
	}

	return response,
		app.AIProviderFixture,
		[]app.AIProviderAttempt{attempt},
		err
}

// The fixture generator simulates only the inference boundary.
// All actual provider response validation remains inside semantic.
type aiProviderPreviewV2FixtureGenerator struct {
	request semantic.EvaluationRequestV2
	used    bool
}

var _ semantic.JSONGenerator = (*aiProviderPreviewV2FixtureGenerator)(nil)

func (g *aiProviderPreviewV2FixtureGenerator) Generate(
	ctx context.Context,
	invocation semantic.JSONInvocation,
) ([]byte, error) {
	if g == nil || ctx == nil {
		return nil, semantic.ErrInvalidDriver
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if g.used {
		return nil, semantic.ErrProviderRequestUsed
	}

	if invocation.ResponseSchema !=
		semantic.JSONResponseSchemaEvaluationV2 ||
		invocation.RequestJSON != g.request.JSON() ||
		invocation.RequestDigest != g.request.DigestHex() ||
		invocation.Instructions == "" ||
		invocation.MaxOutputBytes < 1 ||
		invocation.MaxOutputBytes > semantic.MaxResponseBytes {
		return nil, semantic.ErrInvalidRequest
	}

	g.used = true

	document, err := newAIProviderPreviewV2FixtureResponse(g.request)
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(document)
	if err != nil {
		return nil, err
	}

	if len(raw) > invocation.MaxOutputBytes {
		return nil, semantic.ErrInvalidResponse
	}

	return raw, nil
}

func newAIProviderPreviewV2FixtureResponse(
	request semantic.EvaluationRequestV2,
) (semantic.EvaluationResponseDocumentV2, error) {
	input, err := request.Document()
	if err != nil {
		return semantic.EvaluationResponseDocumentV2{}, err
	}

	if len(input.Goals) != 2 {
		return semantic.EvaluationResponseDocumentV2{},
			semantic.ErrInvalidEvaluationRequestV2
	}

	registrationGoal := input.Goals[0].Alias
	attendanceGoal := input.Goals[1].Alias

	findings := make(
		[]semantic.EvaluationFindingV2,
		0,
		len(objective.Rubric()),
	)

	for _, rule := range objective.Rubric() {
		finding := semantic.EvaluationFindingV2{
			Criterion: rule.Criterion,
			Coverage:  objective.Unassessed,
			Reason:    "The supplied objective does not establish this criterion sufficiently.",
		}

		if rule.Criterion == objective.Outcome {
			finding.Coverage = objective.Resolved
			finding.Reason = "The intended registration and attendance outcomes are explicitly supplied."
			finding.EvidenceRef = "objective.what"
		}

		findings = append(findings, finding)
	}

	noSpend := semantic.EvaluationCostEstimateV2{
		State: semantic.EvaluationCostNoSpendV2,
	}

	actions := []semantic.EvaluationActionV2{
		{
			ID:       "action_001",
			Title:    "Prepare and publish the workshop registration form",
			GoalRefs: []string{registrationGoal, attendanceGoal},
			After:    []string{},
			Effort: semantic.EvaluationEffortEstimateV2{
				OptimisticMinutes:  20,
				LikelyMinutes:      35,
				PessimisticMinutes: 60,
			},
			Cost:               noSpend,
			ExternalWaits:      []semantic.EvaluationExternalWaitV2{},
			CompletionEvidence: "The public registration page loads and accepts a valid test registration.",
		},
		{
			ID:       "action_002",
			Title:    "Distribute the registration link through the organizer mailing list",
			GoalRefs: []string{attendanceGoal},
			After:    []string{"action_001"},
			Effort: semantic.EvaluationEffortEstimateV2{
				OptimisticMinutes:  10,
				LikelyMinutes:      20,
				PessimisticMinutes: 35,
			},
			Cost: noSpend,
			ExternalWaits: []semantic.EvaluationExternalWaitV2{
				{
					Condition:    "Recipients respond to the registration invitation.",
					BlocksAction: false,
				},
			},
			CompletionEvidence: "The invitation containing the canonical registration link is distributed.",
		},
		{
			ID:       "action_003",
			Title:    "Ask partner organizations to circulate the registration link",
			GoalRefs: []string{attendanceGoal},
			After:    []string{"action_001"},
			Effort: semantic.EvaluationEffortEstimateV2{
				OptimisticMinutes:  15,
				LikelyMinutes:      30,
				PessimisticMinutes: 60,
			},
			Cost: noSpend,
			ExternalWaits: []semantic.EvaluationExternalWaitV2{
				{
					Condition:    "Partner organizations decide whether to distribute the invitation.",
					BlocksAction: true,
				},
			},
			CompletionEvidence: "Participating partners confirm circulation of the registration link.",
		},
		{
			ID:       "action_004",
			Title:    "Monitor unique registrations and confirm the attendance target",
			GoalRefs: []string{attendanceGoal},
			After:    []string{"action_001"},
			Effort:   semantic.EvaluationEffortEstimateV2{},
			Cost:     noSpend,
			ExternalWaits: []semantic.EvaluationExternalWaitV2{
				{
					Condition:    "At least 40 eligible attendees confirm registration.",
					BlocksAction: true,
				},
			},
			CompletionEvidence: "At least 40 unique confirmed registrations are recorded.",
		},
	}

	routes := []semantic.EvaluationRouteV2{
		{
			ID:        "route_001",
			Kind:      semantic.EvaluationRoutePrimaryV2,
			Label:     "Direct organizer outreach",
			Rationale: "Use the organizer's existing mailing list to reach potential attendees directly.",
			Tradeoffs: semantic.EvaluationRouteTradeoffsV2{
				Time:         "Less active outreach effort if the mailing list is ready.",
				Cost:         "No paid advertising proposed.",
				Risk:         "The existing audience may be insufficient.",
				Dependencies: "Requires access to the organizer's mailing list.",
			},
			ActionIDs: []string{
				"action_001",
				"action_002",
				"action_004",
			},
		},
		{
			ID:        "route_002",
			Kind:      semantic.EvaluationRouteAlternativeV2,
			Label:     "Partner-assisted outreach",
			Rationale: "Use partner organizations to reach additional eligible participants.",
			Tradeoffs: semantic.EvaluationRouteTradeoffsV2{
				Time:         "More coordination effort and external waiting.",
				Cost:         "No paid advertising proposed.",
				Risk:         "Partners may decline or respond late.",
				Dependencies: "Depends on partner cooperation.",
			},
			ActionIDs: []string{
				"action_001",
				"action_003",
				"action_004",
			},
		},
	}

	return semantic.EvaluationResponseDocumentV2{
		Version:       semantic.EvaluationProtocolVersionV2,
		RequestDigest: request.DigestHex(),
		Findings:      findings,

		GoalAssessments: []semantic.EvaluationGoalAssessmentV2{
			{
				GoalRef:      registrationGoal,
				Coverage:     objective.Resolved,
				Reason:       "The intended registration outcome and success criteria are defined.",
				EvidenceRefs: []string{registrationGoal},
			},
			{
				GoalRef:      attendanceGoal,
				Coverage:     objective.Resolved,
				Reason:       "The attendance target and verification criterion are explicit.",
				EvidenceRefs: []string{attendanceGoal},
			},
		},

		Questions: []semantic.EvaluationQuestionV2{
			{
				Key:         "registration_deadline",
				Scope:       semantic.EvaluationQuestionGoalV2,
				TargetRef:   attendanceGoal,
				Prompt:      "By which date must 40 attendees confirm registration?",
				Reason:      "The deadline affects the feasibility of both outreach routes.",
				Suggestions: []string{},
			},
		},

		Plan: semantic.EvaluationPlanV2{
			Outcome: "A functioning workshop registration page and at least 40 confirmed attendees.",

			Evidence: "The public page accepts registrations and 40 unique confirmed attendees are recorded.",

			HowSuggestion: "Use one shared registration form and select an appropriate outreach channel.",

			HowSuggestionReason: "Both goals can be supported without duplicating the registration preparation.",

			Assumptions: []string{
				"A registration platform can be accessed without additional spending.",
				"At least one proposed communication channel is available.",
				"The attendee eligibility rules will be confirmed before launch.",
			},

			Risks: []semantic.EvaluationRiskV2{
				{
					Description: "The selected outreach channel may not reach enough eligible participants.",
					Mitigation:  "Review confirmed registrations and consider a different outreach route if necessary.",
					Severity:    semantic.EvaluationRiskMediumV2,
				},
			},

			Actions: actions,
			Routes:  routes,
		},
	}, nil
}

// empty-safe copies preserve arrays in CLI JSON and prevent the output
// conversion from modifying the validated application response.
func aiProviderV2OutputSlice[T any](values []T) []T {
	return append([]T{}, values...)
}

func aiProviderV2OutputProposal(
	response semantic.EvaluationResponseV2,
) *semantic.EvaluationResponseDocumentV2 {
	document := &semantic.EvaluationResponseDocumentV2{
		Version:         semantic.EvaluationProtocolVersionV2,
		RequestDigest:   hex.EncodeToString(response.RequestDigest[:]),
		Findings:        aiProviderV2OutputSlice(response.Findings),
		GoalAssessments: aiProviderV2OutputSlice(response.GoalAssessments),
		Questions:       aiProviderV2OutputSlice(response.Questions),
		Plan:            response.Plan,
	}

	for index := range document.GoalAssessments {
		document.GoalAssessments[index].EvidenceRefs =
			aiProviderV2OutputSlice(
				response.GoalAssessments[index].EvidenceRefs,
			)
	}

	for index := range document.Questions {
		document.Questions[index].Suggestions =
			aiProviderV2OutputSlice(
				response.Questions[index].Suggestions,
			)
	}

	document.Plan.Assumptions =
		aiProviderV2OutputSlice(response.Plan.Assumptions)

	document.Plan.Risks =
		aiProviderV2OutputSlice(response.Plan.Risks)

	document.Plan.Actions =
		aiProviderV2OutputSlice(response.Plan.Actions)

	document.Plan.Routes =
		aiProviderV2OutputSlice(response.Plan.Routes)

	for index := range document.Plan.Actions {
		action := &document.Plan.Actions[index]
		original := response.Plan.Actions[index]

		action.GoalRefs =
			aiProviderV2OutputSlice(original.GoalRefs)

		action.After =
			aiProviderV2OutputSlice(original.After)

		action.ExternalWaits =
			aiProviderV2OutputSlice(original.ExternalWaits)
	}

	for index := range document.Plan.Routes {
		document.Plan.Routes[index].ActionIDs =
			aiProviderV2OutputSlice(
				response.Plan.Routes[index].ActionIDs,
			)
	}

	return document
}

func printAIProviderPreviewV2Result(
	output io.Writer,
	result app.AIObjectiveEvaluationV2Result,
) error {
	if output == nil {
		return errors.New("V2 output writer is required")
	}

	if !result.ReadOnly {
		return errors.New(
			"V2 evaluation result violated the read-only contract",
		)
	}

	document := aiProviderPreviewV2Output{
		Version:          semantic.EvaluationProtocolVersionV2,
		Status:           result.Status,
		Provider:         result.Provider,
		RequestDigest:    result.RequestDigest,
		ReadOnly:         result.ReadOnly,
		ProviderAttempts: aiProviderV2OutputSlice(result.ProviderAttempts),
		Failure:          result.Failure,
	}

	if result.Status == app.AIObjectiveEvaluationV2Ready {
		if result.Response == nil || result.Failure != nil {
			return errors.New(
				"ready V2 evaluation has inconsistent response state",
			)
		}

		document.Proposal = aiProviderV2OutputProposal(
			*result.Response,
		)

		if document.Proposal.RequestDigest != document.RequestDigest {
			return semantic.ErrEvaluationDigest
		}
	} else if result.Response != nil {
		return errors.New(
			"unsuccessful V2 evaluation unexpectedly contains a proposal",
		)
	}

	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(document); err != nil {
		return err
	}

	if result.Failure != nil {
		return fmt.Errorf(
			"V2 evaluation failed: %s",
			result.Failure.Code,
		)
	}

	if result.Status != app.AIObjectiveEvaluationV2Ready {
		return fmt.Errorf(
			"V2 evaluation did not produce a ready proposal: %s",
			result.Status,
		)
	}

	return nil
}
