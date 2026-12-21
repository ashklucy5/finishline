package intake

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

type CapacityPreview struct {
	AsOf                     time.Time `json:"as_of"`
	Through                  time.Time `json:"through"`
	Target                   time.Time `json:"target"`
	CompleteHorizon          bool      `json:"complete_horizon"`
	Configured               bool      `json:"configured"`
	CalendarFreeMinutes      *int64    `json:"calendar_free_minutes,omitempty"`
	UnreservedMinutes        *int64    `json:"unreserved_minutes,omitempty"`
	RemainingEstimateMinutes *int      `json:"remaining_estimate_minutes,omitempty"`
	ShortfallMinutes         *int64    `json:"shortfall_minutes,omitempty"`
	Assessment               string    `json:"assessment"`
	Recommendation           string    `json:"recommendation"`
}

// AssessCapacity compares a supplied total remaining estimate with shared
// calendar capacity, not a project allocation. No task schedule is approved.
func AssessCapacity(at, through, target time.Time, configured bool, free, reserved []scheduling.Interval, estimate *int) CapacityPreview {
	out := CapacityPreview{AsOf: at, Through: through, Target: target, Configured: configured}
	if estimate != nil && *estimate > 0 {
		v := *estimate
		out.RemainingEstimateMinutes = &v
	}
	if at.IsZero() || target.IsZero() || !through.After(at) {
		out.Assessment = "invalid_capacity_horizon"
		out.Recommendation = "Refresh the capacity snapshot before assessing feasibility."
		return out
	}
	out.CompleteHorizon = !target.After(through)
	if !target.After(at) {
		out.Assessment = "deadline_elapsed"
		out.Recommendation = "Review the target date and current progress before making a new plan."
		return out
	}
	if !configured {
		out.Assessment = "availability_unknown"
		out.Recommendation = "Configure working hours before assessing deadline capacity."
		return out
	}
	end := through
	if target.Before(end) {
		end = target
	}
	// FreeIntervals supplies non-overlapping calendar-free intervals.
	windows := make([]scheduling.Interval, 0, len(free))
	var calendarFree time.Duration
	for _, w := range free {
		if w.Start.Before(at) {
			w.Start = at
		}
		if w.End.After(end) {
			w.End = end
		}
		if !w.Start.Before(w.End) {
			continue
		}
		windows = append(windows, w)
		calendarFree += w.End.Sub(w.Start)
	}
	for _, b := range reserved {
		if !b.Start.Before(b.End) {
			continue
		}
		next := make([]scheduling.Interval, 0, len(windows)+1)
		for _, w := range windows {
			if !w.Start.Before(b.End) || !b.Start.Before(w.End) {
				next = append(next, w)
				continue
			}
			if w.Start.Before(b.Start) {
				next = append(next, scheduling.Interval{Start: w.Start, End: b.Start})
			}
			if b.End.Before(w.End) {
				next = append(next, scheduling.Interval{Start: b.End, End: w.End})
			}
		}
		windows = next
	}
	var unreserved time.Duration
	for _, w := range windows {
		unreserved += w.End.Sub(w.Start)
	}
	calendarMinutes, unreservedMinutes := int64(calendarFree/time.Minute), int64(unreserved/time.Minute)
	out.CalendarFreeMinutes = &calendarMinutes
	out.UnreservedMinutes = &unreservedMinutes
	switch {
	case !out.CompleteHorizon:
		out.Assessment = "partial_horizon"
		out.Recommendation = "The target extends beyond verified capacity. Review a longer horizon before concluding feasibility."
	case estimate == nil || *estimate <= 0:
		out.Assessment = "remaining_effort_unknown"
		out.Recommendation = "Estimate remaining active work instead of interpreting calendar days as work hours."
	case int64(*estimate) > unreservedMinutes:
		shortfall := int64(*estimate) - unreservedMinutes
		out.ShortfallMinutes = &shortfall
		out.Assessment = "estimated_capacity_shortfall"
		out.Recommendation = "Review scope, extend the target, or identify additional working time. Do not move commitments automatically."
	default:
		out.Assessment = "within_shared_capacity_only"
		out.Recommendation = "The total estimate fits the shared unreserved time. Review dependencies, task estimates, competing work and external waits before committing."
	}
	return out
}
