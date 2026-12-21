package scheduling

import (
	"context"
	"fmt"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type SlotTask struct {
	Candidate PriorityCandidate
	Estimate  *task.DurationEstimate
	Deadline  *time.Time
	Exclusion string
}

type SlotDecision struct {
	TaskID      id.UUID
	Title       string
	Reason      string
	Block       *Interval
	Preparation *Interval
	Recovery    *Interval
}

func PlanSlots(
	ctx context.Context,
	horizon Interval,
	capacity []Interval,
	tasks []SlotTask,
	dependencies []task.TaskDependency,
) ([]SlotDecision, error) {
	return PlanSlotsWithPolicy(
		ctx,
		horizon,
		capacity,
		tasks,
		dependencies,
		FocusPolicy{},
	)
}

func PlanSlotsWithPolicy(
	ctx context.Context,
	horizon Interval,
	capacity []Interval,
	tasks []SlotTask,
	dependencies []task.TaskDependency,
	policy FocusPolicy,
) ([]SlotDecision, error) {
	return planSlots(
		ctx,
		horizon,
		capacity,
		tasks,
		dependencies,
		policy,
		nil,
	)
}

// PlanSlotsWithOrder uses a complete Task-ID permutation as the preference
// order. Dependency gates still take precedence. The normal allocator and
// priority evidence validation are shared with PlanSlotsWithPolicy.
func PlanSlotsWithOrder(
	ctx context.Context,
	horizon Interval,
	capacity []Interval,
	tasks []SlotTask,
	dependencies []task.TaskDependency,
	policy FocusPolicy,
	order []id.UUID,
) ([]SlotDecision, error) {
	if order == nil || len(order) != len(tasks) {
		return nil, fmt.Errorf(
			"explicit order must contain every Task exactly once",
		)
	}

	return planSlots(
		ctx,
		horizon,
		capacity,
		tasks,
		dependencies,
		policy,
		order,
	)
}

func planSlots(
	ctx context.Context,
	horizon Interval,
	capacity []Interval,
	tasks []SlotTask,
	dependencies []task.TaskDependency,
	policy FocusPolicy,
	order []id.UUID,
) ([]SlotDecision, error) {
	if ctx == nil ||
		horizon.Start.IsZero() ||
		horizon.End.IsZero() ||
		!horizon.Start.Before(horizon.End) {
		return nil, fmt.Errorf(
			"valid context and planning horizon required",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := policy.Validate(); err != nil {
		return nil, err
	}

	free, err := copyFreeCapacity(capacity)
	if err != nil {
		return nil, err
	}

	for _, w := range free {
		if w.Start.Before(horizon.Start) ||
			w.End.After(horizon.End) {
			return nil, fmt.Errorf(
				"free interval outside planning horizon",
			)
		}
	}

	byID := make(
		map[id.UUID]SlotTask,
		len(tasks),
	)

	candidates := make(
		[]PriorityCandidate,
		0,
		len(tasks),
	)

	for _, item := range tasks {
		if item.Candidate.Task == nil {
			return nil, task.ErrInvalidTaskID
		}

		byID[item.Candidate.Task.ID()] = item

		candidates = append(
			candidates,
			item.Candidate,
		)
	}

	ranked, err := RankEligibleTasks(candidates)
	if err != nil {
		return nil, err
	}

	if order != nil {
		byRank := make(
			map[id.UUID]RankedTask,
			len(ranked),
		)

		for _, r := range ranked {
			byRank[r.TaskID] = r
		}

		reordered := make(
			[]RankedTask,
			0,
			len(order),
		)

		for _, key := range order {
			r, ok := byRank[key]

			if !ok {
				return nil, fmt.Errorf(
					"unknown or duplicate Task in explicit order: %s",
					key,
				)
			}

			reordered = append(
				reordered,
				r,
			)

			delete(byRank, key)
		}

		ranked = reordered
	}

	incoming := make(
		map[id.UUID][]task.TaskDependency,
	)

	for _, edge := range dependencies {
		if !edge.IsValid() {
			return nil, fmt.Errorf(
				"invalid Task dependency",
			)
		}

		if _, ok := byID[edge.SuccessorTaskID()]; ok {
			incoming[edge.SuccessorTaskID()] = append(
				incoming[edge.SuccessorTaskID()],
				edge,
			)
		}
	}

	done := make(
		map[id.UUID]bool,
		len(tasks),
	)

	anchors := make(
		map[id.UUID]Interval,
	)

	result := make(
		[]SlotDecision,
		0,
		len(tasks),
	)

	for len(result) < len(tasks) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		progress := false

		for _, rank := range ranked {
			key := rank.TaskID

			if done[key] {
				continue
			}

			edges := incoming[key]

			wait := false

			for _, edge := range edges {
				pre := edge.PredecessorTaskID()

				if _, internal := byID[pre]; internal && !done[pre] {
					wait = true
					break
				}
			}

			if wait {
				continue
			}

			item := byID[key]

			decision := SlotDecision{
				TaskID: key,
				Title:  item.Candidate.Task.Title(),
				Reason: item.Exclusion,
			}

			request := PlacementRequest{
				TaskID:   key,
				Estimate: item.Estimate,
				Deadline: item.Deadline,
			}

			if decision.Reason == "" {
				for _, edge := range edges {
					pre := edge.PredecessorTaskID()

					pred, internal := byID[pre]

					if !internal {
						decision.Reason =
							"external_dependency_unverified"

						break
					}

					anchor, known := anchors[pre]

					if !known {
						if pred.Candidate.Task.Status() ==
							task.TaskStatusCompleted {

							if edge.LagMinutes() == 0 {
								continue
							}

							decision.Reason =
								"predecessor_timing_unverified"

						} else {
							decision.Reason =
								"predecessor_unplaced"
						}

						break
					}

					if err := applySlotGate(
						&request,
						edge,
						anchor,
					); err != nil {
						return nil, err
					}
				}
			}

			if decision.Reason == "" {
				placed, err := allocateFocusSlot(
					request,
					free,
					policy,
				)
				if err != nil {
					return nil, err
				}

				decision.Reason = string(placed.Reason)
				decision.Block = placed.Block
				decision.Preparation = placed.Preparation
				decision.Recovery = placed.Recovery

				if placed.Block != nil {
					// Dependency anchors refer to actual work.
					// Remaining capacity also excludes
					// preparation and recovery.
					anchors[key] = *placed.Block

					free = placed.Remaining

				} else if placed.Reason == PlacementZeroDuration {
					at := horizon.Start.UTC()

					for _, bound := range []*time.Time{
						request.EarliestStart,
						request.EarliestFinish,
					} {
						if bound != nil && bound.After(at) {
							at = bound.UTC()
						}
					}

					switch {
					case request.Deadline != nil &&
						at.After(*request.Deadline):

						decision.Reason =
							string(PlacementDeadline)

					case at.After(horizon.End):
						decision.Reason =
							"outside_planning_horizon"

					default:
						anchors[key] = Interval{
							Start: at,
							End:   at,
						}
					}
				}
			}

			done[key] = true

			result = append(
				result,
				decision,
			)

			progress = true

			break
		}

		if !progress {
			return nil, fmt.Errorf(
				"cannot allocate a cyclic Project dependency graph",
			)
		}
	}

	return result, nil
}

func applySlotGate(
	request *PlacementRequest,
	edge task.TaskDependency,
	predecessor Interval,
) error {
	lag := int64(edge.LagMinutes())

	if lag < 0 ||
		lag > int64(1<<63-1)/int64(time.Minute) {
		return fmt.Errorf(
			"unsupported dependency lag: %d minutes",
			lag,
		)
	}

	var origin time.Time
	var bound **time.Time

	switch edge.Type() {
	case task.DependencyFinishToStart:
		origin = predecessor.End
		bound = &request.EarliestStart

	case task.DependencyStartToStart:
		origin = predecessor.Start
		bound = &request.EarliestStart

	case task.DependencyFinishToFinish:
		origin = predecessor.End
		bound = &request.EarliestFinish

	case task.DependencyStartToFinish:
		origin = predecessor.Start
		bound = &request.EarliestFinish

	default:
		return fmt.Errorf(
			"unsupported dependency type %q",
			edge.Type(),
		)
	}

	at := origin.Add(
		time.Duration(lag) * time.Minute,
	)

	if *bound == nil || at.After(**bound) {
		*bound = &at
	}

	return nil
}
