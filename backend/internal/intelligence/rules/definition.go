package rules

import (
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

type InputSpec struct {
	FactKey          string             `json:"fact_key"`
	ValueType        facts.ValueType    `json:"value_type"`
	Required         bool               `json:"required"`
	AcceptedStatuses []facts.FactStatus `json:"accepted_statuses,omitempty"`
}

type OutputSpec struct {
	FactKey         string             `json:"fact_key"`
	ValueType       facts.ValueType    `json:"value_type"`
	Required        bool               `json:"required"`
	AllowedStatuses []facts.FactStatus `json:"allowed_statuses,omitempty"`
}

type PreconditionOperator string

const (
	PreconditionFactPresent PreconditionOperator = "fact_present"
	PreconditionStatusIs    PreconditionOperator = "status_is"
)

type Precondition struct {
	Code           string               `json:"code"`
	FactKey        string               `json:"fact_key"`
	Operator       PreconditionOperator `json:"operator"`
	ExpectedStatus facts.FactStatus     `json:"expected_status,omitempty"`
	Message        string               `json:"message"`
}

type Definition struct {
	ID            string         `json:"id"`
	Version       Version        `json:"version"`
	Name          string         `json:"name"`
	Description   string         `json:"description,omitempty"`
	Inputs        []InputSpec    `json:"inputs,omitempty"`
	Preconditions []Precondition `json:"preconditions,omitempty"`
	Outputs       []OutputSpec   `json:"outputs"`
}

func validateDefinition(definition Definition) (Definition, error) {
	definition.ID = strings.TrimSpace(definition.ID)
	definition.Name = strings.TrimSpace(definition.Name)
	definition.Description = strings.TrimSpace(definition.Description)

	if !validRuleID(definition.ID) {
		return Definition{}, ErrInvalidRuleID
	}
	if !definition.Version.IsValid() {
		return Definition{}, ErrInvalidRuleVersion
	}
	if definition.Name == "" || len([]rune(definition.Name)) > 120 {
		return Definition{}, ErrInvalidRuleName
	}
	if len([]rune(definition.Description)) > 2000 {
		return Definition{}, ErrInvalidRuleDescription
	}
	if len(definition.Inputs) > 256 ||
		len(definition.Preconditions) > 256 ||
		len(definition.Outputs) == 0 ||
		len(definition.Outputs) > 256 {
		return Definition{}, ErrInvalidRuleDefinition
	}

	definition.Inputs = append([]InputSpec(nil), definition.Inputs...)
	definition.Preconditions = append([]Precondition(nil), definition.Preconditions...)
	definition.Outputs = append([]OutputSpec(nil), definition.Outputs...)

	inputKeys := make(map[string]struct{}, len(definition.Inputs))

	for i := range definition.Inputs {
		spec := &definition.Inputs[i]
		spec.FactKey = strings.TrimSpace(spec.FactKey)

		if !validFactKey(spec.FactKey) || !spec.ValueType.IsValid() {
			return Definition{}, fmt.Errorf(
				"%w: %s",
				ErrInvalidRuleInput,
				spec.FactKey,
			)
		}

		if _, exists := inputKeys[spec.FactKey]; exists {
			return Definition{}, fmt.Errorf(
				"%w: %s",
				ErrDuplicateRuleInput,
				spec.FactKey,
			)
		}

		inputKeys[spec.FactKey] = struct{}{}

		if len(spec.AcceptedStatuses) == 0 {
			spec.AcceptedStatuses = allFactStatuses()
		}

		spec.AcceptedStatuses = append(
			[]facts.FactStatus(nil),
			spec.AcceptedStatuses...,
		)

		if err := validateStatuses(spec.AcceptedStatuses); err != nil {
			return Definition{}, fmt.Errorf(
				"%w: input %s",
				ErrInvalidRuleInput,
				spec.FactKey,
			)
		}
	}

	preconditionCodes := make(
		map[string]struct{},
		len(definition.Preconditions),
	)

	for i := range definition.Preconditions {
		condition := &definition.Preconditions[i]

		condition.Code = strings.TrimSpace(condition.Code)
		condition.FactKey = strings.TrimSpace(condition.FactKey)
		condition.Message = strings.TrimSpace(condition.Message)

		if !validReasonCode(condition.Code) ||
			!validFactKey(condition.FactKey) ||
			condition.Message == "" ||
			len([]rune(condition.Message)) > 1000 {
			return Definition{}, ErrInvalidRulePrecondition
		}

		if _, exists := inputKeys[condition.FactKey]; !exists {
			return Definition{}, fmt.Errorf(
				"%w: precondition references undeclared input %s",
				ErrInvalidRulePrecondition,
				condition.FactKey,
			)
		}

		if _, exists := preconditionCodes[condition.Code]; exists {
			return Definition{}, fmt.Errorf(
				"%w: %s",
				ErrDuplicateRulePrecondition,
				condition.Code,
			)
		}

		preconditionCodes[condition.Code] = struct{}{}

		switch condition.Operator {
		case PreconditionFactPresent:
			if condition.ExpectedStatus != "" {
				return Definition{}, ErrInvalidRulePrecondition
			}

		case PreconditionStatusIs:
			if !condition.ExpectedStatus.IsValid() {
				return Definition{}, ErrInvalidRulePrecondition
			}

			for _, spec := range definition.Inputs {
				if spec.FactKey == condition.FactKey &&
					!containsStatus(
						spec.AcceptedStatuses,
						condition.ExpectedStatus,
					) {
					return Definition{}, fmt.Errorf(
						"%w: precondition status is not accepted for input %s",
						ErrInvalidRulePrecondition,
						condition.FactKey,
					)
				}
			}

		default:
			return Definition{}, ErrInvalidRulePrecondition
		}
	}

	outputKeys := make(map[string]struct{}, len(definition.Outputs))

	for i := range definition.Outputs {
		spec := &definition.Outputs[i]
		spec.FactKey = strings.TrimSpace(spec.FactKey)

		if !validFactKey(spec.FactKey) || !spec.ValueType.IsValid() {
			return Definition{}, fmt.Errorf(
				"%w: %s",
				ErrInvalidRuleOutput,
				spec.FactKey,
			)
		}

		if _, exists := outputKeys[spec.FactKey]; exists {
			return Definition{}, fmt.Errorf(
				"%w: %s",
				ErrDuplicateRuleOutput,
				spec.FactKey,
			)
		}

		outputKeys[spec.FactKey] = struct{}{}

		if len(spec.AllowedStatuses) == 0 {
			spec.AllowedStatuses = []facts.FactStatus{
				facts.FactStatusConfirmed,
				facts.FactStatusEstimated,
				facts.FactStatusUnknown,
			}
		}

		spec.AllowedStatuses = append(
			[]facts.FactStatus(nil),
			spec.AllowedStatuses...,
		)

		if err := validateStatuses(spec.AllowedStatuses); err != nil {
			return Definition{}, fmt.Errorf(
				"%w: output %s",
				ErrInvalidRuleOutput,
				spec.FactKey,
			)
		}
	}

	return definition, nil
}

func allFactStatuses() []facts.FactStatus {
	return []facts.FactStatus{
		facts.FactStatusConfirmed,
		facts.FactStatusEstimated,
		facts.FactStatusUnknown,
	}
}

func validateStatuses(statuses []facts.FactStatus) error {
	seen := make(map[facts.FactStatus]struct{}, len(statuses))

	for _, status := range statuses {
		if !status.IsValid() {
			return ErrInvalidRuleDefinition
		}

		if _, exists := seen[status]; exists {
			return ErrInvalidRuleDefinition
		}

		seen[status] = struct{}{}
	}

	return nil
}

func validRuleID(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}

	segments := strings.Split(value, ".")
	if len(segments) < 2 {
		return false
	}

	for _, segment := range segments {
		if segment == "" ||
			segment[0] < 'a' ||
			segment[0] > 'z' {
			return false
		}

		for i := 1; i < len(segment); i++ {
			c := segment[i]

			if !((c >= 'a' && c <= 'z') ||
				(c >= '0' && c <= '9') ||
				c == '_') {
				return false
			}
		}
	}

	return true
}

func validFactKey(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}

	for _, segment := range strings.Split(value, ".") {
		if segment == "" ||
			segment[0] < 'a' ||
			segment[0] > 'z' {
			return false
		}

		for i := 1; i < len(segment); i++ {
			c := segment[i]

			if !((c >= 'a' && c <= 'z') ||
				(c >= '0' && c <= '9') ||
				c == '_') {
				return false
			}
		}
	}

	return true
}

func validReasonCode(value string) bool {
	if value == "" ||
		len(value) > 80 ||
		value[0] < 'a' ||
		value[0] > 'z' {
		return false
	}

	for i := 1; i < len(value); i++ {
		c := value[i]

		if !((c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '_') {
			return false
		}
	}

	return true
}
