package dispatcher

import (
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	searchapp "github.com/ashklucy5/finishline/backend/internal/features/search/application"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
)

func extendedErrorCode(err error) string {
	var failure bridgeFailure

	if errors.As(err, &failure) {
		return string(failure)
	}

	switch {
	case matchesAny(
		err,
		intake.ErrInvalidInput,
		approval.ErrInvalidApproval,
		approval.ErrInvalidApprovalPlan,
		execution.ErrInvalid,
		searchapp.ErrEmptySearchQuery,
		taskdomain.ErrInvalidDefinitionItemID,
		taskdomain.ErrInvalidDefinitionTaskID,
		taskdomain.ErrDefinitionItemTitleRequired,
		taskdomain.ErrInvalidDefinitionItemPosition,
		taskdomain.ErrInvalidDefinitionItemStatus,
		taskdomain.ErrDefinitionItemWaiverReasonRequired,
		taskdomain.ErrInvalidTaskCompletionMode,
		taskdomain.ErrTaskCompletionExceptionReasonRequired,
	):
		return protocol.CodeInvalidArgument

	case matchesAny(
		err,
		execution.ErrNotFound,
		readmodel.ErrProjectNotFound,
		taskports.ErrDefinitionItemNotFound,
	):
		return protocol.CodeNotFound

	case matchesAny(
		err,
		execution.ErrStale,
		execution.ErrConflict,
		readmodel.ErrGraphRevisionChanged,
		approval.ErrReviewDigestConflict,
		approval.ErrSourceRevisionConflict,
		approval.ErrProposalAlreadyApproved,
		taskports.ErrDefinitionItemRevisionConflict,
		taskdomain.ErrTaskCompletionReviewMismatch,
	):
		return protocol.CodeConflict

	case matchesAny(
		err,
		execution.ErrState,
		execution.ErrLease,
		execution.ErrEvidence,
		approval.ErrProposalNotReady,
		approval.ErrProposalNeedsClarification,
		approval.ErrCaptureApprovalConfirmation,
		taskdomain.ErrDefinitionItemNotOpen,
		taskdomain.ErrTaskCompletionCriteriaOutstanding,
		taskdomain.ErrTaskCompletionExceptionNotRequired,
		taskdomain.ErrTaskCompletionLocked,
		taskdomain.ErrTaskAlreadyCompleted,
	):
		return protocol.CodeFailedPrecondition

	case matchesAny(
		err,
		approval.ErrCaptureApprovalUnavailable,
		readmodel.ErrLayoutRepositoryUnavailable,
	):
		return protocol.CodeUnavailable

	default:
		return ""
	}
}
