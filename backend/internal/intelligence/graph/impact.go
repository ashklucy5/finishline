package graph

import (
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// ImpactInput describes increases in estimated Task duration.
//
// A delay of 30 means that the Task's estimated duration increases
// by 30 minutes. It does not represent a calendar-date change.
type ImpactInput struct {
	Durations map[id.UUID]int64

	DurationIncreases map[id.UUID]int64
}

// TaskImpact compares baseline and adjusted CPM values.
type TaskImpact struct {
	TaskID id.UUID `json:"task_id"`

	DirectlyAffected bool `json:"directly_affected"`

	BaselineStartMinutes int64 `json:"baseline_start_minutes"`
	AdjustedStartMinutes int64 `json:"adjusted_start_minutes"`

	BaselineFinishMinutes int64 `json:"baseline_finish_minutes"`
	AdjustedFinishMinutes int64 `json:"adjusted_finish_minutes"`

	StartDelayMinutes  int64 `json:"start_delay_minutes"`
	FinishDelayMinutes int64 `json:"finish_delay_minutes"`

	BaselineCritical bool `json:"baseline_critical"`
	AdjustedCritical bool `json:"adjusted_critical"`
}

// ImpactResult summarizes the propagation of duration increases.
type ImpactResult struct {
	BaselineProjectDurationMinutes int64 `json:"baseline_project_duration_minutes"`
	AdjustedProjectDurationMinutes int64 `json:"adjusted_project_duration_minutes"`

	ProjectDelayMinutes int64 `json:"project_delay_minutes"`

	DirectlyAffectedTaskIDs []id.UUID `json:"directly_affected_task_ids,omitempty"`
	ImpactedTaskIDs         []id.UUID `json:"impacted_task_ids,omitempty"`

	Tasks []TaskImpact `json:"tasks"`

	BaselineCriticalPath CriticalPathResult `json:"baseline_critical_path"`
	AdjustedCriticalPath CriticalPathResult `json:"adjusted_critical_path"`
}

// AnalyzeImpact recalculates the entire dependency graph after supplied
// duration increases and compares it with the baseline CPM result.
//
// The calculation propagates impacts through the existing directed graph.
// It does not modify canonical Task records or dependency relationships.
func (g *Graph) AnalyzeImpact(
	input ImpactInput,
) (ImpactResult, error) {
	if g == nil {
		return ImpactResult{}, ErrInvalidGraph
	}

	baseline, err := g.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: input.Durations,
		},
	)
	if err != nil {
		return ImpactResult{}, err
	}

	if len(input.DurationIncreases) > len(g.nodes) {
		return ImpactResult{}, ErrInvalidAnalysisInput
	}

	adjustedDurations := make(
		map[id.UUID]int64,
		len(input.Durations),
	)

	for taskID, duration := range input.Durations {
		adjustedDurations[taskID] = duration
	}

	directIDs := make([]id.UUID, 0, len(input.DurationIncreases))

	for taskID, increase := range input.DurationIncreases {
		if _, exists := g.nodes[taskID]; !exists {
			return ImpactResult{}, fmt.Errorf(
				"%w: unknown delayed Task %s",
				ErrInvalidAnalysisInput,
				taskID.String(),
			)
		}

		if increase < 0 {
			return ImpactResult{}, ErrInvalidDelayIncrease
		}

		updated, err := safeAddInt64(
			adjustedDurations[taskID],
			increase,
		)
		if err != nil {
			return ImpactResult{}, err
		}

		adjustedDurations[taskID] = updated

		if increase > 0 {
			directIDs = append(directIDs, taskID)
		}
	}

	sort.Slice(directIDs, func(i, j int) bool {
		return directIDs[i].String() < directIDs[j].String()
	})

	adjusted, err := g.AnalyzeCriticalPath(
		CriticalPathInput{
			Durations: adjustedDurations,
		},
	)
	if err != nil {
		return ImpactResult{}, err
	}

	baselineByID := make(
		map[id.UUID]TaskCriticality,
		len(baseline.Tasks),
	)

	adjustedByID := make(
		map[id.UUID]TaskCriticality,
		len(adjusted.Tasks),
	)

	for _, item := range baseline.Tasks {
		baselineByID[item.TaskID] = item
	}

	for _, item := range adjusted.Tasks {
		adjustedByID[item.TaskID] = item
	}

	result := ImpactResult{
		BaselineProjectDurationMinutes: baseline.ProjectDurationMinutes,
		AdjustedProjectDurationMinutes: adjusted.ProjectDurationMinutes,
		BaselineCriticalPath:           baseline,
		AdjustedCriticalPath:           adjusted,
		Tasks:                          make([]TaskImpact, 0, len(g.nodeIDs)),
		DirectlyAffectedTaskIDs:        directIDs,
		ImpactedTaskIDs:                make([]id.UUID, 0),
	}

	projectDelay, err := safeSubtractInt64(
		adjusted.ProjectDurationMinutes,
		baseline.ProjectDurationMinutes,
	)
	if err != nil {
		return ImpactResult{}, err
	}

	result.ProjectDelayMinutes = projectDelay

	for _, taskID := range g.nodeIDs {
		before := baselineByID[taskID]
		after := adjustedByID[taskID]

		startDelay, err := safeSubtractInt64(
			after.EarliestStartMinutes,
			before.EarliestStartMinutes,
		)
		if err != nil {
			return ImpactResult{}, err
		}

		finishDelay, err := safeSubtractInt64(
			after.EarliestFinishMinutes,
			before.EarliestFinishMinutes,
		)
		if err != nil {
			return ImpactResult{}, err
		}

		_, direct := input.DurationIncreases[taskID]

		impact := TaskImpact{
			TaskID:                taskID,
			DirectlyAffected:      direct && input.DurationIncreases[taskID] > 0,
			BaselineStartMinutes:  before.EarliestStartMinutes,
			AdjustedStartMinutes:  after.EarliestStartMinutes,
			BaselineFinishMinutes: before.EarliestFinishMinutes,
			AdjustedFinishMinutes: after.EarliestFinishMinutes,
			StartDelayMinutes:     startDelay,
			FinishDelayMinutes:    finishDelay,
			BaselineCritical:      before.Critical,
			AdjustedCritical:      after.Critical,
		}

		result.Tasks = append(result.Tasks, impact)

		if startDelay > 0 || finishDelay > 0 {
			result.ImpactedTaskIDs = append(
				result.ImpactedTaskIDs,
				taskID,
			)
		}
	}

	return result, nil
}

// ErrInvalidDelayIncrease rejects negative duration changes.
var ErrInvalidDelayIncrease = fmt.Errorf(
	"%w: negative duration increase",
	ErrInvalidAnalysisInput,
)
