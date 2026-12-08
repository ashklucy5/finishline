package proposals

import "errors"

var (
	ErrInvalidProposalID         = errors.New("invalid proposal ID")
	ErrInvalidProposalTimestamp  = errors.New("invalid proposal timestamp")
	ErrInvalidProposalRevision   = errors.New("invalid proposal revision")
	ErrInvalidProposalDraft      = errors.New("invalid proposal draft")
	ErrInvalidProposalSource     = errors.New("invalid proposal source")
	ErrInvalidProposalAssumption = errors.New("invalid proposal assumption")
	ErrDuplicateAssumption       = errors.New("duplicate proposal assumption")
	ErrInvalidRuleEvaluation     = errors.New("invalid proposal rule evaluation")
	ErrDuplicateRuleEvaluation   = errors.New("duplicate proposal rule evaluation")
	ErrInvalidClarification      = errors.New("invalid proposal clarification")
	ErrInvalidSourceRevision     = errors.New("invalid proposal source revision")
	ErrConflictingSourceRevision = errors.New("conflicting source revisions")
	ErrInvalidReasonCode         = errors.New("invalid proposal reason code")
	ErrDuplicateFactReference    = errors.New("duplicate proposal fact reference")
	ErrDuplicateFactGap          = errors.New("duplicate proposal fact gap")
	ErrDuplicateLocalWorkItemID  = errors.New("duplicate proposal local work-item ID")
	ErrInvalidProposalWorkItem   = errors.New("invalid proposal work item")
	ErrInvalidProposalFact       = errors.New("invalid proposal fact reference")
)
