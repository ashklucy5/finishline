package semantic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestFinishlineEvaluationResponseSchemaIsClosedAndComplete(t *testing.T) {
	var schema struct {
		Type                 string                     `json:"type"`
		Properties           map[string]json.RawMessage `json:"properties"`
		Required             []string                   `json:"required"`
		AdditionalProperties bool                       `json:"additionalProperties"`
	}
	if err := json.Unmarshal([]byte(finishlineEvaluationResponseSchema), &schema); err != nil {
		t.Fatalf("decode strict response schema: %v", err)
	}

	if schema.Type != "object" || schema.AdditionalProperties {
		t.Fatalf("root schema must be a closed object: %+v", schema)
	}

	for _, field := range []string{
		"version",
		"request_digest",
		"findings",
		"questions",
		"plan",
	} {
		if _, ok := schema.Properties[field]; !ok {
			t.Errorf("schema is missing root field %q", field)
			continue
		}
		found := false
		for _, required := range schema.Required {
			if required == field {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("root field %q is not required", field)
		}
	}
}

func TestOpenAICompatibleGeneratorUsesStrictJSONSchemaWhenEnabled(t *testing.T) {
	requestJSON := `{"version":1,"what":"synthetic objective"}`
	digest := sha256.Sum256([]byte(requestJSON))
	digestText := hex.EncodeToString(digest[:])

	transport := providerRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		var payload struct {
			ResponseFormat struct {
				Type       string `json:"type"`
				JSONSchema struct {
					Name   string          `json:"name"`
					Strict bool            `json:"strict"`
					Schema json.RawMessage `json:"schema"`
				} `json:"json_schema"`
			} `json:"response_format"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload.ResponseFormat.Type != "json_schema" {
			t.Fatalf("response format = %q, want json_schema", payload.ResponseFormat.Type)
		}

		var gotSchema any
		var wantSchema any

		if err := json.Unmarshal(payload.ResponseFormat.JSONSchema.Schema, &gotSchema); err != nil {
			t.Fatalf("decode transmitted schema: %v", err)
		}
		if err := json.Unmarshal([]byte(finishlineEvaluationResponseSchema), &wantSchema); err != nil {
			t.Fatalf("decode expected schema: %v", err)
		}

		if payload.ResponseFormat.JSONSchema.Name != "finishline_objective_evaluation" ||
			!payload.ResponseFormat.JSONSchema.Strict ||
			!reflect.DeepEqual(gotSchema, wantSchema) {
			t.Fatal("strict FINISHLINE evaluation schema was not sent")
		}

		return providerHTTPResponse(
			request,
			http.StatusOK,
			`{"choices":[{"message":{"content":"{\"ok\":true}"},"finish_reason":"stop"}]}`,
			nil,
		), nil
	})

	generator, err := NewOpenAICompatibleGenerator(OpenAICompatibleConfig{
		BaseURL:                "https://api.groq.com/openai/v1",
		APIKey:                 "synthetic-test-key-never-valid",
		Model:                  "openai/gpt-oss-120b",
		MaxOutputTokens:        2048,
		TokenLimitField:        "max_tokens",
		Temperature:            0,
		TemperatureSet:         true,
		StrictStructuredOutput: true,
		Client: &http.Client{
			Transport: transport,
			Timeout:   2 * time.Second,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer generator.Close()

	output, err := generator.Generate(
		context.Background(),
		JSONInvocation{
			Instructions:   "Return the required JSON structure.",
			RequestJSON:    requestJSON,
			RequestDigest:  digestText,
			MaxOutputBytes: 1024,
		},
	)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if string(output) != `{"ok":true}` {
		t.Fatalf("output = %s", output)
	}
}

func TestOnlyGroqDefaultProfileEnablesStrictJSONSchema(t *testing.T) {
	for _, profile := range SupportedProviderProfiles() {
		if profile.ID == ProviderGroq {
			if !profile.SupportsStrictJSONSchema {
				t.Fatal("Groq profile must enable strict JSON Schema")
			}
			continue
		}
		if profile.SupportsStrictJSONSchema {
			t.Errorf("provider %q unexpectedly enables Groq-specific strict schema mode", profile.ID)
		}
	}
}
