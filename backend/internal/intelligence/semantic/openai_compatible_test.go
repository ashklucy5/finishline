package semantic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type providerRoundTripFunc func(*http.Request) (*http.Response, error)

func (f providerRoundTripFunc) RoundTrip(
	r *http.Request,
) (*http.Response, error) {
	return f(r)
}

func newTestGroqGenerator(
	t *testing.T,
	transport http.RoundTripper,
) *OpenAICompatibleGenerator {
	t.Helper()

	generator, err := NewOpenAICompatibleGenerator(
		OpenAICompatibleConfig{
			BaseURL:         "https://api.groq.com/openai/v1",
			APIKey:          "synthetic-test-key-never-valid",
			Model:           "openai/gpt-oss-120b",
			MaxOutputTokens: 2048,
			TokenLimitField: "max_tokens",
			Temperature:     0,
			TemperatureSet:  true,
			Client: &http.Client{
				Transport: transport,
				Timeout:   2 * time.Second,
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = generator.Close()
	})

	return generator
}

func providerHTTPResponse(
	request *http.Request,
	status int,
	body string,
	header http.Header,
) *http.Response {
	if header == nil {
		header = make(http.Header)
	}

	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}
}

func TestOpenAICompatibleGeneratorSeparatesInstructionsAndData(t *testing.T) {
	calls := 0

	requestJSON := `{"version":1,"what":"Prepare a one-page poster","evidence_refs":["objective.what"]}`

	digest := sha256.Sum256([]byte(requestJSON))
	digestText := hex.EncodeToString(digest[:])

	transport := providerRoundTripFunc(
		func(request *http.Request) (*http.Response, error) {
			calls++

			if request.Method != http.MethodPost {
				t.Fatalf("method = %s, want POST", request.Method)
			}

			if request.URL.Host != "api.groq.com" ||
				request.URL.Path != "/openai/v1/chat/completions" {
				t.Fatalf("unexpected endpoint: %s", request.URL)
			}

			if got := request.Header.Get("Authorization"); got !=
				"Bearer synthetic-test-key-never-valid" {
				t.Fatalf("unexpected authorization header: %q", got)
			}

			var payload struct {
				Model       string  `json:"model"`
				Temperature float64 `json:"temperature"`
				MaxTokens   int     `json:"max_tokens"`
				Stream      bool    `json:"stream"`
				Messages    []struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"messages"`
			}

			if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}

			if payload.Model != "openai/gpt-oss-120b" ||
				payload.Temperature != 0 ||
				payload.MaxTokens != 2048 ||
				payload.Stream {
				t.Fatalf("unexpected request settings: %+v", payload)
			}

			if len(payload.Messages) != 2 {
				t.Fatalf(
					"message count = %d, want system and user",
					len(payload.Messages),
				)
			}

			if payload.Messages[0].Role != "system" ||
				payload.Messages[0].Content != "trusted evaluator instructions" {
				t.Fatalf(
					"system message not preserved: %+v",
					payload.Messages[0],
				)
			}

			if payload.Messages[1].Role != "user" {
				t.Fatalf(
					"second message role = %q, want user",
					payload.Messages[1].Role,
				)
			}

			var data struct {
				RequestDigest string          `json:"request_digest"`
				Request       json.RawMessage `json:"request"`
			}

			if err := json.Unmarshal(
				[]byte(payload.Messages[1].Content),
				&data,
			); err != nil {
				t.Fatalf("user data message is not JSON: %v", err)
			}

			if data.RequestDigest != digestText ||
				string(data.Request) != requestJSON {
				t.Fatalf("request data mismatch: %+v", data)
			}

			if strings.Contains(
				payload.Messages[1].Content,
				"trusted evaluator instructions",
			) {
				t.Fatal("trusted instructions were concatenated into untrusted user data")
			}

			return providerHTTPResponse(
				request,
				http.StatusOK,
				`{"choices":[{"message":{"content":"{\"ok\":true}"},"finish_reason":"stop"}]}`,
				nil,
			), nil
		},
	)

	generator := newTestGroqGenerator(t, transport)

	output, err := generator.Generate(
		context.Background(),
		JSONInvocation{
			Instructions:   "trusted evaluator instructions",
			RequestJSON:    requestJSON,
			RequestDigest:  digestText,
			MaxOutputBytes: 1024,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if string(output) != `{"ok":true}` {
		t.Fatalf("output = %s", output)
	}

	if calls != 1 {
		t.Fatalf("transport calls = %d, want 1", calls)
	}

	_, err = generator.Generate(
		context.Background(),
		JSONInvocation{
			Instructions:   "trusted evaluator instructions",
			RequestJSON:    requestJSON,
			RequestDigest:  digestText,
			MaxOutputBytes: 1024,
		},
	)

	if !errors.Is(err, ErrProviderRequestUsed) {
		t.Fatalf(
			"second call error = %v, want single-use rejection",
			err,
		)
	}
}

func TestOpenAICompatibleGeneratorBlocksRedirectsAndClassifiesHTTP(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		want      error
		wantKind  ProviderFailureKind
		wantRetry bool
		body      string
	}{
		{
			name:     "redirect",
			status:   http.StatusFound,
			want:     ErrProviderRedirect,
			wantKind: ProviderFailureRedirect,
		},
		{
			name:     "access denied",
			status:   http.StatusUnauthorized,
			want:     ErrProviderAccessDenied,
			wantKind: ProviderFailureAccessDenied,
		},
		{
			name:     "credits exhausted",
			status:   http.StatusPaymentRequired,
			want:     ErrProviderCreditsExhausted,
			wantKind: ProviderFailureCreditsExhausted,
		},
		{
			name:      "rate limited",
			status:    http.StatusTooManyRequests,
			want:      ErrProviderRateLimited,
			wantKind:  ProviderFailureRateLimited,
			wantRetry: true,
		},
		{
			name:     "quota exhausted on rate status",
			status:   http.StatusTooManyRequests,
			want:     ErrProviderCreditsExhausted,
			wantKind: ProviderFailureCreditsExhausted,
			body:     `{"error":{"type":"insufficient_quota","code":"insufficient_quota","message":"private provider text"}}`,
		},
		{
			name:      "server unavailable",
			status:    http.StatusBadGateway,
			want:      ErrProviderFailure,
			wantKind:  ProviderFailureTransport,
			wantRetry: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0

			transport := providerRoundTripFunc(
				func(request *http.Request) (*http.Response, error) {
					calls++

					header := make(http.Header)

					if test.status >= 300 && test.status < 400 {
						header.Set(
							"Location",
							"https://attacker.example/collect",
						)
					}

					body := test.body

					if body == "" {
						body = `{"error":"private provider body"}`
					}

					return providerHTTPResponse(
						request,
						test.status,
						body,
						header,
					), nil
				},
			)

			generator := newTestGroqGenerator(t, transport)

			requestJSON := `{"what":"test"}`
			digest := sha256.Sum256([]byte(requestJSON))

			_, err := generator.Generate(
				context.Background(),
				JSONInvocation{
					Instructions:   "system policy",
					RequestJSON:    requestJSON,
					RequestDigest:  hex.EncodeToString(digest[:]),
					MaxOutputBytes: 1024,
				},
			)

			if !errors.Is(err, test.want) {
				t.Fatalf(
					"error = %v, want errors.Is(_, %v)",
					err,
					test.want,
				)
			}

			var providerErr ProviderError

			if !errors.As(err, &providerErr) {
				t.Fatalf(
					"error type = %T, want ProviderError",
					err,
				)
			}

			if providerErr.Kind != test.wantKind ||
				providerErr.Retryable != test.wantRetry {
				t.Fatalf("provider error = %+v", providerErr)
			}

			if calls != 1 {
				t.Fatalf(
					"transport calls = %d, want exactly 1 (no redirect follow-up)",
					calls,
				)
			}

			if strings.Contains(err.Error(), "private provider body") ||
				strings.Contains(err.Error(), "private provider text") {
				t.Fatal("provider response body leaked into error")
			}
		})
	}
}

func TestOpenAICompatibleGeneratorRejectsUnregisteredEndpoints(t *testing.T) {
	for _, endpoint := range []string{
		"http://api.groq.com/openai/v1",
		"https://attacker.example/openai/v1",
		"https://api.groq.com/other/path",
		"https://user:pass@api.groq.com/openai/v1",
		"https://api.groq.com/openai/v1?redirect=1",
	} {
		t.Run(endpoint, func(t *testing.T) {
			_, err := NewOpenAICompatibleGenerator(
				OpenAICompatibleConfig{
					BaseURL: endpoint,
					APIKey:  "synthetic-key",
					Model:   "openai/gpt-oss-120b",
				},
			)

			if !errors.Is(err, ErrInvalidProviderConfig) {
				t.Fatalf("endpoint accepted or wrong error: %v", err)
			}
		})
	}
}

func TestOpenAICompatibleGeneratorClassifiesRefusalAndTruncation(t *testing.T) {
	tests := []struct {
		name string
		body string
		max  int
		want error
	}{
		{
			name: "refusal",
			body: `{"choices":[{"message":{"content":"","refusal":"private refusal text"},"finish_reason":"stop"}]}`,
			max:  1024,
			want: ErrProviderRefused,
		},
		{
			name: "generation length limit",
			body: `{"choices":[{"message":{"content":"{}"},"finish_reason":"length"}]}`,
			max:  1024,
			want: ErrProviderTruncated,
		},
		{
			name: "decoded content exceeds contract",
			body: `{"choices":[{"message":{"content":"{\"ok\":true}"},"finish_reason":"stop"}]}`,
			max:  2,
			want: ErrProviderTruncated,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transport := providerRoundTripFunc(
				func(request *http.Request) (*http.Response, error) {
					return providerHTTPResponse(
						request,
						http.StatusOK,
						test.body,
						nil,
					), nil
				},
			)

			generator := newTestGroqGenerator(t, transport)

			requestJSON := `{"what":"test"}`
			digest := sha256.Sum256([]byte(requestJSON))

			_, err := generator.Generate(
				context.Background(),
				JSONInvocation{
					Instructions:   "system policy",
					RequestJSON:    requestJSON,
					RequestDigest:  hex.EncodeToString(digest[:]),
					MaxOutputBytes: test.max,
				},
			)

			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}

			if strings.Contains(err.Error(), "private refusal text") {
				t.Fatal("provider refusal text leaked into the error")
			}
		})
	}
}

func TestOpenAICompatibleGeneratorRejectsDuplicateEnvelopeKeys(t *testing.T) {
	transport := providerRoundTripFunc(
		func(request *http.Request) (*http.Response, error) {
			body := `{"choices":[],"choices":[{"message":{"content":"{}"},"finish_reason":"stop"}]}`

			return providerHTTPResponse(
				request,
				http.StatusOK,
				body,
				nil,
			), nil
		},
	)

	generator := newTestGroqGenerator(t, transport)

	requestJSON := `{"what":"test"}`
	digest := sha256.Sum256([]byte(requestJSON))

	_, err := generator.Generate(
		context.Background(),
		JSONInvocation{
			Instructions:   "system policy",
			RequestJSON:    requestJSON,
			RequestDigest:  hex.EncodeToString(digest[:]),
			MaxOutputBytes: 1024,
		},
	)

	if !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf(
			"duplicate envelope key error = %v, want ErrInvalidResponse",
			err,
		)
	}
}
