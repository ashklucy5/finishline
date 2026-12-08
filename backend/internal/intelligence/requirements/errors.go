package requirements

import "errors"

var (
	ErrInvalidRequirementSet = errors.New("invalid requirement set")
	ErrInvalidSchemaVersion  = errors.New("unsupported requirement schema version")
	ErrInvalidSetID          = errors.New("invalid requirement set identifier")
	ErrInvalidTarget         = errors.New("invalid requirement target")
	ErrInvalidGroup          = errors.New("invalid requirement group")
	ErrInvalidGroupID        = errors.New("invalid requirement group identifier")
	ErrDuplicateGroupID      = errors.New("duplicate requirement group identifier")
	ErrInvalidGroupMode      = errors.New("invalid requirement group mode")
	ErrInvalidStrength       = errors.New("invalid requirement strength")
	ErrInvalidMember         = errors.New("invalid requirement member")
	ErrDuplicateMember       = errors.New("duplicate requirement member")
	ErrSelfRequirement       = errors.New("requirement cannot reference its own target")
	ErrTooManyGroups         = errors.New("too many requirement groups")
	ErrTooManyMembers        = errors.New("too many requirement members")
	ErrInvalidMemberState    = errors.New("invalid requirement member state")
	ErrInvalidEvaluation     = errors.New("invalid requirement evaluation")
)
