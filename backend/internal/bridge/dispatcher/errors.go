package dispatcher

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	capturedomain "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	captureports "github.com/ashklucy5/finishline/backend/internal/features/capture/ports"
	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	projectports "github.com/ashklucy5/finishline/backend/internal/features/projects/ports"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	apperrors "github.com/ashklucy5/finishline/backend/internal/shared/errors"
)

func errorCode(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return protocol.CodeCanceled

	case errors.Is(err, context.DeadlineExceeded):
		return protocol.CodeDeadlineExceeded
	}

	if code := extendedErrorCode(err); code != "" {
		return code
	}
	if code := workspaceErrorCode(err); code != "" {
		return code
	}

	if code, ok := apperrors.CodeOf(err); ok {
		switch code {
		case apperrors.CodeInvalidArgument,
			apperrors.CodeNotFound,
			apperrors.CodeConflict,
			apperrors.CodeFailedPrecondition,
			apperrors.CodeUnauthenticated,
			apperrors.CodePermissionDenied,
			apperrors.CodeUnavailable,
			apperrors.CodeCanceled,
			apperrors.CodeInternal:
			return string(code)
		}
	}

	switch {
	case matchesAny(
		err,
		errInvalidArgument,
		protocol.ErrInvalidJSON,
		projectdomain.ErrInvalidProjectID,
		projectdomain.ErrProjectTitleRequired,
		projectdomain.ErrInvalidProjectPriority,
		projectdomain.ErrInvalidProjectStatus,
		projectdomain.ErrInvalidProjectDateRange,
		projectdomain.ErrInvalidProjectTimezone,
		capturedomain.ErrInvalidCaptureItemID,
		capturedomain.ErrCaptureTextRequired,
		capturedomain.ErrInvalidCaptureSource,
		capturedomain.ErrInvalidCaptureStatus,
		taskdomain.ErrInvalidTaskID,
		taskdomain.ErrInvalidTaskProjectID,
		taskdomain.ErrInvalidTaskLifeAreaID,
		taskdomain.ErrInvalidTaskMilestoneID,
		taskdomain.ErrInvalidTaskParentID,
		taskdomain.ErrTaskTitleRequired,
		taskdomain.ErrInvalidTaskType,
		taskdomain.ErrInvalidTaskStatus,
		taskdomain.ErrInvalidTaskPriority,
		taskdomain.ErrInvalidDurationEstimate,
		taskdomain.ErrInvalidDeadline,
		taskdomain.ErrInvalidDeadlineKind,
		taskdomain.ErrInvalidDeadlineBoundary,
		taskdomain.ErrInvalidTaskHierarchy,
	):
		return protocol.CodeInvalidArgument

	case matchesAny(
		err,
		projectports.ErrProjectNotFound,
		captureports.ErrCaptureItemNotFound,
		taskports.ErrTaskNotFound,
		taskdomain.ErrTaskProjectNotFound,
		taskdomain.ErrTaskLifeAreaNotFound,
		taskdomain.ErrTaskMilestoneNotFound,
		taskdomain.ErrTaskParentNotFound,
	):
		return protocol.CodeNotFound

	case matchesAny(
		err,
		projectports.ErrRevisionConflict,
		captureports.ErrCaptureItemConflict,
		taskports.ErrTaskAlreadyExists,
		taskports.ErrTaskRevisionConflict,
		taskdomain.ErrTaskHierarchyCycle,
	):
		return protocol.CodeConflict

	case matchesAny(
		err,
		projectdomain.ErrInvalidProjectTransition,
		projectdomain.ErrProjectArchived,
		projectdomain.ErrProjectNotArchived,
		capturedomain.ErrInvalidCaptureTransition,
		taskdomain.ErrInvalidTaskTransition,
		taskdomain.ErrTaskArchived,
		taskdomain.ErrTaskNotArchived,
		taskdomain.ErrTaskCompletionRequiresReview,
		taskdomain.ErrTaskProjectArchived,
		taskdomain.ErrTaskLifeAreaArchived,
		taskdomain.ErrTaskMilestoneArchived,
		taskdomain.ErrTaskParentArchived,
		taskdomain.ErrTaskMilestoneProjectMismatch,
		taskdomain.ErrTaskParentProjectMismatch,
		taskdomain.ErrTaskParentMismatch,
	):
		return protocol.CodeFailedPrecondition

	case errors.Is(err, taskdomain.ErrTaskReaderUnavailable):
		return protocol.CodeUnavailable

	default:
		return protocol.CodeInternal
	}
}

func matchesAny(err error, candidates ...error) bool {
	for _, candidate := range candidates {
		if errors.Is(err, candidate) {
			return true
		}
	}

	return false
}
