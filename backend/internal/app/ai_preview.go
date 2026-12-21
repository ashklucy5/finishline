package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

type AIProviderChoice string

const (
	AIProviderFixture     AIProviderChoice = "fixture"
	AIProviderAuto        AIProviderChoice = "auto"
	AIProviderGroq        AIProviderChoice = "groq"
	AIProviderOpenRouter  AIProviderChoice = "openrouter"
	AIProviderDeepSeek    AIProviderChoice = "deepseek"
	AIProviderHuggingFace AIProviderChoice = "huggingface"
)

var DefaultAIProviderFallbackOrder = []AIProviderChoice{
	AIProviderGroq,
	AIProviderOpenRouter,
	AIProviderDeepSeek,
	AIProviderHuggingFace,
}

func isLiveAIProvider(provider AIProviderChoice) bool {
	switch provider {
	case AIProviderGroq,
		AIProviderOpenRouter,
		AIProviderDeepSeek,
		AIProviderHuggingFace:
		return true
	default:
		return false
	}
}

func isAIProviderChoice(provider AIProviderChoice) bool {
	return provider == AIProviderFixture ||
		provider == AIProviderAuto ||
		isLiveAIProvider(provider)
}

type AIReviewAction string

const (
	AIReviewActionPreview AIReviewAction = "preview"
	AIReviewActionDecline AIReviewAction = "decline"
	AIReviewActionCancel  AIReviewAction = "cancel"
)

type AIReviewStatus string

const (
	AIReviewStatusReady     AIReviewStatus = "preview_ready"
	AIReviewStatusDeclined  AIReviewStatus = "declined"
	AIReviewStatusCancelled AIReviewStatus = "cancelled"
	AIReviewStatusFailed    AIReviewStatus = "failed"
)

var (
	ErrInvalidAIObjectivePreviewRequest = errors.New("invalid AI objective preview request")
	ErrStaleAIObjectivePreview          = errors.New("AI objective preview is stale")
)

type AIObjectiveEvaluator interface {
	EvaluateRoot(
		context.Context,
		objective.JournalState,
		time.Time,
	) (semantic.EvaluationPreview, error)
}

type AIObjectiveFallbackEvaluator interface {
	EvaluateRootWithFallback(
		context.Context,
		objective.JournalState,
		time.Time,
		AIProviderChoice,
	) (
		semantic.EvaluationPreview,
		AIProviderChoice,
		[]AIProviderAttempt,
		error,
	)
}

type AIProviderAttempt struct {
	Provider     AIProviderChoice
	Outcome      string
	FallbackSafe bool
}

type AIObjectivePreviewService struct {
	providers map[AIProviderChoice]AIObjectiveEvaluator
}

func NewAIObjectivePreviewService(
	providers map[AIProviderChoice]AIObjectiveEvaluator,
) (*AIObjectivePreviewService, error) {
	registered := make(
		map[AIProviderChoice]AIObjectiveEvaluator,
		len(providers),
	)

	for choice, evaluator := range providers {
		if !isAIProviderChoice(choice) || evaluator == nil {
			return nil, ErrInvalidAIObjectivePreviewRequest
		}

		registered[choice] = evaluator
	}

	return &AIObjectivePreviewService{
		providers: registered,
	}, nil
}

type AIObjectivePreviewRequest struct {
	State                   objective.JournalState
	ExpectedJournalSequence int64
	ExpectedDraftRevision   int64
	Provider                AIProviderChoice
	Action                  AIReviewAction
	At                      time.Time
}

type AIObjectiveFinding struct {
	Criterion   objective.Criterion
	Coverage    objective.Coverage
	CriticalGap bool
	Reason      string
	Evidence    string
}

type AIObjectiveAssessment struct {
	Policy                   string
	ScoreKnown               bool
	ScoreBasisPoints         int
	QualityTargetBasisPoints int
	QualityTargetReached     bool
	HasCriticalGap           bool
	Decision                 objective.Decision
	Findings                 []AIObjectiveFinding
	OpenCriteria             []objective.Criterion
}

type AIObjectiveQuestion struct {
	Criterion   objective.Criterion
	Prompt      string
	Reason      string
	Suggestions []string
}

type AIObjectiveAction struct {
	Title       string
	After       []int
	Minutes     int
	EffortKnown bool
	Spend       bool
	WaitFor     string
}

type AIObjectivePlan struct {
	Outcome             string
	Evidence            string
	HowSuggestion       string
	HowSuggestionReason string
	Actions             []AIObjectiveAction
}

type AIReviewFailure struct {
	Code      string
	Message   string
	Retryable bool
}

type AIObjectivePreviewResult struct {
	Action   AIReviewAction
	Status   AIReviewStatus
	Provider AIProviderChoice
	Source   objective.JournalStamp

	Assessment   *AIObjectiveAssessment
	NextQuestion *AIObjectiveQuestion
	Plan         *AIObjectivePlan

	ActiveMinutes    int64
	HasUnknownEffort bool
	DependencyCount  int
	Warnings         []string
	Failure          *AIReviewFailure

	ProviderAttempts []AIProviderAttempt
}

func (s *AIObjectivePreviewService) Preview(
	ctx context.Context,
	request AIObjectivePreviewRequest,
) (AIObjectivePreviewResult, error) {
	if s == nil ||
		ctx == nil ||
		request.At.IsZero() ||
		request.ExpectedJournalSequence < 1 ||
		request.ExpectedDraftRevision < 1 {
		return AIObjectivePreviewResult{}, ErrInvalidAIObjectivePreviewRequest
	}

	if !isAIProviderChoice(request.Provider) {
		return AIObjectivePreviewResult{}, ErrInvalidAIObjectivePreviewRequest
	}

	switch request.Action {
	case AIReviewActionPreview,
		AIReviewActionDecline,
		AIReviewActionCancel:
	default:
		return AIObjectivePreviewResult{}, ErrInvalidAIObjectivePreviewRequest
	}

	draft, exists := request.State.Draft()
	if !exists {
		return AIObjectivePreviewResult{}, objective.ErrIncompleteObjective
	}

	if request.State.Sequence() != request.ExpectedJournalSequence ||
		draft.Snapshot().Revision != request.ExpectedDraftRevision {
		return AIObjectivePreviewResult{}, ErrStaleAIObjectivePreview
	}

	stamp, err := request.State.Stamp()
	if err != nil {
		return AIObjectivePreviewResult{}, err
	}

	result := AIObjectivePreviewResult{
		Action:   request.Action,
		Provider: request.Provider,
		Source:   stamp,
		Warnings: []string{},
	}

	if request.Action == AIReviewActionDecline {
		result.Status = AIReviewStatusDeclined
		return result, nil
	}

	if request.Action == AIReviewActionCancel {
		result.Status = AIReviewStatusCancelled
		return result, nil
	}

	if err := ctx.Err(); err != nil {
		result.Status = AIReviewStatusCancelled
		result.Failure = safeAIReviewFailure(err)
		return result, nil
	}

	evaluator, configured := s.providers[request.Provider]

	if !configured {
		result.Status = AIReviewStatusFailed
		result.Failure = &AIReviewFailure{
			Code:    "provider_not_configured",
			Message: "This provider is not configured for the current preview workflow.",
		}
		return result, nil
	}

	var preview semantic.EvaluationPreview
	var evaluationErr error

	if fallbackEvaluator, ok := evaluator.(AIObjectiveFallbackEvaluator); ok {
		var usedProvider AIProviderChoice
		var attempts []AIProviderAttempt

		preview, usedProvider, attempts, evaluationErr =
			fallbackEvaluator.EvaluateRootWithFallback(
				ctx,
				request.State,
				request.At,
				request.Provider,
			)

		result.ProviderAttempts = append(
			[]AIProviderAttempt(nil),
			attempts...,
		)

		if usedProvider != "" {
			result.Provider = usedProvider
		}
	} else {
		preview, evaluationErr = evaluator.EvaluateRoot(
			ctx,
			request.State,
			request.At,
		)
	}

	if evaluationErr != nil {
		result.Status = AIReviewStatusFailed

		if errors.Is(evaluationErr, context.Canceled) {
			result.Status = AIReviewStatusCancelled
		}

		result.Failure = safeAIReviewFailure(evaluationErr)
		return result, nil
	}

	if preview.ValidateAgainst(request.State) != nil ||
		preview.Source != stamp ||
		preview.ExpectedSequence != request.ExpectedJournalSequence {
		result.Status = AIReviewStatusFailed
		result.Failure = &AIReviewFailure{
			Code:    "stale_preview",
			Message: "The objective changed or the returned preview no longer matches the submitted revision.",
		}
		return result, nil
	}

	result.Status = AIReviewStatusReady

	result.Assessment = &AIObjectiveAssessment{
		Policy:                   preview.Assessment.Policy,
		ScoreKnown:               preview.Assessment.ScoreKnown,
		ScoreBasisPoints:         preview.Assessment.ScoreBasisPoints,
		QualityTargetBasisPoints: objective.ThresholdBasisPoints,
		QualityTargetReached: preview.Assessment.ScoreKnown &&
			preview.Assessment.ScoreBasisPoints >= objective.ThresholdBasisPoints,
		HasCriticalGap: preview.Assessment.HasCriticalGap,
		Decision:       preview.Assessment.Decision,
		Findings:       make([]AIObjectiveFinding, 0, len(preview.Assessment.Findings)),
		OpenCriteria:   []objective.Criterion{},
	}

	for _, finding := range preview.Assessment.Findings {
		result.Assessment.Findings = append(
			result.Assessment.Findings,
			AIObjectiveFinding{
				Criterion:   finding.Criterion,
				Coverage:    finding.Coverage,
				CriticalGap: finding.CriticalGap,
				Reason:      finding.Reason,
				Evidence:    aiEvidenceLabel(finding.EvidenceRef),
			},
		)

		if finding.Coverage == objective.Partial ||
			finding.Coverage == objective.Unresolved ||
			finding.Coverage == objective.Unassessed {
			result.Assessment.OpenCriteria = append(
				result.Assessment.OpenCriteria,
				finding.Criterion,
			)
		}
	}

	if preview.NextQuestion != nil {
		result.NextQuestion = &AIObjectiveQuestion{
			Criterion: preview.NextQuestion.Criterion,
			Prompt:    preview.NextQuestion.Question.Prompt,
			Reason:    preview.NextQuestion.Question.Reason,
			Suggestions: append(
				[]string(nil),
				preview.NextQuestion.Suggestions...,
			),
		}
	}

	result.Plan = &AIObjectivePlan{
		Outcome:             preview.Plan.Outcome,
		Evidence:            preview.Plan.Evidence,
		HowSuggestion:       preview.Plan.HowSuggestion,
		HowSuggestionReason: preview.Plan.HowSuggestionReason,
		Actions:             make([]AIObjectiveAction, 0, len(preview.Plan.Actions)),
	}

	for _, action := range preview.Plan.Actions {
		result.Plan.Actions = append(
			result.Plan.Actions,
			AIObjectiveAction{
				Title:       action.Title,
				After:       append([]int(nil), action.After...),
				Minutes:     action.Minutes,
				EffortKnown: action.Minutes > 0,
				Spend:       action.Spend,
				WaitFor:     action.WaitFor,
			},
		)
	}

	result.ActiveMinutes = preview.ActiveMinutes
	result.HasUnknownEffort = preview.HasUnknownEffort
	result.DependencyCount = preview.DependencyCount

	if !result.Assessment.ScoreKnown {
		result.Warnings = append(
			result.Warnings,
			"Clarity is unassessed. No percentage has been invented; the plan remains reviewable.",
		)
	} else if !result.Assessment.QualityTargetReached {
		result.Warnings = append(
			result.Warnings,
			"Clarity is below the 95% quality target. This is guidance, not a pass/fail gate; the plan remains reviewable.",
		)
	}

	if result.Assessment.HasCriticalGap {
		result.Warnings = append(
			result.Warnings,
			"A critical gap remains visible. Review the affected finding and waiting condition before relying on that part of the plan.",
		)
	}

	if result.Assessment.QualityTargetReached &&
		len(result.Assessment.OpenCriteria) > 0 &&
		!result.Assessment.HasCriticalGap {
		result.Warnings = append(
			result.Warnings,
			"The 95% quality target is reached, but remaining non-critical open criteria are still shown for your review.",
		)
	}

	if result.NextQuestion != nil {
		result.Warnings = append(
			result.Warnings,
			"One optional clarification is available. It does not prevent review of independent work.",
		)
	}

	if result.HasUnknownEffort {
		result.Warnings = append(
			result.Warnings,
			"Some effort estimates are unknown and are excluded from active minutes.",
		)
	}

	for _, action := range result.Plan.Actions {
		if action.Spend {
			result.Warnings = append(
				result.Warnings,
				"Proposed spending requires separate explicit approval.",
			)
			break
		}
	}

	for _, action := range result.Plan.Actions {
		if action.WaitFor != "" {
			result.Warnings = append(
				result.Warnings,
				"Some actions depend on external confirmation. Waiting time is not active effort.",
			)
			break
		}
	}

	if result.Plan.HowSuggestion != "" {
		result.Warnings = append(
			result.Warnings,
			"A suggested HOW change has not been applied to the user's original method.",
		)
	}

	return result, nil
}

func (r AIObjectivePreviewResult) ValidateAgainst(
	current objective.JournalState,
) error {
	if r.Status != AIReviewStatusReady {
		return ErrStaleAIObjectivePreview
	}

	stamp, err := current.Stamp()

	if err != nil || stamp != r.Source {
		return ErrStaleAIObjectivePreview
	}

	return nil
}

func aiEvidenceLabel(reference string) string {
	switch reference {
	case objective.WhatFactKey:
		return "WHAT"
	case objective.WhyFactKey:
		return "WHY"
	case objective.HowFactKey:
		return "HOW"
	}

	if strings.HasPrefix(reference, objective.AnswerFactPrefix) {
		return "Clarification answer"
	}

	if reference == "" {
		return "No evidence supplied"
	}

	return "Objective evidence"
}

func safeAIReviewFailure(err error) *AIReviewFailure {
	if errors.Is(err, ErrAIBudgetedEvaluationRequired) {
		return &AIReviewFailure{
			Code: "budgeted_evaluation_required",
			Message: "Use a revisioned objective draft with a current " +
				"free allocation for live AI evaluation.",
		}
	}
	var providerErr semantic.ProviderError

	if errors.As(err, &providerErr) {
		switch providerErr.Kind {
		case semantic.ProviderFailureAccessDenied:
			return &AIReviewFailure{
				Code:    "provider_access_denied",
				Message: "The provider rejected the configured credential or account access.",
			}

		case semantic.ProviderFailureCreditsExhausted:
			return &AIReviewFailure{
				Code:    "provider_credits_exhausted",
				Message: "The provider reports that the account has insufficient credits or quota.",
			}

		case semantic.ProviderFailureRateLimited:
			return &AIReviewFailure{
				Code:      "provider_rate_limited",
				Message:   "The provider rate limit was reached. Try again after its cooldown.",
				Retryable: true,
			}

		case semantic.ProviderFailureRefused:
			return &AIReviewFailure{
				Code:    "provider_refused",
				Message: "The provider refused this request. The original objective remains available for manual work.",
			}

		case semantic.ProviderFailureTruncated:
			return &AIReviewFailure{
				Code:    "provider_truncated",
				Message: "The provider response was incomplete or exceeded the allowed output size.",
			}

		case semantic.ProviderFailureRedirect:
			return &AIReviewFailure{
				Code:    "provider_redirect_blocked",
				Message: "The provider endpoint attempted a redirect, which FINISHLINE blocks for credential safety.",
			}

		case semantic.ProviderFailureTransport:
			return &AIReviewFailure{
				Code:      "provider_transport",
				Message:   "The provider could not be reached reliably. The original objective remains unchanged.",
				Retryable: providerErr.Retryable,
			}

		case semantic.ProviderFailureRejected:
			return &AIReviewFailure{
				Code:    "provider_rejected",
				Message: "The provider rejected the request. Check the provider configuration.",
			}
		}
	}

	switch {
	case errors.Is(err, context.Canceled):
		return &AIReviewFailure{
			Code:    "cancelled",
			Message: "The preview was cancelled. No result was retained.",
		}

	case errors.Is(err, context.DeadlineExceeded):
		return &AIReviewFailure{
			Code:      "provider_timeout",
			Message:   "The provider did not respond before the time limit.",
			Retryable: true,
		}

	case errors.Is(err, semantic.ErrStaleEvaluationPreview),
		errors.Is(err, objective.ErrStaleRevision):
		return &AIReviewFailure{
			Code:    "stale_revision",
			Message: "The objective changed. Review the current version before continuing.",
		}

	case errors.Is(err, semantic.ErrEvaluationDigest):
		return &AIReviewFailure{
			Code:    "digest_mismatch",
			Message: "The provider response did not match the submitted request.",
		}

	case errors.Is(err, semantic.ErrEvaluationEvidence):
		return &AIReviewFailure{
			Code:    "unsupported_evidence",
			Message: "The provider referenced evidence that was not supplied.",
		}

	case errors.Is(err, semantic.ErrIncompleteEvaluation):
		return &AIReviewFailure{
			Code:    "incomplete_assessment",
			Message: "The provider did not assess every required criterion.",
		}

	case errors.Is(err, semantic.ErrInvalidEvaluation),
		errors.Is(err, semantic.ErrInvalidResponse):
		return &AIReviewFailure{
			Code:    "invalid_response",
			Message: "The provider response did not satisfy the evaluation contract.",
		}

	case errors.Is(err, semantic.ErrInvalidProviderConfig):
		return &AIReviewFailure{
			Code:    "provider_configuration",
			Message: "The selected provider configuration is not supported.",
		}

	case errors.Is(err, semantic.ErrProviderRequestUsed):
		return &AIReviewFailure{
			Code:    "provider_operation_used",
			Message: "This provider instance has already completed its one authorized attempt.",
		}

	case errors.Is(err, semantic.ErrProviderFailure):
		return &AIReviewFailure{
			Code:    "provider_failure",
			Message: "The provider request failed. The original objective remains unchanged.",
		}

	case errors.Is(err, ErrNoConfiguredAIProviders):
		return &AIReviewFailure{
			Code:    "no_provider_configured",
			Message: "No enabled AI provider has a saved API key. Add a provider key in FINISHLINE settings or continue manually.",
		}

	default:
		return &AIReviewFailure{
			Code:    "provider_failure",
			Message: "The provider operation failed. The original objective remains unchanged.",
		}
	}
}
