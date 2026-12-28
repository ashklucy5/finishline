package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

func TestObjectiveEvaluationRejectsChangedReviewedDigest(
	t *testing.T,
) {
	ctx := context.Background()

	service, _, now := durableFixture(t)

	providerCalls := 0

	service.factory = func(
		_ draftsqlite.FreeAllocation,
		_ []byte,
	) (
		semantic.EvaluationProviderV2,
		func() error,
		error,
	) {
		return evaluationV2ProviderFunc(
			func(
				_ context.Context,
				request semantic.EvaluationRequestV2,
			) (semantic.EvaluationResponseV2, error) {
				providerCalls++

				return completeDurableResponse(
					t,
					request,
				), nil
			},
		), nil, nil
	}

	aggregate, err := service.Create(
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

	command := DurableEvaluationCommand{
		DraftID:               aggregate.Draft.ID,
		ExpectedRevision:      aggregate.Draft.CurrentRevision,
		ExpectedRequestDigest: strings.Repeat("0", 64),
		Kind:                  "initial_evaluation",
		Actor:                 "user",
		Grants:                grantFixtures(*now, 10),
	}

	_, err = service.Evaluate(ctx, command)

	if !errors.Is(err, drafts.ErrStale) {
		t.Fatalf(
			"changed reviewed digest was not rejected: %v",
			err,
		)
	}

	if providerCalls != 0 {
		t.Fatal("provider called before digest verification")
	}

	current, err := service.Load(
		ctx,
		aggregate.Draft.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if current.Draft.CurrentRevision != command.ExpectedRevision {
		t.Fatal("rejected request changed the draft revision")
	}

	intake, err := readIntake(current)
	if err != nil {
		t.Fatal(err)
	}

	request, err := objectiveRequest(intake, false)
	if err != nil {
		t.Fatal(err)
	}

	command.ExpectedRequestDigest = request.DigestHex()

	updated, err := service.Evaluate(ctx, command)
	if err != nil {
		t.Fatal(err)
	}

	if providerCalls != 1 {
		t.Fatalf(
			"expected one provider call, got %d",
			providerCalls,
		)
	}

	if updated.Draft.CurrentRevision <= command.ExpectedRevision {
		t.Fatal("successful evaluation did not advance revision")
	}

	t.Log("REVIEWED_REQUEST_DIGEST_ENFORCED=PASS")
	t.Log("STALE_REQUEST_PROVIDER_CALLS_ZERO=PASS")
	t.Log("VALID_REVIEWED_REQUEST_ACCEPTED=PASS")
}
