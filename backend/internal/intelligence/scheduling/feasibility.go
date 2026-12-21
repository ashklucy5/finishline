package scheduling

import (
	"fmt"
	"sort"
	"strings"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type FeasibilityFinding struct {
	TaskID     id.UUID
	Title      string
	Reason     string
	Detail     string
	Suggestion string
}

type FeasibilityReport struct {
	Working      time.Duration
	Available    time.Duration
	CalendarBusy time.Duration
	Work         time.Duration
	Preparation  time.Duration
	Recovery     time.Duration
	Remaining    time.Duration
	Scheduled    int
	ZeroDuration int
	Excluded     int
	Unscheduled  int
	Findings     []FeasibilityFinding
}

// BuildFeasibilityReport explains the allocator's actual decisions.
// decisions must be in allocator order, before any display sorting.
// working is availability before calendar subtraction; free is capacity after it.
func BuildFeasibilityReport(
	working, free []Interval,
	tasks []SlotTask,
	edges []task.TaskDependency,
	decisions []SlotDecision,
	policy FocusPolicy,
) (FeasibilityReport, error) {
	if err := policy.Validate(); err != nil {
		return FeasibilityReport{}, err
	}
	working, err := copyFreeCapacity(working)
	if err != nil {
		return FeasibilityReport{}, err
	}
	remaining, err := copyFreeCapacity(free)
	if err != nil {
		return FeasibilityReport{}, err
	}

	var report FeasibilityReport
	report.Working, _, err = feasibilityCapacity(working)
	if err != nil {
		return FeasibilityReport{}, err
	}
	report.Available, _, err = feasibilityCapacity(remaining)
	if err != nil {
		return FeasibilityReport{}, err
	}

	// Each free interval must be contained in the working windows.
	i := 0
	for _, w := range remaining {
		for i < len(working) && !working[i].End.After(w.Start) {
			i++
		}
		if i == len(working) || w.Start.Before(working[i].Start) || w.End.After(working[i].End) {
			return FeasibilityReport{}, fmt.Errorf("free interval outside working availability")
		}
	}
	report.CalendarBusy = report.Working - report.Available

	byID := make(map[id.UUID]SlotTask, len(tasks))
	for _, item := range tasks {
		if item.Candidate.Task == nil || item.Candidate.Task.ID().IsZero() {
			return FeasibilityReport{}, task.ErrInvalidTaskID
		}
		key := item.Candidate.Task.ID()
		if _, exists := byID[key]; exists {
			return FeasibilityReport{}, fmt.Errorf("duplicate report Task %s", key)
		}
		byID[key] = item
	}
	if len(decisions) != len(byID) {
		return FeasibilityReport{}, fmt.Errorf("expected one placement decision per Task")
	}

	incoming := make(map[id.UUID][]id.UUID)
	for _, edge := range edges {
		incoming[edge.SuccessorTaskID()] = append(
			incoming[edge.SuccessorTaskID()], edge.PredecessorTaskID(),
		)
	}
	processed := make(map[id.UUID]SlotDecision, len(decisions))
	for _, d := range decisions {
		item, ok := byID[d.TaskID]
		if !ok {
			return FeasibilityReport{}, fmt.Errorf("unknown report Task %s", d.TaskID)
		}
		if _, duplicate := processed[d.TaskID]; duplicate {
			return FeasibilityReport{}, fmt.Errorf("duplicate decision for Task %s", d.TaskID)
		}

		if d.Block != nil {
			if d.Reason != string(PlacementScheduled) {
				return FeasibilityReport{}, fmt.Errorf("scheduled Task %s has reason %q", d.TaskID, d.Reason)
			}
			reservation := *d.Block
			if !reservation.Start.Before(reservation.End) {
				return FeasibilityReport{}, fmt.Errorf("invalid work block for %s", d.TaskID)
			}
			if d.Preparation != nil {
				if !d.Preparation.End.Equal(d.Block.Start) ||
					!d.Preparation.Start.Before(d.Preparation.End) {
					return FeasibilityReport{}, fmt.Errorf("invalid preparation for %s", d.TaskID)
				}
				reservation.Start = d.Preparation.Start
			}
			if d.Recovery != nil {
				if !d.Recovery.Start.Equal(d.Block.End) ||
					!d.Recovery.Start.Before(d.Recovery.End) {
					return FeasibilityReport{}, fmt.Errorf("invalid recovery for %s", d.TaskID)
				}
				reservation.End = d.Recovery.End
			}

			index := sort.Search(len(remaining), func(i int) bool {
				return remaining[i].End.After(reservation.Start)
			})
			if index == len(remaining) || reservation.Start.Before(remaining[index].Start) ||
				reservation.End.After(remaining[index].End) {
				return FeasibilityReport{}, fmt.Errorf("reservation for %s exceeds remaining capacity", d.TaskID)
			}
			remaining = reserveSlot(remaining, index, reservation)
			report.Scheduled++
			report.Work += d.Block.End.Sub(d.Block.Start)
			if d.Preparation != nil {
				report.Preparation += d.Preparation.End.Sub(d.Preparation.Start)
			}
			if d.Recovery != nil {
				report.Recovery += d.Recovery.End.Sub(d.Recovery.Start)
			}
		} else {
			if d.Preparation != nil || d.Recovery != nil || d.Reason == string(PlacementScheduled) {
				return FeasibilityReport{}, fmt.Errorf("incomplete work reservation for %s", d.TaskID)
			}
			switch d.Reason {
			case string(PlacementZeroDuration):
				report.ZeroDuration++
			case "task_completed", "task_cancelled", "task_on_hold":
				report.Excluded++
			default:
				total, longest, err := feasibilityCapacity(remaining)
				if err != nil {
					return FeasibilityReport{}, err
				}
				f := explainPlacement(d, item, report, total, longest, policy)
				if d.Reason == "predecessor_unplaced" ||
					d.Reason == "external_dependency_unverified" ||
					d.Reason == "predecessor_timing_unverified" {
					names := feasibilityPredecessors(d.Reason, incoming[d.TaskID], byID, processed)
					if len(names) > 0 {
						f.Detail += " Related prerequisites: " + strings.Join(names, ", ") + "."
					}
				}
				report.Unscheduled++
				report.Findings = append(report.Findings, f)
			}
		}
		processed[d.TaskID] = d
	}

	report.Remaining, _, err = feasibilityCapacity(remaining)
	if err != nil {
		return FeasibilityReport{}, err
	}
	return report, nil
}

func feasibilityCapacity(windows []Interval) (time.Duration, time.Duration, error) {
	const maxDuration = time.Duration(1<<63 - 1)
	var total, longest time.Duration
	for _, w := range windows {
		length := w.End.Sub(w.Start)
		if length <= 0 || !w.Start.Add(length).Equal(w.End) || total > maxDuration-length {
			return 0, 0, fmt.Errorf("capacity duration outside supported range")
		}
		total += length
		if length > longest {
			longest = length
		}
	}
	return total, longest, nil
}

func explainPlacement(
	d SlotDecision,
	item SlotTask,
	r FeasibilityReport,
	total, longest time.Duration,
	policy FocusPolicy,
) FeasibilityFinding {
	f := FeasibilityFinding{TaskID: d.TaskID, Title: d.Title, Reason: d.Reason}
	switch d.Reason {
	case string(PlacementMissingEstimate):
		f.Detail = "This Task has no usable duration estimate."
		f.Suggestion = "Enter a likely duration, or a minimum, likely, and maximum estimate."
	case "remaining_effort_unknown":
		f.Detail = "Work has started and the remaining effort is unknown."
		f.Suggestion = "Review what is already complete and estimate the remaining work."
	case string(PlacementFocusLimit):
		f.Detail = fmt.Sprintf("This Task exceeds the focus limit of %d min.", policy.MaxFocusMinutes)
		f.Suggestion = "Split it at a meaningful stopping point, or review the focus limit."
	case string(PlacementRestSpace):
		f.Detail = fmt.Sprintf("The work fits on its own. Preparation of %d min and recovery of %d min also need the same opening.",
			policy.BufferBeforeMinutes, policy.BreakAfterMinutes)
		f.Suggestion = "Look for a longer opening or split the work while keeping adequate recovery."
	case string(PlacementDeadline):
		f.Detail = "The earliest placement found under the current constraints finishes after the deadline."
		if item.Deadline != nil {
			f.Detail += " Latest allowed finish: " + item.Deadline.Format(time.RFC3339) + "."
		}
		f.Suggestion = "Look for earlier capacity, reduce scope, or review whether the deadline can move."
	case string(PlacementNoCapacity):
		switch {
		case r.Working == 0:
			f.Detail = "No working window applies in this planning horizon."
			f.Suggestion = "Choose a date covered by an availability rule, or review your working hours."
		case r.Available == 0:
			f.Detail = "Calendar blocks occupy all working time in this horizon."
			f.Suggestion = "Choose another working window or review the calendar commitments."
		case total == 0:
			f.Detail = "Earlier placements used all available working time."
			f.Suggestion = "Review the allocation order or extend the planning horizon."
		default:
			f.Detail = fmt.Sprintf("At this Task's turn, %s remained; the longest continuous opening was %s.",
				total, longest)
			if item.Estimate != nil && item.Estimate.LikelyMinutes != nil {
				n := *item.Estimate.LikelyMinutes
				f.Detail += fmt.Sprintf(" The Task requires %d min of continuous work.", n)
				switch {
				case int64(n) > int64(total/time.Minute):
					f.Suggestion = "Reduce the work in this horizon or make additional working time available."
				case int64(n) > int64(longest/time.Minute):
					f.Suggestion = "Split the Task into independently useful pieces or find a longer continuous window."
				default:
					f.Suggestion = "Review dependency timing and look for a free window after the relevant gate."
				}
			}
		}
	case "predecessor_unplaced", string(PlacementDependencyBlocked):
		f.Detail = "A prerequisite prevents this placement."
		f.Suggestion = "Resolve the prerequisite or consider eligible work on another branch."
	case "external_dependency_unverified", "predecessor_timing_unverified":
		f.Detail = "The prerequisite timing needed for this placement is unverified."
		f.Suggestion = "Verify the predecessor's actual timing before committing to a start."
	case "explicit_commitment":
		f.Detail = "Explicit execution time is already reserved for this Task."
		f.Suggestion = "Review or postpone the existing commitment explicitly before allocating it again."
	case "required_preparation_pending":
		f.Detail = "Required preparation is still pending."
		f.Suggestion = "Review the Task's requirements and complete or confirm the outstanding prerequisite."
	case "outside_planning_horizon":
		f.Detail = "The earliest permitted point falls outside this horizon."
		f.Suggestion = "Preview a horizon that includes the permitted time."
	default:
		f.Detail = "The allocator reported " + d.Reason + "."
		f.Suggestion = "Review this Task's constraints before scheduling it."
	}
	return f
}

func feasibilityPredecessors(
	reason string,
	ids []id.UUID,
	tasks map[id.UUID]SlotTask,
	done map[id.UUID]SlotDecision,
) []string {
	unique := make(map[string]bool)
	for _, key := range ids {
		item, internal := tasks[key]
		if !internal {
			if reason == "external_dependency_unverified" {
				unique[key.String()] = true
			}
			continue
		}
		p, seen := done[key]
		if !seen {
			continue
		}
		if reason == "predecessor_unplaced" && p.Block == nil &&
			p.Reason != string(PlacementZeroDuration) && p.Reason != "task_completed" {
			unique[item.Candidate.Task.Title()+" ["+key.String()+"]"] = true
		}
		// A completed predecessor is a possible source of unknown positive
		// lag timing. The allocator's reason is authoritative; identities
		// for this case require checking the actual lag-bearing edges.
	}
	names := make([]string, 0, len(unique))
	for name := range unique {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
