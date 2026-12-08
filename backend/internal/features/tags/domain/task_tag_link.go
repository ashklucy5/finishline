package domain

import "github.com/ashklucy5/finishline/backend/internal/shared/id"

// TaskTagLink represents a many-to-many Task-Tag association.
type TaskTagLink struct {
	taskID id.UUID
	tagID  id.UUID
}

func NewTaskTagLink(
	taskID id.UUID,
	tagID id.UUID,
) (*TaskTagLink, error) {
	if taskID.IsZero() || tagID.IsZero() {
		return nil, ErrInvalidTaskTagLink
	}

	return &TaskTagLink{
		taskID: taskID,
		tagID:  tagID,
	}, nil
}

func (l *TaskTagLink) TaskID() id.UUID {
	return l.taskID
}

func (l *TaskTagLink) TagID() id.UUID {
	return l.tagID
}
