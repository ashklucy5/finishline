package scheduling

import (
	"encoding/json"
	"fmt"
)

// BuildScheduleSnapshot captures the inputs and results of one completed
// allocation. It does not query storage, allocate work or approve the plan.
// The returned value owns its data independently of the caller.
func BuildScheduleSnapshot(
	key SchedulePlanKey,
	graphRevision int64,
	horizon Interval,
	focus FocusPolicy,
	working, free []Interval,
	work []SlotTask,
	decisions []SlotDecision,
	report FeasibilityReport,
) (ScheduleSnapshot, error) {
	snapshot := ScheduleSnapshot{
		ProjectID:        key.ProjectID,
		GraphRevision:    graphRevision,
		AlgorithmVersion: ScheduleAlgorithmVersion,
		PriorityVersion:  PriorityPolicyVersion,
		Horizon:          horizon,
		Focus:            focus,
		Working:          working,
		Free:             free,
		Tasks:            make([]ScheduleTaskInput, 0, len(work)),
		Decisions:        decisions,
		Feasibility:      report,
	}

	for _, item := range work {
		current := item.Candidate.Task

		if current == nil {
			return ScheduleSnapshot{}, fmt.Errorf(
				"%w: missing task input",
				ErrInvalidScheduleSnapshot,
			)
		}

		projectID := current.ProjectID()

		if projectID == nil ||
			*projectID != key.ProjectID ||
			current.IsArchived() {
			return ScheduleSnapshot{}, fmt.Errorf(
				"%w: task %s is not active in the plan project",
				ErrInvalidScheduleSnapshot,
				current.ID(),
			)
		}

		snapshot.Tasks = append(
			snapshot.Tasks,
			ScheduleTaskInput{
				TaskID:            current.ID(),
				Revision:          current.Revision(),
				Title:             current.Title(),
				Deadline:          current.Deadline(),
				EffectiveDeadline: item.Deadline,
				Estimate:          item.Estimate,
			},
		)
	}

	// Clone every nested slice and pointer using the existing format-1 codec.
	// In particular, preserve resolved estimates rather than stored estimates.
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return ScheduleSnapshot{}, fmt.Errorf(
			"%w: %v",
			ErrInvalidScheduleSnapshot,
			err,
		)
	}

	captured, err := decodeScheduleSnapshot(string(raw))
	if err != nil {
		return ScheduleSnapshot{}, err
	}

	if err := captured.Validate(key); err != nil {
		return ScheduleSnapshot{}, err
	}

	return captured, nil
}
