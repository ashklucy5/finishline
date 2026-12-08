package roadmap

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrInvalidProjectionInput = errors.New("invalid roadmap projection input")
	ErrInvalidMilestoneData   = errors.New("invalid milestone data")
	ErrInvalidTaskData        = errors.New("invalid task data")
	ErrInvalidDependencyData  = errors.New("invalid dependency data")
	ErrDuplicateMilestone     = errors.New("duplicate roadmap milestone")
	ErrDuplicateTask          = errors.New("duplicate roadmap task")
	ErrDuplicateDependency    = errors.New("duplicate roadmap dependency")
	ErrUnknownDependencyTask  = errors.New("roadmap dependency references unknown task")
	ErrInvalidProjectionTime  = errors.New("invalid roadmap projection time")
	ErrInvalidRiskWindow      = errors.New("invalid milestone risk window")
)

type milestoneAccumulator struct {
	projection MilestoneProjection
}

type dependencyPair struct {
	from id.UUID
	to   id.UUID
}

// BuildProjectRoadmap creates a deterministic, read-only Project roadmap.
//
// Task membership is determined by the canonical milestone_id field.
// Child Tasks are not automatically assigned to a parent's Milestone.
//
// Task dependency relationships are projected into Milestone-level
// dependency summaries without creating or modifying Milestone records.
func BuildProjectRoadmap(
	snapshot *readmodel.Snapshot,
	options ProjectionOptions,
) (*ProjectRoadmap, error) {
	if snapshot == nil ||
		snapshot.ProjectID.IsZero() ||
		snapshot.Project.ID != snapshot.ProjectID ||
		snapshot.GraphRevision < 1 ||
		snapshot.ReadModelVersion != readmodel.ReadModelVersion ||
		snapshot.Graph == nil {
		return nil, ErrInvalidProjectionInput
	}

	if options.AsOf.IsZero() {
		return nil, ErrInvalidProjectionTime
	}

	if options.AtRiskWindow < 0 {
		return nil, ErrInvalidRiskWindow
	}

	asOf := options.AsOf.UTC()

	result := &ProjectRoadmap{
		ProjectID:     snapshot.ProjectID,
		GraphRevision: snapshot.GraphRevision,
		GeneratedAt:   asOf,
		AtRiskWindow:  options.AtRiskWindow,

		Milestones:   make([]MilestoneProjection, 0, len(snapshot.Milestones)),
		Dependencies: make([]MilestoneDependency, 0),

		TotalMilestoneCount: len(snapshot.Milestones),
	}

	milestones := make(
		map[id.UUID]*milestoneAccumulator,
		len(snapshot.Milestones),
	)

	for _, milestone := range snapshot.Milestones {
		if milestone.ID.IsZero() ||
			milestone.Title == "" ||
			milestone.Revision < 1 ||
			!projectdomain.MilestoneStatus(milestone.Status).IsValid() {
			return nil, ErrInvalidMilestoneData
		}

		if _, exists := milestones[milestone.ID]; exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrDuplicateMilestone,
				milestone.ID.String(),
			)
		}

		projection := MilestoneProjection{
			ID:          milestone.ID,
			Title:       milestone.Title,
			Description: milestone.Description,
			Sequence:    milestone.Sequence,
			Status:      milestone.Status,
			Revision:    milestone.Revision,
			Progress:    TaskProgress{},
		}

		if milestone.TargetAtMS != nil {
			target := time.UnixMilli(*milestone.TargetAtMS).UTC()
			projection.TargetAt = &target
		}

		milestones[milestone.ID] = &milestoneAccumulator{
			projection: projection,
		}
	}

	tasks := make(
		map[id.UUID]readmodel.TaskNode,
		len(snapshot.Tasks),
	)

	for _, task := range snapshot.Tasks {
		if task.ID.IsZero() ||
			task.Title == "" ||
			task.Revision < 1 ||
			!validTaskState(task.GraphState) {
			return nil, ErrInvalidTaskData
		}

		if _, exists := tasks[task.ID]; exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrDuplicateTask,
				task.ID.String(),
			)
		}

		tasks[task.ID] = task

		addTaskProgress(
			&result.ProjectProgress,
			task.GraphState,
		)

		if task.MilestoneID == nil {
			result.UnassignedTaskCount++
			continue
		}

		accumulator, exists := milestones[*task.MilestoneID]

		if !exists {
			// An archived or absent Milestone is not recreated.
			result.UnassignedTaskCount++
			continue
		}

		addTaskProgress(
			&accumulator.projection.Progress,
			task.GraphState,
		)
	}

	finalizeProgress(&result.ProjectProgress)

	for _, accumulator := range milestones {
		finalizeProgress(&accumulator.projection.Progress)

		accumulator.projection.ScheduleSignal = calculateScheduleSignal(
			accumulator.projection.Status,
			accumulator.projection.TargetAt,
			asOf,
			options.AtRiskWindow,
		)

		accumulator.projection.CompletionStatusMismatch =
			accumulator.projection.Status == string(projectdomain.MilestoneStatusCompleted) &&
				accumulator.projection.Progress.Total > 0 &&
				accumulator.projection.Progress.Completed !=
					accumulator.projection.Progress.Total

		switch accumulator.projection.ScheduleSignal {
		case ScheduleOverdue:
			result.OverdueMilestoneCount++

		case ScheduleAtRisk:
			result.AtRiskMilestoneCount++

		case ScheduleCompleted:
			result.CompletedMilestoneCount++
		}
	}

	dependencies, err := projectDependencySummary(
		snapshot.Dependencies,
		tasks,
		milestones,
	)
	if err != nil {
		return nil, err
	}

	result.Dependencies = dependencies

	for _, accumulator := range milestones {
		result.Milestones = append(
			result.Milestones,
			accumulator.projection,
		)
	}

	sort.Slice(result.Milestones, func(i, j int) bool {
		left := result.Milestones[i]
		right := result.Milestones[j]

		if left.Sequence != right.Sequence {
			return left.Sequence < right.Sequence
		}

		return left.ID.String() < right.ID.String()
	})

	return result, nil
}

func addTaskProgress(
	progress *TaskProgress,
	state graph.NodeState,
) {
	progress.Total++

	switch state {
	case graph.NodeCompleted:
		progress.Completed++

	case graph.NodeInProgress:
		progress.InProgress++

	case graph.NodeOnHold:
		progress.OnHold++

	case graph.NodePending:
		progress.Pending++

	case graph.NodeUnavailable:
		progress.Unavailable++

	case graph.NodeSkipped:
		progress.Skipped++
	}
}

func finalizeProgress(progress *TaskProgress) {
	if progress == nil || progress.Total == 0 {
		return
	}

	progress.CompletionPercent = math.Round(
		(float64(progress.Completed)/float64(progress.Total)*100)*100,
	) / 100
}

func validTaskState(state graph.NodeState) bool {
	switch state {
	case graph.NodePending,
		graph.NodeInProgress,
		graph.NodeCompleted,
		graph.NodeOnHold,
		graph.NodeUnavailable,
		graph.NodeSkipped:
		return true

	default:
		return false
	}
}

func calculateScheduleSignal(
	status string,
	targetAt *time.Time,
	asOf time.Time,
	atRiskWindow time.Duration,
) ScheduleSignal {
	switch projectdomain.MilestoneStatus(status) {
	case projectdomain.MilestoneStatusCompleted:
		return ScheduleCompleted

	case projectdomain.MilestoneStatusCancelled:
		return ScheduleCancelled

	case projectdomain.MilestoneStatusMissed:
		return ScheduleMissed
	}

	if targetAt == nil {
		return ScheduleNoTarget
	}

	target := targetAt.UTC()

	if !target.After(asOf) {
		return ScheduleOverdue
	}

	if atRiskWindow > 0 &&
		!target.After(asOf.Add(atRiskWindow)) {
		return ScheduleAtRisk
	}

	return ScheduleOnTrack
}

// projectDependencySummary aggregates Task dependencies into
// Milestone-to-Milestone relationships.
//
// Dependencies with an unassigned endpoint are counted separately.
// Dependencies entirely outside the active Milestone projection
// are not represented as Milestone dependencies.
func projectDependencySummary(
	dependencies []readmodel.DependencyEdge,
	tasks map[id.UUID]readmodel.TaskNode,
	milestones map[id.UUID]*milestoneAccumulator,
) ([]MilestoneDependency, error) {
	seen := make(map[[2]id.UUID]struct{}, len(dependencies))

	pairs := make(map[dependencyPair]map[string]int)

	for _, dependency := range dependencies {
		if dependency.PredecessorTaskID.IsZero() ||
			dependency.SuccessorTaskID.IsZero() ||
			dependency.PredecessorTaskID == dependency.SuccessorTaskID ||
			dependency.LagMinutes < 0 ||
			!validDependencyType(dependency.Type) {
			return nil, ErrInvalidDependencyData
		}

		key := [2]id.UUID{
			dependency.PredecessorTaskID,
			dependency.SuccessorTaskID,
		}

		if _, exists := seen[key]; exists {
			return nil, ErrDuplicateDependency
		}
		seen[key] = struct{}{}

		predecessor, predecessorExists := tasks[dependency.PredecessorTaskID]
		successor, successorExists := tasks[dependency.SuccessorTaskID]

		if !predecessorExists || !successorExists {
			return nil, fmt.Errorf(
				"%w: %s -> %s",
				ErrUnknownDependencyTask,
				dependency.PredecessorTaskID.String(),
				dependency.SuccessorTaskID.String(),
			)
		}

		var predecessorMilestone *id.UUID
		var successorMilestone *id.UUID

		if predecessor.MilestoneID != nil {
			if _, exists := milestones[*predecessor.MilestoneID]; exists {
				predecessorMilestone = predecessor.MilestoneID
			}
		}

		if successor.MilestoneID != nil {
			if _, exists := milestones[*successor.MilestoneID]; exists {
				successorMilestone = successor.MilestoneID
			}
		}

		switch {
		case predecessorMilestone == nil && successorMilestone == nil:
			// Both endpoints are outside the active Milestone projection.

		case predecessorMilestone == nil:
			milestones[*successorMilestone].projection.UnassignedIncomingDependencyCount++

		case successorMilestone == nil:
			milestones[*predecessorMilestone].projection.UnassignedOutgoingDependencyCount++

		case *predecessorMilestone == *successorMilestone:
			milestones[*predecessorMilestone].projection.InternalDependencyCount++

		default:
			from := *predecessorMilestone
			to := *successorMilestone

			pair := dependencyPair{
				from: from,
				to:   to,
			}

			if pairs[pair] == nil {
				pairs[pair] = make(map[string]int)
			}

			pairs[pair][dependency.Type]++

			milestones[from].projection.OutgoingMilestoneDependencyCount++
			milestones[to].projection.IncomingMilestoneDependencyCount++
		}
	}

	pairKeys := make([]dependencyPair, 0, len(pairs))

	for pair := range pairs {
		pairKeys = append(pairKeys, pair)
	}

	sort.Slice(pairKeys, func(i, j int) bool {
		if pairKeys[i].from != pairKeys[j].from {
			return pairKeys[i].from.String() < pairKeys[j].from.String()
		}

		return pairKeys[i].to.String() < pairKeys[j].to.String()
	})

	result := make([]MilestoneDependency, 0, len(pairKeys))

	for _, pair := range pairKeys {
		typeCounts := pairs[pair]

		types := make([]DependencyTypeCount, 0, len(typeCounts))
		total := 0

		for dependencyType, count := range typeCounts {
			types = append(types, DependencyTypeCount{
				Type:  dependencyType,
				Count: count,
			})

			total += count
		}

		sort.Slice(types, func(i, j int) bool {
			return types[i].Type < types[j].Type
		})

		result = append(result, MilestoneDependency{
			FromMilestoneID:     pair.from,
			ToMilestoneID:       pair.to,
			TaskDependencyCount: total,
			Types:               types,
		})
	}

	return result, nil
}

func validDependencyType(value string) bool {
	switch taskdomain.DependencyType(value) {
	case taskdomain.DependencyFinishToStart,
		taskdomain.DependencyStartToStart,
		taskdomain.DependencyFinishToFinish,
		taskdomain.DependencyStartToFinish:
		return true

	default:
		return false
	}
}
