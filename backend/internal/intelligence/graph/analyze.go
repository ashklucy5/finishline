package graph

import (
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/requirements"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func (g *Graph) Analyze(
	input AnalysisInput,
) (AnalysisResult, error) {
	if g == nil {
		return AnalysisResult{}, ErrInvalidGraph
	}

	result := AnalysisResult{
		TopologicalOrder:  make([]id.UUID, 0, len(g.nodes)),
		TopologicalLayers: make([][]id.UUID, 0),
		ReadyToStart:      make([]id.UUID, 0),
		Nodes:             make([]NodeEvaluation, 0, len(g.nodes)),
	}

	layers, err := g.topologicalLayers()
	if err != nil {
		return AnalysisResult{}, err
	}

	result.TopologicalLayers = layers

	for _, layer := range layers {
		result.TopologicalOrder = append(
			result.TopologicalOrder,
			layer...,
		)
	}

	for _, taskID := range result.TopologicalOrder {
		evaluation, err := g.evaluateNode(taskID, input)
		if err != nil {
			return AnalysisResult{}, err
		}

		result.Nodes = append(result.Nodes, evaluation)

		if evaluation.ReadyToStart {
			result.ReadyToStart = append(
				result.ReadyToStart,
				taskID,
			)
		}
	}

	return result, nil
}

// topologicalLayers returns deterministic Kahn topological layers.
// These layers represent graph ordering, not calendar schedule slots.
func (g *Graph) topologicalLayers() ([][]id.UUID, error) {
	indegree := make(map[id.UUID]int, len(g.nodes))

	for _, nodeID := range g.nodeIDs {
		indegree[nodeID] = 0
	}

	for _, dependency := range g.dependencies {
		indegree[dependency.SuccessorTaskID()]++
	}

	ready := make([]id.UUID, 0, len(g.nodes))

	for _, nodeID := range g.nodeIDs {
		if indegree[nodeID] == 0 {
			ready = append(ready, nodeID)
		}
	}

	layers := make([][]id.UUID, 0)
	visited := 0

	for len(ready) > 0 {
		sort.Slice(ready, func(i, j int) bool {
			return ready[i].String() < ready[j].String()
		})

		currentLayer := append([]id.UUID(nil), ready...)
		layers = append(layers, currentLayer)
		visited += len(currentLayer)

		nextLayer := make([]id.UUID, 0)

		for _, current := range currentLayer {
			for _, dependency := range g.outgoing[current] {
				successor := dependency.SuccessorTaskID()

				indegree[successor]--

				if indegree[successor] == 0 {
					nextLayer = append(nextLayer, successor)
				}
			}
		}

		ready = nextLayer
	}

	if visited != len(g.nodes) {
		return nil, ErrDependencyCycle
	}

	return layers, nil
}

func (g *Graph) evaluateNode(
	taskID id.UUID,
	input AnalysisInput,
) (NodeEvaluation, error) {
	node, exists := g.nodes[taskID]
	if !exists {
		return NodeEvaluation{}, ErrInvalidGraphNode
	}

	result := NodeEvaluation{
		TaskID:                     taskID,
		State:                      node.State,
		DependencyStartPermitted:   true,
		RequirementsReady:          true,
		StartPermitted:             true,
		FinishPermitted:            true,
		BlockingStartDependencies:  make([]DependencyResult, 0),
		BlockingFinishDependencies: make([]DependencyResult, 0),
		ReasonCodes:                make([]string, 0),
	}

	for _, dependency := range g.incoming[taskID] {
		constraint := evaluateDependency(
			dependency,
			g.nodes[dependency.PredecessorTaskID()].State,
		)

		switch constraint.Gate {
		case GateStart:
			if !constraint.Satisfied {
				result.BlockingStartDependencies = append(
					result.BlockingStartDependencies,
					constraint,
				)
			}

		case GateFinish:
			if !constraint.Satisfied {
				result.BlockingFinishDependencies = append(
					result.BlockingFinishDependencies,
					constraint,
				)
			}
		}
	}

	result.DependencyStartPermitted =
		len(result.BlockingStartDependencies) == 0

	result.FinishPermitted =
		len(result.BlockingFinishDependencies) == 0

	if !result.DependencyStartPermitted {
		result.ReasonCodes = append(
			result.ReasonCodes,
			"dependency_start_pending",
		)
	}

	requirementSet, exists := input.RequirementSets[taskID]

	if exists {
		if requirementSet == nil {
			return NodeEvaluation{}, ErrInvalidAnalysisInput
		}

		target := requirementSet.Target()

		if target.Kind != requirements.NodeKindTask ||
			target.ID != taskID.String() {
			return NodeEvaluation{}, fmt.Errorf(
				"%w: Task %s",
				ErrInvalidRequirementTarget,
				taskID.String(),
			)
		}

		states, err := g.buildRequirementStates(
			input.RequirementStates[taskID],
		)
		if err != nil {
			return NodeEvaluation{}, err
		}

		requirementResult, err := requirementSet.Evaluate(
			requirements.EvaluationInput{
				States: states,
			},
		)
		if err != nil {
			return NodeEvaluation{}, fmt.Errorf(
				"evaluate requirements for Task %s: %w",
				taskID.String(),
				err,
			)
		}

		result.Requirements = &requirementResult

		result.RequirementsReady =
			requirementResult.Readiness == requirements.ReadinessReady

		if !result.RequirementsReady {
			if requirementResult.Readiness == requirements.ReadinessBlocked {
				result.ReasonCodes = append(
					result.ReasonCodes,
					"required_requirements_blocked",
				)
			} else {
				result.ReasonCodes = append(
					result.ReasonCodes,
					"required_requirements_pending",
				)
			}
		}
	}

	result.StartPermitted =
		result.DependencyStartPermitted &&
			result.RequirementsReady

	result.ReadyToStart =
		node.State == NodePending &&
			result.StartPermitted

	if node.State == NodeUnavailable {
		result.ReasonCodes = append(
			result.ReasonCodes,
			"task_unavailable",
		)
	}

	if node.State == NodeSkipped {
		result.ReasonCodes = append(
			result.ReasonCodes,
			"task_skipped",
		)
	}

	if node.State == NodeOnHold {
		result.ReasonCodes = append(
			result.ReasonCodes,
			"task_on_hold",
		)
	}

	sort.Strings(result.ReasonCodes)

	return result, nil
}

func evaluateDependency(
	dependency domain.TaskDependency,
	predecessorState NodeState,
) DependencyResult {
	result := DependencyResult{
		PredecessorTaskID: dependency.PredecessorTaskID(),
		SuccessorTaskID:   dependency.SuccessorTaskID(),
		Type:              string(dependency.Type()),
		LagMinutes:        dependency.LagMinutes(),
	}

	started := predecessorState == NodeInProgress ||
		predecessorState == NodeCompleted

	completed := predecessorState == NodeCompleted

	switch dependency.Type() {
	case domain.DependencyFinishToStart:
		result.Gate = GateStart
		result.Satisfied = completed
		result.ReasonCode = "predecessor_must_finish_before_start"

	case domain.DependencyStartToStart:
		result.Gate = GateStart
		result.Satisfied = started
		result.ReasonCode = "predecessor_must_start_before_start"

	case domain.DependencyFinishToFinish:
		result.Gate = GateFinish
		result.Satisfied = completed
		result.ReasonCode = "predecessor_must_finish_before_finish"

	case domain.DependencyStartToFinish:
		result.Gate = GateFinish
		result.Satisfied = started
		result.ReasonCode = "predecessor_must_start_before_finish"
	}

	return result
}

func (g *Graph) buildRequirementStates(
	external map[requirements.NodeRef]requirements.MemberState,
) (map[requirements.NodeRef]requirements.MemberState, error) {
	result := make(
		map[requirements.NodeRef]requirements.MemberState,
		len(g.nodes)+len(external),
	)

	// Canonical graph Task states are authoritative.
	for _, nodeID := range g.nodeIDs {
		reference := requirements.NodeRef{
			Kind: requirements.NodeKindTask,
			ID:   nodeID.String(),
		}

		result[reference] = requirementMemberState(
			g.nodes[nodeID].State,
		)
	}

	for reference, state := range external {
		if !validRequirementReference(reference) ||
			!validRequirementState(state) {
			return nil, ErrInvalidAnalysisInput
		}

		if reference.Kind == requirements.NodeKindTask {
			referencedID, err := id.Parse(reference.ID)
			if err != nil {
				return nil, ErrInvalidAnalysisInput
			}

			if node, exists := g.nodes[referencedID]; exists {
				expected := requirementMemberState(node.State)

				if expected != state {
					return nil, fmt.Errorf(
						"%w: Task %s",
						ErrConflictingRequirementState,
						referencedID.String(),
					)
				}

				continue
			}
		}

		result[reference] = state
	}

	return result, nil
}

func requirementMemberState(
	state NodeState,
) requirements.MemberState {
	switch state {
	case NodePending, NodeOnHold:
		return requirements.MemberPending

	case NodeInProgress:
		return requirements.MemberInProgress

	case NodeCompleted:
		return requirements.MemberSatisfied

	case NodeUnavailable:
		return requirements.MemberUnavailable

	case NodeSkipped:
		return requirements.MemberSkipped

	default:
		return requirements.MemberPending
	}
}

func validRequirementReference(
	reference requirements.NodeRef,
) bool {
	if reference.ID == "" {
		return false
	}

	switch reference.Kind {
	case requirements.NodeKindProject,
		requirements.NodeKindMilestone,
		requirements.NodeKindTask,
		requirements.NodeKindFact,
		requirements.NodeKindCondition:
		return true

	default:
		return false
	}
}

func validRequirementState(
	state requirements.MemberState,
) bool {
	switch state {
	case requirements.MemberSatisfied,
		requirements.MemberPending,
		requirements.MemberInProgress,
		requirements.MemberUnavailable,
		requirements.MemberSkipped:
		return true

	default:
		return false
	}
}
