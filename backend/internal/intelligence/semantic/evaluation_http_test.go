package semantic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

type evaluationRoundTripper func(
	*http.Request,
) (*http.Response, error)

func (f evaluationRoundTripper) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return f(req)
}

func TestEvaluationHTTPBoundary(t *testing.T) {
	tests := []struct {
		name      string
		mode      string
		status    int
		wantError error
		wantScore int
		wantKnown bool
		wantAsk   bool
	}{
		{
			name:      "complete objective",
			mode:      "clear",
			status:    http.StatusOK,
			wantScore: 10000,
			wantKnown: true,
		},
		{
			name:      "clarification required",
			mode:      "partial",
			status:    http.StatusOK,
			wantScore: 8500,
			wantKnown: true,
			wantAsk:   true,
		},
		{
			name:      "unknown clarity",
			mode:      "unknown",
			status:    http.StatusOK,
			wantKnown: false,
		},
		{
			name:      "invented evidence",
			mode:      "invalid_evidence",
			status:    http.StatusOK,
			wantError: ErrEvaluationEvidence,
		},
		{
			name:      "wrong digest",
			mode:      "wrong_digest",
			status:    http.StatusOK,
			wantError: ErrEvaluationDigest,
		},
		{
			name:      "provider truncation",
			mode:      "truncated",
			status:    http.StatusOK,
			wantError: ErrProviderTruncated,
		},
		{
			name:      "rate limited",
			mode:      "rate_limit",
			status:    http.StatusTooManyRequests,
			wantError: ErrProviderFailure,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := rootFixture(
				t,
				"Produce a one-page exhibition poster PDF",
				"The organizer will print it",
				"Use approved artwork, export and inspect the PDF",
			)

			stamp, err := state.Stamp()
			if err != nil {
				t.Fatal(err)
			}

			before := state.Sequence()
			calls := 0

			transport := evaluationRoundTripper(
				func(req *http.Request) (
					*http.Response,
					error,
				) {
					calls++

					if req.URL.Hostname() != "api.groq.com" ||
						req.URL.Path != "/openai/v1/chat/completions" {
						t.Fatal("unexpected provider endpoint")
					}

					if req.Header.Get("Authorization") !=
						"Bearer artificial-test-key" {
						t.Fatal("incorrect authorization header")
					}

					raw, err := io.ReadAll(req.Body)
					if err != nil {
						t.Fatal(err)
					}

					if strings.Contains(
						string(raw),
						stamp.Source.TaskID.String(),
					) {
						t.Fatal("local task identity leaked")
					}

					if strings.Contains(
						string(raw),
						"artificial-test-key",
					) {
						t.Fatal("API key leaked into payload")
					}

					var payload struct {
						Messages []struct {
							Role    string `json:"role"`
							Content string `json:"content"`
						} `json:"messages"`
					}

					if err := json.Unmarshal(
						raw,
						&payload,
					); err != nil {
						t.Fatal(err)
					}

					if len(payload.Messages) != 2 ||
						payload.Messages[0].Role != "system" ||
						payload.Messages[1].Role != "user" {
						t.Fatal("instruction/data separation failed")
					}

					content := payload.Messages[1].Content

					var userData struct {
						RequestDigest string          `json:"request_digest"`
						Request       json.RawMessage `json:"request"`
					}

					if err := json.Unmarshal(
						[]byte(content),
						&userData,
					); err != nil {
						t.Fatalf("user data envelope is invalid: %v", err)
					}

					if len(userData.RequestDigest) != 64 ||
						len(userData.Request) == 0 {
						t.Fatal("missing request digest or request JSON")
					}

					digest := userData.RequestDigest

					var requestFields map[string]json.RawMessage

					if err := json.Unmarshal(
						userData.Request,
						&requestFields,
					); err != nil {
						t.Fatal(err)
					}

					allowed := map[string]bool{
						"version":         true,
						"what":            true,
						"why":             true,
						"how":             true,
						"rubric":          true,
						"prior_responses": true,
						"evidence_refs":   true,
					}

					if len(requestFields) != len(allowed) {
						t.Fatal("unexpected request shape")
					}

					for name := range requestFields {
						if !allowed[name] {
							t.Fatalf(
								"unexpected request field: %s",
								name,
							)
						}
					}

					var refs []string

					if err := json.Unmarshal(
						requestFields["evidence_refs"],
						&refs,
					); err != nil {
						t.Fatal(err)
					}

					if len(refs) != 3 {
						t.Fatal("incorrect evidence reference list")
					}

					if tc.status != http.StatusOK {
						return &http.Response{
							StatusCode: tc.status,
							Header:     make(http.Header),
							Body: io.NopCloser(
								strings.NewReader(
									`{"error":"rate limited"}`,
								),
							),
						}, nil
					}

					wireFindings := make(
						[]evaluationWireFinding,
						0,
						6,
					)

					for _, rule := range objective.Rubric() {
						f := evaluationWireFinding{
							Criterion:   rule.Criterion,
							Coverage:    objective.Resolved,
							Reason:      "Supported by objective text",
							EvidenceRef: objective.HowFactKey,
						}

						if rule.Criterion == objective.Method {
							switch tc.mode {
							case "partial":
								f.Coverage = objective.Partial
								f.CriticalGap = true

							case "unknown":
								f.Coverage = objective.Unassessed
								f.EvidenceRef = ""

							case "invalid_evidence":
								f.EvidenceRef = "invented.reference"
							}
						}

						wireFindings = append(wireFindings, f)
					}

					questions := []evaluationWireQuestion{}

					if tc.mode == "partial" {
						questions = append(
							questions,
							evaluationWireQuestion{
								Key:       "print_size",
								Criterion: objective.Method,
								Prompt:    "Which print size is required?",
								Reason:    "The size affects the final layout.",
								Suggestions: []string{
									"A3",
									"A4",
								},
							},
						)
					}

					if tc.mode == "wrong_digest" {
						digest = strings.Repeat("0", 64)
					}

					plan := EvaluationPlan{
						Outcome:  "Print-ready PDF",
						Evidence: "One page without clipping",
						Actions: []PlanAction{
							{
								Title:   "Collect approved materials",
								After:   []int{},
								Minutes: 10,
							},
							{
								Title:   "Prepare the layout",
								After:   []int{1},
								Minutes: 35,
							},
							{
								Title:   "Export PDF",
								After:   []int{2},
								Minutes: 5,
							},
							{
								Title:   "Inspect exported PDF",
								After:   []int{3},
								Minutes: 5,
							},
						},
					}

					inner, err := json.Marshal(
						map[string]any{
							"version":        1,
							"request_digest": digest,
							"findings":       wireFindings,
							"questions":      questions,
							"plan":           plan,
						},
					)

					if err != nil {
						t.Fatal(err)
					}

					finishReason := "stop"

					if tc.mode == "truncated" {
						finishReason = "length"
					}

					envelope, err := json.Marshal(
						map[string]any{
							"choices": []any{
								map[string]any{
									"message": map[string]string{
										"content": string(inner),
									},
									"finish_reason": finishReason,
								},
							},
						},
					)

					if err != nil {
						t.Fatal(err)
					}

					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body: io.NopCloser(
							strings.NewReader(string(envelope)),
						),
					}, nil
				},
			)

			generator, err := NewOpenAICompatibleGenerator(
				OpenAICompatibleConfig{
					BaseURL: "https://api.groq.com/openai/v1",
					APIKey:  "artificial-test-key",
					Model:   "openai/gpt-oss-120b",
					Client: &http.Client{
						Transport: transport,
					},
				},
			)

			if err != nil {
				t.Fatal(err)
			}

			defer generator.Close()

			provider, err := NewJSONEvaluationProvider(generator)
			if err != nil {
				t.Fatal(err)
			}

			driver, err := NewEvaluationDriver(provider, time.Second)
			if err != nil {
				t.Fatal(err)
			}

			preview, err := driver.EvaluateRoot(
				context.Background(),
				state,
				now,
			)

			if calls != 1 {
				t.Fatalf(
					"HTTP calls = %d, want exactly 1",
					calls,
				)
			}

			if state.Sequence() != before {
				t.Fatal("source journal was modified")
			}

			if tc.wantError != nil {
				if !errors.Is(err, tc.wantError) {
					t.Fatalf(
						"error = %v, want %v",
						err,
						tc.wantError,
					)
				}

				if tc.status == http.StatusTooManyRequests {
					var httpErr ProviderError

					if !errors.As(err, &httpErr) {
						t.Fatalf(
							"error type = %T, want ProviderError",
							err,
						)
					}

					if httpErr.StatusCode != tc.status {
						t.Fatalf(
							"status code = %d, want %d",
							httpErr.StatusCode,
							tc.status,
						)
					}
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if preview.Assessment.ScoreKnown != tc.wantKnown {
				t.Fatal("incorrect clarity availability")
			}

			if tc.wantKnown &&
				preview.Assessment.ScoreBasisPoints != tc.wantScore {
				t.Fatalf(
					"clarity = %d, want %d",
					preview.Assessment.ScoreBasisPoints,
					tc.wantScore,
				)
			}

			if (preview.NextQuestion != nil) != tc.wantAsk {
				t.Fatal("incorrect clarification behavior")
			}

			if preview.ActiveMinutes != 55 ||
				preview.DependencyCount != 3 ||
				len(preview.Plan.Actions) != 4 {
				t.Fatal("incorrect plan calculation")
			}

			if err := preview.ValidateAgainst(state); err != nil {
				t.Fatal(err)
			}
		})
	}
}
