package domain

import (
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// TaskGoalLink represents a direct association between a Task and Goal.
type TaskGoalLink struct {
	taskID id.UUID
	goalID id.UUID
}

type TaskGoalLinkSnapshot struct {
	TaskID id.UUID
	GoalID id.UUID
}

func NewTaskGoalLink(
	taskID id.UUID,
	goalID id.UUID,
) (*TaskGoalLink, error) {
	if taskID.IsZero() || goalID.IsZero() {
		return nil, ErrInvalidTaskGoalLink
	}

	return &TaskGoalLink{
		taskID: taskID,
		goalID: goalID,
	}, nil
}

func ReconstituteTaskGoalLink(
	snapshot TaskGoalLinkSnapshot,
) (*TaskGoalLink, error) {
	return NewTaskGoalLink(
		snapshot.TaskID,
		snapshot.GoalID,
	)
}

func (l *TaskGoalLink) Snapshot() TaskGoalLinkSnapshot {
	return TaskGoalLinkSnapshot{
		TaskID: l.taskID,
		GoalID: l.goalID,
	}
}

func (l *TaskGoalLink) TaskID() id.UUID {
	return l.taskID
}

func (l *TaskGoalLink) GoalID() id.UUID {
	return l.goalID
}

func (l *TaskGoalLink) IsValid() bool {
	return l != nil &&
		!l.taskID.IsZero() &&
		!l.goalID.IsZero()
}
