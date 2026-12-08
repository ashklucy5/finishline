package rules

import (
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type EvaluationStatus string

const (
	EvaluationApplied          EvaluationStatus = "applied"
	EvaluationNotApplicable    EvaluationStatus = "not_applicable"
	EvaluationNeedsInformation EvaluationStatus = "needs_information"
)

type Output struct {
	FactKey string           `json:"fact_key"`
	Value   facts.Value      `json:"-"`
	Status  facts.FactStatus `json:"status"`
}

type Reason struct {
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	FactKeys []string `json:"fact_keys,omitempty"`
}

type Evaluation struct {
	Outputs []Output `json:"-"`
	Reasons []Reason `json:"reasons"`
}

// Evaluator must be deterministic and side-effect free for identical inputs
// and the same immutable rule version. It must not mutate canonical data.
type Evaluator func(input RuleInput) (Evaluation, error)

type InputReference struct {
	FactKey  string           `json:"fact_key"`
	FactID   id.UUID          `json:"fact_id"`
	Status   facts.FactStatus `json:"status"`
	Evidence []facts.Evidence `json:"-"`
}

type Result struct {
	RuleID       string           `json:"rule_id"`
	RuleVersion  Version          `json:"rule_version"`
	Status       EvaluationStatus `json:"status"`
	Outputs      []Output         `json:"-"`
	Reasons      []Reason         `json:"reasons"`
	InputSources []InputReference `json:"input_sources"`
}

// Rule is an immutable definition paired with its deterministic evaluator.
type Rule struct {
	definition Definition
	evaluator  Evaluator
}

func NewRule(
	definition Definition,
	evaluator Evaluator,
) (*Rule, error) {
	if evaluator == nil {
		return nil, ErrRuleEvaluatorRequired
	}

	validated, err := validateDefinition(definition)
	if err != nil {
		return nil, err
	}

	return &Rule{
		definition: validated,
		evaluator:  evaluator,
	}, nil
}

// Definition returns a deep copy of the validated rule definition.
func (rule *Rule) Definition() Definition {
	if rule == nil {
		return Definition{}
	}

	return cloneDefinition(rule.definition)
}

func (rule *Rule) ID() string {
	if rule == nil {
		return ""
	}

	return rule.definition.ID
}

func (rule *Rule) Version() Version {
	if rule == nil {
		return Version{}
	}

	return rule.definition.Version
}

// Evaluate validates input contracts, checks declarative preconditions,
// invokes the evaluator and validates every produced output and reason.
func (rule *Rule) Evaluate(input RuleInput) (Result, error) {
	if rule == nil || rule.evaluator == nil {
		return Result{}, ErrRuleEvaluatorRequired
	}

	result := Result{
		RuleID:      rule.definition.ID,
		RuleVersion: rule.definition.Version,
	}

	inputSpecs := make(
		map[string]InputSpec,
		len(rule.definition.Inputs),
	)

	for _, spec := range rule.definition.Inputs {
		inputSpecs[spec.FactKey] = spec
	}

	for _, item := range input.Facts() {
		if _, exists := inputSpecs[item.Key()]; !exists {
			return Result{}, fmt.Errorf(
				"%w: %s",
				ErrUnknownRuleInput,
				item.Key(),
			)
		}
	}

	for _, spec := range rule.definition.Inputs {
		item, exists := input.Fact(spec.FactKey)

		if !exists {
			if spec.Required {
				result.Status = EvaluationNeedsInformation

				result.Reasons = append(result.Reasons, Reason{
					Code: "missing_required_fact",
					Message: fmt.Sprintf(
						"Required fact %q is not available.",
						spec.FactKey,
					),
					FactKeys: []string{spec.FactKey},
				})
			}

			continue
		}

		if item.ValueType() != spec.ValueType {
			return Result{}, fmt.Errorf(
				"%w: %s has type %s, want %s",
				ErrRuleInputTypeMismatch,
				spec.FactKey,
				item.ValueType(),
				spec.ValueType,
			)
		}

		if !containsStatus(spec.AcceptedStatuses, item.Status()) {
			result.Status = EvaluationNeedsInformation

			result.Reasons = append(result.Reasons, Reason{
				Code: "input_status_not_accepted",
				Message: fmt.Sprintf(
					"Fact %q has status %q, which this rule does not accept.",
					spec.FactKey,
					item.Status(),
				),
				FactKeys: []string{spec.FactKey},
			})
		}
	}

	result.InputSources = buildInputReferences(input)

	if result.Status == EvaluationNeedsInformation {
		return result, nil
	}

	for _, condition := range rule.definition.Preconditions {
		item, exists := input.Fact(condition.FactKey)
		passed := false

		switch condition.Operator {
		case PreconditionFactPresent:
			passed = exists

		case PreconditionStatusIs:
			passed = exists &&
				item.Status() == condition.ExpectedStatus
		}

		if !passed {
			result.Status = EvaluationNotApplicable

			result.Reasons = append(result.Reasons, Reason{
				Code:     condition.Code,
				Message:  condition.Message,
				FactKeys: []string{condition.FactKey},
			})

			return result, nil
		}
	}

	evaluation, err := rule.evaluator(input)
	if err != nil {
		return Result{}, fmt.Errorf(
			"evaluate rule %s@%s: %w",
			rule.ID(),
			rule.Version(),
			err,
		)
	}

	if err := validateEvaluation(
		rule.definition,
		evaluation,
	); err != nil {
		return Result{}, err
	}

	result.Status = EvaluationApplied
	result.Outputs = cloneOutputs(evaluation.Outputs)
	result.Reasons = cloneReasons(evaluation.Reasons)

	return result, nil
}

func validateEvaluation(
	definition Definition,
	evaluation Evaluation,
) error {
	if len(evaluation.Reasons) == 0 {
		return ErrInvalidRuleReason
	}

	knownKeys := make(
		map[string]struct{},
		len(definition.Inputs)+len(definition.Outputs),
	)

	for _, spec := range definition.Inputs {
		knownKeys[spec.FactKey] = struct{}{}
	}

	outputSpecs := make(
		map[string]OutputSpec,
		len(definition.Outputs),
	)

	for _, spec := range definition.Outputs {
		knownKeys[spec.FactKey] = struct{}{}
		outputSpecs[spec.FactKey] = spec
	}

	for _, reason := range evaluation.Reasons {
		if !validReasonCode(reason.Code) ||
			strings.TrimSpace(reason.Message) == "" ||
			len([]rune(reason.Message)) > 1000 {
			return ErrInvalidRuleReason
		}

		seen := make(map[string]struct{}, len(reason.FactKeys))

		for _, key := range reason.FactKeys {
			if _, exists := knownKeys[key]; !exists {
				return fmt.Errorf(
					"%w: unknown fact key %s",
					ErrInvalidRuleReason,
					key,
				)
			}

			if _, exists := seen[key]; exists {
				return fmt.Errorf(
					"%w: duplicate fact key %s",
					ErrInvalidRuleReason,
					key,
				)
			}

			seen[key] = struct{}{}
		}
	}

	seenOutputs := make(
		map[string]struct{},
		len(evaluation.Outputs),
	)

	for _, output := range evaluation.Outputs {
		spec, exists := outputSpecs[output.FactKey]

		if !exists {
			return fmt.Errorf(
				"%w: undeclared output %s",
				ErrInvalidRuleOutput,
				output.FactKey,
			)
		}

		if _, exists := seenOutputs[output.FactKey]; exists {
			return fmt.Errorf(
				"%w: duplicate output %s",
				ErrInvalidRuleOutput,
				output.FactKey,
			)
		}

		seenOutputs[output.FactKey] = struct{}{}

		if !output.Status.IsValid() ||
			!containsStatus(spec.AllowedStatuses, output.Status) {
			return fmt.Errorf(
				"%w: unsupported status for %s",
				ErrInvalidRuleOutput,
				output.FactKey,
			)
		}

		if output.Status == facts.FactStatusUnknown {
			if output.Value.IsSet() {
				return fmt.Errorf(
					"%w: unknown output %s cannot contain a value",
					ErrInvalidRuleOutput,
					output.FactKey,
				)
			}
		} else if !output.Value.IsSet() ||
			output.Value.Type() != spec.ValueType {
			return fmt.Errorf(
				"%w: output %s must contain a %s value",
				ErrInvalidRuleOutput,
				output.FactKey,
				spec.ValueType,
			)
		}
	}

	for _, spec := range definition.Outputs {
		if spec.Required {
			if _, exists := seenOutputs[spec.FactKey]; !exists {
				return fmt.Errorf(
					"%w: %s",
					ErrMissingRuleOutput,
					spec.FactKey,
				)
			}
		}
	}

	return nil
}

func buildInputReferences(input RuleInput) []InputReference {
	items := input.Facts()
	result := make([]InputReference, 0, len(items))

	for _, item := range items {
		result = append(result, InputReference{
			FactKey:  item.Key(),
			FactID:   item.ID(),
			Status:   item.Status(),
			Evidence: item.Evidence(),
		})
	}

	return result
}

func cloneDefinition(definition Definition) Definition {
	cloned := definition

	cloned.Inputs = append(
		[]InputSpec(nil),
		definition.Inputs...,
	)

	for i := range cloned.Inputs {
		cloned.Inputs[i].AcceptedStatuses = append(
			[]facts.FactStatus(nil),
			definition.Inputs[i].AcceptedStatuses...,
		)
	}

	cloned.Preconditions = append(
		[]Precondition(nil),
		definition.Preconditions...,
	)

	cloned.Outputs = append(
		[]OutputSpec(nil),
		definition.Outputs...,
	)

	for i := range cloned.Outputs {
		cloned.Outputs[i].AllowedStatuses = append(
			[]facts.FactStatus(nil),
			definition.Outputs[i].AllowedStatuses...,
		)
	}

	return cloned
}

func cloneOutputs(outputs []Output) []Output {
	return append([]Output(nil), outputs...)
}

func cloneReasons(reasons []Reason) []Reason {
	result := append([]Reason(nil), reasons...)

	for i := range result {
		result[i].FactKeys = append(
			[]string(nil),
			reasons[i].FactKeys...,
		)
	}

	return result
}

func containsStatus(
	statuses []facts.FactStatus,
	target facts.FactStatus,
) bool {
	for _, status := range statuses {
		if status == target {
			return true
		}
	}

	return false
}
