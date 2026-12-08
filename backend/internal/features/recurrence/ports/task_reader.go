package ports

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskEstimate struct {
	MinimumMinutes *int
	LikelyMinutes  *int
	MaximumMinutes *int
}

type TaskTemplate struct {
	ID           id.UUID
	ProjectID    *id.UUID
	LifeAreaID   *id.UUID
	MilestoneID  *id.UUID
	ParentTaskID *id.UUID

	Title       string
	Description string

	Type     string
	Priority int

	Estimate *TaskEstimate
	Archived bool
}

type OccurrenceTask struct {
	ID           id.UUID
	ProjectID    *id.UUID
	LifeAreaID   *id.UUID
	MilestoneID  *id.UUID
	ParentTaskID *id.UUID

	Title       string
	Description string

	Type     string
	Priority int

	Estimate *TaskEstimate

	CreatedAt time.Time
	UpdatedAt time.Time
}

type TaskReader interface {
	FindTask(context.Context, id.UUID) (TaskTemplate, error)
}
