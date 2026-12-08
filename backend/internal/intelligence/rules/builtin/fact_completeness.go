package builtin

import (
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const (
	FactCompletenessOutputKey = "analysis.facts.complete"
	FactMissingCountOutputKey = "analysis.facts.missing_count"
)

type RequiredFact struct {
	Key              string
	ValueType        facts.ValueType
	AcceptedStatuses []facts.FactStatus
}

func NewFactCompletenessRule(
	ruleID string,
	version corerules.Version,
	required []RequiredFact,
) (*corerules.Rule, error) {
	if len(required) == 0 || len(required) > 256 {
		return nil, ErrInvalidRequiredFact
	}

	normalized := make([]RequiredFact, len(required))
	inputs := make([]corerules.InputSpec, 0, len(required))
	seen := make(map[string]struct{}, len(required))

	for i, requirement := range required {
		requirement.Key = strings.TrimSpace(requirement.Key)

		if requirement.Key == "" || !requirement.ValueType.IsValid() {
			return nil, fmt.Errorf(
				"%w: key %q or value type",
				ErrInvalidRequiredFact,
				requirement.Key,
			)
		}

		if _, exists := seen[requirement.Key]; exists {
			return nil, fmt.Errorf(
				"%w: duplicate key %s",
				ErrInvalidRequiredFact,
				requirement.Key,
			)
		}

		seen[requirement.Key] = struct{}{}

		if len(requirement.AcceptedStatuses) == 0 {
			requirement.AcceptedStatuses = []facts.FactStatus{
				facts.FactStatusConfirmed,
				facts.FactStatusEstimated,
			}
		} else {
			requirement.AcceptedStatuses = append(
				[]facts.FactStatus(nil),
				requirement.AcceptedStatuses...,
			)
		}

		if err := validateCompletenessStatuses(
			requirement.AcceptedStatuses,
		); err != nil {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrInvalidRequiredFact,
				requirement.Key,
			)
		}

		normalized[i] = requirement

		inputs = append(inputs, corerules.InputSpec{
			FactKey:   requirement.Key,
			ValueType: requirement.ValueType,
			Required:  false,
			AcceptedStatuses: []facts.FactStatus{
				facts.FactStatusConfirmed,
				facts.FactStatusEstimated,
				facts.FactStatusUnknown,
			},
		})
	}

	definition := corerules.Definition{
		ID:          ruleID,
		Version:     version,
		Name:        "Fact completeness",
		Description: "Evaluates whether all configured facts are sufficiently established.",
		Inputs:      inputs,
		Outputs: []corerules.OutputSpec{
			{
				FactKey:   FactCompletenessOutputKey,
				ValueType: facts.ValueTypeBoolean,
				Required:  true,
				AllowedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
				},
			},
			{
				FactKey:   FactMissingCountOutputKey,
				ValueType: facts.ValueTypeInteger,
				Required:  true,
				AllowedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
				},
			},
		},
	}

	evaluator := func(
		input corerules.RuleInput,
	) (corerules.Evaluation, error) {
		missing := make([]string, 0)

		for _, requirement := range normalized {
			item, exists := input.Fact(requirement.Key)

			if !exists ||
				!containsAcceptedStatus(
					requirement.AcceptedStatuses,
					item.Status(),
				) {
				missing = append(missing, requirement.Key)
			}
		}

		completeValue := facts.NewBooleanValue(len(missing) == 0)
		missingCountValue := facts.NewIntegerValue(int64(len(missing)))

		reasons := make(
			[]corerules.Reason,
			0,
			len(missing)+1,
		)

		if len(missing) == 0 {
			keys := make([]string, 0, len(normalized))

			for _, requirement := range normalized {
				keys = append(keys, requirement.Key)
			}

			reasons = append(reasons, corerules.Reason{
				Code:     "all_required_facts_available",
				Message:  "All configured facts have an accepted status.",
				FactKeys: keys,
			})
		} else {
			for _, key := range missing {
				reasons = append(reasons, corerules.Reason{
					Code: "required_fact_missing",
					Message: fmt.Sprintf(
						"Required fact %q is missing or does not have an accepted status.",
						key,
					),
					FactKeys: []string{key},
				})
			}
		}

		return corerules.Evaluation{
			Outputs: []corerules.Output{
				{
					FactKey: FactCompletenessOutputKey,
					Value:   completeValue,
					Status:  facts.FactStatusConfirmed,
				},
				{
					FactKey: FactMissingCountOutputKey,
					Value:   missingCountValue,
					Status:  facts.FactStatusConfirmed,
				},
			},
			Reasons: reasons,
		}, nil
	}

	return corerules.NewRule(definition, evaluator)
}

func validateCompletenessStatuses(
	statuses []facts.FactStatus,
) error {
	seen := make(map[facts.FactStatus]struct{}, len(statuses))

	for _, status := range statuses {
		if !status.IsValid() ||
			status == facts.FactStatusUnknown {
			return ErrInvalidRequiredFact
		}

		if _, exists := seen[status]; exists {
			return ErrInvalidRequiredFact
		}

		seen[status] = struct{}{}
	}

	return nil
}

// containsAcceptedStatus checks whether a fact status is accepted
// by the completeness requirement.
func containsAcceptedStatus(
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
