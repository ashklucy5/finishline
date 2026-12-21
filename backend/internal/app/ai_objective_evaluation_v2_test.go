package app

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

// evaluationV2CredentialStore is an in-memory test implementation of the
// complete application credential store.
type evaluationV2CredentialStore struct {
	order       []string
	credentials map[string][]byte
}

var (
	_ AIProviderCredentialStore  = (*evaluationV2CredentialStore)(nil)
	_ AIProviderCredentialReader = (*evaluationV2CredentialStore)(nil)
)

func (r *evaluationV2CredentialStore) Load(
	ctx context.Context,
	provider string,
) ([]byte, error) {
	if ctx == nil {
		return nil, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	value, ok := r.credentials[provider]
	if !ok {
		return nil, errors.New("credential not found")
	}

	return append([]byte(nil), value...), nil
}

func (r *evaluationV2CredentialStore) Has(
	ctx context.Context,
	provider string,
) (bool, error) {
	if ctx == nil {
		return false, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}

	_, ok := r.credentials[provider]
	return ok, nil
}

func (r *evaluationV2CredentialStore) FallbackOrder(
	ctx context.Context,
) ([]string, error) {
	if ctx == nil {
		return nil, errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return append([]string(nil), r.order...), nil
}

func (r *evaluationV2CredentialStore) Save(
	ctx context.Context,
	provider string,
	credential []byte,
) error {
	if ctx == nil {
		return errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if r.credentials == nil {
		r.credentials = make(map[string][]byte)
	}

	r.credentials[provider] = append([]byte(nil), credential...)
	return nil
}

func (r *evaluationV2CredentialStore) Delete(
	ctx context.Context,
	provider string,
) error {
	if ctx == nil {
		return errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if value, ok := r.credentials[provider]; ok {
		clear(value)
		delete(r.credentials, provider)
	}

	return nil
}

func (r *evaluationV2CredentialStore) SetFallbackOrder(
	ctx context.Context,
	order []string,
) error {
	if ctx == nil {
		return errors.New("context is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	r.order = append([]string(nil), order...)
	return nil
}

func (r *evaluationV2CredentialStore) Close() error {
	if r == nil {
		return nil
	}

	for provider, value := range r.credentials {
		clear(value)
		delete(r.credentials, provider)
	}

	r.order = nil
	return nil
}

type evaluationV2ProviderFunc func(
	context.Context,
	semantic.EvaluationRequestV2,
) (semantic.EvaluationResponseV2, error)

func (f evaluationV2ProviderFunc) Evaluate(
	ctx context.Context,
	request semantic.EvaluationRequestV2,
) (semantic.EvaluationResponseV2, error) {
	return f(ctx, request)
}

type evaluationV2FallbackFunc func(
	context.Context,
	semantic.EvaluationRequestV2,
	AIProviderChoice,
) (
	semantic.EvaluationResponseV2,
	AIProviderChoice,
	[]AIProviderAttempt,
	error,
)

func (f evaluationV2FallbackFunc) EvaluateV2WithFallback(
	ctx context.Context,
	request semantic.EvaluationRequestV2,
	preferred AIProviderChoice,
) (
	semantic.EvaluationResponseV2,
	AIProviderChoice,
	[]AIProviderAttempt,
	error,
) {
	return f(ctx, request, preferred)
}

func evaluationV2InputForAppTest() semantic.EvaluationInputV2 {
	return semantic.EvaluationInputV2{
		TaskTitle: "Prepare the workshop registration service",
		Context: semantic.EvaluationOptionalInputV2{
			State: semantic.EvaluationFieldOmittedV2,
		},
		How: semantic.EvaluationOptionalInputV2{
			State: semantic.EvaluationFieldUnknownV2,
		},
	}
}

func evaluationV2RequestForAppTest(
	t *testing.T,
) semantic.EvaluationRequestV2 {
	t.Helper()

	request, err := semantic.NewEvaluationRequestV2(
		evaluationV2InputForAppTest(),
	)
	if err != nil {
		t.Fatalf("NewEvaluationRequestV2: %v", err)
	}

	return request
}

func evaluationV2ResponseForAppTest(
	t *testing.T,
	request semantic.EvaluationRequestV2,
) semantic.EvaluationResponseV2 {
	t.Helper()

	findings := make(
		[]semantic.EvaluationFindingV2,
		0,
		len(objective.Rubric()),
	)

	for _, rule := range objective.Rubric() {
		findings = append(findings, semantic.EvaluationFindingV2{
			Criterion:   rule.Criterion,
			Coverage:    objective.Unassessed,
			CriticalGap: false,
			Reason:      "The supplied information is not sufficient to assess this criterion.",
			EvidenceRef: "",
		})
	}

	document := semantic.EvaluationResponseDocumentV2{
		Version:         semantic.EvaluationProtocolVersionV2,
		RequestDigest:   request.DigestHex(),
		Findings:        findings,
		GoalAssessments: []semantic.EvaluationGoalAssessmentV2{},
		Questions: []semantic.EvaluationQuestionV2{
			{
				Key:         "clarify_outcome",
				Scope:       semantic.EvaluationQuestionObjectiveV2,
				TargetRef:   "",
				Prompt:      "What observable result should this objective produce?",
				Reason:      "The expected result is needed before a reliable action plan can be proposed.",
				Suggestions: []string{},
			},
		},
		Plan: semantic.EvaluationPlanV2{
			Outcome:             "Clarify the intended workshop registration result.",
			Evidence:            "The user confirms an observable intended result.",
			HowSuggestion:       "",
			HowSuggestionReason: "",
			Assumptions:         []string{},
			Risks:               []semantic.EvaluationRiskV2{},
			Actions:             []semantic.EvaluationActionV2{},
			Routes:              []semantic.EvaluationRouteV2{},
		},
	}

	raw, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("marshal V2 response: %v", err)
	}

	response, err := semantic.DecodeEvaluationV2(request, raw)
	if err != nil {
		t.Fatalf("DecodeEvaluationV2: %v", err)
	}

	return response
}

func TestAIObjectiveEvaluationV2ServiceReturnsReadOnlyProposal(
	t *testing.T,
) {
	request := evaluationV2RequestForAppTest(t)
	expected := evaluationV2ResponseForAppTest(t, request)
	calls := 0

	service, err := NewAIObjectiveEvaluationV2Service(
		evaluationV2FallbackFunc(
			func(
				ctx context.Context,
				actual semantic.EvaluationRequestV2,
				preferred AIProviderChoice,
			) (
				semantic.EvaluationResponseV2,
				AIProviderChoice,
				[]AIProviderAttempt,
				error,
			) {
				calls++

				if preferred != AIProviderAuto {
					t.Fatalf(
						"preferred provider = %q, want auto",
						preferred,
					)
				}

				if actual.Digest() != request.Digest() {
					t.Fatal("service changed the canonical request")
				}

				if err := ctx.Err(); err != nil {
					return semantic.EvaluationResponseV2{}, "", nil, err
				}

				return expected, AIProviderGroq, []AIProviderAttempt{
					{Provider: AIProviderGroq, Outcome: "success"},
				}, nil
			},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.Evaluate(
		context.Background(),
		AIObjectiveEvaluationV2Request{
			Input:    evaluationV2InputForAppTest(),
			Provider: AIProviderAuto,
		},
	)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}

	if calls != 1 {
		t.Fatalf("evaluator calls = %d, want 1", calls)
	}

	if result.Status != AIObjectiveEvaluationV2Ready {
		t.Fatalf("status = %q, want ready", result.Status)
	}

	if !result.ReadOnly {
		t.Fatal("V2 evaluation must always be read-only")
	}

	if result.Provider != AIProviderGroq {
		t.Fatalf("provider = %q, want groq", result.Provider)
	}

	if result.RequestDigest != request.DigestHex() {
		t.Fatal("result request digest does not match the request")
	}

	if result.Response == nil ||
		result.Response.RequestDigest != request.Digest() {
		t.Fatal("validated V2 response was not returned")
	}

	if len(result.ProviderAttempts) != 1 {
		t.Fatalf(
			"provider attempts = %d, want 1",
			len(result.ProviderAttempts),
		)
	}
}

func TestAIObjectiveEvaluationV2ServiceRejectsUnsupportedProvider(
	t *testing.T,
) {
	calls := 0

	service, err := NewAIObjectiveEvaluationV2Service(
		evaluationV2FallbackFunc(
			func(
				context.Context,
				semantic.EvaluationRequestV2,
				AIProviderChoice,
			) (
				semantic.EvaluationResponseV2,
				AIProviderChoice,
				[]AIProviderAttempt,
				error,
			) {
				calls++
				return semantic.EvaluationResponseV2{}, "", nil, nil
			},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.Evaluate(
		context.Background(),
		AIObjectiveEvaluationV2Request{
			Input:    evaluationV2InputForAppTest(),
			Provider: AIProviderFixture,
		},
	)

	if !errors.Is(err, ErrUnsupportedAIProvider) {
		t.Fatalf("error = %v, want ErrUnsupportedAIProvider", err)
	}

	if calls != 0 {
		t.Fatalf("evaluator calls = %d, want 0", calls)
	}
}

func TestAIObjectiveEvaluationV2ServiceHonorsCancellation(
	t *testing.T,
) {
	calls := 0

	service, err := NewAIObjectiveEvaluationV2Service(
		evaluationV2FallbackFunc(
			func(
				context.Context,
				semantic.EvaluationRequestV2,
				AIProviderChoice,
			) (
				semantic.EvaluationResponseV2,
				AIProviderChoice,
				[]AIProviderAttempt,
				error,
			) {
				calls++
				return semantic.EvaluationResponseV2{}, "", nil, nil
			},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := service.Evaluate(
		ctx,
		AIObjectiveEvaluationV2Request{
			Input:    evaluationV2InputForAppTest(),
			Provider: AIProviderAuto,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != AIObjectiveEvaluationV2Cancelled {
		t.Fatalf("status = %q, want cancelled", result.Status)
	}

	if calls != 0 {
		t.Fatalf("evaluator calls = %d, want 0", calls)
	}
}

func TestAIObjectiveEvaluationV2RouterFallsBackOnlyOnSafeProviderErrors(
	t *testing.T,
) {
	request := evaluationV2RequestForAppTest(t)
	expected := evaluationV2ResponseForAppTest(t, request)

	credentials := &evaluationV2CredentialStore{
		order: []string{"groq", "openrouter"},
		credentials: map[string][]byte{
			"groq":       []byte("synthetic-groq-key"),
			"openrouter": []byte("synthetic-openrouter-key"),
		},
	}

	calls := make([]AIProviderChoice, 0, 2)
	closed := make([]AIProviderChoice, 0, 2)

	router := &AIObjectiveEvaluationV2FallbackRouter{
		credentials: credentials,
		providerFactory: func(
			provider AIProviderChoice,
			apiKey []byte,
		) (
			semantic.EvaluationProviderV2,
			func() error,
			error,
		) {
			if len(apiKey) == 0 {
				t.Fatal("provider factory received an empty credential")
			}

			return evaluationV2ProviderFunc(
					func(
						ctx context.Context,
						actual semantic.EvaluationRequestV2,
					) (semantic.EvaluationResponseV2, error) {
						calls = append(calls, provider)

						if actual.Digest() != request.Digest() {
							t.Fatal("fallback attempt received a changed request")
						}

						if err := ctx.Err(); err != nil {
							return semantic.EvaluationResponseV2{}, err
						}

						if provider == AIProviderGroq {
							return semantic.EvaluationResponseV2{}, semantic.ProviderError{
								Kind:         semantic.ProviderFailureRateLimited,
								FallbackSafe: true,
							}
						}

						return expected, nil
					},
				), func() error {
					closed = append(closed, provider)
					return nil
				}, nil
		},
	}

	actual, usedProvider, attempts, err := router.EvaluateV2WithFallback(
		context.Background(),
		request,
		AIProviderAuto,
	)
	if err != nil {
		t.Fatalf("EvaluateV2WithFallback: %v", err)
	}

	if usedProvider != AIProviderOpenRouter {
		t.Fatalf("used provider = %q, want openrouter", usedProvider)
	}

	if actual.RequestDigest != expected.RequestDigest {
		t.Fatal("fallback response digest changed")
	}

	if !reflect.DeepEqual(
		calls,
		[]AIProviderChoice{AIProviderGroq, AIProviderOpenRouter},
	) {
		t.Fatalf("provider calls = %v", calls)
	}

	if !reflect.DeepEqual(
		closed,
		[]AIProviderChoice{AIProviderGroq, AIProviderOpenRouter},
	) {
		t.Fatalf("closed providers = %v", closed)
	}

	if len(attempts) != 2 ||
		!attempts[0].FallbackSafe ||
		attempts[1].Outcome != "success" {
		t.Fatalf("unexpected provider attempts: %+v", attempts)
	}
}

func TestAIObjectiveEvaluationV2RouterDoesNotFallbackOnInvalidResponse(
	t *testing.T,
) {
	request := evaluationV2RequestForAppTest(t)

	credentials := &evaluationV2CredentialStore{
		order: []string{"groq", "openrouter"},
		credentials: map[string][]byte{
			"groq":       []byte("synthetic-groq-key"),
			"openrouter": []byte("synthetic-openrouter-key"),
		},
	}

	calls := 0

	router := &AIObjectiveEvaluationV2FallbackRouter{
		credentials: credentials,
		providerFactory: func(
			provider AIProviderChoice,
			_ []byte,
		) (
			semantic.EvaluationProviderV2,
			func() error,
			error,
		) {
			return evaluationV2ProviderFunc(
				func(
					context.Context,
					semantic.EvaluationRequestV2,
				) (semantic.EvaluationResponseV2, error) {
					calls++
					return semantic.EvaluationResponseV2{}, semantic.ErrInvalidEvaluationV2
				},
			), nil, nil
		},
	}

	_, usedProvider, attempts, err := router.EvaluateV2WithFallback(
		context.Background(),
		request,
		AIProviderAuto,
	)

	if !errors.Is(err, semantic.ErrInvalidEvaluationV2) {
		t.Fatalf("error = %v, want ErrInvalidEvaluationV2", err)
	}

	if usedProvider != AIProviderGroq {
		t.Fatalf("used provider = %q, want groq", usedProvider)
	}

	if calls != 1 || len(attempts) != 1 {
		t.Fatalf(
			"calls = %d, attempts = %d; want 1 each",
			calls,
			len(attempts),
		)
	}

	if attempts[0].FallbackSafe ||
		attempts[0].Outcome != "invalid_response" {
		t.Fatalf(
			"invalid response was incorrectly marked fallback-safe: %+v",
			attempts[0],
		)
	}
}

func TestAIObjectiveEvaluationV2RouterReportsNoConfiguredProviders(
	t *testing.T,
) {
	request := evaluationV2RequestForAppTest(t)

	router, err := NewAIObjectiveEvaluationV2FallbackRouter(
		&evaluationV2CredentialStore{
			order:       []string{"groq", "openrouter"},
			credentials: map[string][]byte{},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, _, attempts, err := router.EvaluateV2WithFallback(
		context.Background(),
		request,
		AIProviderAuto,
	)

	if !errors.Is(err, ErrNoConfiguredAIProviders) {
		t.Fatalf("error = %v, want ErrNoConfiguredAIProviders", err)
	}

	if len(attempts) != 2 ||
		!attempts[0].FallbackSafe ||
		!attempts[1].FallbackSafe {
		t.Fatalf("unexpected unconfigured provider attempts: %+v", attempts)
	}
}

func TestApplicationEvaluateAIObjectiveV2UsesExistingProviderRuntime(
	t *testing.T,
) {
	application := &Application{
		aiProviderCredentials: &evaluationV2CredentialStore{
			order:       []string{"groq"},
			credentials: map[string][]byte{},
		},
	}

	result, err := application.EvaluateAIObjectiveV2(
		context.Background(),
		AIObjectiveEvaluationV2Request{
			Input:    evaluationV2InputForAppTest(),
			Provider: AIProviderAuto,
		},
	)
	if err != nil {
		t.Fatalf("EvaluateAIObjectiveV2: %v", err)
	}

	if result.Status != AIObjectiveEvaluationV2Failed {
		t.Fatalf(
			"status = %q, want failed without configured credentials",
			result.Status,
		)
	}

	if !result.ReadOnly {
		t.Fatal("application V2 evaluation must remain read-only")
	}

	if result.Failure == nil ||
		result.Failure.Code != "no_configured_providers" {
		t.Fatalf(
			"failure = %+v, want no_configured_providers",
			result.Failure,
		)
	}

	if len(result.ProviderAttempts) != 1 ||
		result.ProviderAttempts[0].Outcome != "not_configured" {
		t.Fatalf("unexpected provider attempts: %+v", result.ProviderAttempts)
	}
}

func TestApplicationAIObjectiveEvaluationV2RequiresProviderRuntime(
	t *testing.T,
) {
	var application *Application

	if _, err := application.AIObjectiveEvaluationV2(); !errors.Is(
		err,
		ErrAIProviderRuntimeUnavailable,
	) {
		t.Fatalf(
			"error = %v, want ErrAIProviderRuntimeUnavailable",
			err,
		)
	}
}
