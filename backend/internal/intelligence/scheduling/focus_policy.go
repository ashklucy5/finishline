package scheduling

import (
	"fmt"
	"time"
)

// FocusPolicy applies to a single preview. Zero disables the corresponding
// setting. All values are elapsed minutes.
type FocusPolicy struct {
	MaxFocusMinutes     int
	BufferBeforeMinutes int
	BreakAfterMinutes   int
}

func (p FocusPolicy) Validate() error {
	const maxMinutes = int64(1<<63-1) / int64(time.Minute)
	values := []struct {
		name string
		n    int
	}{
		{"maximum focus", p.MaxFocusMinutes},
		{"preparation buffer", p.BufferBeforeMinutes},
		{"recovery break", p.BreakAfterMinutes},
	}
	for _, v := range values {
		if v.n < 0 || int64(v.n) > maxMinutes {
			return fmt.Errorf("%s must be a supported nonnegative minute count", v.name)
		}
	}
	return nil
}

const (
	PlacementFocusLimit PlacementReason = "focus_limit_exceeded"
	PlacementRestSpace  PlacementReason = "insufficient_space_for_buffer_or_break"
)

type focusPlacement struct {
	PlacementResult
	Preparation *Interval
	Recovery    *Interval
}

// allocateFocusSlot receives canonical capacity from the Project planner.
// Only a successful placement consumes capacity.
func allocateFocusSlot(
	request PlacementRequest,
	free []Interval,
	policy FocusPolicy,
) (focusPlacement, error) {
	if err := policy.Validate(); err != nil {
		return focusPlacement{}, err
	}

	// Establish the ordinary 6.5 result first. This retains its validation,
	// missing/zero semantics, dependency bounds, and deadline explanations.
	base, err := AllocateFirstSlot(request, free)
	if err != nil {
		return focusPlacement{}, err
	}
	if base.Reason == PlacementDependencyBlocked ||
		base.Reason == PlacementMissingEstimate ||
		base.Reason == PlacementZeroDuration {
		return focusPlacement{PlacementResult: base}, nil
	}

	if policy.MaxFocusMinutes > 0 &&
		*request.Estimate.LikelyMinutes > policy.MaxFocusMinutes {
		return focusPlacement{PlacementResult: PlacementResult{
			TaskID: request.TaskID, Reason: PlacementFocusLimit, Remaining: free,
		}}, nil
	}
	if base.Block == nil ||
		(policy.BufferBeforeMinutes == 0 && policy.BreakAfterMinutes == 0) {
		return focusPlacement{PlacementResult: base}, nil
	}

	before := time.Duration(policy.BufferBeforeMinutes) * time.Minute
	after := time.Duration(policy.BreakAfterMinutes) * time.Minute

	// Shrink each candidate interval to the region in which work can occur.
	// Keep its original index so the final reservation includes the margins.
	workWindows := make([]Interval, 0, len(free))
	for _, w := range free {
		left, right := w.Start.Add(before), w.End.Add(-after)
		if left.Before(right) {
			workWindows = append(workWindows, Interval{Start: left, End: right})
		}
	}
	work, err := AllocateFirstSlot(request, workWindows)
	if err != nil {
		return focusPlacement{}, err
	}
	if work.Block == nil {
		reason := work.Reason
		if reason == PlacementNoCapacity {
			reason = PlacementRestSpace
		}
		return focusPlacement{PlacementResult: PlacementResult{
			TaskID: request.TaskID, Reason: reason, Remaining: free,
		}}, nil
	}

	block := *work.Block
	reservation := Interval{Start: block.Start.Add(-before), End: block.End.Add(after)}
	for index, w := range free {
		if reservation.Start.Before(w.Start) || reservation.End.After(w.End) {
			continue
		}
		result := focusPlacement{PlacementResult: PlacementResult{
			TaskID: request.TaskID, Reason: PlacementScheduled, Block: &block,
			Remaining: reserveSlot(free, index, reservation),
		}}
		if before > 0 {
			result.Preparation = &Interval{Start: reservation.Start, End: block.Start}
		}
		if after > 0 {
			result.Recovery = &Interval{Start: block.End, End: reservation.End}
		}
		return result, nil
	}
	return focusPlacement{}, fmt.Errorf("focus reservation fell outside its source interval")
}
