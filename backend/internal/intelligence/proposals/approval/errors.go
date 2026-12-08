package approval

import "errors"

var (
	ErrInvalidApproval                 = errors.New("invalid proposal approval")
	ErrProposalNotReady                = errors.New("proposal is not ready for approval")
	ErrProposalNeedsClarification      = errors.New("proposal has unresolved required information")
	ErrInvalidApprovalActor            = errors.New("invalid approval actor")
	ErrInvalidApprovalTimestamp        = errors.New("invalid approval timestamp")
	ErrProposalAlreadyApproved         = errors.New("proposal has already been approved")
	ErrSourceRevisionConflict          = errors.New("proposal source revision conflict")
	ErrUnsupportedSourceRevisionEntity = errors.New("unsupported source revision entity")
	ErrInvalidApprovalPlan             = errors.New("invalid proposal approval plan")
	ErrApprovalEventCorrupt            = errors.New("proposal approval history is corrupt")
)
