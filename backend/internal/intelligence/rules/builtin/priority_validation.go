package builtin

import (
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const (
	TaskPriorityInputKey = "task.priority"
	TaskPriorityValidKey = "task.priority.valid"

	TaskPriorityMinimum int64 = 1
	TaskPriorityMaximum int64 = 5
)

// NewTaskPriorityValidationRule validates the existing Task priority range.
//
// It deliberately does not assign meaning to individual priority levels.
// Their meaning and presentation remain application-configurable.
func NewTaskPriorityValidationRule() (*corerules.Rule, error) {
	definition := corerules.Definition{
		ID:          "task.priority.validate",
		Version:     corerules.Version{Major: 1},
		Name:        "Task priority validation",
		Description: "Validates that a task priority is within the existing 1-5 range.",
		Inputs: []corerules.InputSpec{
			{
				FactKey:          TaskPriorityInputKey,
				ValueType:        facts.ValueTypeInteger,
				Required:         false,
				AcceptedStatuses: allStatuses(),
			},
		},
		Outputs: []corerules.OutputSpec{
			{
				FactKey:   TaskPriorityValidKey,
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
		item, exists := input.Fact(TaskPriorityInputKey)

		if !exists || item.Status() == facts.FactStatusUnknown {
			return priorityResult(
				false,
				facts.FactStatusUnknown,
				"priority_not_established",
				"Task priority has not been established.",
			), nil
		}

		value, ok := item.Value().IntegerValue()
		if !ok {
			return corerules.Evaluation{}, fmt.Errorf(
				"%w: %s",
				corerules.ErrInvalidRuleInput,
				TaskPriorityInputKey,
			)
		}

		if value < TaskPriorityMinimum || value > TaskPriorityMaximum {
			return priorityResult(
				false,
				facts.FactStatusConfirmed,
				"priority_out_of_range",
				"Task priority must be between 1 and 5.",
			), nil
		}

		return priorityResult(
			true,
			facts.FactStatusConfirmed,
			"priority_within_range",
			"Task priority is within the supported 1-5 range.",
		), nil
	}

	return corerules.NewRule(definition, evaluator)
}

func priorityResult(
	valid bool,
	status facts.FactStatus,
	code string,
	message string,
) corerules.Evaluation {
	value := facts.Value{}

	if status != facts.FactStatusUnknown {
		value = facts.NewBooleanValue(valid)
	}

	return corerules.Evaluation{
		Outputs: []corerules.Output{
			{
				FactKey: TaskPriorityValidKey,
				Value:   value,
				Status:  status,
			},
		},
		Reasons: []corerules.Reason{
			{
				Code:     code,
				Message:  message,
				FactKeys: []string{TaskPriorityInputKey, TaskPriorityValidKey},
			},
		},
	}
}
