package builtin

import (
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const (
	DurationMinimumMinutesKey = "task.duration.minimum_minutes"
	DurationLikelyMinutesKey  = "task.duration.likely_minutes"
	DurationMaximumMinutesKey = "task.duration.maximum_minutes"
	DurationRangeValidKey     = "task.duration.range_valid"
)

// NewDurationEstimateValidationRule validates the existing Task duration
// estimate contract.
//
// A likely-only estimate is supported for legacy compatibility.
// If minimum or maximum is supplied, all three values are required.
// All values are expressed in minutes and must be non-negative.
func NewDurationEstimateValidationRule() (*corerules.Rule, error) {
	inputKeys := []string{
		DurationMinimumMinutesKey,
		DurationLikelyMinutesKey,
		DurationMaximumMinutesKey,
	}

	inputs := make([]corerules.InputSpec, 0, len(inputKeys))

	for _, key := range inputKeys {
		inputs = append(inputs, corerules.InputSpec{
			FactKey:          key,
			ValueType:        facts.ValueTypeInteger,
			Required:         false,
			AcceptedStatuses: allStatuses(),
		})
	}

	definition := corerules.Definition{
		ID:          "task.duration.range.validate",
		Version:     corerules.Version{Major: 1},
		Name:        "Task duration estimate validation",
		Description: "Validates non-negative likely-only or complete minimum/likely/maximum duration estimates in minutes.",
		Inputs:      inputs,
		Outputs: []corerules.OutputSpec{
			{
				FactKey:   DurationRangeValidKey,
				ValueType: facts.ValueTypeBoolean,
				Required:  true,
				AllowedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
					facts.FactStatusUnknown,
				},
			},
		},
	}

	evaluator := func(input corerules.RuleInput) (corerules.Evaluation, error) {
		values := make(map[string]int64, len(inputKeys))
		present := make(map[string]bool, len(inputKeys))
		hasUnknown := false

		for _, key := range inputKeys {
			item, exists := input.Fact(key)
			if !exists {
				continue
			}

			if item.Status() == facts.FactStatusUnknown {
				hasUnknown = true
				continue
			}

			value, ok := item.Value().IntegerValue()
			if !ok {
				return corerules.Evaluation{}, fmt.Errorf(
					"%w: %s",
					corerules.ErrInvalidRuleInput,
					key,
				)
			}

			values[key] = value
			present[key] = true

			if value < 0 {
				return durationResult(
					false,
					facts.FactStatusConfirmed,
					"duration_negative",
					fmt.Sprintf("Duration value for %s cannot be negative.", key),
					inputKeys,
				), nil
			}
		}

		if hasUnknown {
			return durationResult(
				false,
				facts.FactStatusUnknown,
				"duration_input_unknown",
				"At least one duration estimate value is unknown, so the range cannot be fully validated.",
				inputKeys,
			), nil
		}

		minimumPresent := present[DurationMinimumMinutesKey]
		likelyPresent := present[DurationLikelyMinutesKey]
		maximumPresent := present[DurationMaximumMinutesKey]

		if !minimumPresent && !likelyPresent && !maximumPresent {
			return durationResult(
				false,
				facts.FactStatusUnknown,
				"duration_estimate_missing",
				"No duration estimate was supplied.",
				inputKeys,
			), nil
		}

		// Existing Task domain supports a likely-only estimate.
		if !minimumPresent && likelyPresent && !maximumPresent {
			return durationResult(
				true,
				facts.FactStatusConfirmed,
				"duration_likely_only_valid",
				"The non-negative likely-only duration estimate is valid.",
				inputKeys,
			), nil
		}

		// Supplying either bound requires all three values.
		if !minimumPresent || !likelyPresent || !maximumPresent {
			return durationResult(
				false,
				facts.FactStatusConfirmed,
				"duration_range_incomplete",
				"Minimum, likely and maximum must all be supplied when either range boundary is provided.",
				inputKeys,
			), nil
		}

		minimum := values[DurationMinimumMinutesKey]
		likely := values[DurationLikelyMinutesKey]
		maximum := values[DurationMaximumMinutesKey]

		if minimum > likely {
			return durationResult(
				false,
				facts.FactStatusConfirmed,
				"duration_minimum_exceeds_likely",
				"Minimum duration cannot exceed likely duration.",
				inputKeys,
			), nil
		}

		if likely > maximum {
			return durationResult(
				false,
				facts.FactStatusConfirmed,
				"duration_likely_exceeds_maximum",
				"Likely duration cannot exceed maximum duration.",
				inputKeys,
			), nil
		}

		return durationResult(
			true,
			facts.FactStatusConfirmed,
			"duration_range_valid",
			"The minimum, likely and maximum duration values are non-negative and correctly ordered.",
			inputKeys,
		), nil
	}

	return corerules.NewRule(definition, evaluator)
}

func durationResult(
	valid bool,
	status facts.FactStatus,
	code string,
	message string,
	inputKeys []string,
) corerules.Evaluation {
	value := facts.Value{}

	if status != facts.FactStatusUnknown {
		value = facts.NewBooleanValue(valid)
	}

	return corerules.Evaluation{
		Outputs: []corerules.Output{
			{
				FactKey: DurationRangeValidKey,
				Value:   value,
				Status:  status,
			},
		},
		Reasons: []corerules.Reason{
			{
				Code:     code,
				Message:  message,
				FactKeys: append([]string(nil), inputKeys...),
			},
		},
	}
}
