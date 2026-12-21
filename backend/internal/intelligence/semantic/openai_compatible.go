package semantic

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var (
	ErrProviderRequestUsed   = errors.New("provider request already used")
	ErrInvalidProviderConfig = errors.New("invalid OpenAI-compatible provider configuration")
)

const maxProviderEnvelopeBytes = 2 * 1024 * 1024

// OpenAICompatibleConfig is intentionally limited to the currently approved
// Groq endpoint. Additional providers must be added through a fixed registry.
type OpenAICompatibleConfig struct {
	BaseURL                string
	APIKey                 string
	Model                  string
	MaxOutputTokens        int
	TokenLimitField        string
	ReasoningEffort        string
	ReasoningFormat        string
	StrictStructuredOutput bool
	Temperature            float64
	TemperatureSet         bool
	Client                 *http.Client
}

type OpenAICompatibleGenerator struct {
	endpoint               string
	apiKey                 []byte
	model                  string
	maxOutputTokens        int
	tokenLimitField        string
	reasoningEffort        string
	reasoningFormat        string
	strictStructuredOutput bool
	temperature            float64
	client                 *http.Client

	mu   sync.Mutex
	used bool
}

var _ JSONGenerator = (*OpenAICompatibleGenerator)(nil)

func NewOpenAICompatibleGenerator(
	cfg OpenAICompatibleConfig,
) (*OpenAICompatibleGenerator, error) {
	endpoint, err := normalizeChatCompletionsURL(cfg.BaseURL)
	if err != nil {
		return nil, err
	}

	key := strings.TrimSpace(cfg.APIKey)
	model := strings.TrimSpace(cfg.Model)

	if key == "" ||
		model == "" ||
		strings.ContainsAny(key, "\r\n") ||
		len(key) > 4096 ||
		len(model) > 200 ||
		strings.ContainsAny(model, "\r\n") {
		return nil, ErrInvalidProviderConfig
	}

	tokenField := cfg.TokenLimitField

	if tokenField == "" {
		tokenField = "max_tokens"
	}

	if tokenField != "max_tokens" &&
		tokenField != "max_completion_tokens" {
		return nil, ErrInvalidProviderConfig
	}

	if cfg.MaxOutputTokens == 0 {
		cfg.MaxOutputTokens = 2048
	}

	if cfg.MaxOutputTokens < 64 ||
		cfg.MaxOutputTokens > 8192 {
		return nil, ErrInvalidProviderConfig
	}

	if !cfg.TemperatureSet && cfg.Temperature == 0 {
		cfg.Temperature = 0.2
	}

	if cfg.Temperature < 0 ||
		cfg.Temperature > 2 {
		return nil, ErrInvalidProviderConfig
	}

	if cfg.ReasoningEffort != "" &&
		cfg.ReasoningEffort != "low" &&
		cfg.ReasoningEffort != "medium" &&
		cfg.ReasoningEffort != "high" {
		return nil, ErrInvalidProviderConfig
	}

	if cfg.ReasoningFormat != "" &&
		cfg.ReasoningFormat != "hidden" &&
		cfg.ReasoningFormat != "parsed" &&
		cfg.ReasoningFormat != "raw" {
		return nil, ErrInvalidProviderConfig
	}

	client := cfg.Client

	if client == nil {
		client = &http.Client{
			Timeout: 90 * time.Second,
		}
	}

	clientCopy := *client
	clientCopy.CheckRedirect = func(
		_ *http.Request,
		_ []*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	return &OpenAICompatibleGenerator{
		endpoint:               endpoint,
		apiKey:                 []byte(key),
		model:                  model,
		maxOutputTokens:        cfg.MaxOutputTokens,
		tokenLimitField:        tokenField,
		reasoningEffort:        cfg.ReasoningEffort,
		reasoningFormat:        cfg.ReasoningFormat,
		strictStructuredOutput: cfg.StrictStructuredOutput,
		temperature:            cfg.Temperature,
		client:                 &clientCopy,
	}, nil
}

func normalizeChatCompletionsURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))

	if err != nil ||
		u == nil ||
		u.Scheme != "https" ||
		!strings.EqualFold(u.Hostname(), "api.groq.com") ||
		(u.Port() != "" && u.Port() != "443") ||
		u.User != nil ||
		u.RawQuery != "" ||
		u.Fragment != "" ||
		u.Opaque != "" {
		return "", ErrInvalidProviderConfig
	}

	path := strings.TrimRight(u.Path, "/")

	if path == "/openai/v1" {
		path += "/chat/completions"
	}

	if path != "/openai/v1/chat/completions" {
		return "", ErrInvalidProviderConfig
	}

	u.Path = path
	u.RawPath = ""

	return u.String(), nil
}

func (g *OpenAICompatibleGenerator) Close() error {
	if g == nil {
		return nil
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	clear(g.apiKey)
	g.apiKey = nil
	g.used = true

	return nil
}

type openAIUserDataMessage struct {
	RequestDigest string          `json:"request_digest"`
	Request       json.RawMessage `json:"request"`
}

func (g *OpenAICompatibleGenerator) Generate(
	ctx context.Context,
	in JSONInvocation,
) ([]byte, error) {
	if g == nil || ctx == nil {
		return nil, ErrInvalidDriver
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(in.Instructions) == 0 ||
		len(in.Instructions) > 65536 ||
		len(in.RequestJSON) == 0 ||
		len(in.RequestJSON) > MaxRequestBytes ||
		!json.Valid([]byte(in.RequestJSON)) ||
		in.MaxOutputBytes < 1 ||
		in.MaxOutputBytes > MaxResponseBytes {
		return nil, ErrInvalidRequest
	}

	digest, err := hex.DecodeString(in.RequestDigest)

	if err != nil || len(digest) != sha256.Size {
		return nil, ErrInvalidRequest
	}

	actualDigest := sha256.Sum256([]byte(in.RequestJSON))

	if subtle.ConstantTimeCompare(digest, actualDigest[:]) != 1 {
		return nil, ErrInvalidRequest
	}

	schemaName, schemaJSON, err := evaluationResponseSchemaFor(
		in.ResponseSchema,
	)
	if err != nil {
		return nil, err
	}

	g.mu.Lock()

	if g.used || len(g.apiKey) == 0 {
		g.mu.Unlock()
		return nil, ErrProviderRequestUsed
	}

	// One generator represents one explicitly authorized attempt.
	g.used = true

	key := append([]byte(nil), g.apiKey...)
	clear(g.apiKey)
	g.apiKey = nil

	g.mu.Unlock()

	defer clear(key)

	userData, err := json.Marshal(openAIUserDataMessage{
		RequestDigest: in.RequestDigest,
		Request:       json.RawMessage(in.RequestJSON),
	})

	if err != nil {
		return nil, ErrInvalidRequest
	}

	defer clear(userData)

	responseFormat := map[string]any{
		"type": "json_object",
	}

	if g.strictStructuredOutput {
		responseFormat = map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   schemaName,
				"strict": true,
				"schema": json.RawMessage(schemaJSON),
			},
		}
	}

	payload := map[string]any{
		"model": g.model,
		"messages": []map[string]string{
			{"role": "system", "content": in.Instructions},
			{"role": "user", "content": string(userData)},
		},
		"temperature":     g.temperature,
		"response_format": responseFormat,
		"stream":          false,
	}

	payload[g.tokenLimitField] = g.maxOutputTokens

	if g.reasoningEffort != "" {
		payload["reasoning_effort"] = g.reasoningEffort
	}

	if g.reasoningFormat != "" {
		payload["reasoning_format"] = g.reasoningFormat
	}

	body, err := json.Marshal(payload)

	if err != nil {
		return nil, ErrInvalidRequest
	}

	defer clear(body)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		g.endpoint,
		bytes.NewReader(body),
	)

	if err != nil {
		return nil, ErrInvalidRequest
	}

	req.Header.Set("Authorization", "Bearer "+string(key))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)

	req.Header.Del("Authorization")

	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		return nil, ProviderError{
			Kind:      ProviderFailureTransport,
			Retryable: true,
		}
	}

	defer resp.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(
			resp.Body,
			maxProviderEnvelopeBytes+1,
		),
	)

	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		return nil, ProviderError{
			Kind:      ProviderFailureTransport,
			Retryable: true,
		}
	}

	defer clear(responseBody)

	if len(responseBody) > maxProviderEnvelopeBytes {
		return nil, ProviderError{
			Kind: ProviderFailureTruncated,
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, providerHTTPFailure(
			resp.StatusCode,
			responseBody,
		)
	}

	if err := checkProviderEnvelopeJSON(responseBody); err != nil {
		return nil, ErrInvalidResponse
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}

	if json.Unmarshal(responseBody, &result) != nil ||
		len(result.Choices) != 1 {
		return nil, ErrInvalidResponse
	}

	choice := result.Choices[0]

	if strings.TrimSpace(choice.Message.Refusal) != "" ||
		choice.FinishReason == "content_filter" {
		return nil, ProviderError{
			Kind: ProviderFailureRefused,
		}
	}

	if choice.FinishReason == "length" {
		return nil, ProviderError{
			Kind: ProviderFailureTruncated,
		}
	}

	if choice.FinishReason != "stop" {
		return nil, ErrInvalidResponse
	}

	output := []byte(strings.TrimSpace(choice.Message.Content))

	if len(output) == 0 {
		return nil, ErrInvalidResponse
	}

	if len(output) > in.MaxOutputBytes {
		return nil, ProviderError{
			Kind: ProviderFailureTruncated,
		}
	}

	return output, nil
}

func checkProviderEnvelopeJSON(raw []byte) error {
	if len(raw) == 0 ||
		len(raw) > maxProviderEnvelopeBytes ||
		!utf8.Valid(raw) {
		return ErrInvalidResponse
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	if err := scanValue(decoder, 0); err != nil {
		return ErrInvalidResponse
	}

	if _, err := decoder.Token(); err != io.EOF ||
		!validSurrogates(raw) {
		return ErrInvalidResponse
	}

	return nil
}

func providerHTTPFailure(status int, body []byte) error {
	var providerEnvelope struct {
		Error struct {
			Type string `json:"type"`
			Code string `json:"code"`
		} `json:"error"`
	}

	_ = json.Unmarshal(body, &providerEnvelope)

	code := strings.ToLower(
		providerEnvelope.Error.Type + " " +
			providerEnvelope.Error.Code,
	)

	if strings.Contains(code, "insufficient_quota") ||
		strings.Contains(code, "billing") ||
		strings.Contains(code, "credit") {
		return ProviderError{
			Kind:       ProviderFailureCreditsExhausted,
			StatusCode: status,
		}
	}

	switch {
	case status >= 300 && status < 400:
		return ProviderError{
			Kind:       ProviderFailureRedirect,
			StatusCode: status,
		}

	case status == http.StatusUnauthorized ||
		status == http.StatusForbidden:
		return ProviderError{
			Kind:       ProviderFailureAccessDenied,
			StatusCode: status,
		}

	case status == http.StatusPaymentRequired:
		return ProviderError{
			Kind:       ProviderFailureCreditsExhausted,
			StatusCode: status,
		}

	case status == http.StatusTooManyRequests:
		return ProviderError{
			Kind:       ProviderFailureRateLimited,
			StatusCode: status,
			Retryable:  true,
		}

	case status == http.StatusRequestTimeout ||
		status == http.StatusTooEarly ||
		status >= 500:
		return ProviderError{
			Kind:       ProviderFailureTransport,
			StatusCode: status,
			Retryable:  true,
		}

	default:
		return ProviderError{
			Kind:       ProviderFailureRejected,
			StatusCode: status,
		}
	}
}

func (e ProviderError) StatusText() string {
	if e.StatusCode == 0 {
		return e.Error()
	}

	return fmt.Sprintf(
		"%s (HTTP %d)",
		e.Error(),
		e.StatusCode,
	)
}
