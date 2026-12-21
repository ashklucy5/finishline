package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

func TestAIProviderPreviewV2Help(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeAIProvider(
		[]string{"preview", "v2", "--help"},
		cliOptions{},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("V2 help: %v", err)
	}

	for _, expected := range []string{
		"V2 Multi-Goal Evaluation",
		"--fixture",
		"--provider",
		"--confirm-api-request",
		"structured JSON",
		"No proposed work is committed",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("V2 help is missing %q", expected)
		}
	}
}

func TestAIProviderPreviewHelpIncludesV1AndV2(t *testing.T) {
	var stdout bytes.Buffer

	printAIProviderPreviewHelp(&stdout)

	for _, expected := range []string{
		"ai-provider preview --confirm-api-request",
		"ai-provider preview --task-id UUID",
		"ai-provider preview v2 --fixture",
		"ai-provider preview v2 --provider groq",
		"source freshness",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("preview help is missing %q", expected)
		}
	}
}

func TestAIProviderPreviewV2RejectsUnsafeArguments(
	t *testing.T,
) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "live request without confirmation",
			args: []string{
				"preview",
				"v2",
				"--provider",
				"groq",
			},
			want: "--confirm-api-request",
		},
		{
			name: "fixture combined with live provider",
			args: []string{
				"preview",
				"v2",
				"--fixture",
				"--provider",
				"groq",
				"--confirm-api-request",
			},
			want: "--fixture cannot be combined",
		},
		{
			name: "fixture combined with confirmation",
			args: []string{
				"preview",
				"v2",
				"--fixture",
				"--confirm-api-request",
			},
			want: "--fixture cannot be combined",
		},
		{
			name: "unknown provider",
			args: []string{
				"preview",
				"v2",
				"--provider",
				"unsupported",
				"--confirm-api-request",
			},
			want: "unsupported provider",
		},
		{
			name: "saved Task not supported by V2 synthetic command",
			args: []string{
				"preview",
				"v2",
				"--task-id",
				"some-task-id",
				"--confirm-api-request",
			},
			want: "flag provided but not defined",
		},
		{
			name: "unexpected positional argument",
			args: []string{
				"preview",
				"v2",
				"--confirm-api-request",
				"unexpected",
			},
			want: "positional arguments",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			err := executeAIProvider(
				test.args,
				cliOptions{},
				&stdout,
				&stderr,
			)

			if err == nil {
				t.Fatal("expected command validation failure")
			}

			if !strings.Contains(err.Error(), test.want) {
				t.Fatalf(
					"error = %q, want it to contain %q",
					err.Error(),
					test.want,
				)
			}

			if stdout.Len() != 0 {
				t.Fatal("invalid command unexpectedly produced a proposal")
			}
		})
	}
}

func TestAIProviderPreviewV2FixtureEndToEnd(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeAIProvider(
		[]string{
			"preview",
			"v2",
			"--fixture",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf(
			"offline V2 evaluation: %v\nstdout: %s\nstderr: %s",
			err,
			stdout.String(),
			stderr.String(),
		)
	}

	var result aiProviderPreviewV2Output

	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf(
			"decode CLI output: %v\noutput: %s",
			err,
			stdout.String(),
		)
	}

	if result.Version != semantic.EvaluationProtocolVersionV2 {
		t.Fatalf("protocol version = %d, want 2", result.Version)
	}

	if result.Status != app.AIObjectiveEvaluationV2Ready {
		t.Fatalf("evaluation status = %q, want ready", result.Status)
	}

	if result.Provider != app.AIProviderFixture {
		t.Fatalf(
			"provider = %q, want offline fixture",
			result.Provider,
		)
	}

	if !result.ReadOnly {
		t.Fatal("offline evaluation must be read-only")
	}

	if result.Failure != nil {
		t.Fatalf("unexpected failure: %+v", result.Failure)
	}

	if result.Proposal == nil {
		t.Fatal("validated V2 proposal is missing")
	}

	if len(result.ProviderAttempts) != 1 {
		t.Fatalf(
			"fixture attempts = %d, want 1",
			len(result.ProviderAttempts),
		)
	}

	attempt := result.ProviderAttempts[0]

	if attempt.Provider != app.AIProviderFixture ||
		attempt.Outcome != "success" {
		t.Fatalf("unexpected fixture attempt: %+v", attempt)
	}

	request, err := semantic.NewEvaluationRequestV2(
		newAIProviderPreviewV2Input(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.RequestDigest != request.DigestHex() ||
		result.Proposal.RequestDigest != request.DigestHex() {
		t.Fatal("request digest changed across the CLI workflow")
	}

	// The proposal emitted by the CLI must itself round-trip through
	// the authoritative semantic V2 decoder.
	rawProposal, err := json.Marshal(result.Proposal)
	if err != nil {
		t.Fatal(err)
	}

	response, err := semantic.DecodeEvaluationV2(
		request,
		rawProposal,
	)
	if err != nil {
		t.Fatalf("CLI proposal failed strict V2 validation: %v", err)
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

	if len(response.Questions) != 1 {
		t.Fatalf(
			"questions = %d, want 1",
			len(response.Questions),
		)
	}

	if len(response.Plan.Actions) != 4 {
		t.Fatalf(
			"shared action pool = %d, want 4",
			len(response.Plan.Actions),
		)
	}

	if len(response.Plan.Routes) != 2 {
		t.Fatalf(
			"routes = %d, want 2",
			len(response.Plan.Routes),
		)
	}

	if response.Plan.Routes[0].Kind !=
		semantic.EvaluationRoutePrimaryV2 {
		t.Fatal("first route must be primary")
	}

	if response.Plan.Routes[1].Kind !=
		semantic.EvaluationRouteAlternativeV2 {
		t.Fatal("second route must be an alternative")
	}

	actions := make(
		map[string]semantic.EvaluationActionV2,
		len(response.Plan.Actions),
	)

	for _, action := range response.Plan.Actions {
		if _, exists := actions[action.ID]; exists {
			t.Fatalf("duplicate shared action: %s", action.ID)
		}

		actions[action.ID] = action
	}

	shared, ok := actions["action_001"]
	if !ok {
		t.Fatal("shared registration preparation is missing")
	}

	if len(shared.GoalRefs) != 2 {
		t.Fatal("shared registration action must support both goals")
	}

	for _, route := range response.Plan.Routes {
		selected := make(map[string]bool)

		for _, actionID := range route.ActionIDs {
			if selected[actionID] {
				t.Fatalf(
					"route %s duplicates action %s",
					route.ID,
					actionID,
				)
			}

			selected[actionID] = true

			if _, ok := actions[actionID]; !ok {
				t.Fatalf(
					"route %s references unknown action %s",
					route.ID,
					actionID,
				)
			}
		}

		if !selected["action_001"] ||
			!selected["action_004"] {
			t.Fatalf(
				"route %s omitted shared work",
				route.ID,
			)
		}

		for actionID := range selected {
			for _, predecessor := range actions[actionID].After {
				if !selected[predecessor] {
					t.Fatalf(
						"route %s omitted prerequisite %s",
						route.ID,
						predecessor,
					)
				}
			}
		}
	}

	if actions["action_004"].Effort.LikelyMinutes != 0 {
		t.Fatal("unknown monitoring effort was replaced with an invented estimate")
	}

	if actions["action_003"].Cost.State !=
		semantic.EvaluationCostNoSpendV2 {
		t.Fatal("fixture cost state was not preserved")
	}

	if stderr.Len() != 0 {
		t.Fatalf(
			"offline fixture produced unexpected stderr: %s",
			stderr.String(),
		)
	}
}

func TestAIProviderPreviewV2FixtureGeneratorIsSingleUse(
	t *testing.T,
) {
	request, err := semantic.NewEvaluationRequestV2(
		newAIProviderPreviewV2Input(),
	)
	if err != nil {
		t.Fatal(err)
	}

	generator := &aiProviderPreviewV2FixtureGenerator{
		request: request,
	}

	invocation := semantic.JSONInvocation{
		Instructions:   "Synthetic fixture instructions",
		RequestJSON:    request.JSON(),
		RequestDigest:  request.DigestHex(),
		MaxOutputBytes: semantic.MaxResponseBytes,
		ResponseSchema: semantic.JSONResponseSchemaEvaluationV2,
	}

	raw, err := generator.Generate(
		context.Background(),
		invocation,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(raw) == 0 {
		t.Fatal("fixture generated an empty response")
	}

	_, err = generator.Generate(
		context.Background(),
		invocation,
	)

	if !errors.Is(err, semantic.ErrProviderRequestUsed) {
		t.Fatalf(
			"second invocation error = %v, want ErrProviderRequestUsed",
			err,
		)
	}
}

func TestAIProviderPreviewV2FixtureGeneratorRejectsWrongDigest(
	t *testing.T,
) {
	request, err := semantic.NewEvaluationRequestV2(
		newAIProviderPreviewV2Input(),
	)
	if err != nil {
		t.Fatal(err)
	}

	generator := &aiProviderPreviewV2FixtureGenerator{
		request: request,
	}

	_, err = generator.Generate(
		context.Background(),
		semantic.JSONInvocation{
			Instructions:   "Synthetic fixture instructions",
			RequestJSON:    request.JSON(),
			RequestDigest:  strings.Repeat("0", 64),
			MaxOutputBytes: semantic.MaxResponseBytes,
			ResponseSchema: semantic.JSONResponseSchemaEvaluationV2,
		},
	)

	if !errors.Is(err, semantic.ErrInvalidRequest) {
		t.Fatalf(
			"invalid digest error = %v, want ErrInvalidRequest",
			err,
		)
	}

	if generator.used {
		t.Fatal("invalid invocation consumed the fixture attempt")
	}
}

func TestAIProviderPreviewV2FixtureGeneratorHonorsCancellation(
	t *testing.T,
) {
	request, err := semantic.NewEvaluationRequestV2(
		newAIProviderPreviewV2Input(),
	)
	if err != nil {
		t.Fatal(err)
	}

	generator := &aiProviderPreviewV2FixtureGenerator{
		request: request,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = generator.Generate(
		ctx,
		semantic.JSONInvocation{},
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"error = %v, want context.Canceled",
			err,
		)
	}

	if generator.used {
		t.Fatal("cancelled invocation consumed the fixture attempt")
	}
}

func TestAIProviderPreviewV2ResultRejectsNonReadOnlyResult(
	t *testing.T,
) {
	var stdout bytes.Buffer

	err := printAIProviderPreviewV2Result(
		&stdout,
		app.AIObjectiveEvaluationV2Result{
			Status:   app.AIObjectiveEvaluationV2Ready,
			ReadOnly: false,
		},
	)

	if err == nil {
		t.Fatal("expected read-only contract violation")
	}

	if stdout.Len() != 0 {
		t.Fatal("invalid result must not be emitted")
	}
}

func TestAIProviderPreviewV2ResultRejectsMissingProposal(
	t *testing.T,
) {
	var stdout bytes.Buffer

	err := printAIProviderPreviewV2Result(
		&stdout,
		app.AIObjectiveEvaluationV2Result{
			Status:   app.AIObjectiveEvaluationV2Ready,
			ReadOnly: true,
			Response: nil,
		},
	)

	if err == nil {
		t.Fatal("ready evaluation without proposal was accepted")
	}

	if stdout.Len() != 0 {
		t.Fatal("inconsistent result must not be emitted")
	}
}

func TestAIProviderPreviewV2ResultReportsFailureWithoutProposal(
	t *testing.T,
) {
	var stdout bytes.Buffer

	err := printAIProviderPreviewV2Result(
		&stdout,
		app.AIObjectiveEvaluationV2Result{
			Status:        app.AIObjectiveEvaluationV2Failed,
			Provider:      app.AIProviderAuto,
			RequestDigest: strings.Repeat("a", 64),
			ReadOnly:      true,
			Failure: &app.AIReviewFailure{
				Code:    "no_configured_providers",
				Message: "No configured provider is available.",
			},
			ProviderAttempts: []app.AIProviderAttempt{},
		},
	)

	if err == nil {
		t.Fatal("failed evaluation must return an error")
	}

	var result aiProviderPreviewV2Output

	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if result.Status != app.AIObjectiveEvaluationV2Failed {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	if result.Failure == nil ||
		result.Failure.Code != "no_configured_providers" {
		t.Fatalf("unexpected failure: %+v", result.Failure)
	}

	if result.Proposal != nil {
		t.Fatal("failed evaluation must not contain a proposal")
	}
}
