package scheduling

import (
	"fmt"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type PlacementReason string

const (
	PlacementScheduled         PlacementReason = "scheduled"
	PlacementDependencyBlocked PlacementReason = "dependency_blocked"
	PlacementMissingEstimate   PlacementReason = "missing_duration_estimate"
	PlacementZeroDuration      PlacementReason = "zero_duration_no_block_required"
	PlacementNoCapacity        PlacementReason = "no_contiguous_capacity"
	PlacementDeadline          PlacementReason = "deadline_prevents_placement"
)

// PlacementRequest describes one Task's timing constraints.
// Estimate may come directly from the Task or from the accepted 6.3 baseline.
// EarliestFinish supports a known finish gate without delaying the start
// longer than necessary. Deadline is an inclusive latest finish instant.
type PlacementRequest struct {
	TaskID            id.UUID
	Estimate          *taskdomain.DurationEstimate
	DependencyBlocked bool
	EarliestStart     *time.Time
	EarliestFinish    *time.Time
	Deadline          *time.Time
}

type PlacementResult struct {
	TaskID    id.UUID
	Reason    PlacementReason
	Block     *Interval
	Remaining []Interval
}

// AllocateFirstSlot places one uninterrupted block using likely duration.
// Free intervals must be in chronological order and disjoint. Touching
// intervals are accepted and joined. Caller-owned input is never modified.
func AllocateFirstSlot(
	request PlacementRequest,
	free []Interval,
) (PlacementResult, error) {
	if request.TaskID.IsZero() {
		return PlacementResult{}, taskdomain.ErrInvalidTaskID
	}
	if err := request.Estimate.Validate(); err != nil {
		return PlacementResult{}, fmt.Errorf("invalid planning estimate: %w", err)
	}
	for _, bound := range []*time.Time{
		request.EarliestStart, request.EarliestFinish, request.Deadline,
	} {
		if bound != nil && bound.IsZero() {
			return PlacementResult{}, fmt.Errorf("a supplied timing bound cannot be zero")
		}
	}

	capacity, err := copyFreeCapacity(free)
	if err != nil {
		return PlacementResult{}, err
	}
	result := PlacementResult{TaskID: request.TaskID, Remaining: capacity}

	switch {
	case request.DependencyBlocked:
		result.Reason = PlacementDependencyBlocked
		return result, nil
	case request.Estimate == nil:
		result.Reason = PlacementMissingEstimate
		return result, nil
	}

	minutes := *request.Estimate.LikelyMinutes
	if minutes == 0 {
		result.Reason = PlacementZeroDuration
		return result, nil
	}

	// time.Duration stores nanoseconds in an int64.
	const maxMinutes = int64(1<<63-1) / int64(time.Minute)
	if int64(minutes) > maxMinutes {
		return PlacementResult{}, fmt.Errorf("planning duration exceeds the supported time range")
	}
	duration := time.Duration(minutes) * time.Minute

	result.Reason = PlacementNoCapacity
	for index, window := range capacity {
		start := window.Start
		if request.EarliestStart != nil && request.EarliestStart.After(start) {
			start = request.EarliestStart.UTC()
		}
		if request.EarliestFinish != nil {
			finishGateStart := request.EarliestFinish.UTC().Add(-duration)
			if finishGateStart.After(start) {
				start = finishGateStart
			}
		}

		end := start.Add(duration)
		if end.After(window.End) {
			continue
		}

		// The Task fits this free interval with its dependency bounds.
		// Later intervals cannot improve its finish time.
		if request.Deadline != nil && end.After(*request.Deadline) {
			result.Reason = PlacementDeadline
			return result, nil
		}

		block := Interval{Start: start, End: end}
		result.Block = &block
		result.Reason = PlacementScheduled
		result.Remaining = reserveSlot(capacity, index, block)
		return result, nil
	}

	return result, nil
}

func copyFreeCapacity(free []Interval) ([]Interval, error) {
	result := make([]Interval, 0, len(free))
	for index, supplied := range free {
		current := Interval{Start: supplied.Start.UTC(), End: supplied.End.UTC()}
		if current.Start.IsZero() || current.End.IsZero() ||
			!current.Start.Before(current.End) {
			return nil, fmt.Errorf("free interval %d must have a start before its end", index)
		}

		if len(result) > 0 {
			previous := &result[len(result)-1]
			if current.Start.Before(previous.End) {
				return nil, fmt.Errorf("free interval %d overlaps or is out of order", index)
			}
			if current.Start.Equal(previous.End) {
				previous.End = current.End
				continue
			}
		}
		result = append(result, current)
	}
	return result, nil
}

func reserveSlot(capacity []Interval, index int, block Interval) []Interval {
	result := make([]Interval, 0, len(capacity)+1)
	result = append(result, capacity[:index]...)

	window := capacity[index]
	if window.Start.Before(block.Start) {
		result = append(result, Interval{Start: window.Start, End: block.Start})
	}
	if block.End.Before(window.End) {
		result = append(result, Interval{Start: block.End, End: window.End})
	}

	return append(result, capacity[index+1:]...)
}
