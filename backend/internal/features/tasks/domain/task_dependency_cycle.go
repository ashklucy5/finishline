package domain

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type TaskDependencyCycleError struct {
	path []id.UUID
}

func NewTaskDependencyCycleError(path []id.UUID) *TaskDependencyCycleError {
	if len(path) < 3 || path[0].IsZero() || path[0] != path[len(path)-1] {
		return &TaskDependencyCycleError{}
	}

	for _, taskID := range path {
		if taskID.IsZero() {
			return &TaskDependencyCycleError{}
		}
	}

	return &TaskDependencyCycleError{
		path: append([]id.UUID(nil), path...),
	}
}

func (e *TaskDependencyCycleError) Error() string {
	if e == nil || len(e.path) == 0 {
		return ErrTaskDependencyCycle.Error()
	}

	parts := make([]string, len(e.path))
	for i, taskID := range e.path {
		parts[i] = taskID.String()
	}

	return fmt.Sprintf(
		"%s: %s",
		ErrTaskDependencyCycle,
		strings.Join(parts, " -> "),
	)
}

func (e *TaskDependencyCycleError) Unwrap() error {
	return ErrTaskDependencyCycle
}

// Path returns the cycle Task IDs in traversal order, including the
// repeated first/last Task ID.
func (e *TaskDependencyCycleError) Path() []id.UUID {
	if e == nil {
		return nil
	}
	return append([]id.UUID(nil), e.path...)
}

// FindDependencyCyclePath returns the cycle a candidate edge would introduce.
// An edge A -> B means B depends on A.
func FindDependencyCyclePath(
	existing []TaskDependency,
	candidate TaskDependency,
) []id.UUID {
	if !candidate.IsValid() {
		return nil
	}

	graph := make(map[id.UUID][]id.UUID)

	for _, dependency := range existing {
		if !dependency.IsValid() {
			return nil
		}

		graph[dependency.predecessorTaskID] = append(
			graph[dependency.predecessorTaskID],
			dependency.successorTaskID,
		)
	}

	path := findDependencyPath(
		graph,
		candidate.successorTaskID,
		candidate.predecessorTaskID,
	)

	if len(path) == 0 {
		return nil
	}

	cycle := make([]id.UUID, 0, len(path)+1)
	cycle = append(cycle, candidate.predecessorTaskID)
	cycle = append(cycle, path...)

	return cycle
}

func findDependencyPath(
	graph map[id.UUID][]id.UUID,
	start id.UUID,
	target id.UUID,
) []id.UUID {
	if start.IsZero() || target.IsZero() || start == target {
		return nil
	}

	queue := []id.UUID{start}
	visited := map[id.UUID]struct{}{start: {}}
	parents := make(map[id.UUID]id.UUID)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		nextIDs := append([]id.UUID(nil), graph[current]...)

		sort.Slice(nextIDs, func(i, j int) bool {
			return nextIDs[i].String() < nextIDs[j].String()
		})

		for _, next := range nextIDs {
			if _, exists := visited[next]; exists {
				continue
			}

			visited[next] = struct{}{}
			parents[next] = current

			if next == target {
				path := []id.UUID{target}

				for current := target; current != start; {
					parent, exists := parents[current]
					if !exists {
						return nil
					}

					path = append(path, parent)
					current = parent
				}

				for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
					path[left], path[right] = path[right], path[left]
				}

				return path
			}

			queue = append(queue, next)
		}
	}

	return nil
}
