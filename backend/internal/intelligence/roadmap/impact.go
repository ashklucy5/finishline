package roadmap

import (
	"errors"
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrInvalidImpactInput       = errors.New("invalid roadmap impact input")
	ErrMissingDurationEstimate  = errors.New("missing exact Task duration estimate")
	ErrUnknownImpactTask        = errors.New("impact scenario references unknown Task")
	ErrNegativeDurationOverride = errors.New("negative duration override")
	ErrNegativeDurationIncrease = errors.New("negative duration increase")
)

type MissingDurationEstimate struct {
	TaskID id.UUID `json:"task_id"`
	Title  string  `json:"title"`
}

type MissingDurationEstimatesError struct {
	Tasks []MissingDurationEstimate
}

func (e *MissingDurationEstimatesError) Error() string {
	if e == nil {
		return ErrMissingDurationEstimate.Error()
	}

	return fmt.Sprintf(
		"%s: %d Task estimates missing",
		ErrMissingDurationEstimate,
		len(e.Tasks),
	)
}

func (e *MissingDurationEstimatesError) Unwrap() error {
	return ErrMissingDurationEstimate
}

type RoadmapImpactInput struct {
	// DurationOverrides supplies exact scenario estimates when
	// canonical Tasks do not have an exact estimate.
	DurationOverrides map[id.UUID]int64

	// DurationIncreases adds estimated minutes to selected Tasks.
	DurationIncreases map[id.UUID]int64
}

type MilestoneImpact struct {
	MilestoneID id.UUID `json:"milestone_id"`
	Title       string  `json:"title"`
	Sequence    int     `json:"sequence"`

	DirectlyAffectedTaskCount int `json:"directly_affected_task_count"`
	ImpactedTaskCount         int `json:"impacted_task_count"`

	BaselineCriticalTaskCount int `json:"baseline_critical_task_count"`
	AdjustedCriticalTaskCount int `json:"adjusted_critical_task_count"`

	MaximumStartDelayMinutes  int64 `json:"maximum_start_delay_minutes"`
	MaximumFinishDelayMinutes int64 `json:"maximum_finish_delay_minutes"`

	DirectlyAffected   bool `json:"directly_affected"`
	Impacted           bool `json:"impacted"`
	CriticalityChanged bool `json:"criticality_changed"`
}

type RoadmapImpactResult struct {
	ProjectID     id.UUID `json:"project_id"`
	GraphRevision int64   `json:"graph_revision"`

	BaselineProjectDurationMinutes int64 `json:"baseline_project_duration_minutes"`
	AdjustedProjectDurationMinutes int64 `json:"adjusted_project_duration_minutes"`
	ProjectDelayMinutes            int64 `json:"project_delay_minutes"`

	ProjectCompletionDelayed bool `json:"project_completion_delayed"`

	DirectlyAffectedTaskIDs []id.UUID `json:"directly_affected_task_ids"`
	ImpactedTaskIDs         []id.UUID `json:"impacted_task_ids"`

	BaselineCriticalTaskIDs []id.UUID `json:"baseline_critical_task_ids"`
	AdjustedCriticalTaskIDs []id.UUID `json:"adjusted_critical_task_ids"`

	BaselineCriticalPaths [][]id.UUID `json:"baseline_critical_paths"`
	AdjustedCriticalPaths [][]id.UUID `json:"adjusted_critical_paths"`

	BaselineCriticalPathsTruncated bool `json:"baseline_critical_paths_truncated"`
	AdjustedCriticalPathsTruncated bool `json:"adjusted_critical_paths_truncated"`

	Milestones []MilestoneImpact `json:"milestones"`

	UnassignedImpactedTaskCount int `json:"unassigned_impacted_task_count"`

	ReasonCodes []string `json:"reason_codes"`
}

func AnalyzeRoadmapImpact(
	snapshot *readmodel.Snapshot,
	input RoadmapImpactInput,
) (*RoadmapImpactResult, error) {
	if snapshot == nil ||
		snapshot.ProjectID.IsZero() ||
		snapshot.Project.ID != snapshot.ProjectID ||
		snapshot.GraphRevision < 1 ||
		snapshot.ReadModelVersion != readmodel.ReadModelVersion ||
		snapshot.Graph == nil {
		return nil, ErrInvalidImpactInput
	}

	if len(input.DurationOverrides) > len(snapshot.Tasks) ||
		len(input.DurationIncreases) > len(snapshot.Tasks) {
		return nil, ErrInvalidImpactInput
	}

	tasks := make(map[id.UUID]readmodel.TaskNode, len(snapshot.Tasks))
	durations := make(map[id.UUID]int64, len(snapshot.Tasks))

	for _, task := range snapshot.Tasks {
		if task.ID.IsZero() || task.Title == "" {
			return nil, ErrInvalidImpactInput
		}

		if _, exists := tasks[task.ID]; exists {
			return nil, fmt.Errorf(
				"%w: duplicate Task %s",
				ErrInvalidImpactInput,
				task.ID.String(),
			)
		}

		tasks[task.ID] = task

		if override, exists := input.DurationOverrides[task.ID]; exists {
			if override < 0 {
				return nil, fmt.Errorf(
					"%w: Task %s",
					ErrNegativeDurationOverride,
					task.ID.String(),
				)
			}

			durations[task.ID] = override
			continue
		}

		if task.EstimateMinutes == nil {
			continue
		}

		if *task.EstimateMinutes < 0 {
			return nil, fmt.Errorf(
				"%w: Task %s",
				ErrNegativeDurationOverride,
				task.ID.String(),
			)
		}

		durations[task.ID] = *task.EstimateMinutes
	}

	for taskID := range input.DurationOverrides {
		if _, exists := tasks[taskID]; !exists {
			return nil, fmt.Errorf(
				"%w: duration override for Task %s",
				ErrUnknownImpactTask,
				taskID.String(),
			)
		}
	}

	for taskID, increase := range input.DurationIncreases {
		if _, exists := tasks[taskID]; !exists {
			return nil, fmt.Errorf(
				"%w: duration increase for Task %s",
				ErrUnknownImpactTask,
				taskID.String(),
			)
		}

		if increase < 0 {
			return nil, fmt.Errorf(
				"%w: Task %s",
				ErrNegativeDurationIncrease,
				taskID.String(),
			)
		}
	}

	missing := make([]MissingDurationEstimate, 0)

	for _, task := range snapshot.Tasks {
		if _, exists := durations[task.ID]; !exists {
			missing = append(missing, MissingDurationEstimate{
				TaskID: task.ID,
				Title:  task.Title,
			})
		}
	}

	if len(missing) > 0 {
		sort.Slice(missing, func(i, j int) bool {
			return missing[i].TaskID.String() < missing[j].TaskID.String()
		})

		return nil, &MissingDurationEstimatesError{
			Tasks: missing,
		}
	}

	impact, err := snapshot.Graph.AnalyzeImpact(
		graph.ImpactInput{
			Durations:         durations,
			DurationIncreases: input.DurationIncreases,
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"calculate roadmap impact: %w",
			err,
		)
	}

	result := &RoadmapImpactResult{
		ProjectID:     snapshot.ProjectID,
		GraphRevision: snapshot.GraphRevision,

		BaselineProjectDurationMinutes: impact.BaselineProjectDurationMinutes,
		AdjustedProjectDurationMinutes: impact.AdjustedProjectDurationMinutes,
		ProjectDelayMinutes:            impact.ProjectDelayMinutes,

		ProjectCompletionDelayed: impact.ProjectDelayMinutes > 0,

		DirectlyAffectedTaskIDs: append(
			[]id.UUID(nil),
			impact.DirectlyAffectedTaskIDs...,
		),

		ImpactedTaskIDs: append(
			[]id.UUID(nil),
			impact.ImpactedTaskIDs...,
		),

		BaselineCriticalTaskIDs: append(
			[]id.UUID(nil),
			impact.BaselineCriticalPath.CriticalTaskIDs...,
		),

		AdjustedCriticalTaskIDs: append(
			[]id.UUID(nil),
			impact.AdjustedCriticalPath.CriticalTaskIDs...,
		),

		BaselineCriticalPaths: clonePaths(
			impact.BaselineCriticalPath.CriticalPaths,
		),

		AdjustedCriticalPaths: clonePaths(
			impact.AdjustedCriticalPath.CriticalPaths,
		),

		BaselineCriticalPathsTruncated: impact.BaselineCriticalPath.CriticalPathsTruncated,
		AdjustedCriticalPathsTruncated: impact.AdjustedCriticalPath.CriticalPathsTruncated,

		Milestones:  make([]MilestoneImpact, 0, len(snapshot.Milestones)),
		ReasonCodes: make([]string, 0),
	}

	for _, milestone := range snapshot.Milestones {
		projection := MilestoneImpact{
			MilestoneID: milestone.ID,
			Title:       milestone.Title,
			Sequence:    milestone.Sequence,
		}

		baselineCritical := make(map[id.UUID]struct{})
		adjustedCritical := make(map[id.UUID]struct{})

		for _, task := range snapshot.Tasks {
			if task.MilestoneID == nil ||
				*task.MilestoneID != milestone.ID {
				continue
			}

			taskImpact, exists := findTaskImpact(
				impact.Tasks,
				task.ID,
			)
			if !exists {
				continue
			}

			if taskImpact.DirectlyAffected {
				projection.DirectlyAffectedTaskCount++
			}

			if taskImpact.StartDelayMinutes > 0 ||
				taskImpact.FinishDelayMinutes > 0 {
				projection.ImpactedTaskCount++
			}

			if taskImpact.BaselineCritical {
				projection.BaselineCriticalTaskCount++
				baselineCritical[task.ID] = struct{}{}
			}

			if taskImpact.AdjustedCritical {
				projection.AdjustedCriticalTaskCount++
				adjustedCritical[task.ID] = struct{}{}
			}

			if taskImpact.StartDelayMinutes >
				projection.MaximumStartDelayMinutes {
				projection.MaximumStartDelayMinutes =
					taskImpact.StartDelayMinutes
			}

			if taskImpact.FinishDelayMinutes >
				projection.MaximumFinishDelayMinutes {
				projection.MaximumFinishDelayMinutes =
					taskImpact.FinishDelayMinutes
			}
		}

		projection.DirectlyAffected =
			projection.DirectlyAffectedTaskCount > 0

		projection.Impacted =
			projection.ImpactedTaskCount > 0

		projection.CriticalityChanged =
			!sameTaskSet(baselineCritical, adjustedCritical)

		if projection.DirectlyAffected {
			result.ReasonCodes = append(
				result.ReasonCodes,
				"milestone_contains_directly_affected_tasks",
			)
		}

		if projection.Impacted && !projection.DirectlyAffected {
			result.ReasonCodes = append(
				result.ReasonCodes,
				"milestone_affected_by_upstream_delay",
			)
		}

		if projection.CriticalityChanged {
			result.ReasonCodes = append(
				result.ReasonCodes,
				"milestone_criticality_changed",
			)
		}

		result.Milestones = append(
			result.Milestones,
			projection,
		)
	}

	impactedTasks := make(map[id.UUID]struct{}, len(impact.ImpactedTaskIDs))

	for _, taskID := range impact.ImpactedTaskIDs {
		impactedTasks[taskID] = struct{}{}
	}

	for _, task := range snapshot.Tasks {
		if _, impacted := impactedTasks[task.ID]; !impacted {
			continue
		}

		if task.MilestoneID == nil ||
			!containsMilestone(snapshot.Milestones, *task.MilestoneID) {
			result.UnassignedImpactedTaskCount++
		}
	}

	if result.ProjectCompletionDelayed {
		result.ReasonCodes = append(
			result.ReasonCodes,
			"project_completion_delayed",
		)
	} else if len(result.DirectlyAffectedTaskIDs) > 0 {
		result.ReasonCodes = append(
			result.ReasonCodes,
			"project_completion_preserved",
		)
	}

	sort.Slice(result.Milestones, func(i, j int) bool {
		left := result.Milestones[i]
		right := result.Milestones[j]

		if left.Sequence != right.Sequence {
			return left.Sequence < right.Sequence
		}

		return left.MilestoneID.String() < right.MilestoneID.String()
	})

	result.ReasonCodes = uniqueSortedStrings(result.ReasonCodes)

	return result, nil
}

func findTaskImpact(
	impacts []graph.TaskImpact,
	taskID id.UUID,
) (graph.TaskImpact, bool) {
	for _, impact := range impacts {
		if impact.TaskID == taskID {
			return impact, true
		}
	}

	return graph.TaskImpact{}, false
}

func containsMilestone(
	milestones []readmodel.MilestoneNode,
	milestoneID id.UUID,
) bool {
	for _, milestone := range milestones {
		if milestone.ID == milestoneID {
			return true
		}
	}

	return false
}

func sameTaskSet(
	left map[id.UUID]struct{},
	right map[id.UUID]struct{},
) bool {
	if len(left) != len(right) {
		return false
	}

	for taskID := range left {
		if _, exists := right[taskID]; !exists {
			return false
		}
	}

	return true
}

func clonePaths(paths [][]id.UUID) [][]id.UUID {
	if paths == nil {
		return nil
	}

	result := make([][]id.UUID, len(paths))

	for i, path := range paths {
		result[i] = append([]id.UUID(nil), path...)
	}

	return result
}

func uniqueSortedStrings(values []string) []string {
	if len(values) == 0 {
		return values
	}

	sort.Strings(values)

	result := make([]string, 0, len(values))

	for _, value := range values {
		if len(result) == 0 || result[len(result)-1] != value {
			result = append(result, value)
		}
	}

	return result
}
