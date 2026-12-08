package graph

import (
	"github.com/ashklucy5/finishline/backend/internal/intelligence/requirements"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type NodeState string

const (
	NodePending     NodeState = "pending"
	NodeInProgress  NodeState = "in_progress"
	NodeCompleted   NodeState = "completed"
	NodeOnHold      NodeState = "on_hold"
	NodeUnavailable NodeState = "unavailable"
	NodeSkipped     NodeState = "skipped"
)

type Node struct {
	ID    id.UUID   `json:"id"`
	State NodeState `json:"state"`
}

type DependencyGate string

const (
	GateStart  DependencyGate = "start"
	GateFinish DependencyGate = "finish"
)

type DependencyResult struct {
	PredecessorTaskID id.UUID        `json:"predecessor_task_id"`
	SuccessorTaskID   id.UUID        `json:"successor_task_id"`
	Type              string         `json:"type"`
	LagMinutes        int            `json:"lag_minutes"`
	Gate              DependencyGate `json:"gate"`
	Satisfied         bool           `json:"satisfied"`
	ReasonCode        string         `json:"reason_code"`
}

type NodeEvaluation struct {
	TaskID id.UUID `json:"task_id"`

	State NodeState `json:"state"`

	DependencyStartPermitted bool `json:"dependency_start_permitted"`
	RequirementsReady        bool `json:"requirements_ready"`
	StartPermitted           bool `json:"start_permitted"`
	FinishPermitted          bool `json:"finish_permitted"`
	ReadyToStart             bool `json:"ready_to_start"`

	BlockingStartDependencies  []DependencyResult `json:"blocking_start_dependencies,omitempty"`
	BlockingFinishDependencies []DependencyResult `json:"blocking_finish_dependencies,omitempty"`

	Requirements *requirements.EvaluationResult `json:"requirements,omitempty"`

	ReasonCodes []string `json:"reason_codes,omitempty"`
}

type AnalysisInput struct {
	RequirementSets map[id.UUID]*requirements.RequirementSet

	RequirementStates map[id.UUID]map[requirements.NodeRef]requirements.MemberState
}

type AnalysisResult struct {
	TopologicalOrder  []id.UUID        `json:"topological_order"`
	TopologicalLayers [][]id.UUID      `json:"topological_layers"`
	ReadyToStart      []id.UUID        `json:"ready_to_start"`
	Nodes             []NodeEvaluation `json:"nodes"`
}
