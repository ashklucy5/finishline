package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

var (
	ErrInvalidAIObjectiveEvaluationV2Request = errors.New(
		"invalid AI objective evaluation v2 request",
	)
	ErrAIObjectiveEvaluationV2Unavailable = errors.New(
		"AI objective evaluation v2 is unavailable",
	)
)

type AIObjectiveEvaluationV2Status string

const (
	AIObjectiveEvaluationV2Ready     AIObjectiveEvaluationV2Status = "evaluation_ready"
	AIObjectiveEvaluationV2Failed    AIObjectiveEvaluationV2Status = "failed"
	AIObjectiveEvaluationV2Cancelled AIObjectiveEvaluationV2Status = "cancelled"
)

type AIObjectiveEvaluationV2Request struct {
	Input    semantic.EvaluationInputV2
	Provider AIProviderChoice
}

type AIObjectiveEvaluationV2Result struct {
	Status           AIObjectiveEvaluationV2Status
	Provider         AIProviderChoice
	RequestDigest    string
	Response         *semantic.EvaluationResponseV2
	ProviderAttempts []AIProviderAttempt
	Failure          *AIReviewFailure
	ReadOnly         bool
}

type AIObjectiveEvaluationV2FallbackEvaluator interface {
	EvaluateV2WithFallback(
		context.Context,
		semantic.EvaluationRequestV2,
		AIProviderChoice,
	) (
		semantic.EvaluationResponseV2,
		AIProviderChoice,
		[]AIProviderAttempt,
		error,
	)
}

type AIObjectiveEvaluationV2Service struct {
	evaluator AIObjectiveEvaluationV2FallbackEvaluator
}

func NewAIObjectiveEvaluationV2Service(
	evaluator AIObjectiveEvaluationV2FallbackEvaluator,
) (*AIObjectiveEvaluationV2Service, error) {
	if evaluator == nil {
		return nil, ErrAIObjectiveEvaluationV2Unavailable
	}

	return &AIObjectiveEvaluationV2Service{
		evaluator: evaluator,
	}, nil
}

// Evaluate creates a validated, read-only V2 proposal. It never persists
// goals, tasks, dependencies, routes, schedules or approvals.
func (s *AIObjectiveEvaluationV2Service) Evaluate(
	ctx context.Context,
	request AIObjectiveEvaluationV2Request,
) (AIObjectiveEvaluationV2Result, error) {
	if s == nil || s.evaluator == nil || ctx == nil {
		return AIObjectiveEvaluationV2Result{}, ErrInvalidAIObjectiveEvaluationV2Request
	}

	if request.Provider != AIProviderAuto && !isLiveAIProvider(request.Provider) {
		return AIObjectiveEvaluationV2Result{}, ErrUnsupportedAIProvider
	}

	return s.evaluate(ctx, request)
}

// evaluate is shared by the explicit local preview and the cloud entry point.
// Each public entry point selects its own authorized provider route.
func (s *AIObjectiveEvaluationV2Service) evaluate(
	ctx context.Context,
	request AIObjectiveEvaluationV2Request,
) (AIObjectiveEvaluationV2Result, error) {
	semanticRequest, err := semantic.NewEvaluationRequestV2(request.Input)
	if err != nil {
		return AIObjectiveEvaluationV2Result{}, fmt.Errorf(
			"%w: %v",
			ErrInvalidAIObjectiveEvaluationV2Request,
			err,
		)
	}

	result := AIObjectiveEvaluationV2Result{
		Status:           AIObjectiveEvaluationV2Failed,
		Provider:         request.Provider,
		RequestDigest:    semanticRequest.DigestHex(),
		ReadOnly:         true,
		ProviderAttempts: []AIProviderAttempt{},
	}

	if err := ctx.Err(); err != nil {
		result.Status = AIObjectiveEvaluationV2Cancelled
		result.Failure = safeAIObjectiveEvaluationV2Failure(err)
		return result, nil
	}

	response, usedProvider, attempts, evaluationErr := s.evaluator.EvaluateV2WithFallback(
		ctx,
		semanticRequest,
		request.Provider,
	)

	result.ProviderAttempts = append(
		[]AIProviderAttempt(nil),
		attempts...,
	)

	if usedProvider != "" {
		result.Provider = usedProvider
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		result.Status = AIObjectiveEvaluationV2Cancelled
		result.Failure = safeAIObjectiveEvaluationV2Failure(ctxErr)
		return result, nil
	}

	if evaluationErr != nil {
		if errors.Is(evaluationErr, context.Canceled) {
			result.Status = AIObjectiveEvaluationV2Cancelled
		}
		result.Failure = safeAIObjectiveEvaluationV2Failure(evaluationErr)
		return result, nil
	}

	if response.RequestDigest != semanticRequest.Digest() {
		result.Failure = safeAIObjectiveEvaluationV2Failure(semantic.ErrEvaluationDigest)
		return result, nil
	}

	result.Status = AIObjectiveEvaluationV2Ready
	result.Response = &response
	return result, nil
}

// AIObjectiveEvaluationV2 returns the stateless orchestration service backed
// by the application's existing encrypted provider credential store.
func (a *Application) AIObjectiveEvaluationV2() (*AIObjectiveEvaluationV2Service, error) {
	if a == nil || a.aiProviderCredentials == nil {
		return nil, ErrAIProviderRuntimeUnavailable
	}

	router, err := NewAIObjectiveEvaluationV2FallbackRouter(a.aiProviderCredentials)
	if err != nil {
		return nil, err
	}

	return NewAIObjectiveEvaluationV2Service(router)
}

func (a *Application) EvaluateAIObjectiveV2(
	ctx context.Context,
	request AIObjectiveEvaluationV2Request,
) (AIObjectiveEvaluationV2Result, error) {
	service, err := a.AIObjectiveEvaluationV2()
	if err != nil {
		return AIObjectiveEvaluationV2Result{}, err
	}

	return service.Evaluate(ctx, request)
}

type aiObjectiveEvaluationV2ProviderFactory func(
	AIProviderChoice,
	[]byte,
) (semantic.EvaluationProviderV2, func() error, error)

type AIObjectiveEvaluationV2FallbackRouter struct {
	credentials     AIProviderCredentialReader
	providerFactory aiObjectiveEvaluationV2ProviderFactory
}

func NewAIObjectiveEvaluationV2FallbackRouter(
	credentials AIProviderCredentialReader,
) (*AIObjectiveEvaluationV2FallbackRouter, error) {
	if credentials == nil {
		return nil, ErrAIProviderRuntimeUnavailable
	}

	return &AIObjectiveEvaluationV2FallbackRouter{
		credentials: credentials,
	}, nil
}

func (r *AIObjectiveEvaluationV2FallbackRouter) EvaluateV2WithFallback(
	ctx context.Context,
	request semantic.EvaluationRequestV2,
	preferred AIProviderChoice,
) (
	semantic.EvaluationResponseV2,
	AIProviderChoice,
	[]AIProviderAttempt,
	error,
) {
	if r == nil || r.credentials == nil || ctx == nil {
		return semantic.EvaluationResponseV2{}, "", nil, ErrAIProviderRuntimeUnavailable
	}

	if preferred != AIProviderAuto && !isLiveAIProvider(preferred) {
		return semantic.EvaluationResponseV2{}, "", nil, ErrUnsupportedAIProvider
	}

	if err := ctx.Err(); err != nil {
		return semantic.EvaluationResponseV2{}, "", nil, err
	}

	if _, err := request.Document(); err != nil {
		return semantic.EvaluationResponseV2{}, "", nil, err
	}

	storedOrder, err := r.credentials.FallbackOrder(ctx)
	if err != nil {
		return semantic.EvaluationResponseV2{}, "", nil, fmt.Errorf(
			"load AI provider fallback order: %w",
			err,
		)
	}

	providers, err := normalizeAIProviderOrder(storedOrder, preferred)
	if err != nil {
		return semantic.EvaluationResponseV2{}, "", nil, err
	}

	attempts := make([]AIProviderAttempt, 0, len(providers))
	var lastError error
	var lastProvider AIProviderChoice
	configuredCount := 0

	for _, provider := range providers {
		if err := ctx.Err(); err != nil {
			return semantic.EvaluationResponseV2{}, provider, attempts, err
		}

		hasCredential, err := r.credentials.Has(ctx, string(provider))
		if err != nil {
			return semantic.EvaluationResponseV2{}, provider, attempts, fmt.Errorf(
				"check %s provider credential: %w",
				provider,
				err,
			)
		}

		if !hasCredential {
			attempts = append(attempts, AIProviderAttempt{
				Provider:     provider,
				Outcome:      "not_configured",
				FallbackSafe: true,
			})
			continue
		}

		configuredCount++
		lastProvider = provider

		if r.providerFactory == nil {
			return semantic.EvaluationResponseV2{},
				"",
				attempts,
				ErrAIBudgetedEvaluationRequired
		}

		configuredCount++
		lastProvider = provider

		response, evaluationErr := r.evaluateV2WithProvider(
			ctx,
			request,
			provider,
		)
		if evaluationErr == nil {
			attempts = append(attempts, AIProviderAttempt{
				Provider: provider,
				Outcome:  "success",
			})
			return response, provider, attempts, nil
		}

		var providerError semantic.ProviderError
		if errors.As(evaluationErr, &providerError) {
			attempts = append(attempts, AIProviderAttempt{
				Provider:     provider,
				Outcome:      string(providerError.Kind),
				FallbackSafe: providerError.FallbackSafe,
			})

			if providerError.FallbackSafe {
				lastError = evaluationErr
				continue
			}

			return semantic.EvaluationResponseV2{}, provider, attempts, evaluationErr
		}

		attempts = append(attempts, AIProviderAttempt{
			Provider: provider,
			Outcome:  safeAIObjectiveEvaluationV2ProviderOutcome(evaluationErr),
		})

		return semantic.EvaluationResponseV2{}, provider, attempts, evaluationErr
	}

	if configuredCount == 0 {
		return semantic.EvaluationResponseV2{}, "", attempts, ErrNoConfiguredAIProviders
	}

	if lastError != nil {
		return semantic.EvaluationResponseV2{}, lastProvider, attempts, lastError
	}

	return semantic.EvaluationResponseV2{}, "", attempts, ErrNoConfiguredAIProviders
}

func (r *AIObjectiveEvaluationV2FallbackRouter) evaluateV2WithProvider(
	ctx context.Context,
	request semantic.EvaluationRequestV2,
	provider AIProviderChoice,
) (semantic.EvaluationResponseV2, error) {
	apiKey, err := r.credentials.Load(ctx, string(provider))
	if err != nil {
		return semantic.EvaluationResponseV2{}, fmt.Errorf(
			"load %s provider credential: %w",
			provider,
			err,
		)
	}

	jsonProvider, closeProvider, factoryErr := r.providerFactory(provider, apiKey)
	clear(apiKey)

	if factoryErr != nil {
		return semantic.EvaluationResponseV2{}, factoryErr
	}
	if jsonProvider == nil {
		if closeProvider != nil {
			_ = closeProvider()
		}
		return semantic.EvaluationResponseV2{}, ErrAIObjectiveEvaluationV2Unavailable
	}
	if closeProvider != nil {
		defer closeProvider()
	}

	attemptCtx, cancel := context.WithTimeout(ctx, aiProviderEvaluationTimeout)
	defer cancel()

	return jsonProvider.Evaluate(attemptCtx, request)
}

func safeAIObjectiveEvaluationV2ProviderOutcome(err error) string {
	switch {
	case errors.Is(err, semantic.ErrInvalidEvaluationV2),
		errors.Is(err, semantic.ErrInvalidEvaluationRequestV2),
		errors.Is(err, semantic.ErrInvalidResponse):
		return "invalid_response"

	case errors.Is(err, semantic.ErrEvaluationDigest):
		return "digest_mismatch"

	case errors.Is(err, semantic.ErrEvaluationEvidence):
		return "unsupported_evidence"

	default:
		return safeProviderOutcome(err)
	}
}

func safeAIObjectiveEvaluationV2Failure(err error) *AIReviewFailure {
	switch {
	case errors.Is(err, ErrNoConfiguredAIProviders):
		return &AIReviewFailure{
			Code:    "no_configured_providers",
			Message: "No configured AI provider is available for this evaluation.",
		}

	case errors.Is(err, semantic.ErrInvalidEvaluationV2),
		errors.Is(err, semantic.ErrInvalidEvaluationRequestV2),
		errors.Is(err, semantic.ErrInvalidResponse):
		return &AIReviewFailure{
			Code:    "invalid_response",
			Message: "The provider response did not satisfy the V2 evaluation contract.",
		}

	default:
		return safeAIReviewFailure(err)
	}
}
