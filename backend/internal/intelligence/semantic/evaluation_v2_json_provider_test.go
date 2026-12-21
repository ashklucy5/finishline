package semantic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

type evaluationV2JSONGeneratorFunc func(
	context.Context,
	JSONInvocation,
) ([]byte, error)

func (f evaluationV2JSONGeneratorFunc) Generate(
	ctx context.Context,
	invocation JSONInvocation,
) ([]byte, error) {
	return f(ctx, invocation)
}

func evaluationV2ProviderRequestForTest(
	t *testing.T,
) EvaluationRequestV2 {
	t.Helper()

	request, err := NewEvaluationRequestV2(EvaluationInputV2{
		TaskTitle: "Launch the workshop registration service",

		Context: EvaluationOptionalInputV2{
			State: EvaluationFieldOmittedV2,
		},

		How: EvaluationOptionalInputV2{
			State: EvaluationFieldUnknownV2,
		},

		Goals: []EvaluationGoalInputV2{
			{
				Title:             "Publish the registration page",
				Outcome:           "The registration page is publicly available.",
				SuccessCriteria:   []string{"The page loads successfully."},
				ShareWithProvider: true,
			},
			{
				Title:             "Accept attendee registrations",
				Outcome:           "Attendees can submit registrations.",
				SuccessCriteria:   []string{"A test registration is recorded."},
				ShareWithProvider: true,
			},
		},
	})

	if err != nil {
		t.Fatalf("create V2 request: %v", err)
	}

	return request
}

func evaluationV2ResponseForTest(
	t *testing.T,
	request EvaluationRequestV2,
) EvaluationResponseDocumentV2 {
	t.Helper()

	requestDocument, err := request.Document()
	if err != nil {
		t.Fatalf("read V2 request: %v", err)
	}

	findings := make(
		[]EvaluationFindingV2,
		0,
		len(objective.Rubric()),
	)

	for _, rule := range objective.Rubric() {
		finding := EvaluationFindingV2{
			Criterion:   rule.Criterion,
			Coverage:    objective.Unassessed,
			CriticalGap: false,
			Reason:      "The supplied information does not establish this criterion.",
			EvidenceRef: "",
		}

		if rule.Criterion == objective.Outcome {
			finding.Coverage = objective.Resolved
			finding.Reason = "The requested objective is explicitly supplied."
			finding.EvidenceRef = "objective.what"
		}

		findings = append(findings, finding)
	}

	goalAssessments := make(
		[]EvaluationGoalAssessmentV2,
		0,
		len(requestDocument.Goals),
	)

	goalRefs := make([]string, 0, len(requestDocument.Goals))

	for _, goal := range requestDocument.Goals {
		goalRefs = append(goalRefs, goal.Alias)

		goalAssessments = append(
			goalAssessments,
			EvaluationGoalAssessmentV2{
				GoalRef:      goal.Alias,
				Coverage:     objective.Resolved,
				Reason:       "The supplied goal and its success criterion are identifiable.",
				EvidenceRefs: []string{goal.Alias},
			},
		)
	}

	action := EvaluationActionV2{
		ID:             "action_001",
		Title:          "Prepare and publish the workshop registration service",
		GoalRefs:       goalRefs,
		After:          []string{},
		ExclusiveGroup: "",
		Effort:         EvaluationEffortEstimateV2{},
		Cost: EvaluationCostEstimateV2{
			State: EvaluationCostUnknownV2,
		},
		ExternalWaits:      []EvaluationExternalWaitV2{},
		CompletionEvidence: "The public page loads and a test registration is recorded.",
	}

	route := EvaluationRouteV2{
		ID:        "route_001",
		Kind:      EvaluationRoutePrimaryV2,
		Label:     "Coordinated launch",
		Rationale: "One coordinated action addresses both supplied goals.",
		Tradeoffs: EvaluationRouteTradeoffsV2{},
		ActionIDs: []string{"action_001"},
	}

	return EvaluationResponseDocumentV2{
		Version:         EvaluationProtocolVersionV2,
		RequestDigest:   request.DigestHex(),
		Findings:        findings,
		GoalAssessments: goalAssessments,
		Questions:       []EvaluationQuestionV2{},
		Plan: EvaluationPlanV2{
			Outcome:             "A functioning workshop registration service.",
			Evidence:            "The public registration page loads and accepts a test registration.",
			HowSuggestion:       "",
			HowSuggestionReason: "",
			Assumptions:         []string{},
			Risks:               []EvaluationRiskV2{},
			Actions:             []EvaluationActionV2{action},
			Routes:              []EvaluationRouteV2{route},
		},
	}
}

func TestJSONEvaluationProviderV2UsesV2SchemaAndDecodesResponse(
	t *testing.T,
) {
	request := evaluationV2ProviderRequestForTest(t)

	document := evaluationV2ResponseForTest(t, request)

	raw, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}

	calls := 0

	generator := evaluationV2JSONGeneratorFunc(
		func(
			ctx context.Context,
			invocation JSONInvocation,
		) ([]byte, error) {
			calls++

			if ctx.Err() != nil {
				return nil, ctx.Err()
			}

			if invocation.ResponseSchema != JSONResponseSchemaEvaluationV2 {
				t.Fatalf(
					"response schema = %q, want V2",
					invocation.ResponseSchema,
				)
			}

			if invocation.RequestDigest != request.DigestHex() {
				t.Fatal("provider invocation has incorrect request digest")
			}

			if invocation.RequestJSON != request.JSON() {
				t.Fatal("provider invocation changed request JSON")
			}

			if invocation.MaxOutputBytes != MaxResponseBytes {
				t.Fatalf(
					"maximum output = %d, want %d",
					invocation.MaxOutputBytes,
					MaxResponseBytes,
				)
			}

			if !strings.Contains(
				invocation.Instructions,
				"SHARED ACTION POOL",
			) {
				t.Fatal("V2 planning instructions were not supplied")
			}

			return raw, nil
		},
	)

	provider, err := NewJSONEvaluationProviderV2(generator)
	if err != nil {
		t.Fatal(err)
	}

	response, err := provider.Evaluate(
		context.Background(),
		request,
	)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	if calls != 1 {
		t.Fatalf("generator calls = %d, want exactly one", calls)
	}

	if response.RequestDigest != request.Digest() {
		t.Fatal("response digest does not match the original request")
	}

	if len(response.Findings) != len(objective.Rubric()) {
		t.Fatalf(
			"findings = %d, want %d",
			len(response.Findings),
			len(objective.Rubric()),
		)
	}

	if len(response.GoalAssessments) != 2 {
		t.Fatalf(
			"goal assessments = %d, want 2",
			len(response.GoalAssessments),
		)
	}

	if len(response.Plan.Actions) != 1 {
		t.Fatalf(
			"shared actions = %d, want 1",
			len(response.Plan.Actions),
		)
	}

	if len(response.Plan.Actions[0].GoalRefs) != 2 {
		t.Fatal("shared action does not support both supplied goals")
	}

	if len(response.Plan.Routes) != 1 ||
		response.Plan.Routes[0].Kind != EvaluationRoutePrimaryV2 {
		t.Fatal("primary route was not preserved")
	}
}

func TestJSONEvaluationProviderV2RejectsWrongDigest(
	t *testing.T,
) {
	request := evaluationV2ProviderRequestForTest(t)

	document := evaluationV2ResponseForTest(t, request)
	document.RequestDigest = strings.Repeat("0", 64)

	raw, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}

	calls := 0

	provider, err := NewJSONEvaluationProviderV2(
		evaluationV2JSONGeneratorFunc(
			func(
				_ context.Context,
				_ JSONInvocation,
			) ([]byte, error) {
				calls++
				return raw, nil
			},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = provider.Evaluate(context.Background(), request)

	if !errors.Is(err, ErrEvaluationDigest) {
		t.Fatalf("error = %v, want ErrEvaluationDigest", err)
	}

	if calls != 1 {
		t.Fatalf("provider calls = %d, want exactly one", calls)
	}
}

func TestJSONEvaluationProviderV2DoesNotRetryProviderFailure(
	t *testing.T,
) {
	request := evaluationV2ProviderRequestForTest(t)

	expected := errors.New("synthetic provider failure")
	calls := 0

	provider, err := NewJSONEvaluationProviderV2(
		evaluationV2JSONGeneratorFunc(
			func(
				_ context.Context,
				_ JSONInvocation,
			) ([]byte, error) {
				calls++
				return nil, expected
			},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = provider.Evaluate(context.Background(), request)

	if !errors.Is(err, expected) {
		t.Fatalf("error = %v, want original provider failure", err)
	}

	if calls != 1 {
		t.Fatalf("provider calls = %d, want exactly one", calls)
	}
}

func TestJSONEvaluationProviderV2HonorsCancellation(
	t *testing.T,
) {
	request := evaluationV2ProviderRequestForTest(t)

	calls := 0

	provider, err := NewJSONEvaluationProviderV2(
		evaluationV2JSONGeneratorFunc(
			func(
				_ context.Context,
				_ JSONInvocation,
			) ([]byte, error) {
				calls++
				return nil, nil
			},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = provider.Evaluate(ctx, request)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	if calls != 0 {
		t.Fatalf("provider calls = %d, want zero", calls)
	}
}

func TestEvaluationV2SchemaSelectorPreservesV1Default(
	t *testing.T,
) {
	name, schema, err := evaluationResponseSchemaFor(
		JSONResponseSchemaDefault,
	)
	if err != nil {
		t.Fatal(err)
	}

	if name != "finishline_objective_evaluation" ||
		schema != finishlineEvaluationResponseSchema {
		t.Fatal("default response schema no longer selects V1")
	}

	name, schema, err = evaluationResponseSchemaFor(
		JSONResponseSchemaEvaluationV2,
	)
	if err != nil {
		t.Fatal(err)
	}

	if name != "finishline_objective_evaluation_v2" ||
		schema != finishlineEvaluationV2ResponseSchema {
		t.Fatal("V2 response schema selection failed")
	}

	if _, _, err := evaluationResponseSchemaFor("unsupported"); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("unknown schema error = %v", err)
	}
}

func TestOpenAICompatibleGeneratorUsesV2StrictJSONSchema(
	t *testing.T,
) {
	requestJSON := `{"version":2,"task_title":"Synthetic V2 request"}`

	requestDigest := func() string {
		digest := sha256.Sum256([]byte(requestJSON))
		return hex.EncodeToString(digest[:])
	}()

	calls := 0

	transport := providerRoundTripFunc(
		func(request *http.Request) (*http.Response, error) {
			calls++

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
				t.Fatalf("decode HTTP payload: %v", err)
			}

			if payload.ResponseFormat.Type != "json_schema" {
				t.Fatalf(
					"response type = %q, want json_schema",
					payload.ResponseFormat.Type,
				)
			}

			var actualSchema any
			var expectedSchema any

			if err := json.Unmarshal(
				payload.ResponseFormat.JSONSchema.Schema,
				&actualSchema,
			); err != nil {
				t.Fatal(err)
			}

			if err := json.Unmarshal(
				[]byte(finishlineEvaluationV2ResponseSchema),
				&expectedSchema,
			); err != nil {
				t.Fatal(err)
			}

			if payload.ResponseFormat.JSONSchema.Name != "finishline_objective_evaluation_v2" ||
				!payload.ResponseFormat.JSONSchema.Strict ||
				!reflect.DeepEqual(actualSchema, expectedSchema) {
				t.Fatal("Groq did not receive the correct strict V2 schema")
			}

			return providerHTTPResponse(
				request,
				http.StatusOK,
				`{"choices":[{"message":{"content":"{}"},"finish_reason":"stop"}]}`,
				nil,
			), nil
		},
	)

	generator, err := NewOpenAICompatibleGenerator(
		OpenAICompatibleConfig{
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
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer generator.Close()

	_, err = generator.Generate(
		context.Background(),
		JSONInvocation{
			Instructions:   "Return the V2 response.",
			RequestJSON:    requestJSON,
			RequestDigest:  requestDigest,
			MaxOutputBytes: 1024,
			ResponseSchema: JSONResponseSchemaEvaluationV2,
		},
	)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if calls != 1 {
		t.Fatalf("HTTP calls = %d, want one", calls)
	}
}

func TestOpenAICompatibleGeneratorRejectsUnknownSchemaBeforeHTTP(
	t *testing.T,
) {
	calls := 0

	transport := providerRoundTripFunc(
		func(request *http.Request) (*http.Response, error) {
			calls++
			return providerHTTPResponse(
				request,
				http.StatusOK,
				`{"choices":[{"message":{"content":"{}"},"finish_reason":"stop"}]}`,
				nil,
			), nil
		},
	)

	generator, err := NewOpenAICompatibleGenerator(
		OpenAICompatibleConfig{
			BaseURL:                "https://api.groq.com/openai/v1",
			APIKey:                 "synthetic-test-key-never-valid",
			Model:                  "openai/gpt-oss-120b",
			StrictStructuredOutput: true,
			Client: &http.Client{
				Transport: transport,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer generator.Close()

	requestJSON := `{"version":2}`
	digest := sha256.Sum256([]byte(requestJSON))

	_, err = generator.Generate(
		context.Background(),
		JSONInvocation{
			Instructions:   "Test",
			RequestJSON:    requestJSON,
			RequestDigest:  hex.EncodeToString(digest[:]),
			MaxOutputBytes: 1024,
			ResponseSchema: JSONResponseSchema("unsupported"),
		},
	)

	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("error = %v, want ErrInvalidRequest", err)
	}

	if calls != 0 {
		t.Fatalf("HTTP calls = %d, want zero", calls)
	}
}

func TestEvaluationV2ResponseSchemaIsClosedAndComplete(
	t *testing.T,
) {
	var schema map[string]any

	if err := json.Unmarshal(
		[]byte(finishlineEvaluationV2ResponseSchema),
		&schema,
	); err != nil {
		t.Fatalf("invalid V2 JSON schema: %v", err)
	}

	if schema["type"] != "object" ||
		schema["additionalProperties"] != false {
		t.Fatal("V2 schema root must be a closed object")
	}

	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("V2 schema properties missing")
	}

	required, ok := schema["required"].([]any)
	if !ok {
		t.Fatal("V2 schema required list missing")
	}

	expected := []string{
		"version",
		"request_digest",
		"findings",
		"goal_assessments",
		"questions",
		"plan",
	}

	if len(required) != len(expected) ||
		len(properties) != len(expected) {
		t.Fatal("V2 root fields do not match the required contract")
	}

	for _, field := range expected {
		if _, ok := properties[field]; !ok {
			t.Errorf("missing V2 field %q", field)
		}

		found := false
		for _, value := range required {
			if value == field {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("V2 field %q is not required", field)
		}
	}
}
