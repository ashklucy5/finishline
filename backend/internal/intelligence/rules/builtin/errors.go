package builtin

import "errors"

var (
	ErrInvalidConfiguration  = errors.New("invalid built-in rule configuration")
	ErrInvalidRequiredFact   = errors.New("invalid required fact configuration")
	ErrInvalidEvidencePolicy = errors.New("invalid evidence suitability policy")
	ErrRegistryRequired      = errors.New("rule registry is required")
)
