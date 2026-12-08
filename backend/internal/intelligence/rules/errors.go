package rules

import "errors"

var (
	ErrInvalidRuleID             = errors.New("invalid rule identifier")
	ErrInvalidRuleVersion        = errors.New("invalid rule version")
	ErrInvalidRuleName           = errors.New("invalid rule name")
	ErrInvalidRuleDescription    = errors.New("invalid rule description")
	ErrInvalidRuleDefinition     = errors.New("invalid rule definition")
	ErrInvalidRuleInput          = errors.New("invalid rule input")
	ErrDuplicateRuleInput        = errors.New("duplicate rule input")
	ErrDuplicateRuleOutput       = errors.New("duplicate rule output")
	ErrInvalidRulePrecondition   = errors.New("invalid rule precondition")
	ErrDuplicateRulePrecondition = errors.New("duplicate rule precondition")
	ErrUnknownRuleInput          = errors.New("input fact is not declared by the rule")
	ErrRuleInputTypeMismatch     = errors.New("rule input fact has an unexpected type")
	ErrInvalidRuleOutput         = errors.New("invalid rule output")
	ErrMissingRuleOutput         = errors.New("required rule output is missing")
	ErrInvalidRuleReason         = errors.New("invalid rule explanation reason")
	ErrDuplicateRule             = errors.New("rule identifier and version are already registered")
	ErrRuleNotFound              = errors.New("rule not found")
	ErrRuleEvaluatorRequired     = errors.New("rule evaluator is required")
)
