package scheduling

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func (s ScheduleSnapshot) Validate(key SchedulePlanKey) error {
	if err := key.Validate(); err != nil {
		return err
	}
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrInvalidScheduleSnapshot, message) }
	if s.ProjectID != key.ProjectID || s.GraphRevision < 1 || strings.TrimSpace(s.AlgorithmVersion) == "" || strings.TrimSpace(s.PriorityVersion) == "" {
		return invalid("missing or mismatched planning source")
	}
	loc, _ := time.LoadLocation(key.TimeZone)
	if !validPlanInterval(s.Horizon) || s.Horizon.Start.In(loc).Format("2006-01-02") != key.PlanDate || s.Horizon.End.Add(-time.Nanosecond).In(loc).Format("2006-01-02") != key.PlanDate {
		return invalid("horizon must lie within the plan's local date")
	}
	if err := s.Focus.Validate(); err != nil {
		return invalid(err.Error())
	}
	working, err := copyFreeCapacity(s.Working)
	if err != nil {
		return invalid(err.Error())
	}
	free, err := copyFreeCapacity(s.Free)
	if err != nil {
		return invalid(err.Error())
	}
	for _, w := range working {
		if !containsPlanInterval(s.Horizon, w) {
			return invalid("working capacity outside horizon")
		}
	}
	for _, w := range free {
		if !containedInCapacity(working, w) {
			return invalid("free capacity outside working windows")
		}
	}
	var expected FeasibilityReport
	expected.Working, _, err = feasibilityCapacity(working)
	if err != nil {
		return invalid(err.Error())
	}
	expected.Available, _, err = feasibilityCapacity(free)
	if err != nil {
		return invalid(err.Error())
	}
	expected.CalendarBusy = expected.Working - expected.Available

	inputs := make(map[id.UUID]ScheduleTaskInput, len(s.Tasks))
	for _, input := range s.Tasks {
		if input.TaskID.IsZero() || input.Revision < 1 || strings.TrimSpace(input.Title) == "" {
			return invalid("invalid task input")
		}
		if _, exists := inputs[input.TaskID]; exists {
			return invalid("duplicate task input")
		}
		if err := input.Deadline.Validate(); err != nil {
			return invalid(err.Error())
		}
		if input.EffectiveDeadline != nil && (input.EffectiveDeadline.IsZero() || input.Deadline == nil) {
			return invalid("invalid effective deadline")
		}
		if err := input.Estimate.Validate(); err != nil {
			return invalid(err.Error())
		}
		inputs[input.TaskID] = input
	}
	if len(s.Decisions) != len(inputs) {
		return invalid("expected one decision per task")
	}
	seen := make(map[id.UUID]bool, len(inputs))
	unplaced := make(map[id.UUID]SlotDecision)
	reservations := make([]Interval, 0, len(inputs))
	for _, d := range s.Decisions {
		input, ok := inputs[d.TaskID]
		if !ok || seen[d.TaskID] || d.Title != input.Title || strings.TrimSpace(d.Reason) == "" {
			return invalid("invalid or duplicate task decision")
		}
		seen[d.TaskID] = true
		if d.Block == nil {
			if d.Preparation != nil || d.Recovery != nil || d.Reason == string(PlacementScheduled) {
				return invalid("incomplete reservation")
			}
			switch d.Reason {
			case string(PlacementZeroDuration):
				if input.Estimate == nil || input.Estimate.LikelyMinutes == nil || *input.Estimate.LikelyMinutes != 0 {
					return invalid("invalid zero-duration decision")
				}
				expected.ZeroDuration++
			case "task_completed", "task_cancelled", "task_on_hold":
				expected.Excluded++
			default:
				expected.Unscheduled++
				unplaced[d.TaskID] = d
			}
			continue
		}
		if d.Reason != string(PlacementScheduled) || !validPlanInterval(*d.Block) || input.Estimate == nil || input.Estimate.LikelyMinutes == nil {
			return invalid("invalid scheduled decision")
		}
		minutes := *input.Estimate.LikelyMinutes
		if minutes <= 0 || int64(minutes) > int64(1<<63-1)/int64(time.Minute) || d.Block.End.Sub(d.Block.Start) != time.Duration(minutes)*time.Minute || (s.Focus.MaxFocusMinutes > 0 && minutes > s.Focus.MaxFocusMinutes) {
			return invalid("work duration disagrees with estimate or focus policy")
		}
		if input.Deadline != nil && input.EffectiveDeadline == nil {
			return invalid("scheduled task missing effective deadline")
		}
		if input.EffectiveDeadline != nil && d.Block.End.After(*input.EffectiveDeadline) {
			return invalid("work ends after effective deadline")
		}
		reservation := *d.Block
		if !validPlanMargin(d.Preparation, s.Focus.BufferBeforeMinutes, d.Block.Start, true) || !validPlanMargin(d.Recovery, s.Focus.BreakAfterMinutes, d.Block.End, false) {
			return invalid("invalid preparation or recovery interval")
		}
		if d.Preparation != nil {
			reservation.Start = d.Preparation.Start
		}
		if d.Recovery != nil {
			reservation.End = d.Recovery.End
		}
		if !containedInCapacity(free, reservation) {
			return invalid("reservation outside free capacity")
		}
		reservations = append(reservations, reservation)
		expected.Scheduled++
	}
	// Validate overlap before accumulating durations. With disjoint reservations
	// inside free capacity, the duration sums cannot overflow.
	sort.Slice(reservations, func(i, j int) bool { return reservations[i].Start.Before(reservations[j].Start) })
	for i := 1; i < len(reservations); i++ {
		if reservations[i].Start.Before(reservations[i-1].End) {
			return invalid("overlapping reservations")
		}
	}
	for _, d := range s.Decisions {
		if d.Block == nil {
			continue
		}
		expected.Work += d.Block.End.Sub(d.Block.Start)
		if d.Preparation != nil {
			expected.Preparation += d.Preparation.End.Sub(d.Preparation.Start)
		}
		if d.Recovery != nil {
			expected.Recovery += d.Recovery.End.Sub(d.Recovery.Start)
		}
	}
	expected.Remaining = expected.Available - expected.Work - expected.Preparation - expected.Recovery
	r := s.Feasibility
	if r.Working != expected.Working || r.Available != expected.Available || r.CalendarBusy != expected.CalendarBusy || r.Work != expected.Work || r.Preparation != expected.Preparation || r.Recovery != expected.Recovery || r.Remaining != expected.Remaining || r.Scheduled != expected.Scheduled || r.Excluded != expected.Excluded || r.ZeroDuration != expected.ZeroDuration || r.Unscheduled != expected.Unscheduled || len(r.Findings) != len(unplaced) {
		return invalid("feasibility totals disagree with captured decisions")
	}
	for _, finding := range r.Findings {
		d, ok := unplaced[finding.TaskID]
		if !ok || finding.Title != d.Title || finding.Reason != d.Reason || strings.TrimSpace(finding.Detail) == "" || strings.TrimSpace(finding.Suggestion) == "" {
			return invalid("invalid or duplicate feasibility finding")
		}
		delete(unplaced, finding.TaskID)
	}
	return nil
}

func validPlanInterval(w Interval) bool {
	return !w.Start.IsZero() && !w.End.IsZero() && w.Start.Before(w.End)
}

func containsPlanInterval(outer, inner Interval) bool {
	return validPlanInterval(inner) && !inner.Start.Before(outer.Start) && !inner.End.After(outer.End)
}

func containedInCapacity(windows []Interval, w Interval) bool {
	i := sort.Search(len(windows), func(i int) bool { return windows[i].End.After(w.Start) })
	return i < len(windows) && containsPlanInterval(windows[i], w)
}

func validPlanMargin(w *Interval, minutes int, anchor time.Time, before bool) bool {
	if minutes == 0 {
		return w == nil
	}
	if w == nil || !validPlanInterval(*w) || w.End.Sub(w.Start) != time.Duration(minutes)*time.Minute {
		return false
	}
	if before {
		return w.End.Equal(anchor)
	}
	return w.Start.Equal(anchor)
}
