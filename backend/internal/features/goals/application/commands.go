package application

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/goals/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateGoalCommand struct {
	AreaID          id.UUID
	Title           string
	Outcome         string
	SuccessCriteria string
	TargetDate      *time.Time
	Priority        domain.Priority
}

type UpdateGoalCommand struct {
	GoalID           id.UUID
	ExpectedRevision int64

	AreaID          id.UUID
	Title           string
	Outcome         string
	SuccessCriteria string
	TargetDate      *time.Time
	Priority        domain.Priority
}

type ChangeGoalStatusCommand struct {
	GoalID           id.UUID
	ExpectedRevision int64
	Status           domain.Status
}

type ArchiveGoalCommand struct {
	GoalID           id.UUID
	ExpectedRevision int64
}

type RestoreGoalCommand struct {
	GoalID           id.UUID
	ExpectedRevision int64
}

type ListGoalsQuery struct {
	AreaID          *id.UUID
	Status          *domain.Status
	Priority        *domain.Priority
	IncludeArchived bool
	Limit           int
	Offset          int
}
