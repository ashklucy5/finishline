package roadmap

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type ScheduleSignal string

const (
	ScheduleCompleted ScheduleSignal = "completed"
	ScheduleCancelled ScheduleSignal = "cancelled"
	ScheduleMissed    ScheduleSignal = "missed"
	ScheduleNoTarget  ScheduleSignal = "no_target"
	ScheduleOverdue   ScheduleSignal = "overdue"
	ScheduleAtRisk    ScheduleSignal = "at_risk"
	ScheduleOnTrack   ScheduleSignal = "on_track"
)

type TaskProgress struct {
	Total       int `json:"total"`
	Completed   int `json:"completed"`
	InProgress  int `json:"in_progress"`
	OnHold      int `json:"on_hold"`
	Pending     int `json:"pending"`
	Unavailable int `json:"unavailable"`
	Skipped     int `json:"skipped"`

	CompletionPercent float64 `json:"completion_percent"`
}

type DependencyTypeCount struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

// MilestoneDependency describes a dependency between two Milestones.
//
// It is derived from Task dependency edges. It does not create a new
// canonical Milestone dependency.
type MilestoneDependency struct {
	FromMilestoneID id.UUID `json:"from_milestone_id"`
	ToMilestoneID   id.UUID `json:"to_milestone_id"`

	TaskDependencyCount int `json:"task_dependency_count"`

	Types []DependencyTypeCount `json:"types"`
}

type MilestoneProjection struct {
	ID          id.UUID `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Sequence    int     `json:"sequence"`
	Status      string  `json:"status"`
	Revision    int64   `json:"revision"`

	TargetAt *time.Time `json:"target_at,omitempty"`

	Progress TaskProgress `json:"progress"`

	ScheduleSignal ScheduleSignal `json:"schedule_signal"`

	InternalDependencyCount           int `json:"internal_dependency_count"`
	IncomingMilestoneDependencyCount  int `json:"incoming_milestone_dependency_count"`
	OutgoingMilestoneDependencyCount  int `json:"outgoing_milestone_dependency_count"`
	UnassignedIncomingDependencyCount int `json:"unassigned_incoming_dependency_count"`
	UnassignedOutgoingDependencyCount int `json:"unassigned_outgoing_dependency_count"`

	CompletionStatusMismatch bool `json:"completion_status_mismatch"`
}

type ProjectRoadmap struct {
	ProjectID     id.UUID `json:"project_id"`
	GraphRevision int64   `json:"graph_revision"`

	GeneratedAt  time.Time     `json:"generated_at"`
	AtRiskWindow time.Duration `json:"at_risk_window"`

	ProjectProgress TaskProgress `json:"project_progress"`

	Milestones []MilestoneProjection `json:"milestones"`

	Dependencies []MilestoneDependency `json:"dependencies"`

	UnassignedTaskCount int `json:"unassigned_task_count"`

	OverdueMilestoneCount   int `json:"overdue_milestone_count"`
	AtRiskMilestoneCount    int `json:"at_risk_milestone_count"`
	CompletedMilestoneCount int `json:"completed_milestone_count"`
	TotalMilestoneCount     int `json:"total_milestone_count"`
}

type ProjectionOptions struct {
	// AsOf is the reference timestamp used for overdue and at-risk evaluation.
	AsOf time.Time

	// AtRiskWindow is the period before a Milestone target date
	// during which an unfinished Milestone is considered at risk.
	//
	// A zero value disables the early-warning window.
	AtRiskWindow time.Duration
}
