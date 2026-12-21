package app

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

func TestDurableProviderOrder(t *testing.T) {
	ctx := context.Background()
	s, _, now := durableFixture(t)

	store := s.credentials.(*evaluationV2CredentialStore)
	store.credentials["deepseek"] = []byte("fixture")

	grants := append(
		grantFixtures(*now, 5),
		draftsqlite.FreeAllocation{
			Provider:     "deepseek",
			Model:        "fixture",
			VerifiedFree: true,
			CheckedAt:    now.Add(-time.Minute),
			ValidUntil:   now.Add(time.Minute),
			Remaining:    5,
		},
	)

	tests := []struct {
		name  string
		order []string
		kind  string
		want  []string
	}{
		{
			name:  "initial_primary",
			order: []string{"deepseek", "groq", "openrouter"},
			kind:  draftsqlite.InitialEvaluation,
			want:  []string{"groq", "deepseek", "openrouter"},
		},
		{
			name:  "excluded_primary",
			order: []string{"openrouter"},
			kind:  draftsqlite.InitialEvaluation,
			want:  []string{"openrouter"},
		},
		{
			name:  "daily_no_groq",
			order: []string{"groq", "deepseek"},
			kind:  draftsqlite.DailyUpdate,
			want:  []string{"deepseek"},
		},
		{
			name:  "daily_no_alternative",
			order: []string{"groq"},
			kind:  draftsqlite.DailyUpdate,
			want:  []string{},
		},
		{
			name: "default_order",
			kind: draftsqlite.InitialEvaluation,
			want: []string{"groq", "openrouter", "deepseek"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store.order = tc.order

			got, err := s.eligibleGrants(ctx, grants, tc.kind)
			if err != nil {
				t.Fatal(err)
			}

			providers := make([]string, 0, len(got))

			for _, grant := range got {
				providers = append(providers, grant.Provider)
			}

			if !reflect.DeepEqual(providers, tc.want) {
				t.Fatalf(
					"providers = %v, want %v",
					providers,
					tc.want,
				)
			}
		})
	}

	store.order = []string{"groq", "groq"}

	if _, err := s.eligibleGrants(
		ctx,
		grants,
		draftsqlite.InitialEvaluation,
	); !errors.Is(err, ErrUnsupportedAIProvider) {
		t.Fatalf("invalid order accepted: %v", err)
	}
}

func TestDurableEvaluationRequiresCurrentGrant(t *testing.T) {
	ctx := context.Background()
	s, db, now := durableFixture(t)

	s.factory = func(
		draftsqlite.FreeAllocation,
		[]byte,
	) (
		semantic.EvaluationProviderV2,
		func() error,
		error,
	) {
		t.Fatal("provider constructed without valid authorization")
		return nil, nil, nil
	}

	a, err := s.Create(
		ctx,
		ObjectiveIntake{
			Evaluation: evaluationV2InputForAppTest(),
		},
		"UTC",
		"user",
	)
	if err != nil {
		t.Fatal(err)
	}

	base := grantFixtures(*now, 1)[0]

	expired := base
	expired.ValidUntil = *now

	unverified := base
	unverified.VerifiedFree = false

	empty := base
	empty.Remaining = 0

	command := DurableEvaluationCommand{
		DraftID:          a.Draft.ID,
		ExpectedRevision: 1,
		Kind:             "initial_evaluation",
		Actor:            "user",
	}

	cases := [][]draftsqlite.FreeAllocation{
		nil,
		{expired},
		{unverified},
		{empty},
	}

	for _, grants := range cases {
		command.Grants = grants

		if _, err := s.Evaluate(
			ctx,
			command,
		); !errors.Is(err, draftsqlite.ErrFreeAllocation) {
			t.Fatalf("invalid grants accepted: %v", err)
		}
	}

	command.Grants = []draftsqlite.FreeAllocation{base}
	command.ExpectedRevision = 2

	if _, err := s.Evaluate(
		ctx,
		command,
	); !errors.Is(err, drafts.ErrStale) {
		t.Fatalf("stale revision accepted: %v", err)
	}

	var count int

	err = db.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM ai_operation_attempts",
	).Scan(&count)

	if err != nil || count != 0 {
		t.Fatalf(
			"unexpected attempt count %d: %v",
			count,
			err,
		)
	}
}

func TestDurableEvaluationDoesNotRetryUncertainResponse(
	t *testing.T,
) {
	ctx := context.Background()
	s, db, now := durableFixture(t)

	input := evaluationV2InputForAppTest()

	input.Context = semantic.EvaluationOptionalInputV2{
		State:             semantic.EvaluationFieldProvidedV2,
		Text:              "private-context-marker",
		ShareWithProvider: false,
	}

	input.How = semantic.EvaluationOptionalInputV2{
		State:             semantic.EvaluationFieldProvidedV2,
		Text:              "shared-method-marker",
		ShareWithProvider: true,
	}

	calls := []string{}

	s.factory = func(
		g draftsqlite.FreeAllocation,
		_ []byte,
	) (
		semantic.EvaluationProviderV2,
		func() error,
		error,
	) {
		return evaluationV2ProviderFunc(
			func(
				_ context.Context,
				r semantic.EvaluationRequestV2,
			) (semantic.EvaluationResponseV2, error) {
				calls = append(calls, g.Provider)

				if strings.Contains(
					r.JSON(),
					"private-context-marker",
				) || !strings.Contains(
					r.JSON(),
					"shared-method-marker",
				) {
					t.Fatal(
						"provider request violated field sharing permissions",
					)
				}

				return semantic.EvaluationResponseV2{},
					context.DeadlineExceeded
			},
		), nil, nil
	}

	a, err := s.Create(
		ctx,
		ObjectiveIntake{Evaluation: input},
		"UTC",
		"user",
	)
	if err != nil {
		t.Fatal(err)
	}

	command := DurableEvaluationCommand{
		DraftID:          a.Draft.ID,
		ExpectedRevision: 1,
		Kind:             "initial_evaluation",
		Actor:            "user",
		Grants:           grantFixtures(*now, 5),
	}

	if _, err := s.Evaluate(ctx, command); err == nil {
		t.Fatal("uncertain response accepted")
	}

	if _, err := s.Evaluate(
		ctx,
		command,
	); !errors.Is(err, drafts.ErrOperationActive) {
		t.Fatalf("uncertain request retried: %v", err)
	}

	if !reflect.DeepEqual(calls, []string{"groq"}) {
		t.Fatalf("unexpected dispatches: %v", calls)
	}

	var status string
	var outcome string
	var fallback bool

	err = db.Reader().QueryRowContext(
		ctx,
		`
		SELECT o.status, a.outcome, a.fallback_safe
		FROM ai_operations o
		JOIN ai_operation_attempts a
			ON a.operation_id = o.id
		WHERE o.draft_id = ?
		`,
		a.Draft.ID.Bytes(),
	).Scan(
		&status,
		&outcome,
		&fallback,
	)

	if err != nil {
		t.Fatal(err)
	}

	if status != "uncertain" ||
		outcome != "timeout_or_uncertain" ||
		fallback {
		t.Fatalf(
			"unexpected persisted outcome: %s %s %v",
			status,
			outcome,
			fallback,
		)
	}

	current, err := s.Load(ctx, a.Draft.ID)

	if err != nil ||
		current.Draft.CurrentRevision != 1 ||
		current.Approval != nil {
		t.Fatalf(
			"uncertain evaluation changed the draft: %v",
			err,
		)
	}
}

type previewPolicyCredentials struct {
	*evaluationV2CredentialStore
	t *testing.T
}

func (c previewPolicyCredentials) Load(
	context.Context,
	string,
) ([]byte, error) {
	c.t.Fatal("unbudgeted preview attempted to load a credential")
	return nil, nil
}

func TestUnbudgetedObjectivePreviewsDenied(t *testing.T) {
	ctx := context.Background()

	credentials := previewPolicyCredentials{
		evaluationV2CredentialStore: &evaluationV2CredentialStore{
			order: []string{"groq"},
			credentials: map[string][]byte{
				"groq": []byte("fixture"),
			},
		},
		t: t,
	}

	legacy, err := NewAIProviderFallbackEvaluator(credentials)
	if err != nil {
		t.Fatal(err)
	}

	_, _, attempts, err := legacy.EvaluateRootWithFallback(
		ctx,
		objective.JournalState{},
		time.Now(),
		AIProviderAuto,
	)

	if !errors.Is(err, ErrAIBudgetedEvaluationRequired) ||
		len(attempts) != 0 {
		t.Fatalf(
			"legacy preview not blocked: %v %v",
			attempts,
			err,
		)
	}

	router, err := NewAIObjectiveEvaluationV2FallbackRouter(
		credentials,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, _, attempts, err = router.EvaluateV2WithFallback(
		ctx,
		evaluationV2RequestForAppTest(t),
		AIProviderAuto,
	)

	if !errors.Is(err, ErrAIBudgetedEvaluationRequired) ||
		len(attempts) != 0 {
		t.Fatalf(
			"V2 preview not blocked: %v %v",
			attempts,
			err,
		)
	}
}
