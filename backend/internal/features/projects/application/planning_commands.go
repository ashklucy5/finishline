package application

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateMilestoneCommand struct {
	ProjectID   id.UUID
	Title       string
	Description string
	TargetAt    *time.Time
	Sequence    int
}

type UpdateMilestoneCommand struct {
	MilestoneID      id.UUID
	ExpectedRevision int64
	Title            string
	Description      string
	TargetAt         *time.Time
	Sequence         int
}

type ChangeMilestoneStatusCommand struct {
	MilestoneID      id.UUID
	ExpectedRevision int64
	Status           domain.MilestoneStatus
}

type ArchiveMilestoneCommand struct {
	MilestoneID      id.UUID
	ExpectedRevision int64
}

type RestoreMilestoneCommand struct {
	MilestoneID      id.UUID
	ExpectedRevision int64
}

type ListMilestonesQuery struct {
	ProjectID       id.UUID
	IncludeArchived bool
	Limit           int
	Offset          int
}

type CreateDeliverableCommand struct {
	ProjectID          id.UUID
	MilestoneID        *id.UUID
	Title              string
	AcceptanceCriteria string
}

type UpdateDeliverableCommand struct {
	DeliverableID      id.UUID
	ExpectedRevision   int64
	MilestoneID        *id.UUID
	Title              string
	AcceptanceCriteria string
}

type ChangeDeliverableStatusCommand struct {
	DeliverableID    id.UUID
	ExpectedRevision int64
	Status           domain.DeliverableStatus
}

type ArchiveDeliverableCommand struct {
	DeliverableID    id.UUID
	ExpectedRevision int64
}

type RestoreDeliverableCommand struct {
	DeliverableID    id.UUID
	ExpectedRevision int64
}

type ListDeliverablesByProjectQuery struct {
	ProjectID       id.UUID
	IncludeArchived bool
	Limit           int
	Offset          int
}

type ListDeliverablesByMilestoneQuery struct {
	MilestoneID     id.UUID
	IncludeArchived bool
	Limit           int
	Offset          int
}
