package decomposition

import "errors"

var (
	ErrInvalidObjective          = errors.New("invalid decomposition objective")
	ErrInvalidOutline            = errors.New("invalid custom decomposition outline")
	ErrInvalidDecomposer         = errors.New("invalid decomposer")
	ErrInvalidTemplateSource     = errors.New("invalid template source")
	ErrInvalidDraft              = errors.New("invalid decomposition draft")
	ErrFactTypeMismatch          = errors.New("decomposition fact has an unexpected value type")
	ErrDuplicateInputFact        = errors.New("duplicate decomposition input fact")
	ErrInvalidFactReference      = errors.New("invalid decomposition fact reference")
	ErrInvalidFactGap            = errors.New("invalid decomposition fact gap")
	ErrInvalidMilestoneDraft     = errors.New("invalid milestone draft")
	ErrInvalidTaskDraft          = errors.New("invalid task draft")
	ErrDuplicateLocalID          = errors.New("duplicate decomposition local identifier")
	ErrUnknownMilestoneParent    = errors.New("task references an unknown milestone")
	ErrTooManyDecompositionItems = errors.New("decomposition contains too many items")
)
