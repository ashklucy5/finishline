package domain

import "github.com/ashklucy5/finishline/backend/internal/shared/id"

type DependencyType string

const (
	DependencyFinishToStart  DependencyType = "finish_to_start"
	DependencyStartToStart   DependencyType = "start_to_start"
	DependencyFinishToFinish DependencyType = "finish_to_finish"
	DependencyStartToFinish  DependencyType = "start_to_finish"
)

func (t DependencyType) IsValid() bool {
	switch t {
	case DependencyFinishToStart,
		DependencyStartToStart,
		DependencyFinishToFinish,
		DependencyStartToFinish:
		return true
	default:
		return false
	}
}

type TaskDependency struct {
	predecessorTaskID id.UUID
	successorTaskID   id.UUID
	dependencyType    DependencyType
	lagMinutes        int
}

type TaskDependencySnapshot struct {
	PredecessorTaskID id.UUID
	SuccessorTaskID   id.UUID
	Type              DependencyType
	LagMinutes        int
}

func NewTaskDependency(
	predecessorTaskID id.UUID,
	successorTaskID id.UUID,
	dependencyType DependencyType,
	lagMinutes int,
) (*TaskDependency, error) {
	if predecessorTaskID.IsZero() ||
		successorTaskID.IsZero() {
		return nil, ErrInvalidTaskDependencyID
	}

	if predecessorTaskID == successorTaskID {
		return nil, ErrTaskDependencySelfReference
	}

	// Preserve the database default.
	if dependencyType == "" {
		dependencyType = DependencyFinishToStart
	}

	if !dependencyType.IsValid() {
		return nil, ErrInvalidTaskDependencyType
	}

	if lagMinutes < 0 {
		return nil, ErrInvalidTaskDependencyLag
	}

	return &TaskDependency{
		predecessorTaskID: predecessorTaskID,
		successorTaskID:   successorTaskID,
		dependencyType:    dependencyType,
		lagMinutes:        lagMinutes,
	}, nil
}

func ReconstituteTaskDependency(
	snapshot TaskDependencySnapshot,
) (*TaskDependency, error) {
	return NewTaskDependency(
		snapshot.PredecessorTaskID,
		snapshot.SuccessorTaskID,
		snapshot.Type,
		snapshot.LagMinutes,
	)
}

func (d *TaskDependency) Snapshot() TaskDependencySnapshot {
	return TaskDependencySnapshot{
		PredecessorTaskID: d.predecessorTaskID,
		SuccessorTaskID:   d.successorTaskID,
		Type:              d.dependencyType,
		LagMinutes:        d.lagMinutes,
	}
}

func (d *TaskDependency) PredecessorTaskID() id.UUID {
	return d.predecessorTaskID
}

func (d *TaskDependency) SuccessorTaskID() id.UUID {
	return d.successorTaskID
}

func (d *TaskDependency) Type() DependencyType {
	return d.dependencyType
}

func (d *TaskDependency) LagMinutes() int {
	return d.lagMinutes
}

func (d *TaskDependency) IsValid() bool {
	return d != nil &&
		!d.predecessorTaskID.IsZero() &&
		!d.successorTaskID.IsZero() &&
		d.predecessorTaskID != d.successorTaskID &&
		d.dependencyType.IsValid() &&
		d.lagMinutes >= 0
}

// ValidateDependencyGraph validates the complete directed dependency graph.
// An edge A -> B means B depends on A.
func ValidateDependencyGraph(
	dependencies []TaskDependency,
) error {
	graph := make(map[id.UUID][]id.UUID)
	seen := make(map[[2]id.UUID]struct{})

	for _, dependency := range dependencies {
		if !dependency.IsValid() {
			return ErrInvalidTaskDependency
		}

		key := [2]id.UUID{
			dependency.predecessorTaskID,
			dependency.successorTaskID,
		}

		if _, exists := seen[key]; exists {
			return ErrTaskDependencyAlreadyExists
		}
		seen[key] = struct{}{}

		graph[dependency.predecessorTaskID] = append(
			graph[dependency.predecessorTaskID],
			dependency.successorTaskID,
		)
	}

	if containsDependencyCycle(graph) {
		return ErrTaskDependencyCycle
	}

	return nil
}

// ValidateNewTaskDependency validates a proposed relationship against
// the existing dependency graph.
func ValidateNewTaskDependency(
	existing []TaskDependency,
	candidate TaskDependency,
) error {
	combined := make([]TaskDependency, 0, len(existing)+1)
	combined = append(combined, existing...)
	combined = append(combined, candidate)

	return ValidateDependencyGraph(combined)
}

// WouldCreateDependencyCycle checks whether adding the candidate edge
// would create a directed cycle.
func WouldCreateDependencyCycle(
	existing []TaskDependency,
	candidate TaskDependency,
) bool {
	if !candidate.IsValid() {
		return false
	}

	graph := make(map[id.UUID][]id.UUID)

	for _, dependency := range existing {
		if !dependency.IsValid() {
			return false
		}

		graph[dependency.predecessorTaskID] = append(
			graph[dependency.predecessorTaskID],
			dependency.successorTaskID,
		)
	}

	graph[candidate.predecessorTaskID] = append(
		graph[candidate.predecessorTaskID],
		candidate.successorTaskID,
	)

	return containsDependencyCycle(graph)
}

func containsDependencyCycle(
	graph map[id.UUID][]id.UUID,
) bool {
	indegree := make(map[id.UUID]int)

	for source, destinations := range graph {
		if _, exists := indegree[source]; !exists {
			indegree[source] = 0
		}

		for _, destination := range destinations {
			indegree[destination]++
		}
	}

	queue := make([]id.UUID, 0, len(indegree))

	for node, degree := range indegree {
		if degree == 0 {
			queue = append(queue, node)
		}
	}

	visited := 0

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		visited++

		for _, next := range graph[current] {
			indegree[next]--

			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	return visited != len(indegree)
}
