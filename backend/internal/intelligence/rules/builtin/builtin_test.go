package builtin

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func testTime() time.Time {
	return time.Date(
		2026, time.December, 8,
		12, 0, 0, 0,
		time.UTC,
	)
}

func testFact(
	t *testing.T,
	key string,
	valueType facts.ValueType,
	status facts.FactStatus,
	value facts.Value,
) *facts.Fact {
	t.Helper()

	factID, err := id.NewUUIDv7At(testTime())
	if err != nil {
		t.Fatal(err)
	}

	var evidence []facts.Evidence
	unknownReason := ""

	if status == facts.FactStatusUnknown {
		unknownReason = "The value has not been established."
	} else {
		item, err := facts.NewEvidence(facts.EvidenceParams{
			Source: facts.EvidenceSourceUserInput,
		})
		if err != nil {
			t.Fatal(err)
		}

		evidence = []facts.Evidence{item}
	}

	result, err := facts.NewFact(factID, facts.FactParams{
		Key:           key,
		ValueType:     valueType,
		Status:        status,
		Value:         value,
		Evidence:      evidence,
		UnknownReason: unknownReason,
	}, testTime())

	if err != nil {
		t.Fatalf("create fact %s: %v", key, err)
	}

	return result
}

func stringFact(
	t *testing.T,
	key string,
	value string,
	status facts.FactStatus,
) *facts.Fact {
	t.Helper()

	v, err := facts.NewStringValue(value)
	if err != nil {
		t.Fatal(err)
	}

	return testFact(t, key, facts.ValueTypeString, status, v)
}

func integerFact(
	t *testing.T,
	key string,
	value int64,
) *facts.Fact {
	t.Helper()

	return testFact(
		t,
		key,
		facts.ValueTypeInteger,
		facts.FactStatusConfirmed,
		facts.NewIntegerValue(value),
	)
}

func unknownFact(
	t *testing.T,
	key string,
	valueType facts.ValueType,
) *facts.Fact {
	t.Helper()

	return testFact(
		t,
		key,
		valueType,
		facts.FactStatusUnknown,
		facts.Value{},
	)
}

func ruleInput(
	t *testing.T,
	items ...*facts.Fact,
) corerules.RuleInput {
	t.Helper()

	input, err := corerules.NewRuleInput(items...)
	if err != nil {
		t.Fatal(err)
	}

	return input
}

func findOutput(
	t *testing.T,
	result corerules.Result,
	key string,
) corerules.Output {
	t.Helper()

	for _, output := range result.Outputs {
		if output.FactKey == key {
			return output
		}
	}

	t.Fatalf("output %q not found", key)
	return corerules.Output{}
}

func TestFactCompletenessRule(t *testing.T) {
	rule, err := NewFactCompletenessRule(
		"facts.completeness.project_setup",
		corerules.Version{Major: 1},
		[]RequiredFact{
			{
				Key:       "project.title",
				ValueType: facts.ValueTypeString,
			},
			{
				Key:       "project.deadline",
				ValueType: facts.ValueTypeDate,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	title := stringFact(
		t,
		"project.title",
		"FINISHLINE",
		facts.FactStatusConfirmed,
	)

	deadlineValue, err := facts.NewDateValue(
		2026, time.December, 20,
	)
	if err != nil {
		t.Fatal(err)
	}

	deadlineID, err := id.NewUUIDv7At(testTime())
	if err != nil {
		t.Fatal(err)
	}

	deadlineEvidence, err := facts.NewEvidence(facts.EvidenceParams{
		Source: facts.EvidenceSourceUserInput,
	})
	if err != nil {
		t.Fatal(err)
	}

	deadline, err := facts.NewFact(deadlineID, facts.FactParams{
		Key:       "project.deadline",
		ValueType: facts.ValueTypeDate,
		Status:    facts.FactStatusEstimated,
		Value:     deadlineValue,
		Evidence:  []facts.Evidence{deadlineEvidence},
	}, testTime())
	if err != nil {
		t.Fatal(err)
	}

	result, err := rule.Evaluate(ruleInput(t, title, deadline))
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != corerules.EvaluationApplied {
		t.Fatalf("evaluation status = %s", result.Status)
	}

	complete := findOutput(t, result, FactCompletenessOutputKey)

	if value, ok := complete.Value.BooleanValue(); !ok || !value {
		t.Fatalf("completeness = %v, set = %v", value, ok)
	}

	missing := findOutput(t, result, FactMissingCountOutputKey)

	if value, ok := missing.Value.IntegerValue(); !ok || value != 0 {
		t.Fatalf("missing count = %d, set = %v", value, ok)
	}

	result, err = rule.Evaluate(ruleInput(t, title))
	if err != nil {
		t.Fatal(err)
	}

	complete = findOutput(t, result, FactCompletenessOutputKey)
	if value, ok := complete.Value.BooleanValue(); !ok || value {
		t.Fatalf("expected incomplete result, got %v", value)
	}

	missing = findOutput(t, result, FactMissingCountOutputKey)
	if value, ok := missing.Value.IntegerValue(); !ok || value != 1 {
		t.Fatalf("missing count = %d, want 1", value)
	}

	if len(result.Reasons) != 1 ||
		result.Reasons[0].Code != "required_fact_missing" {
		t.Fatal("missing fact explanation was not returned")
	}
}

func TestFactCompletenessRejectsUnknownAndInvalidConfiguration(t *testing.T) {
	rule, err := NewFactCompletenessRule(
		"facts.completeness.research",
		corerules.Version{Major: 1},
		[]RequiredFact{
			{
				Key:       "research.topic",
				ValueType: facts.ValueTypeString,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	unknown := unknownFact(
		t,
		"research.topic",
		facts.ValueTypeString,
	)

	result, err := rule.Evaluate(ruleInput(t, unknown))
	if err != nil {
		t.Fatal(err)
	}

	complete := findOutput(t, result, FactCompletenessOutputKey)

	if value, ok := complete.Value.BooleanValue(); !ok || value {
		t.Fatal("unknown fact was incorrectly treated as complete")
	}

	if _, err := NewFactCompletenessRule(
		"facts.completeness.empty",
		corerules.Version{Major: 1},
		nil,
	); !errors.Is(err, ErrInvalidRequiredFact) {
		t.Fatalf("empty requirements error = %v", err)
	}

	if _, err := NewFactCompletenessRule(
		"facts.completeness.unknown",
		corerules.Version{Major: 1},
		[]RequiredFact{
			{
				Key:              "research.topic",
				ValueType:        facts.ValueTypeString,
				AcceptedStatuses: []facts.FactStatus{facts.FactStatusUnknown},
			},
		},
	); !errors.Is(err, ErrInvalidRequiredFact) {
		t.Fatalf("unknown accepted status error = %v", err)
	}
}

func TestEvidenceSuitabilityRule(t *testing.T) {
	rule, err := NewEvidenceSuitabilityRule(
		"evidence.suitability.research",
		corerules.Version{Major: 1},
		EvidencePolicy{
			FactKey:         "research.topic",
			ValueType:       facts.ValueTypeString,
			MinimumEvidence: 1,
			AcceptedSources: []facts.EvidenceSource{
				facts.EvidenceSourceUserInput,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	item := stringFact(
		t,
		"research.topic",
		"Research on energy storage",
		facts.FactStatusConfirmed,
	)

	result, err := rule.Evaluate(ruleInput(t, item))
	if err != nil {
		t.Fatal(err)
	}

	output := findOutput(t, result, EvidenceSuitabilityOutputKey)

	if value, ok := output.Value.BooleanValue(); !ok || !value {
		t.Fatal("valid user-input evidence was rejected")
	}

	unknown := unknownFact(
		t,
		"research.topic",
		facts.ValueTypeString,
	)

	result, err = rule.Evaluate(ruleInput(t, unknown))
	if err != nil {
		t.Fatal(err)
	}

	output = findOutput(t, result, EvidenceSuitabilityOutputKey)

	if value, ok := output.Value.BooleanValue(); !ok || value {
		t.Fatal("unknown fact incorrectly passed evidence suitability")
	}
}

func TestEvidenceSuitabilityRejectsDisallowedSources(t *testing.T) {
	rule, err := NewEvidenceSuitabilityRule(
		"evidence.suitability.external_only",
		corerules.Version{Major: 1},
		EvidencePolicy{
			FactKey:         "research.topic",
			ValueType:       facts.ValueTypeString,
			MinimumEvidence: 1,
			AcceptedSources: []facts.EvidenceSource{
				facts.EvidenceSourceExternalSource,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	item := stringFact(
		t,
		"research.topic",
		"Research on energy storage",
		facts.FactStatusConfirmed,
	)

	result, err := rule.Evaluate(ruleInput(t, item))
	if err != nil {
		t.Fatal(err)
	}

	output := findOutput(t, result, EvidenceSuitabilityOutputKey)

	if value, ok := output.Value.BooleanValue(); !ok || value {
		t.Fatal("disallowed evidence source was accepted")
	}

	if _, err := NewEvidenceSuitabilityRule(
		"evidence.suitability.invalid",
		corerules.Version{Major: 1},
		EvidencePolicy{
			FactKey:         "research.topic",
			ValueType:       facts.ValueTypeString,
			MinimumEvidence: 0,
		},
	); !errors.Is(err, ErrInvalidEvidencePolicy) {
		t.Fatalf("invalid evidence policy error = %v", err)
	}
}

func TestDeadlineClassificationDoesNotGuess(t *testing.T) {
	rule, err := NewDeadlineClassificationRule()
	if err != nil {
		t.Fatal(err)
	}

	result, err := rule.Evaluate(ruleInput(t))
	if err != nil {
		t.Fatal(err)
	}

	output := findOutput(t, result, DeadlineClassificationKey)

	if output.Status != facts.FactStatusUnknown ||
		output.Value.IsSet() {
		t.Fatal("missing deadline type was incorrectly classified")
	}

	hard := stringFact(
		t,
		DeadlineExplicitTypeInputKey,
		DeadlineKindHard,
		facts.FactStatusConfirmed,
	)

	result, err = rule.Evaluate(ruleInput(t, hard))
	if err != nil {
		t.Fatal(err)
	}

	output = findOutput(t, result, DeadlineClassificationKey)

	value, ok := output.Value.StringValue()

	if !ok ||
		value != DeadlineKindHard ||
		output.Status != facts.FactStatusConfirmed {
		t.Fatal("explicit hard deadline was not preserved")
	}

	flexible := stringFact(
		t,
		DeadlineExplicitTypeInputKey,
		DeadlineKindFlexible,
		facts.FactStatusEstimated,
	)

	result, err = rule.Evaluate(ruleInput(t, flexible))
	if err != nil {
		t.Fatal(err)
	}

	output = findOutput(t, result, DeadlineClassificationKey)

	value, ok = output.Value.StringValue()

	if !ok ||
		value != DeadlineKindFlexible ||
		output.Status != facts.FactStatusEstimated {
		t.Fatal("estimated flexible deadline was incorrectly promoted to confirmed")
	}
}

func TestDeadlineClassificationRejectsUnsupportedLabel(t *testing.T) {
	rule, err := NewDeadlineClassificationRule()
	if err != nil {
		t.Fatal(err)
	}

	input := stringFact(
		t,
		DeadlineExplicitTypeInputKey,
		"probably flexible",
		facts.FactStatusConfirmed,
	)

	result, err := rule.Evaluate(ruleInput(t, input))
	if err != nil {
		t.Fatal(err)
	}

	output := findOutput(t, result, DeadlineClassificationKey)

	if output.Status != facts.FactStatusUnknown ||
		output.Value.IsSet() {
		t.Fatal("unsupported classification was accepted as a known value")
	}
}

func durationRangeInput(
	t *testing.T,
	minimum *int64,
	likely *int64,
	maximum *int64,
) corerules.RuleInput {
	t.Helper()

	items := make([]*facts.Fact, 0, 3)

	values := []struct {
		key   string
		value *int64
	}{
		{DurationMinimumMinutesKey, minimum},
		{DurationLikelyMinutesKey, likely},
		{DurationMaximumMinutesKey, maximum},
	}

	for _, item := range values {
		if item.value != nil {
			items = append(
				items,
				integerFact(t, item.key, *item.value),
			)
		}
	}

	return ruleInput(t, items...)
}

func int64Pointer(value int64) *int64 {
	return &value
}

func TestDurationEstimateValidation(t *testing.T) {
	rule, err := NewDurationEstimateValidationRule()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		minimum    *int64
		likely     *int64
		maximum    *int64
		wantValid  bool
		wantStatus facts.FactStatus
		wantReason string
	}{
		{
			name:       "complete valid range",
			minimum:    int64Pointer(30),
			likely:     int64Pointer(60),
			maximum:    int64Pointer(90),
			wantValid:  true,
			wantStatus: facts.FactStatusConfirmed,
			wantReason: "duration_range_valid",
		},
		{
			name:       "zero values",
			minimum:    int64Pointer(0),
			likely:     int64Pointer(0),
			maximum:    int64Pointer(0),
			wantValid:  true,
			wantStatus: facts.FactStatusConfirmed,
			wantReason: "duration_range_valid",
		},
		{
			name:       "legacy likely only",
			likely:     int64Pointer(45),
			wantValid:  true,
			wantStatus: facts.FactStatusConfirmed,
			wantReason: "duration_likely_only_valid",
		},
		{
			name:       "negative likely",
			likely:     int64Pointer(-1),
			wantValid:  false,
			wantStatus: facts.FactStatusConfirmed,
			wantReason: "duration_negative",
		},
		{
			name:       "minimum exceeds likely",
			minimum:    int64Pointer(80),
			likely:     int64Pointer(60),
			maximum:    int64Pointer(100),
			wantValid:  false,
			wantStatus: facts.FactStatusConfirmed,
			wantReason: "duration_minimum_exceeds_likely",
		},
		{
			name:       "likely exceeds maximum",
			minimum:    int64Pointer(30),
			likely:     int64Pointer(100),
			maximum:    int64Pointer(90),
			wantValid:  false,
			wantStatus: facts.FactStatusConfirmed,
			wantReason: "duration_likely_exceeds_maximum",
		},
		{
			name:       "incomplete range",
			minimum:    int64Pointer(30),
			likely:     int64Pointer(60),
			wantValid:  false,
			wantStatus: facts.FactStatusConfirmed,
			wantReason: "duration_range_incomplete",
		},
		{
			name:       "no estimate",
			wantValid:  false,
			wantStatus: facts.FactStatusUnknown,
			wantReason: "duration_estimate_missing",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := rule.Evaluate(durationRangeInput(
				t,
				test.minimum,
				test.likely,
				test.maximum,
			))
			if err != nil {
				t.Fatal(err)
			}

			output := findOutput(t, result, DurationRangeValidKey)

			if output.Status != test.wantStatus {
				t.Fatalf(
					"status = %s, want %s",
					output.Status,
					test.wantStatus,
				)
			}

			if output.Status == facts.FactStatusUnknown {
				if output.Value.IsSet() {
					t.Fatal("unknown validation result contains a value")
				}
			} else {
				value, ok := output.Value.BooleanValue()

				if !ok || value != test.wantValid {
					t.Fatalf(
						"valid = %v, set = %v, want %v",
						value,
						ok,
						test.wantValid,
					)
				}
			}

			if len(result.Reasons) != 1 ||
				result.Reasons[0].Code != test.wantReason {
				t.Fatalf("unexpected reasons: %+v", result.Reasons)
			}
		})
	}
}

func TestDurationEstimateUnknownInputRemainsUnknown(t *testing.T) {
	rule, err := NewDurationEstimateValidationRule()
	if err != nil {
		t.Fatal(err)
	}

	unknown := unknownFact(
		t,
		DurationMinimumMinutesKey,
		facts.ValueTypeInteger,
	)

	likely := integerFact(
		t,
		DurationLikelyMinutesKey,
		60,
	)

	maximum := integerFact(
		t,
		DurationMaximumMinutesKey,
		90,
	)

	result, err := rule.Evaluate(ruleInput(t, unknown, likely, maximum))
	if err != nil {
		t.Fatal(err)
	}

	output := findOutput(t, result, DurationRangeValidKey)

	if output.Status != facts.FactStatusUnknown ||
		output.Value.IsSet() {
		t.Fatal("unknown duration boundary was treated as a known value")
	}
}

func TestTaskPriorityValidation(t *testing.T) {
	rule, err := NewTaskPriorityValidationRule()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		value     int64
		wantValid bool
	}{
		{"minimum", 1, true},
		{"maximum", 5, true},
		{"middle", 3, true},
		{"below range", 0, false},
		{"above range", 6, false},
		{"negative", -1, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := ruleInput(
				t,
				integerFact(t, TaskPriorityInputKey, test.value),
			)

			result, err := rule.Evaluate(input)
			if err != nil {
				t.Fatal(err)
			}

			output := findOutput(t, result, TaskPriorityValidKey)

			if output.Status != facts.FactStatusConfirmed {
				t.Fatalf("status = %s", output.Status)
			}

			value, ok := output.Value.BooleanValue()

			if !ok || value != test.wantValid {
				t.Fatalf(
					"valid = %v, set = %v, want %v",
					value,
					ok,
					test.wantValid,
				)
			}
		})
	}
}

func TestTaskPriorityUnknownRemainsUnknown(t *testing.T) {
	rule, err := NewTaskPriorityValidationRule()
	if err != nil {
		t.Fatal(err)
	}

	result, err := rule.Evaluate(ruleInput(t))
	if err != nil {
		t.Fatal(err)
	}

	output := findOutput(t, result, TaskPriorityValidKey)

	if output.Status != facts.FactStatusUnknown ||
		output.Value.IsSet() {
		t.Fatal("missing priority was incorrectly classified")
	}
}

func TestNewCoreRegistry(t *testing.T) {
	registry, err := NewCoreRegistry()
	if err != nil {
		t.Fatal(err)
	}

	if registry.Count() != 3 {
		t.Fatalf("core rule count = %d, want 3", registry.Count())
	}

	expected := []string{
		"deadline.classification.explicit",
		"task.duration.range.validate",
		"task.priority.validate",
	}

	for _, ruleID := range expected {
		rule, err := registry.Latest(ruleID)
		if err != nil {
			t.Fatalf("core rule %s missing: %v", ruleID, err)
		}

		if rule.Version().Compare(corerules.Version{Major: 1}) != 0 {
			t.Fatalf("unexpected version for %s", ruleID)
		}
	}
}
