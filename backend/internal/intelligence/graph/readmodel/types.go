package readmodel

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	ReadModelVersion = 1
	DefaultCacheSize = 64
	MaxLayoutUpdates = 1000
	MaxCoordinate    = 1000000.0
)

var (
	ErrInvalidReadModel            = errors.New("invalid graph read model")
	ErrProjectNotFound             = errors.New("graph project not found")
	ErrGraphRevisionChanged        = errors.New("project graph revision changed during loading")
	ErrInvalidCacheCapacity        = errors.New("invalid graph cache capacity")
	ErrInvalidViewID               = errors.New("invalid graph view identifier")
	ErrInvalidLayout               = errors.New("invalid graph layout")
	ErrDuplicateLayoutNode         = errors.New("duplicate graph layout node")
	ErrLayoutConflict              = errors.New("graph layout revision conflict")
	ErrLayoutNodeNotFound          = errors.New("graph layout node does not belong to project")
	ErrLayoutRepositoryUnavailable = errors.New("graph layout repository unavailable")
)

type ProjectNode struct {
	ID          id.UUID `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    int     `json:"priority"`
	StartDate   *string `json:"start_date,omitempty"`
	TargetDate  *string `json:"target_date,omitempty"`
	Timezone    string  `json:"timezone"`
	Revision    int64   `json:"revision"`
}

type MilestoneNode struct {
	ID          id.UUID `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	TargetAtMS  *int64  `json:"target_at_ms,omitempty"`
	Sequence    int     `json:"sequence"`
	Status      string  `json:"status"`
	Revision    int64   `json:"revision"`
}

type TaskNode struct {
	ID          id.UUID `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`

	Status     string          `json:"status"`
	GraphState graph.NodeState `json:"graph_state"`
	TaskType   string          `json:"task_type"`
	Priority   int             `json:"priority"`

	MilestoneID  *id.UUID `json:"milestone_id,omitempty"`
	ParentTaskID *id.UUID `json:"parent_task_id,omitempty"`

	EstimateMinutes    *int64 `json:"estimate_minutes,omitempty"`
	EstimateMinMinutes *int64 `json:"estimate_min_minutes,omitempty"`
	EstimateMaxMinutes *int64 `json:"estimate_max_minutes,omitempty"`

	DeadlineKind    string  `json:"deadline_kind"`
	DueAtMillis     *int64  `json:"due_at_ms,omitempty"`
	DueDate         *string `json:"due_date,omitempty"`
	FlexibleUntilMS *int64  `json:"flexible_until_ms,omitempty"`

	Revision int64 `json:"revision"`
}

type DependencyEdge struct {
	PredecessorTaskID id.UUID `json:"predecessor_task_id"`
	SuccessorTaskID   id.UUID `json:"successor_task_id"`
	Type              string  `json:"type"`
	LagMinutes        int     `json:"lag_minutes"`
}

type HierarchyEdge struct {
	ParentTaskID id.UUID `json:"parent_task_id"`
	ChildTaskID  id.UUID `json:"child_task_id"`
}

type Snapshot struct {
	ReadModelVersion int     `json:"read_model_version"`
	ProjectID        id.UUID `json:"project_id"`
	GraphRevision    int64   `json:"graph_revision"`

	Project      ProjectNode      `json:"project"`
	Milestones   []MilestoneNode  `json:"milestones"`
	Tasks        []TaskNode       `json:"tasks"`
	Dependencies []DependencyEdge `json:"dependencies"`
	Hierarchy    []HierarchyEdge  `json:"hierarchy"`

	Graph *graph.Graph `json:"-"`

	LoadedAt time.Time `json:"loaded_at"`
}

func (snapshot *Snapshot) Clone() *Snapshot {
	if snapshot == nil {
		return nil
	}

	cloned := *snapshot

	cloned.Project.StartDate = cloneString(
		snapshot.Project.StartDate,
	)

	cloned.Project.TargetDate = cloneString(
		snapshot.Project.TargetDate,
	)

	cloned.Milestones = append(
		[]MilestoneNode(nil),
		snapshot.Milestones...,
	)

	for i := range cloned.Milestones {
		cloned.Milestones[i].TargetAtMS = cloneInt64(
			snapshot.Milestones[i].TargetAtMS,
		)
	}

	cloned.Tasks = append(
		[]TaskNode(nil),
		snapshot.Tasks...,
	)

	for i := range cloned.Tasks {
		source := snapshot.Tasks[i]

		cloned.Tasks[i].MilestoneID = cloneUUID(source.MilestoneID)
		cloned.Tasks[i].ParentTaskID = cloneUUID(source.ParentTaskID)

		cloned.Tasks[i].EstimateMinutes = cloneInt64(
			source.EstimateMinutes,
		)

		cloned.Tasks[i].EstimateMinMinutes = cloneInt64(
			source.EstimateMinMinutes,
		)

		cloned.Tasks[i].EstimateMaxMinutes = cloneInt64(
			source.EstimateMaxMinutes,
		)

		cloned.Tasks[i].DueAtMillis = cloneInt64(
			source.DueAtMillis,
		)

		cloned.Tasks[i].DueDate = cloneString(
			source.DueDate,
		)

		cloned.Tasks[i].FlexibleUntilMS = cloneInt64(
			source.FlexibleUntilMS,
		)
	}

	cloned.Dependencies = append(
		[]DependencyEdge(nil),
		snapshot.Dependencies...,
	)

	cloned.Hierarchy = append(
		[]HierarchyEdge(nil),
		snapshot.Hierarchy...,
	)

	// graph.Graph is immutable after construction.
	// Its public accessors return defensive copies.
	return &cloned
}

func cloneUUID(value *id.UUID) *id.UUID {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

func cloneInt64(value *int64) *int64 {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

type Repository interface {
	GraphRevision(
		ctx context.Context,
		projectID id.UUID,
	) (int64, error)

	LoadProjectGraph(
		ctx context.Context,
		projectID id.UUID,
		expectedRevision int64,
	) (*Snapshot, error)
}

type LayoutPosition struct {
	NodeID    id.UUID   `json:"node_id"`
	X         float64   `json:"x"`
	Y         float64   `json:"y"`
	Pinned    bool      `json:"pinned"`
	Revision  int64     `json:"revision"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LayoutUpdate struct {
	NodeID           id.UUID `json:"node_id"`
	X                float64 `json:"x"`
	Y                float64 `json:"y"`
	Pinned           bool    `json:"pinned"`
	ExpectedRevision int64   `json:"expected_revision"`
}

type LayoutRepository interface {
	ListLayout(
		ctx context.Context,
		projectID id.UUID,
		viewID string,
	) ([]LayoutPosition, error)

	SaveLayout(
		ctx context.Context,
		projectID id.UUID,
		viewID string,
		updates []LayoutUpdate,
		occurredAt time.Time,
	) ([]LayoutPosition, error)
}

func ValidateLayoutUpdates(
	viewID string,
	updates []LayoutUpdate,
) error {
	if !validViewID(viewID) {
		return ErrInvalidViewID
	}

	if len(updates) > MaxLayoutUpdates {
		return ErrInvalidLayout
	}

	seen := make(map[id.UUID]struct{}, len(updates))

	for _, update := range updates {
		if update.NodeID.IsZero() ||
			math.IsNaN(update.X) ||
			math.IsNaN(update.Y) ||
			math.IsInf(update.X, 0) ||
			math.IsInf(update.Y, 0) ||
			math.Abs(update.X) > MaxCoordinate ||
			math.Abs(update.Y) > MaxCoordinate ||
			update.ExpectedRevision < 0 {
			return ErrInvalidLayout
		}

		if _, exists := seen[update.NodeID]; exists {
			return ErrDuplicateLayoutNode
		}

		seen[update.NodeID] = struct{}{}
	}

	return nil
}

func validViewID(value string) bool {
	if value == "" || len(value) > 80 {
		return false
	}

	for i := 0; i < len(value); i++ {
		c := value[i]

		if !((c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' ||
			c == '_') {
			return false
		}
	}

	return true
}
