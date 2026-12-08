package ports

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// DefinitionItemVersion identifies the exact version of a completion
// criterion that was included in a completion review.
type DefinitionItemVersion struct {
	ItemID   id.UUID
	Revision int64
}

// DefinitionOfDoneRepository persists completion criteria.
//
// Create and Save must verify transactionally that the parent Task
// exists and is neither archived nor completed.
//
// Save must enforce the expected item revision.
//
// ListByTaskID should return criteria ordered by position,
// creation timestamp and ID.
type DefinitionOfDoneRepository interface {
	Create(
		ctx context.Context,
		item *domain.DefinitionOfDoneItem,
	) error

	FindByID(
		ctx context.Context,
		itemID id.UUID,
	) (*domain.DefinitionOfDoneItem, error)

	Save(
		ctx context.Context,
		item *domain.DefinitionOfDoneItem,
		expectedRevision int64,
	) error

	ListByTaskID(
		ctx context.Context,
		taskID id.UUID,
	) ([]*domain.DefinitionOfDoneItem, error)
}

// TaskCompletionRepository owns atomic Task completion.
//
// CompleteTask must perform the following operations in ONE transaction:
//
//  1. Verify the Task's expected revision.
//  2. Verify that the Task is not archived or already completed.
//  3. Verify that the current checklist contains exactly the expected
//     item IDs and revisions.
//  4. Persist the completed Task.
//  5. Persist the immutable completion decision.
//
// If the Task revision changes, return ErrTaskRevisionConflict.
//
// If the checklist changes after review, return
// ErrTaskCompletionRevisionConflict.
//
// No partial Task or completion-decision write is permitted.
type TaskCompletionRepository interface {
	CompleteTask(
		ctx context.Context,
		task *domain.Task,
		decision *domain.TaskCompletionDecision,
		expectedTaskRevision int64,
		expectedItems []DefinitionItemVersion,
	) error

	ListByTaskID(
		ctx context.Context,
		taskID id.UUID,
	) ([]*domain.TaskCompletionDecision, error)
}
