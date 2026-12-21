package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

var (
	ErrAIProviderRuntimeUnavailable = errors.New(
		"AI provider runtime is unavailable",
	)

	ErrUnsupportedAIProvider = errors.New(
		"AI provider is not supported",
	)

	ErrAIProviderRuntimeAlreadyConfigured = errors.New(
		"AI provider runtime is already configured",
	)

	ErrAIProviderSecretOutputNotConfirmed = errors.New(
		"explicit confirmation is required before displaying an API credential",
	)
)

type AIProviderCredentialReader interface {
	Load(context.Context, string) ([]byte, error)
	Has(context.Context, string) (bool, error)
	FallbackOrder(context.Context) ([]string, error)
}

type AIProviderCredentialStore interface {
	AIProviderCredentialReader
	Save(context.Context, string, []byte) error
	Delete(context.Context, string) error
	SetFallbackOrder(context.Context, []string) error
	Close() error
}

func (a *Application) SetAIProviderRuntime(
	store AIProviderCredentialStore,
	preview *AIObjectivePreviewService,
	saved *SavedAIObjectivePreviewService,
) error {
	if a == nil {
		return errors.New("application is required")
	}

	if store == nil || preview == nil || saved == nil {
		return ErrAIProviderRuntimeUnavailable
	}

	if a.aiProviderCredentials != nil ||
		a.aiObjectivePreview != nil ||
		a.savedAIObjective != nil {
		return ErrAIProviderRuntimeAlreadyConfigured
	}

	a.aiProviderCredentials = store
	a.aiObjectivePreview = preview
	a.savedAIObjective = saved

	return nil
}

func (a *Application) SaveAIProviderCredential(
	ctx context.Context,
	provider string,
	apiKey []byte,
) error {
	if a == nil || ctx == nil {
		return ErrAIProviderRuntimeUnavailable
	}

	if !isLiveAIProvider(AIProviderChoice(provider)) {
		return ErrUnsupportedAIProvider
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if a.aiProviderCredentials == nil {
		return ErrAIProviderRuntimeUnavailable
	}

	return a.aiProviderCredentials.Save(ctx, provider, apiKey)
}

func (a *Application) HasAIProviderCredential(
	ctx context.Context,
	provider string,
) (bool, error) {
	if a == nil || ctx == nil {
		return false, ErrAIProviderRuntimeUnavailable
	}

	if !isLiveAIProvider(AIProviderChoice(provider)) {
		return false, ErrUnsupportedAIProvider
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	if a.aiProviderCredentials == nil {
		return false, ErrAIProviderRuntimeUnavailable
	}

	return a.aiProviderCredentials.Has(ctx, provider)
}

// RevealAIProviderCredential loads an existing credential for explicit
// local display. The caller must clear the returned byte slice after use.
// This method never sends the credential to the provider.
func (a *Application) RevealAIProviderCredential(
	ctx context.Context,
	provider string,
	confirmed bool,
) ([]byte, error) {
	if !confirmed {
		return nil, ErrAIProviderSecretOutputNotConfirmed
	}

	if a == nil || ctx == nil {
		return nil, ErrAIProviderRuntimeUnavailable
	}

	if !isLiveAIProvider(AIProviderChoice(provider)) {
		return nil, ErrUnsupportedAIProvider
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if a.aiProviderCredentials == nil {
		return nil, ErrAIProviderRuntimeUnavailable
	}

	secret, err := a.aiProviderCredentials.Load(
		ctx,
		provider,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"load saved %s provider credential: %w",
			provider,
			err,
		)
	}

	if len(secret) == 0 {
		clear(secret)
		return nil, errors.New(
			"saved provider credential is empty",
		)
	}

	return secret, nil
}

// VerifyAIProviderCredential retrieves the existing encrypted credential
// internally and checks authentication through the provider's model-list API.
// It never submits an inference request and never exposes the credential.
func (a *Application) VerifyAIProviderCredential(
	ctx context.Context,
	provider string,
) (semantic.ProviderCredentialVerification, error) {
	if a == nil || ctx == nil {
		return semantic.ProviderCredentialVerification{},
			ErrAIProviderRuntimeUnavailable
	}

	if !isLiveAIProvider(AIProviderChoice(provider)) {
		return semantic.ProviderCredentialVerification{},
			ErrUnsupportedAIProvider
	}

	if err := ctx.Err(); err != nil {
		return semantic.ProviderCredentialVerification{}, err
	}

	if a.aiProviderCredentials == nil {
		return semantic.ProviderCredentialVerification{},
			ErrAIProviderRuntimeUnavailable
	}

	apiKey, err := a.aiProviderCredentials.Load(
		ctx,
		provider,
	)
	if err != nil {
		return semantic.ProviderCredentialVerification{},
			fmt.Errorf(
				"load saved %s provider credential: %w",
				provider,
				err,
			)
	}
	defer clear(apiKey)

	return semantic.VerifyRegisteredProviderCredential(
		ctx,
		semantic.ProviderID(provider),
		apiKey,
	)
}

func (a *Application) DeleteAIProviderCredential(
	ctx context.Context,
	provider string,
) error {
	if a == nil || ctx == nil {
		return ErrAIProviderRuntimeUnavailable
	}

	if !isLiveAIProvider(AIProviderChoice(provider)) {
		return ErrUnsupportedAIProvider
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if a.aiProviderCredentials == nil {
		return ErrAIProviderRuntimeUnavailable
	}

	return a.aiProviderCredentials.Delete(ctx, provider)
}

func (a *Application) SetAIProviderFallbackOrder(
	ctx context.Context,
	order []AIProviderChoice,
) error {
	if a == nil || ctx == nil || a.aiProviderCredentials == nil {
		return ErrAIProviderRuntimeUnavailable
	}

	if len(order) > len(DefaultAIProviderFallbackOrder) {
		return ErrUnsupportedAIProvider
	}

	values := make([]string, 0, len(order))
	seen := make(map[AIProviderChoice]struct{}, len(order))

	for _, provider := range order {
		if !isLiveAIProvider(provider) {
			return ErrUnsupportedAIProvider
		}

		if _, exists := seen[provider]; exists {
			return ErrUnsupportedAIProvider
		}

		seen[provider] = struct{}{}
		values = append(values, string(provider))
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return a.aiProviderCredentials.SetFallbackOrder(ctx, values)
}

func (a *Application) AIProviderFallbackOrder(
	ctx context.Context,
) ([]AIProviderChoice, error) {
	if a == nil || ctx == nil || a.aiProviderCredentials == nil {
		return nil, ErrAIProviderRuntimeUnavailable
	}

	values, err := a.aiProviderCredentials.FallbackOrder(ctx)
	if err != nil {
		return nil, err
	}

	if len(values) == 0 {
		return append(
			[]AIProviderChoice(nil),
			DefaultAIProviderFallbackOrder...,
		), nil
	}

	result := make([]AIProviderChoice, 0, len(values))

	for _, value := range values {
		provider := AIProviderChoice(value)

		if !isLiveAIProvider(provider) {
			return nil, fmt.Errorf(
				"%w: invalid saved provider order",
				ErrUnsupportedAIProvider,
			)
		}

		result = append(result, provider)
	}

	return result, nil
}

func (a *Application) AIObjectivePreview() *AIObjectivePreviewService {
	if a == nil {
		return nil
	}

	return a.aiObjectivePreview
}

func (a *Application) SavedAIObjectivePreview() *SavedAIObjectivePreviewService {
	if a == nil {
		return nil
	}

	return a.savedAIObjective
}
