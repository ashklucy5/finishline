package domain

import (
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type DeliverableContributionRole string

const (
	DeliverableContributionRequired   DeliverableContributionRole = "required"
	DeliverableContributionSupporting DeliverableContributionRole = "supporting"
)

func (r DeliverableContributionRole) IsValid() bool {
	switch r {
	case DeliverableContributionRequired,
		DeliverableContributionSupporting:
		return true
	default:
		return false
	}
}

// TaskDeliverableLink represents a Task's contribution to a Deliverable.
type TaskDeliverableLink struct {
	taskID        id.UUID
	deliverableID id.UUID
	role          DeliverableContributionRole
}

type TaskDeliverableLinkSnapshot struct {
	TaskID        id.UUID
	DeliverableID id.UUID
	Role          DeliverableContributionRole
}

func NewTaskDeliverableLink(
	taskID id.UUID,
	deliverableID id.UUID,
	role DeliverableContributionRole,
) (*TaskDeliverableLink, error) {
	if taskID.IsZero() || deliverableID.IsZero() {
		return nil, ErrInvalidTaskDeliverableLink
	}

	if role == "" {
		role = DeliverableContributionRequired
	}

	if !role.IsValid() {
		return nil, ErrInvalidTaskDeliverableRole
	}

	return &TaskDeliverableLink{
		taskID:        taskID,
		deliverableID: deliverableID,
		role:          role,
	}, nil
}

func ReconstituteTaskDeliverableLink(
	snapshot TaskDeliverableLinkSnapshot,
) (*TaskDeliverableLink, error) {
	return NewTaskDeliverableLink(
		snapshot.TaskID,
		snapshot.DeliverableID,
		snapshot.Role,
	)
}

func (l *TaskDeliverableLink) Snapshot() TaskDeliverableLinkSnapshot {
	return TaskDeliverableLinkSnapshot{
		TaskID:        l.taskID,
		DeliverableID: l.deliverableID,
		Role:          l.role,
	}
}

func (l *TaskDeliverableLink) TaskID() id.UUID {
	return l.taskID
}

func (l *TaskDeliverableLink) DeliverableID() id.UUID {
	return l.deliverableID
}

func (l *TaskDeliverableLink) Role() DeliverableContributionRole {
	return l.role
}

func (l *TaskDeliverableLink) IsValid() bool {
	return l != nil &&
		!l.taskID.IsZero() &&
		!l.deliverableID.IsZero() &&
		l.role.IsValid()
}
