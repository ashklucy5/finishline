package semantic

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

type ProviderID string

const (
	ProviderGroq        ProviderID = "groq"
	ProviderOpenRouter  ProviderID = "openrouter"
	ProviderDeepSeek    ProviderID = "deepseek"
	ProviderHuggingFace ProviderID = "huggingface"
)

type ProviderProfile struct {
	ID                       ProviderID
	Label                    string
	ChatCompletionsURL       string
	DefaultModel             string
	TokenLimitField          string
	MaxOutputTokens          int
	SupportsStrictJSONSchema bool
}

var providerProfiles = map[ProviderID]ProviderProfile{
	ProviderGroq: {
		ID:                       ProviderGroq,
		Label:                    "Groq",
		ChatCompletionsURL:       "https://api.groq.com/openai/v1/chat/completions",
		DefaultModel:             "openai/gpt-oss-120b",
		TokenLimitField:          "max_tokens",
		MaxOutputTokens:          2048,
		SupportsStrictJSONSchema: true,
	},
	ProviderOpenRouter: {
		ID:                 ProviderOpenRouter,
		Label:              "OpenRouter",
		ChatCompletionsURL: "https://openrouter.ai/api/v1/chat/completions",
		DefaultModel:       "openai/gpt-oss-120b",
		TokenLimitField:    "max_tokens",
		MaxOutputTokens:    2048,
	},
	ProviderDeepSeek: {
		ID:                 ProviderDeepSeek,
		Label:              "DeepSeek",
		ChatCompletionsURL: "https://api.deepseek.com/chat/completions",
		DefaultModel:       "deepseek-flash",
		TokenLimitField:    "max_tokens",
		MaxOutputTokens:    2048,
	},
	ProviderHuggingFace: {
		ID:                 ProviderHuggingFace,
		Label:              "Hugging Face",
		ChatCompletionsURL: "https://router.huggingface.co/v1/chat/completions",
		DefaultModel:       "deepseek-ai/DeepSeek-V4.1-Flash:fastest",
		TokenLimitField:    "max_tokens",
		MaxOutputTokens:    2048,
	},
}

func LookupProviderProfile(id ProviderID) (ProviderProfile, bool) {
	profile, ok := providerProfiles[id]
	return profile, ok
}

func SupportedProviderProfiles() []ProviderProfile {
	return []ProviderProfile{
		providerProfiles[ProviderGroq],
		providerProfiles[ProviderOpenRouter],
		providerProfiles[ProviderDeepSeek],
		providerProfiles[ProviderHuggingFace],
	}
}

type RegisteredOpenAICompatibleGenerator struct {
	inner     *OpenAICompatibleGenerator
	transport *providerAttemptTransport
}

var _ JSONGenerator = (*RegisteredOpenAICompatibleGenerator)(nil)

func NewRegisteredOpenAICompatibleGenerator(
	providerID ProviderID,
	model string,
	apiKey []byte,
) (*RegisteredOpenAICompatibleGenerator, error) {
	profile, ok := LookupProviderProfile(providerID)
	if !ok {
		return nil, ErrInvalidProviderConfig
	}

	model = strings.TrimSpace(model)
	if model == "" {
		model = profile.DefaultModel
	}

	if model == "" ||
		len(model) > 200 ||
		!utf8.ValidString(model) ||
		strings.ContainsAny(model, "\r\n\x00") {
		return nil, ErrInvalidProviderConfig
	}

	key := bytes.TrimSpace(apiKey)
	if len(key) == 0 ||
		len(key) > 4096 ||
		!utf8.Valid(key) {
		return nil, ErrInvalidProviderConfig
	}

	for _, value := range key {
		if value < 0x20 || value == 0x7f {
			return nil, ErrInvalidProviderConfig
		}
	}

	endpoint, err := validateRegisteredEndpoint(profile)
	if err != nil {
		return nil, err
	}

	transport := &providerAttemptTransport{
		base: http.DefaultTransport,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   95 * time.Second,
	}

	// Reuse the existing generator's strict request validation,
	// single-use behavior and redirect protections.
	inner, err := NewOpenAICompatibleGenerator(
		OpenAICompatibleConfig{
			BaseURL:                "https://api.groq.com/openai/v1",
			APIKey:                 "finishline-temporary-key-placeholder",
			Model:                  model,
			MaxOutputTokens:        profile.MaxOutputTokens,
			TokenLimitField:        profile.TokenLimitField,
			Temperature:            0.2,
			TemperatureSet:         true,
			StrictStructuredOutput: profile.SupportsStrictJSONSchema && model == profile.DefaultModel,
			Client:                 client,
		},
	)
	if err != nil {
		return nil, err
	}

	clear(inner.apiKey)

	inner.apiKey = append([]byte(nil), key...)
	inner.endpoint = endpoint

	return &RegisteredOpenAICompatibleGenerator{
		inner:     inner,
		transport: transport,
	}, nil
}

func validateRegisteredEndpoint(profile ProviderProfile) (string, error) {
	u, err := url.Parse(profile.ChatCompletionsURL)
	if err != nil || u == nil {
		return "", ErrInvalidProviderConfig
	}

	var expectedHost string
	var expectedPath string

	switch profile.ID {
	case ProviderGroq:
		expectedHost = "api.groq.com"
		expectedPath = "/openai/v1/chat/completions"

	case ProviderOpenRouter:
		expectedHost = "openrouter.ai"
		expectedPath = "/api/v1/chat/completions"

	case ProviderDeepSeek:
		expectedHost = "api.deepseek.com"
		expectedPath = "/chat/completions"

	case ProviderHuggingFace:
		expectedHost = "router.huggingface.co"
		expectedPath = "/v1/chat/completions"

	default:
		return "", ErrInvalidProviderConfig
	}

	if u.Scheme != "https" ||
		!strings.EqualFold(u.Hostname(), expectedHost) ||
		(u.Port() != "" && u.Port() != "443") ||
		u.User != nil ||
		u.RawQuery != "" ||
		u.Fragment != "" ||
		u.Opaque != "" ||
		u.Path != expectedPath {
		return "", ErrInvalidProviderConfig
	}

	return u.String(), nil
}

func (g *RegisteredOpenAICompatibleGenerator) Generate(
	ctx context.Context,
	invocation JSONInvocation,
) ([]byte, error) {
	if g == nil || g.inner == nil || g.transport == nil {
		return nil, ErrInvalidDriver
	}

	g.transport.preSendFailure.Store(false)

	output, err := g.inner.Generate(ctx, invocation)
	if err == nil {
		return output, nil
	}

	var providerErr ProviderError
	if !errors.As(err, &providerErr) {
		return nil, err
	}

	if g.transport.preSendFailure.Load() &&
		providerErr.Kind == ProviderFailureTransport {
		providerErr.FallbackSafe = true
	}

	switch providerErr.Kind {
	case ProviderFailureAccessDenied,
		ProviderFailureCreditsExhausted,
		ProviderFailureRateLimited:
		providerErr.FallbackSafe = true

	case ProviderFailureRejected:
		if providerErr.StatusCode == http.StatusBadRequest ||
			providerErr.StatusCode == http.StatusNotFound ||
			providerErr.StatusCode == http.StatusUnprocessableEntity {
			providerErr.FallbackSafe = true
		}
	}

	return nil, providerErr
}

func (g *RegisteredOpenAICompatibleGenerator) Close() error {
	if g == nil || g.inner == nil {
		return nil
	}

	return g.inner.Close()
}

type providerAttemptTransport struct {
	base           http.RoundTripper
	preSendFailure atomic.Bool
}

func (t *providerAttemptTransport) RoundTrip(
	request *http.Request,
) (*http.Response, error) {
	if t == nil || t.base == nil || request == nil {
		return nil, ErrInvalidProviderConfig
	}

	var requestWritten atomic.Bool

	trace := &httptrace.ClientTrace{
		WroteRequest: func(_ httptrace.WroteRequestInfo) {
			requestWritten.Store(true)
		},
	}

	request = request.WithContext(
		httptrace.WithClientTrace(request.Context(), trace),
	)

	response, err := t.base.RoundTrip(request)

	if err != nil && !requestWritten.Load() {
		t.preSendFailure.Store(true)
	}

	return response, err
}
