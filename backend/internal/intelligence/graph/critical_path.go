package graph

import (
	"fmt"
	"math"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxCriticalPaths = 256

// ErrInvalidDurationEstimate indicates that a Task has no valid duration.
var ErrInvalidDurationEstimate = fmt.Errorf(
	"%w: invalid duration estimate",
	ErrInvalidAnalysisInput,
)

// ErrDurationOverflow indicates that a CPM calculation exceeded int64.
var ErrDurationOverflow = fmt.Errorf(
	"%w: duration calculation overflow",
	ErrInvalidAnalysisInput,
)

// CriticalPathInput supplies estimated Task durations in minutes.
//
// Every graph Task must have exactly one nonnegative duration estimate.
// These are planning estimates, not calendar dates or commitments.
type CriticalPathInput struct {
	Durations map[id.UUID]int64
}

// TaskCriticality contains CPM calculations for one Task.
type TaskCriticality struct {
	TaskID id.UUID `json:"task_id"`

	DurationMinutes int64 `json:"duration_minutes"`

	EarliestStartMinutes  int64 `json:"earliest_start_minutes"`
	EarliestFinishMinutes int64 `json:"earliest_finish_minutes"`

	LatestStartMinutes  int64 `json:"latest_start_minutes"`
	LatestFinishMinutes int64 `json:"latest_finish_minutes"`

	TotalFloatMinutes int64 `json:"total_float_minutes"`
	FreeFloatMinutes  int64 `json:"free_float_minutes"`

	Critical bool `json:"critical"`
}

// CriticalPathResult contains the deterministic CPM result.
//
// ProjectDurationMinutes is the earliest possible completion time
// measured relative to planning time zero.
type CriticalPathResult struct {
	ProjectDurationMinutes int64 `json:"project_duration_minutes"`

	Tasks []TaskCriticality `json:"tasks"`

	CriticalTaskIDs []id.UUID `json:"critical_task_ids"`

	CriticalPaths          [][]id.UUID `json:"critical_paths"`
	CriticalPathsTruncated bool        `json:"critical_paths_truncated"`
}

type cpmEdge struct {
	predecessor id.UUID
	successor   id.UUID
	offset      int64
}

func (g *Graph) AnalyzeCriticalPath(
	input CriticalPathInput,
) (CriticalPathResult, error) {
	if g == nil {
		return CriticalPathResult{}, ErrInvalidGraph
	}

	if err := validateDurationInput(g, input.Durations); err != nil {
		return CriticalPathResult{}, err
	}

	layers, err := g.topologicalLayers()
	if err != nil {
		return CriticalPathResult{}, err
	}

	order := flattenLayers(layers)

	durations := input.Durations

	edges := make([]cpmEdge, 0, len(g.dependencies))
	outgoing := make(map[id.UUID][]cpmEdge, len(g.nodes))
	incoming := make(map[id.UUID][]cpmEdge, len(g.nodes))

	for _, dependency := range g.dependencies {
		edge, err := buildCPMEdge(dependency, durations)
		if err != nil {
			return CriticalPathResult{}, err
		}

		edges = append(edges, edge)
		outgoing[edge.predecessor] = append(
			outgoing[edge.predecessor],
			edge,
		)
		incoming[edge.successor] = append(
			incoming[edge.successor],
			edge,
		)
	}

	// Forward pass: calculate earliest Task start times.
	earliestStart := make(map[id.UUID]int64, len(g.nodes))
	earliestFinish := make(map[id.UUID]int64, len(g.nodes))

	var projectDuration int64

	for _, taskID := range order {
		start := int64(0)

		for _, edge := range incoming[taskID] {
			candidate, err := safeAddInt64(
				earliestStart[edge.predecessor],
				edge.offset,
			)
			if err != nil {
				return CriticalPathResult{}, err
			}

			if candidate > start {
				start = candidate
			}
		}

		finish, err := safeAddInt64(start, durations[taskID])
		if err != nil {
			return CriticalPathResult{}, err
		}

		earliestStart[taskID] = start
		earliestFinish[taskID] = finish

		if finish > projectDuration {
			projectDuration = finish
		}
	}

	// Backward pass: calculate latest Task start times while preserving
	// the earliest possible overall project completion time.
	latestStart := make(map[id.UUID]int64, len(g.nodes))
	latestFinish := make(map[id.UUID]int64, len(g.nodes))

	for _, taskID := range order {
		value, err := safeSubtractInt64(
			projectDuration,
			durations[taskID],
		)
		if err != nil {
			return CriticalPathResult{}, err
		}

		latestStart[taskID] = value
	}

	for i := len(order) - 1; i >= 0; i-- {
		taskID := order[i]

		for _, edge := range outgoing[taskID] {
			candidate, err := safeSubtractInt64(
				latestStart[edge.successor],
				edge.offset,
			)
			if err != nil {
				return CriticalPathResult{}, err
			}

			if candidate < latestStart[taskID] {
				latestStart[taskID] = candidate
			}
		}

		if latestStart[taskID] < earliestStart[taskID] {
			return CriticalPathResult{}, fmt.Errorf(
				"%w: inconsistent float for Task %s",
				ErrInvalidGraph,
				taskID.String(),
			)
		}

		finish, err := safeAddInt64(
			latestStart[taskID],
			durations[taskID],
		)
		if err != nil {
			return CriticalPathResult{}, err
		}

		latestFinish[taskID] = finish
	}

	// Calculate total and free float.
	result := CriticalPathResult{
		ProjectDurationMinutes: projectDuration,
		Tasks:                  make([]TaskCriticality, 0, len(order)),
		CriticalTaskIDs:        make([]id.UUID, 0),
		CriticalPaths:          make([][]id.UUID, 0),
	}

	for _, taskID := range order {
		totalFloat, err := safeSubtractInt64(
			latestStart[taskID],
			earliestStart[taskID],
		)
		if err != nil {
			return CriticalPathResult{}, err
		}

		var freeFloat int64

		if len(outgoing[taskID]) == 0 {
			freeFloat, err = safeSubtractInt64(
				projectDuration,
				earliestFinish[taskID],
			)
			if err != nil {
				return CriticalPathResult{}, err
			}
		} else {
			freeFloat = math.MaxInt64

			for _, edge := range outgoing[taskID] {
				requiredSuccessorStart, addErr := safeAddInt64(
					earliestStart[taskID],
					edge.offset,
				)
				if addErr != nil {
					return CriticalPathResult{}, addErr
				}

				float, subtractErr := safeSubtractInt64(
					earliestStart[edge.successor],
					requiredSuccessorStart,
				)
				if subtractErr != nil {
					return CriticalPathResult{}, subtractErr
				}

				if float < freeFloat {
					freeFloat = float
				}
			}
		}

		if totalFloat < 0 || freeFloat < 0 {
			return CriticalPathResult{}, ErrInvalidGraph
		}

		critical := totalFloat == 0

		item := TaskCriticality{
			TaskID:                taskID,
			DurationMinutes:       durations[taskID],
			EarliestStartMinutes:  earliestStart[taskID],
			EarliestFinishMinutes: earliestFinish[taskID],
			LatestStartMinutes:    latestStart[taskID],
			LatestFinishMinutes:   latestFinish[taskID],
			TotalFloatMinutes:     totalFloat,
			FreeFloatMinutes:      freeFloat,
			Critical:              critical,
		}

		result.Tasks = append(result.Tasks, item)

		if critical {
			result.CriticalTaskIDs = append(
				result.CriticalTaskIDs,
				taskID,
			)
		}
	}

	result.CriticalPaths, result.CriticalPathsTruncated =
		buildCriticalPaths(
			order,
			result.Tasks,
			edges,
		)

	return result, nil
}

func validateDurationInput(
	g *Graph,
	durations map[id.UUID]int64,
) error {
	if len(durations) != len(g.nodes) {
		return fmt.Errorf(
			"%w: supplied %d durations for %d graph Tasks",
			ErrInvalidDurationEstimate,
			len(durations),
			len(g.nodes),
		)
	}

	for taskID, duration := range durations {
		if _, exists := g.nodes[taskID]; !exists {
			return fmt.Errorf(
				"%w: unknown Task %s",
				ErrInvalidDurationEstimate,
				taskID.String(),
			)
		}

		if duration < 0 {
			return fmt.Errorf(
				"%w: negative duration for Task %s",
				ErrInvalidDurationEstimate,
				taskID.String(),
			)
		}
	}

	for _, taskID := range g.nodeIDs {
		if _, exists := durations[taskID]; !exists {
			return fmt.Errorf(
				"%w: missing duration for Task %s",
				ErrInvalidDurationEstimate,
				taskID.String(),
			)
		}
	}

	return nil
}

// buildCPMEdge converts all four dependency types into a constraint
// on the successor's earliest start.
//
// S(successor) >= S(predecessor) + offset
//
// FS: offset = predecessor duration + lag
// SS: offset = lag
// FF: offset = predecessor duration - successor duration + lag
// SF: offset = lag - successor duration
func buildCPMEdge(
	dependency domain.TaskDependency,
	durations map[id.UUID]int64,
) (cpmEdge, error) {
	predecessor := dependency.PredecessorTaskID()
	successor := dependency.SuccessorTaskID()

	predecessorDuration := durations[predecessor]
	successorDuration := durations[successor]
	lag := int64(dependency.LagMinutes())

	var offset int64
	var err error

	switch dependency.Type() {
	case domain.DependencyFinishToStart:
		offset, err = safeAddInt64(predecessorDuration, lag)

	case domain.DependencyStartToStart:
		offset = lag

	case domain.DependencyFinishToFinish:
		offset, err = safeSubtractInt64(
			predecessorDuration,
			successorDuration,
		)
		if err == nil {
			offset, err = safeAddInt64(offset, lag)
		}

	case domain.DependencyStartToFinish:
		offset, err = safeSubtractInt64(
			lag,
			successorDuration,
		)

	default:
		return cpmEdge{}, ErrInvalidGraph
	}

	if err != nil {
		return cpmEdge{}, err
	}

	return cpmEdge{
		predecessor: predecessor,
		successor:   successor,
		offset:      offset,
	}, nil
}

func flattenLayers(layers [][]id.UUID) []id.UUID {
	result := make([]id.UUID, 0)

	for _, layer := range layers {
		result = append(result, layer...)
	}

	return result
}

func safeAddInt64(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, ErrDurationOverflow
	}

	if b < 0 && a < math.MinInt64-b {
		return 0, ErrDurationOverflow
	}

	return a + b, nil
}

func safeSubtractInt64(a, b int64) (int64, error) {
	if b > 0 && a < math.MinInt64+b {
		return 0, ErrDurationOverflow
	}

	if b < 0 && a > math.MaxInt64+b {
		return 0, ErrDurationOverflow
	}

	return a - b, nil
}

func buildCriticalPaths(
	order []id.UUID,
	tasks []TaskCriticality,
	edges []cpmEdge,
) ([][]id.UUID, bool) {
	critical := make(map[id.UUID]bool, len(tasks))
	taskByID := make(map[id.UUID]TaskCriticality, len(tasks))

	for _, task := range tasks {
		critical[task.TaskID] = task.Critical
		taskByID[task.TaskID] = task
	}

	outgoing := make(map[id.UUID][]id.UUID)
	incoming := make(map[id.UUID][]id.UUID)

	for _, edge := range edges {
		if !critical[edge.predecessor] ||
			!critical[edge.successor] {
			continue
		}

		requiredStart, err := safeAddInt64(
			taskByID[edge.predecessor].EarliestStartMinutes,
			edge.offset,
		)
		if err != nil {
			continue
		}

		if requiredStart != taskByID[edge.successor].EarliestStartMinutes {
			continue
		}

		outgoing[edge.predecessor] = append(
			outgoing[edge.predecessor],
			edge.successor,
		)

		incoming[edge.successor] = append(
			incoming[edge.successor],
			edge.predecessor,
		)
	}

	for taskID := range outgoing {
		sort.Slice(outgoing[taskID], func(i, j int) bool {
			return outgoing[taskID][i].String() <
				outgoing[taskID][j].String()
		})
	}

	starts := make([]id.UUID, 0)

	for _, taskID := range order {
		if critical[taskID] && len(incoming[taskID]) == 0 {
			starts = append(starts, taskID)
		}
	}

	paths := make([][]id.UUID, 0)
	truncated := false
	path := make([]id.UUID, 0, len(order))

	var visit func(id.UUID)

	visit = func(current id.UUID) {
		if truncated {
			return
		}

		path = append(path, current)

		successors := outgoing[current]

		if len(successors) == 0 {
			if len(paths) == maxCriticalPaths {
				truncated = true
			} else {
				paths = append(
					paths,
					append([]id.UUID(nil), path...),
				)
			}

			path = path[:len(path)-1]
			return
		}

		for _, successor := range successors {
			if truncated {
				break
			}

			visit(successor)
		}

		path = path[:len(path)-1]
	}

	for _, taskID := range starts {
		if truncated {
			break
		}

		visit(taskID)
	}

	return paths, truncated
}
