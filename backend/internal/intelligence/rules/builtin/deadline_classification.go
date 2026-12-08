package builtin

import (
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const (
	DeadlineExplicitTypeInputKey = "deadline.explicit_type"
	DeadlineClassificationKey    = "deadline.classification"

	DeadlineKindHard     = "hard"
	DeadlineKindFlexible = "flexible"
)

// NewDeadlineClassificationRule classifies only an explicitly supplied
// hard/flexible value. It does not infer deadline type from arbitrary prose.
//
// Missing, unknown or unsupported classifications remain unknown.
func NewDeadlineClassificationRule() (*corerules.Rule, error) {
	definition := corerules.Definition{
		ID:          "deadline.classification.explicit",
		Version:     corerules.Version{Major: 1},
		Name:        "Explicit deadline classification",
		Description: "Preserves an explicitly supplied deadline classification without inferring unknown requirements.",
		Inputs: []corerules.InputSpec{
			{
				FactKey:          DeadlineExplicitTypeInputKey,
				ValueType:        facts.ValueTypeString,
				Required:         false,
				AcceptedStatuses: allStatuses(),
			},
		},
		Outputs: []corerules.OutputSpec{
			{
				FactKey:   DeadlineClassificationKey,
				ValueType: facts.ValueTypeString,
				Required:  true,
				AllowedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
					facts.FactStatusEstimated,
					facts.FactStatusUnknown,
				},
			},
		},
	}

	evaluator := func(input corerules.RuleInput) (corerules.Evaluation, error) {
		item, exists := input.Fact(DeadlineExplicitTypeInputKey)

		if !exists || item.Status() == facts.FactStatusUnknown {
			return unknownDeadlineClassification(
				"deadline_type_not_established",
				"The deadline type has not been explicitly established.",
			), nil
		}

		value, ok := item.Value().StringValue()
		if !ok {
			return unknownDeadlineClassification(
				"deadline_type_not_established",
				"The deadline type does not contain a usable value.",
			), nil
		}

		classification := strings.ToLower(strings.TrimSpace(value))

		if classification != DeadlineKindHard &&
			classification != DeadlineKindFlexible {
			return unknownDeadlineClassification(
				"deadline_type_unrecognized",
				"The supplied deadline type is not a supported explicit classification.",
			), nil
		}

		outputValue, err := facts.NewStringValue(classification)
		if err != nil {
			return corerules.Evaluation{}, err
		}

		reasonCode := "deadline_type_confirmed"
		message := "The deadline type was explicitly supplied and confirmed."

		if item.Status() == facts.FactStatusEstimated {
			reasonCode = "deadline_type_estimated"
			message = "The deadline type was supplied as an estimate and remains estimated."
		}

		return corerules.Evaluation{
			Outputs: []corerules.Output{
				{
					FactKey: DeadlineClassificationKey,
					Value:   outputValue,
					Status:  item.Status(),
				},
			},
			Reasons: []corerules.Reason{
				{
					Code:     reasonCode,
					Message:  message,
					FactKeys: []string{DeadlineExplicitTypeInputKey, DeadlineClassificationKey},
				},
			},
		}, nil
	}

	return corerules.NewRule(definition, evaluator)
}

func unknownDeadlineClassification(
	code string,
	message string,
) corerules.Evaluation {
	return corerules.Evaluation{
		Outputs: []corerules.Output{
			{
				FactKey: DeadlineClassificationKey,
				Value:   facts.Value{},
				Status:  facts.FactStatusUnknown,
			},
		},
		Reasons: []corerules.Reason{
			{
				Code:     code,
				Message:  message,
				FactKeys: []string{DeadlineExplicitTypeInputKey, DeadlineClassificationKey},
			},
		},
	}
}

func allStatuses() []facts.FactStatus {
	return []facts.FactStatus{
		facts.FactStatusConfirmed,
		facts.FactStatusEstimated,
		facts.FactStatusUnknown,
	}
}
