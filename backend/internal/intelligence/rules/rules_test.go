package rules

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func ruleNow() time.Time {
	return time.Date(
		2026, time.December, 8,
		12, 0, 0, 0,
		time.UTC,
	)
}

func makeFact(
	t *testing.T,
	key string,
	status facts.FactStatus,
	value facts.Value,
) *facts.Fact {
	t.Helper()

	uid, err := id.NewUUIDv7At(ruleNow())
	if err != nil {
		t.Fatal(err)
	}

	var evidence []facts.Evidence

	if status != facts.FactStatusUnknown {
		ev, err := facts.NewEvidence(facts.EvidenceParams{
			Source: facts.EvidenceSourceUserInput,
		})
		if err != nil {
			t.Fatal(err)
		}

		evidence = []facts.Evidence{ev}
	}

	item, err := facts.NewFact(uid, facts.FactParams{
		Key:       key,
		ValueType: value.Type(),
		Status:    status,
		Value:     value,
		Evidence:  evidence,
		UnknownReason: func() string {
			if status == facts.FactStatusUnknown {
				return "not established"
			}
			return ""
		}(),
	}, ruleNow())

	if err != nil {
		t.Fatal(err)
	}

	return item
}

func testRule(
	t *testing.T,
	version Version,
	evaluator Evaluator,
) *Rule {
	t.Helper()

	definition := Definition{
		ID:          "deadline.classification",
		Version:     version,
		Name:        "Deadline classification",
		Description: "Classifies a deadline from supported evidence.",
		Inputs: []InputSpec{
			{
				FactKey:   "deadline.description",
				ValueType: facts.ValueTypeString,
				Required:  true,
				AcceptedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
					facts.FactStatusEstimated,
					facts.FactStatusUnknown,
				},
			},
		},
		Preconditions: []Precondition{
			{
				Code:           "deadline_description_confirmed",
				FactKey:        "deadline.description",
				Operator:       PreconditionStatusIs,
				ExpectedStatus: facts.FactStatusConfirmed,
				Message:        "A confirmed deadline description is required.",
			},
		},
		Outputs: []OutputSpec{
			{
				FactKey:   "deadline.kind",
				ValueType: facts.ValueTypeString,
				Required:  true,
				AllowedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
					facts.FactStatusEstimated,
				},
			},
		},
	}

	rule, err := NewRule(definition, evaluator)
	if err != nil {
		t.Fatal(err)
	}

	return rule
}

func classifyEvaluator(input RuleInput) (Evaluation, error) {
	fact, ok := input.Fact("deadline.description")
	if !ok {
		return Evaluation{}, fmt.Errorf("missing deadline description")
	}

	_, ok = fact.Value().StringValue()
	if !ok {
		return Evaluation{}, fmt.Errorf("deadline description is not a string")
	}

	value, err := facts.NewStringValue("hard")
	if err != nil {
		return Evaluation{}, err
	}

	return Evaluation{
		Outputs: []Output{
			{
				FactKey: "deadline.kind",
				Value:   value,
				Status:  facts.FactStatusEstimated,
			},
		},
		Reasons: []Reason{
			{
				Code:    "deadline_classified_from_description",
				Message: "The deadline classification was derived from the supplied description.",
				FactKeys: []string{
					"deadline.description",
					"deadline.kind",
				},
			},
		},
	}, nil
}

func TestRuleEvaluationAppliedAndTraceable(t *testing.T) {
	value, _ := facts.NewStringValue(
		"The university submission cutoff is 12 December.",
	)

	inputFact := makeFact(
		t,
		"deadline.description",
		facts.FactStatusConfirmed,
		value,
	)

	input, err := NewRuleInput(inputFact)
	if err != nil {
		t.Fatal(err)
	}

	rule := testRule(t, Version{Major: 1}, classifyEvaluator)

	result, err := rule.Evaluate(input)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != EvaluationApplied {
		t.Fatalf("status = %s", result.Status)
	}

	if len(result.Outputs) != 1 ||
		result.Outputs[0].FactKey != "deadline.kind" {
		t.Fatal("expected one deadline.kind output")
	}

	if len(result.Reasons) != 1 ||
		len(result.InputSources) != 1 {
		t.Fatal("expected explanation and input provenance")
	}

	if result.InputSources[0].FactID != inputFact.ID() ||
		result.InputSources[0].FactKey != inputFact.Key() {
		t.Fatal("input provenance not preserved")
	}
}

func TestRuleMissingRequiredInputNeedsInformation(t *testing.T) {
	called := false

	rule := testRule(
		t,
		Version{Major: 1},
		func(RuleInput) (Evaluation, error) {
			called = true
			return classifyEvaluator(RuleInput{})
		},
	)

	result, err := rule.Evaluate(RuleInput{})
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != EvaluationNeedsInformation {
		t.Fatalf("status = %s", result.Status)
	}

	if called {
		t.Fatal("evaluator ran without required input")
	}

	if len(result.Reasons) != 1 ||
		result.Reasons[0].Code != "missing_required_fact" {
		t.Fatal("missing-input reason not returned")
	}
}

func TestRuleFailedPreconditionIsNotApplicable(t *testing.T) {
	value, _ := facts.NewStringValue(
		"Likely around mid-December",
	)

	inputFact := makeFact(
		t,
		"deadline.description",
		facts.FactStatusEstimated,
		value,
	)

	input, err := NewRuleInput(inputFact)
	if err != nil {
		t.Fatal(err)
	}

	called := false

	rule := testRule(
		t,
		Version{Major: 1},
		func(RuleInput) (Evaluation, error) {
			called = true
			return classifyEvaluator(input)
		},
	)

	result, err := rule.Evaluate(input)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != EvaluationNotApplicable {
		t.Fatalf("status = %s", result.Status)
	}

	if called {
		t.Fatal("evaluator ran despite failed precondition")
	}
}

func TestRuleRejectsUnknownInputAndTypeMismatch(t *testing.T) {
	rule := testRule(t, Version{Major: 1}, classifyEvaluator)

	unknownValue, _ := facts.NewStringValue("extra")

	unknown := makeFact(
		t,
		"project.title",
		facts.FactStatusConfirmed,
		unknownValue,
	)

	input, err := NewRuleInput(unknown)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := rule.Evaluate(input); !errors.Is(err, ErrUnknownRuleInput) {
		t.Fatalf("unknown input error = %v", err)
	}

	wrongType, _ := facts.NewStringValue("wrong declared type")

	wrongFact := makeFact(
		t,
		"deadline.description",
		facts.FactStatusConfirmed,
		wrongType,
	)

	input, err = NewRuleInput(wrongFact)
	if err != nil {
		t.Fatal(err)
	}

	definition := rule.Definition()
	definition.Inputs[0].ValueType = facts.ValueTypeInteger

	integerRule, err := NewRule(definition, classifyEvaluator)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := integerRule.Evaluate(input); !errors.Is(err, ErrRuleInputTypeMismatch) {
		t.Fatalf("type mismatch error = %v", err)
	}
}

func TestRuleRejectsInvalidEvaluatorOutputs(t *testing.T) {
	value, _ := facts.NewStringValue("description")

	inputFact := makeFact(
		t,
		"deadline.description",
		facts.FactStatusConfirmed,
		value,
	)

	input, err := NewRuleInput(inputFact)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		evaluation Evaluation
		want       error
	}{
		{
			name: "missing required output",
			evaluation: Evaluation{
				Reasons: []Reason{
					{Code: "checked", Message: "Checked."},
				},
			},
			want: ErrMissingRuleOutput,
		},
		{
			name: "unknown output",
			evaluation: Evaluation{
				Outputs: []Output{
					{
						FactKey: "other.key",
						Value:   value,
						Status:  facts.FactStatusConfirmed,
					},
				},
				Reasons: []Reason{
					{Code: "checked", Message: "Checked."},
				},
			},
			want: ErrInvalidRuleOutput,
		},
		{
			name: "missing explanation",
			evaluation: Evaluation{
				Outputs: []Output{
					{
						FactKey: "deadline.kind",
						Value:   value,
						Status:  facts.FactStatusConfirmed,
					},
				},
			},
			want: ErrInvalidRuleReason,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rule := testRule(
				t,
				Version{Major: 1},
				func(RuleInput) (Evaluation, error) {
					return test.evaluation, nil
				},
			)

			if _, err := rule.Evaluate(input); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestRegistryPreservesVersionsAndRejectsDuplicates(t *testing.T) {
	registry := NewRegistry()

	first := testRule(
		t,
		Version{Major: 1},
		classifyEvaluator,
	)

	second := testRule(
		t,
		Version{Major: 1, Minor: 1},
		classifyEvaluator,
	)

	if err := registry.Register(first); err != nil {
		t.Fatal(err)
	}

	if err := registry.Register(first); !errors.Is(err, ErrDuplicateRule) {
		t.Fatalf("duplicate registration error = %v", err)
	}

	if err := registry.Register(second); err != nil {
		t.Fatal(err)
	}

	if registry.Count() != 2 {
		t.Fatalf("count = %d", registry.Count())
	}

	latest, err := registry.Latest(first.ID())
	if err != nil {
		t.Fatal(err)
	}

	if latest.Version().Compare(second.Version()) != 0 {
		t.Fatal("latest returned wrong version")
	}

	found, err := registry.Get(first.ID(), first.Version())
	if err != nil {
		t.Fatal(err)
	}

	if found.Version().Compare(first.Version()) != 0 {
		t.Fatal("exact version lookup returned wrong version")
	}

	if len(registry.List()) != 2 {
		t.Fatal("list did not return both versions")
	}

	if _, err := registry.Latest("unknown.rule"); !errors.Is(err, ErrRuleNotFound) {
		t.Fatalf("not found error = %v", err)
	}
}

func TestRegistryConcurrentRegistrationAndListing(t *testing.T) {
	registry := NewRegistry()

	const count = 20

	var wait sync.WaitGroup

	for i := 0; i < count; i++ {
		wait.Add(1)

		go func(index int) {
			defer wait.Done()

			ruleID := fmt.Sprintf("sample.rule_%d", index)

			rule, err := NewRule(
				Definition{
					ID:      ruleID,
					Version: Version{Major: 1},
					Name:    "Sample",
					Outputs: []OutputSpec{
						{
							FactKey:   "sample.output",
							ValueType: facts.ValueTypeString,
							Required:  true,
						},
					},
				},
				func(RuleInput) (Evaluation, error) {
					return Evaluation{}, nil
				},
			)

			if err != nil {
				t.Errorf("create rule: %v", err)
				return
			}

			if err := registry.Register(rule); err != nil {
				t.Errorf("register rule: %v", err)
			}

			_ = registry.List()
		}(i)
	}

	wait.Wait()

	if registry.Count() != count {
		t.Fatalf("count = %d, want %d", registry.Count(), count)
	}
}

func TestRuleUnacceptedInputStatusNeedsInformation(t *testing.T) {
	value, _ := facts.NewStringValue(
		"Likely around mid-December",
	)

	inputFact := makeFact(
		t,
		"deadline.description",
		facts.FactStatusEstimated,
		value,
	)

	input, err := NewRuleInput(inputFact)
	if err != nil {
		t.Fatal(err)
	}

	definition := Definition{
		ID:      "deadline.confirmed_only",
		Version: Version{Major: 1},
		Name:    "Confirmed deadline only",
		Inputs: []InputSpec{
			{
				FactKey:          "deadline.description",
				ValueType:        facts.ValueTypeString,
				Required:         true,
				AcceptedStatuses: []facts.FactStatus{facts.FactStatusConfirmed},
			},
		},
		Outputs: []OutputSpec{
			{
				FactKey:   "deadline.kind",
				ValueType: facts.ValueTypeString,
				Required:  true,
			},
		},
	}

	rule, err := NewRule(definition, classifyEvaluator)
	if err != nil {
		t.Fatal(err)
	}

	result, err := rule.Evaluate(input)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != EvaluationNeedsInformation {
		t.Fatalf("status = %s, want needs_information", result.Status)
	}

	if len(result.Reasons) != 1 ||
		result.Reasons[0].Code != "input_status_not_accepted" {
		t.Fatal("expected input_status_not_accepted reason")
	}
}

func TestRuleDefinitionRejectsContradictoryPrecondition(t *testing.T) {
	definition := Definition{
		ID:      "deadline.contradictory",
		Version: Version{Major: 1},
		Name:    "Contradictory rule",
		Inputs: []InputSpec{
			{
				FactKey:          "deadline.description",
				ValueType:        facts.ValueTypeString,
				Required:         true,
				AcceptedStatuses: []facts.FactStatus{facts.FactStatusEstimated},
			},
		},
		Preconditions: []Precondition{
			{
				Code:           "requires_confirmed",
				FactKey:        "deadline.description",
				Operator:       PreconditionStatusIs,
				ExpectedStatus: facts.FactStatusConfirmed,
				Message:        "A confirmed fact is required.",
			},
		},
		Outputs: []OutputSpec{
			{
				FactKey:   "deadline.kind",
				ValueType: facts.ValueTypeString,
				Required:  true,
			},
		},
	}

	_, err := NewRule(definition, classifyEvaluator)
	if !errors.Is(err, ErrInvalidRulePrecondition) {
		t.Fatalf("error = %v, want invalid precondition", err)
	}
}
