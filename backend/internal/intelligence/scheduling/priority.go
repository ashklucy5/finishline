package scheduling

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const PriorityPolicyVersion = "priority-v1"

// LevelEvidence describes a supported level from 0 through 3.
// A nil pointer means unknown. A supplied zero means known and neutral.
type LevelEvidence struct {
	Level    int
	Evidence string
}

// FitEvidence describes a mismatch (-1), neutral fit (0), or match (+1).
// For context, -1 means switching and +1 means continuing the current context.
type FitEvidence struct {
	Fit      int
	Evidence string
}

// SlackEvidence measures available working minutes minus required work.
// Negative values describe an estimated shortfall.
type SlackEvidence struct {
	Minutes  int64
	Evidence string
}

// PriorityCandidate is one eligible Task and its scheduling evidence.
// The graph and eligibility stages decide which Tasks may enter this set.
type PriorityCandidate struct {
	Task             *taskdomain.Task
	Importance       *LevelEvidence
	Urgency          *LevelEvidence
	DeadlineSlack    *SlackEvidence
	GoalContribution *LevelEvidence
	DelayRisk        *LevelEvidence
	EnergyFit        *FitEvidence
	ContextFit       *FitEvidence
}

// PriorityReason records the original signal and the resulting points.
// Known distinguishes neutral evidence from unavailable evidence.
type PriorityReason struct {
	Factor   string `json:"factor"`
	Code     string `json:"code"`
	Known    bool   `json:"known"`
	Value    int64  `json:"value"`
	Points   int    `json:"points"`
	Evidence string `json:"evidence,omitempty"`
}

type RankedTask struct {
	TaskID        id.UUID                 `json:"task_id"`
	TaskPriority  taskdomain.TaskPriority `json:"task_priority"`
	PolicyVersion string                  `json:"policy_version"`
	Score         int                     `json:"score"`
	Reasons       []PriorityReason        `json:"reasons"`
}

// RankEligibleTasks returns the highest-scoring Task first.
// Equal scores are ordered by explicit Task priority, then ascending UUID.
// Input order has no effect on the result.
func RankEligibleTasks(candidates []PriorityCandidate) ([]RankedTask, error) {
	ranked := make([]RankedTask, 0, len(candidates))
	seen := make(map[id.UUID]struct{}, len(candidates))

	for index, candidate := range candidates {
		task := candidate.Task
		if task == nil || task.ID().IsZero() {
			return nil, fmt.Errorf("candidate %d requires a valid Task", index)
		}
		if _, exists := seen[task.ID()]; exists {
			return nil, fmt.Errorf("duplicate priority candidate %s", task.ID())
		}
		seen[task.ID()] = struct{}{}

		result, err := scoreCandidate(candidate)
		if err != nil {
			return nil, fmt.Errorf("score Task %s: %w", task.ID(), err)
		}
		ranked = append(ranked, result)
	}

	sort.Slice(ranked, func(i, j int) bool {
		left, right := ranked[i], ranked[j]
		if left.Score != right.Score {
			return left.Score > right.Score
		}
		if left.TaskPriority != right.TaskPriority {
			return left.TaskPriority < right.TaskPriority
		}
		return bytes.Compare(left.TaskID[:], right.TaskID[:]) < 0
	})

	return ranked, nil
}

func scoreCandidate(c PriorityCandidate) (RankedTask, error) {
	priority := c.Task.Priority()
	if !priority.IsValid() {
		return RankedTask{}, fmt.Errorf("invalid Task priority %d", priority)
	}

	result := RankedTask{
		TaskID:        c.Task.ID(),
		TaskPriority:  priority,
		PolicyVersion: PriorityPolicyVersion,
		Reasons:       make([]PriorityReason, 0, 8),
	}
	result.add(PriorityReason{
		Factor:   "task_priority",
		Code:     "stored_task_priority",
		Known:    true,
		Value:    int64(priority),
		Points:   (5 - int(priority)) * 4,
		Evidence: fmt.Sprintf("Stored Task priority P%d", priority),
	})

	levels := []struct {
		factor string
		input  *LevelEvidence
		weight int
	}{
		{"importance", c.Importance, 4},
		{"urgency", c.Urgency, 3},
		{"goal_contribution", c.GoalContribution, 3},
		{"delay_risk", c.DelayRisk, 3},
	}

	for _, level := range levels {
		if level.input == nil {
			result.add(unknownReason(level.factor))
			continue
		}
		evidence := strings.TrimSpace(level.input.Evidence)
		if level.input.Level < 0 || level.input.Level > 3 || evidence == "" {
			return RankedTask{}, fmt.Errorf(
				"%s requires a level from 0 to 3 and supporting evidence",
				level.factor,
			)
		}
		result.add(PriorityReason{
			Factor:   level.factor,
			Code:     level.factor + "_level",
			Known:    true,
			Value:    int64(level.input.Level),
			Points:   level.input.Level * level.weight,
			Evidence: evidence,
		})
	}

	if c.DeadlineSlack == nil {
		result.add(unknownReason("deadline_slack"))
	} else {
		evidence := strings.TrimSpace(c.DeadlineSlack.Evidence)
		if evidence == "" {
			return RankedTask{}, fmt.Errorf("deadline slack requires supporting evidence")
		}
		code, points := slackPoints(c.DeadlineSlack.Minutes)
		result.add(PriorityReason{
			Factor:   "deadline_slack",
			Code:     code,
			Known:    true,
			Value:    c.DeadlineSlack.Minutes,
			Points:   points,
			Evidence: evidence,
		})
	}

	fits := []struct {
		factor string
		input  *FitEvidence
		weight int
		codes  [3]string
	}{
		{
			"energy_fit", c.EnergyFit, 4,
			[3]string{"energy_mismatch", "energy_neutral", "energy_match"},
		},
		{
			"context_fit", c.ContextFit, 3,
			[3]string{"context_switch", "context_neutral", "context_continues"},
		},
	}

	for _, fit := range fits {
		if fit.input == nil {
			result.add(unknownReason(fit.factor))
			continue
		}
		value := fit.input.Fit
		evidence := strings.TrimSpace(fit.input.Evidence)
		if value < -1 || value > 1 || evidence == "" {
			return RankedTask{}, fmt.Errorf(
				"%s requires a fit from -1 to 1 and supporting evidence",
				fit.factor,
			)
		}
		result.add(PriorityReason{
			Factor:   fit.factor,
			Code:     fit.codes[value+1],
			Known:    true,
			Value:    int64(value),
			Points:   value * fit.weight,
			Evidence: evidence,
		})
	}

	return result, nil
}

func (r *RankedTask) add(reason PriorityReason) {
	r.Score += reason.Points
	r.Reasons = append(r.Reasons, reason)
}

func unknownReason(factor string) PriorityReason {
	return PriorityReason{Factor: factor, Code: factor + "_unknown"}
}

func slackPoints(minutes int64) (string, int) {
	switch {
	case minutes < 0:
		return "deadline_capacity_shortfall", 16
	case minutes == 0:
		return "deadline_no_slack", 12
	case minutes <= 60:
		return "deadline_slack_within_hour", 8
	case minutes <= 240:
		return "deadline_slack_within_four_hours", 4
	default:
		return "deadline_slack_above_four_hours", 0
	}
}
