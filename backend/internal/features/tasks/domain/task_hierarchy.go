package domain

import (
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// ValidateTaskParent validates a proposed parent relationship.
//
// ancestorIDs must contain the parent task and its ancestors,
// in order from the immediate parent upwards.
func ValidateTaskParent(
	child *Task,
	parent *Task,
	ancestorIDs []id.UUID,
) error {
	if child == nil || parent == nil {
		return ErrInvalidTaskHierarchy
	}

	if child.IsArchived() {
		return ErrTaskArchived
	}

	if parent.IsArchived() {
		return ErrTaskParentArchived
	}

	if child.ID() == parent.ID() {
		return ErrTaskHierarchyCycle
	}

	childParentID := child.ParentTaskID()

	if childParentID == nil || *childParentID != parent.ID() {
		return ErrTaskParentMismatch
	}

	if !equalUUID(child.ProjectID(), parent.ProjectID()) {
		return ErrTaskParentProjectMismatch
	}

	seen := make(map[id.UUID]struct{}, len(ancestorIDs))

	for _, ancestorID := range ancestorIDs {
		if ancestorID.IsZero() {
			return ErrInvalidTaskHierarchy
		}

		if _, exists := seen[ancestorID]; exists {
			return ErrTaskHierarchyCycle
		}

		seen[ancestorID] = struct{}{}

		if ancestorID == child.ID() {
			return ErrTaskHierarchyCycle
		}
	}

	if len(ancestorIDs) == 0 ||
		ancestorIDs[0] != parent.ID() {
		return ErrInvalidTaskHierarchy
	}

	return nil
}
