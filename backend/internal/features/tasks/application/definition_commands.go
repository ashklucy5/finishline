package application

import (
	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateDefinitionItemCommand struct {
	TaskID      id.UUID
	Title       string
	Description string
	Required    bool
	Position    int
}

type UpdateDefinitionItemCommand struct {
	TaskID           id.UUID
	ItemID           id.UUID
	ExpectedRevision int64

	Title       *string
	Description *string
	Required    *bool
	Position    *int
}

type CompleteDefinitionItemCommand struct {
	TaskID           id.UUID
	ItemID           id.UUID
	ExpectedRevision int64
	Evidence         string
}

type WaiveDefinitionItemCommand struct {
	TaskID           id.UUID
	ItemID           id.UUID
	ExpectedRevision int64
	Reason           string
}

type ReopenDefinitionItemCommand struct {
	TaskID           id.UUID
	ItemID           id.UUID
	ExpectedRevision int64
}

type ReviewTaskCompletionQuery struct {
	TaskID id.UUID
}

type CompleteTaskCommand struct {
	TaskID           id.UUID
	ExpectedRevision int64

	Mode        domain.TaskCompletionMode
	Explanation string
}

type TaskCompletionResult struct {
	Task     *domain.Task
	Decision *domain.TaskCompletionDecision
	Review   domain.TaskCompletionReview
}
