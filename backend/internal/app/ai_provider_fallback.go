package app

import (
	"context"
	"errors"

	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

var ErrNoConfiguredAIProviders = errors.New(
	"no configured AI providers are available",
)
var ErrAIBudgetedEvaluationRequired = errors.New(
	"live AI evaluation requires a revisioned objective draft and a current free allocation",
)

const aiProviderEvaluationTimeout = 90 * time.Second

type AIProviderFallbackEvaluator struct {
	credentials AIProviderCredentialReader
}

var (
	_ AIObjectiveEvaluator         = (*AIProviderFallbackEvaluator)(nil)
	_ AIObjectiveFallbackEvaluator = (*AIProviderFallbackEvaluator)(nil)
)

func NewAIProviderFallbackEvaluator(
	credentials AIProviderCredentialReader,
) (*AIProviderFallbackEvaluator, error) {
	if credentials == nil {
		return nil, ErrAIProviderRuntimeUnavailable
	}

	return &AIProviderFallbackEvaluator{
		credentials: credentials,
	}, nil
}

func (r *AIProviderFallbackEvaluator) EvaluateRoot(
	ctx context.Context,
	state objective.JournalState,
	at time.Time,
) (semantic.EvaluationPreview, error) {
	preview, _, _, err := r.EvaluateRootWithFallback(
		ctx,
		state,
		at,
		AIProviderAuto,
	)

	return preview, err
}

func (r *AIProviderFallbackEvaluator) EvaluateRootWithFallback(
	ctx context.Context,
	_ objective.JournalState,
	at time.Time,
	preferred AIProviderChoice,
) (
	semantic.EvaluationPreview,
	AIProviderChoice,
	[]AIProviderAttempt,
	error,
) {
	if r == nil ||
		r.credentials == nil ||
		ctx == nil ||
		at.IsZero() {
		return semantic.EvaluationPreview{},
			"",
			nil,
			ErrAIProviderRuntimeUnavailable
	}

	if preferred != AIProviderAuto &&
		!isLiveAIProvider(preferred) {
		return semantic.EvaluationPreview{},
			"",
			nil,
			ErrUnsupportedAIProvider
	}

	if err := ctx.Err(); err != nil {
		return semantic.EvaluationPreview{},
			"",
			nil,
			err
	}

	return semantic.EvaluationPreview{},
		"",
		nil,
		ErrAIBudgetedEvaluationRequired
}

func normalizeAIProviderOrder(
	stored []string,
	preferred AIProviderChoice,
) ([]AIProviderChoice, error) {
	if len(stored) > len(DefaultAIProviderFallbackOrder) {
		return nil, ErrUnsupportedAIProvider
	}

	order := make([]AIProviderChoice, 0, len(DefaultAIProviderFallbackOrder))
	seen := make(map[AIProviderChoice]struct{}, len(DefaultAIProviderFallbackOrder))

	if len(stored) == 0 {
		order = append(order, DefaultAIProviderFallbackOrder...)
	} else {
		for _, value := range stored {
			provider := AIProviderChoice(value)

			if !isLiveAIProvider(provider) {
				return nil, ErrUnsupportedAIProvider
			}

			if _, exists := seen[provider]; exists {
				return nil, ErrUnsupportedAIProvider
			}

			seen[provider] = struct{}{}
			order = append(order, provider)
		}
	}

	if preferred == AIProviderAuto {
		return order, nil
	}

	preferredIndex := -1

	for index, provider := range order {
		if provider == preferred {
			preferredIndex = index
			break
		}
	}

	if preferredIndex < 0 {
		return append([]AIProviderChoice{preferred}, order...), nil
	}

	rotated := make([]AIProviderChoice, 0, len(order))
	rotated = append(rotated, order[preferredIndex:]...)
	rotated = append(rotated, order[:preferredIndex]...)

	return rotated, nil
}

func safeProviderOutcome(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "cancelled"

	case errors.Is(err, context.DeadlineExceeded):
		return "timeout_or_uncertain"

	case errors.Is(err, semantic.ErrInvalidResponse),
		errors.Is(err, semantic.ErrInvalidEvaluation):
		return "invalid_response"

	case errors.Is(err, semantic.ErrProviderRefused):
		return "refused"

	default:
		return "evaluation_failed"
	}
}
