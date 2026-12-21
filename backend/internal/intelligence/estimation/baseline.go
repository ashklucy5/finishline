package estimation

import (
	"bytes"
	"fmt"
	"math"
	"sort"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Source string

const (
	SourceMissing  Source = "missing"
	SourceExplicit Source = "explicit"
	SourceHistory  Source = "category_history"
)

type Confidence string

const (
	ConfidenceUnknown  Confidence = "unknown"
	ConfidenceLimited  Confidence = "limited"
	ConfidenceModerate Confidence = "moderate"
)

type Reason string

const (
	ReasonExplicitLikely Reason = "explicit_likely_only"

	ReasonExplicitRange Reason = "explicit_three_point_range"

	ReasonNoCategory Reason = "no_life_area_for_comparison"

	ReasonNoHistory Reason = "no_comparable_measured_history"

	ReasonInsufficientHistory Reason = "insufficient_comparable_measured_history"

	ReasonHistoricalRange Reason = "comparable_measured_task_durations"

	ReasonHistoricalAdaptive Reason = "comparable_measured_task_durations_with_recency"
)

const (
	MinimumHistoryTasks = 3

	AdaptiveSmoothingFactor = 0.25

	MedianPolicyVersion = "median-percentile-v1"

	AdaptivePolicyVersion = "median-ewma-v1"
)

// CompletedEffort is one completed Task's measured total active effort.
// Session observations must be aggregated by Task before estimation.
//
// CompletedAt establishes chronological ordering for adaptive estimates.
// A zero timestamp means chronological evidence is unavailable.
type CompletedEffort struct {
	TaskID        id.UUID
	TaskType      taskdomain.TaskType
	LifeAreaID    id.UUID
	ActiveMinutes int
	CompletedAt   time.Time
}

type Baseline struct {
	TaskID     id.UUID    `json:"task_id"`
	Source     Source     `json:"source"`
	Confidence Confidence `json:"confidence"`
	Reason     Reason     `json:"reason"`

	Estimate *taskdomain.DurationEstimate `json:"estimate,omitempty"`

	HistoryTasks int `json:"history_tasks"`

	HistoryMedianMins *int `json:"history_median_minutes,omitempty"`

	HistoryP75Mins *int `json:"history_p75_minutes,omitempty"`

	HistoryEWMAMins *int `json:"history_ewma_minutes,omitempty"`

	HistoryLatestCompletedAt *time.Time `json:"history_latest_completed_at,omitempty"`

	HistoryPolicy string `json:"history_policy,omitempty"`
}

// Resolve produces an advisory planning estimate.
// It never updates a Task or its execution history.
func Resolve(
	task *taskdomain.Task,
	history []CompletedEffort,
) (Baseline, error) {
	if task == nil || task.ID().IsZero() {
		return Baseline{}, taskdomain.ErrInvalidTaskID
	}

	result := Baseline{
		TaskID:     task.ID(),
		Source:     SourceMissing,
		Confidence: ConfidenceUnknown,
	}

	// Explicit user estimates always take precedence.
	if explicit := task.Estimate(); explicit != nil {
		if err := explicit.Validate(); err != nil {
			return Baseline{}, fmt.Errorf(
				"invalid explicit Task estimate: %w",
				err,
			)
		}

		result.Source = SourceExplicit
		result.Estimate = explicit
		result.Confidence = ConfidenceLimited
		result.Reason = ReasonExplicitLikely

		if explicit.MinimumMinutes != nil {
			result.Confidence = ConfidenceModerate
			result.Reason = ReasonExplicitRange
		}

		return result, nil
	}

	area := task.LifeAreaID()

	if area == nil {
		result.Reason = ReasonNoCategory
		return result, nil
	}

	observations := make(map[id.UUID]CompletedEffort)

	for _, observation := range history {
		if observation.TaskID == task.ID() ||
			observation.TaskType != task.Type() ||
			observation.LifeAreaID != *area {
			continue
		}

		if observation.TaskID.IsZero() ||
			observation.ActiveMinutes < 0 {
			return Baseline{}, fmt.Errorf(
				"invalid measured effort for comparable Task %s",
				observation.TaskID,
			)
		}

		if !observation.CompletedAt.IsZero() {
			observation.CompletedAt =
				observation.CompletedAt.UTC()
		}

		previous, exists := observations[observation.TaskID]

		if exists {
			if previous.ActiveMinutes != observation.ActiveMinutes {
				return Baseline{}, fmt.Errorf(
					"conflicting measured effort totals for Task %s",
					observation.TaskID,
				)
			}

			if !previous.CompletedAt.IsZero() &&
				!observation.CompletedAt.IsZero() &&
				!previous.CompletedAt.Equal(
					observation.CompletedAt,
				) {
				return Baseline{}, fmt.Errorf(
					"conflicting completion timestamps for Task %s",
					observation.TaskID,
				)
			}

			// Prefer known chronological evidence when duplicate
			// observations otherwise describe the same measurement.
			if observation.CompletedAt.IsZero() {
				continue
			}
		}

		observations[observation.TaskID] = observation
	}

	result.HistoryTasks = len(observations)

	switch {
	case result.HistoryTasks == 0:
		result.Reason = ReasonNoHistory
		return result, nil

	case result.HistoryTasks < MinimumHistoryTasks:
		result.Reason = ReasonInsufficientHistory
		return result, nil
	}

	minutes := make([]int, 0, result.HistoryTasks)

	ordered := make(
		[]CompletedEffort,
		0,
		result.HistoryTasks,
	)

	completeChronology := true

	for _, observation := range observations {
		minutes = append(
			minutes,
			observation.ActiveMinutes,
		)

		ordered = append(ordered, observation)

		if observation.CompletedAt.IsZero() {
			completeChronology = false
		}
	}

	sort.Ints(minutes)

	count := len(minutes)

	minimum := minutes[0]
	maximum := minutes[count-1]

	lower := minutes[(count-1)/2]
	upper := minutes[count/2]

	median := lower + (upper-lower)/2

	// Nearest-rank P75.
	p75 := minutes[count-1-count/4]

	likely := median

	result.Source = SourceHistory
	result.Confidence = ConfidenceLimited
	result.Reason = ReasonHistoricalRange

	result.HistoryMedianMins = &median
	result.HistoryP75Mins = &p75

	result.HistoryPolicy = MedianPolicyVersion

	if completeChronology {
		sort.Slice(ordered, func(i, j int) bool {
			left := ordered[i]
			right := ordered[j]

			if !left.CompletedAt.Equal(right.CompletedAt) {
				return left.CompletedAt.Before(
					right.CompletedAt,
				)
			}

			// Equal timestamps use a deterministic tie-breaker.
			return bytes.Compare(
				left.TaskID[:],
				right.TaskID[:],
			) < 0
		})

		ewma := calculateEWMA(
			ordered,
			minimum,
			maximum,
		)

		// Recent increases in effort raise the planning estimate.
		// Recent decreases do not independently justify shortening
		// the established median.
		if ewma > likely {
			likely = ewma
		}

		latest := ordered[len(ordered)-1].CompletedAt

		result.HistoryEWMAMins = &ewma

		result.HistoryLatestCompletedAt = &latest

		result.HistoryPolicy = AdaptivePolicyVersion

		result.Reason = ReasonHistoricalAdaptive
	}

	estimate, err := taskdomain.NewDurationEstimate(
		minimum,
		likely,
		maximum,
	)
	if err != nil {
		return Baseline{}, fmt.Errorf(
			"derive historical estimate: %w",
			err,
		)
	}

	result.Estimate = estimate

	return result, nil
}

// calculateEWMA assumes observations are nonempty and chronologically
// ordered. The estimate remains bounded by the observed range.
func calculateEWMA(
	observations []CompletedEffort,
	minimum int,
	maximum int,
) int {
	average := float64(observations[0].ActiveMinutes)

	for _, observation := range observations[1:] {
		measured := float64(observation.ActiveMinutes)

		average += AdaptiveSmoothingFactor *
			(measured - average)
	}

	rounded := math.Round(average)

	// Clamp before integer conversion.
	if rounded <= float64(minimum) {
		return minimum
	}

	if rounded >= float64(maximum) {
		return maximum
	}

	return int(rounded)
}
