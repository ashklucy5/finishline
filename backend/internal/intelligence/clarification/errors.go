package clarification

import "errors"

var (
	ErrInvalidNeedID             = errors.New("invalid clarification need identifier")
	ErrInvalidNeedFactKey        = errors.New("invalid clarification fact key")
	ErrInvalidNeedType           = errors.New("invalid clarification value type")
	ErrInvalidNeedImportance     = errors.New("invalid clarification importance")
	ErrInvalidNeedPrompt         = errors.New("invalid clarification question prompt")
	ErrInvalidNeedReason         = errors.New("invalid clarification reason")
	ErrInvalidNeedScope          = errors.New("required clarification needs a specific action scope")
	ErrDuplicateNeedID           = errors.New("duplicate clarification need identifier")
	ErrDuplicateNeedFactKey      = errors.New("duplicate clarification fact key")
	ErrInvalidAcceptedStatus     = errors.New("invalid accepted fact status")
	ErrTooManyNeeds              = errors.New("too many clarification needs")
	ErrFactTypeMismatch          = errors.New("clarification fact has an unexpected value type")
	ErrInvalidClarificationInput = errors.New("invalid clarification input")
)
