package graph

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Graph struct {
	nodes        map[id.UUID]Node
	nodeIDs      []id.UUID
	dependencies []domain.TaskDependency
	incoming     map[id.UUID][]domain.TaskDependency
	outgoing     map[id.UUID][]domain.TaskDependency
}

type DependencyCycleError struct {
	path []id.UUID
}

func (e *DependencyCycleError) Error() string {
	if e == nil || len(e.path) == 0 {
		return ErrDependencyCycle.Error()
	}

	parts := make([]string, len(e.path))

	for i, taskID := range e.path {
		parts[i] = taskID.String()
	}

	return fmt.Sprintf(
		"%s: %s",
		ErrDependencyCycle,
		strings.Join(parts, " -> "),
	)
}

func (e *DependencyCycleError) Unwrap() error {
	return ErrDependencyCycle
}

func (e *DependencyCycleError) Path() []id.UUID {
	if e == nil {
		return nil
	}

	return append([]id.UUID(nil), e.path...)
}

// NewGraph validates and constructs an immutable Task dependency graph.
//
// An edge A -> B means Task B depends on Task A.
func NewGraph(
	nodes []Node,
	dependencies []domain.TaskDependency,
) (*Graph, error) {
	result := &Graph{
		nodes:        make(map[id.UUID]Node, len(nodes)),
		nodeIDs:      make([]id.UUID, 0, len(nodes)),
		dependencies: make([]domain.TaskDependency, 0, len(dependencies)),
		incoming:     make(map[id.UUID][]domain.TaskDependency),
		outgoing:     make(map[id.UUID][]domain.TaskDependency),
	}

	for _, node := range nodes {
		if node.ID.IsZero() {
			return nil, ErrInvalidGraphNode
		}

		if node.State == "" {
			node.State = NodePending
		}

		if !validNodeState(node.State) {
			return nil, fmt.Errorf(
				"%w: Task %s has state %q",
				ErrInvalidNodeState,
				node.ID.String(),
				node.State,
			)
		}

		if _, exists := result.nodes[node.ID]; exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrDuplicateGraphNode,
				node.ID.String(),
			)
		}

		result.nodes[node.ID] = node
		result.nodeIDs = append(result.nodeIDs, node.ID)
	}

	sort.Slice(result.nodeIDs, func(i, j int) bool {
		return bytes.Compare(
			result.nodeIDs[i][:],
			result.nodeIDs[j][:],
		) < 0
	})

	seen := make(map[[2]id.UUID]struct{}, len(dependencies))

	for _, dependency := range dependencies {
		if !dependency.IsValid() {
			return nil, domain.ErrInvalidTaskDependency
		}

		predecessor := dependency.PredecessorTaskID()
		successor := dependency.SuccessorTaskID()

		if _, exists := result.nodes[predecessor]; !exists {
			return nil, fmt.Errorf(
				"%w: predecessor %s",
				ErrUnknownDependencyNode,
				predecessor.String(),
			)
		}

		if _, exists := result.nodes[successor]; !exists {
			return nil, fmt.Errorf(
				"%w: successor %s",
				ErrUnknownDependencyNode,
				successor.String(),
			)
		}

		key := [2]id.UUID{predecessor, successor}

		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf(
				"%w: %s -> %s",
				ErrDuplicateGraphEdge,
				predecessor.String(),
				successor.String(),
			)
		}

		seen[key] = struct{}{}

		result.dependencies = append(
			result.dependencies,
			dependency,
		)

		result.incoming[successor] = append(
			result.incoming[successor],
			dependency,
		)

		result.outgoing[predecessor] = append(
			result.outgoing[predecessor],
			dependency,
		)
	}

	sortDependencies(result.dependencies)

	for nodeID := range result.incoming {
		sortDependencies(result.incoming[nodeID])
	}

	for nodeID := range result.outgoing {
		sortDependencies(result.outgoing[nodeID])
	}

	if cycle := result.findCycle(); len(cycle) > 0 {
		return nil, &DependencyCycleError{
			path: cycle,
		}
	}

	return result, nil
}

func validNodeState(state NodeState) bool {
	switch state {
	case NodePending,
		NodeInProgress,
		NodeCompleted,
		NodeOnHold,
		NodeUnavailable,
		NodeSkipped:
		return true
	default:
		return false
	}
}

func sortDependencies(values []domain.TaskDependency) {
	sort.Slice(values, func(i, j int) bool {
		left := values[i]
		right := values[j]

		leftPredecessor := left.PredecessorTaskID()
		rightPredecessor := right.PredecessorTaskID()

		if leftPredecessor != rightPredecessor {
			return bytes.Compare(
				leftPredecessor[:],
				rightPredecessor[:],
			) < 0
		}

		leftSuccessor := left.SuccessorTaskID()
		rightSuccessor := right.SuccessorTaskID()

		return bytes.Compare(
			leftSuccessor[:],
			rightSuccessor[:],
		) < 0
	})
}
func (g *Graph) findCycle() []id.UUID {
	if g == nil {
		return nil
	}

	const (
		unvisited uint8 = 0
		visiting  uint8 = 1
		visited   uint8 = 2
	)

	colors := make(map[id.UUID]uint8, len(g.nodes))
	stack := make([]id.UUID, 0, len(g.nodes))
	stackIndex := make(map[id.UUID]int, len(g.nodes))

	var cycle []id.UUID

	var visit func(id.UUID) bool

	visit = func(current id.UUID) bool {
		colors[current] = visiting
		stackIndex[current] = len(stack)
		stack = append(stack, current)

		for _, dependency := range g.outgoing[current] {
			next := dependency.SuccessorTaskID()

			switch colors[next] {
			case unvisited:
				if visit(next) {
					return true
				}

			case visiting:
				index, exists := stackIndex[next]
				if !exists {
					return false
				}

				cycle = append(cycle, stack[index:]...)
				cycle = append(cycle, next)

				return true
			}
		}

		stack = stack[:len(stack)-1]
		delete(stackIndex, current)
		colors[current] = visited

		return false
	}

	for _, nodeID := range g.nodeIDs {
		if colors[nodeID] == unvisited && visit(nodeID) {
			return cycle
		}
	}

	return nil
}

func (g *Graph) Node(taskID id.UUID) (Node, bool) {
	if g == nil {
		return Node{}, false
	}

	node, exists := g.nodes[taskID]
	return node, exists
}

func (g *Graph) Nodes() []Node {
	if g == nil {
		return nil
	}

	result := make([]Node, 0, len(g.nodeIDs))

	for _, nodeID := range g.nodeIDs {
		result = append(result, g.nodes[nodeID])
	}

	return result
}

func (g *Graph) Dependencies() []domain.TaskDependency {
	if g == nil {
		return nil
	}

	return append(
		[]domain.TaskDependency(nil),
		g.dependencies...,
	)
}
