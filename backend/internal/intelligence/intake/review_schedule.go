package intake

import (
	"context"
	"fmt"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

type ReviewedPlacement struct {
	TaskID      string               `json:"task_id"`
	Title       string               `json:"title"`
	Reason      string               `json:"reason"`
	Block       *scheduling.Interval `json:"block,omitempty"`
	Preparation *scheduling.Interval `json:"preparation,omitempty"`
	Recovery    *scheduling.Interval `json:"recovery,omitempty"`
}

type CalendarForecast struct {
	Kind                string     `json:"kind"`
	State               string     `json:"state"`
	Through             time.Time  `json:"through"`
	WorkMinutes         int64      `json:"work_minutes"`
	CriticalPathMinutes int64      `json:"critical_path_minutes"`
	PlacedTasks         int        `json:"placed_tasks"`
	UnplacedTasks       int        `json:"unplaced_tasks"`
	DeadlineAssessment  string     `json:"deadline_assessment"`
	CandidateCompletion *time.Time `json:"candidate_completion,omitempty"`
}

type ReviewedSchedule struct {
	ReadOnly        bool      `json:"read_only"`
	State           string    `json:"state"`
	ReviewDigest    string    `json:"review_digest"`
	AsOf            time.Time `json:"as_of"`
	Through         time.Time `json:"through"`
	CompleteHorizon bool      `json:"complete_horizon"`

	Capacity *CapacityPreview `json:"capacity,omitempty"`

	PlacedTasks   int `json:"placed_tasks"`
	UnplacedTasks int `json:"unplaced_tasks"`

	CandidateCompletion *time.Time `json:"candidate_completion,omitempty"`

	Placements      []ReviewedPlacement `json:"placements"`
	Forecasts       []CalendarForecast  `json:"forecasts"`
	Recommendations []string            `json:"recommendations"`
}

func PreviewReviewedSchedule(
	ctx context.Context,
	plan ReviewPlan,
	horizon scheduling.Interval,
	configured bool,
	free []scheduling.Interval,
	reserved []scheduling.Interval,
) (ReviewedSchedule, error) {
	out := ReviewedSchedule{
		ReadOnly:        true,
		ReviewDigest:    plan.Digest,
		AsOf:            horizon.Start,
		Through:         horizon.End,
		UnplacedTasks:   len(plan.Proposal.Tasks),
		Placements:      []ReviewedPlacement{},
		Forecasts:       []CalendarForecast{},
		Recommendations: []string{},
	}

	if ctx == nil ||
		plan.Version != ReviewVersion ||
		!plan.ReadOnly ||
		plan.CommitAllowed ||
		plan.Digest == "" ||
		horizon.Start.IsZero() ||
		!horizon.End.After(horizon.Start) {
		return ReviewedSchedule{}, ErrInvalidInput
	}

	if err := ctx.Err(); err != nil {
		return ReviewedSchedule{}, err
	}

	digest, err := reviewedPlanDigest(plan)
	if err != nil {
		return ReviewedSchedule{}, err
	}

	if digest != plan.Digest {
		return ReviewedSchedule{}, fmt.Errorf(
			"%w: reviewed plan content changed",
			ErrInvalidInput,
		)
	}

	var total *int

	if len(plan.MissingEstimates) == 0 {
		value := plan.KnownWorkMinutes
		total = &value
	}

	if plan.TargetAt != nil {
		capacity := AssessCapacity(
			horizon.Start,
			horizon.End,
			*plan.TargetAt,
			configured,
			free,
			reserved,
			total,
		)

		out.Capacity = &capacity
		out.CompleteHorizon = capacity.CompleteHorizon
	}

	if !configured {
		out.State = "availability_unknown"

		out.Recommendations = append(
			out.Recommendations,
			"Configure available working hours before allocating tasks.",
		)

		return out, nil
	}

	if len(plan.MissingEstimates) > 0 {
		out.State = "estimates_required"

		out.Recommendations = append(
			out.Recommendations,
			"Review and confirm the missing task estimates.",
		)

		return out, nil
	}

	if plan.Graph.CriticalPathState != "estimated" {
		out.State = "dependency_review_required"

		out.Recommendations = append(
			out.Recommendations,
			"Confirm the dependency graph before allocating work.",
		)

		return out, nil
	}

	reviewGraph, err := buildReviewedGraph(plan)
	if err != nil {
		return ReviewedSchedule{}, err
	}

	// Forecast against the full verified horizon. Unlike the primary
	// deadline-constrained preview, a forecast can reveal a projected
	// completion after the target.
	fullCapacity := reviewedAvailableWindows(
		horizon,
		free,
		reserved,
	)

	var likelyDecisions []scheduling.SlotDecision

	for _, scenario := range plan.Scenarios {
		decisions, err := allocateReviewedScenario(
			ctx,
			plan,
			reviewGraph,
			horizon,
			fullCapacity,
			nil,
			scenario.Kind,
		)
		if err != nil {
			return ReviewedSchedule{}, err
		}

		placed, completion := summarizeReviewedDecisions(decisions)

		forecast := CalendarForecast{
			Kind:                scenario.Kind,
			State:               "unplaced_within_horizon",
			Through:             horizon.End,
			WorkMinutes:         scenario.WorkMinutes,
			CriticalPathMinutes: scenario.CriticalPathMinutes,
			PlacedTasks:         placed,
			UnplacedTasks:       len(plan.Proposal.Tasks) - placed,
			DeadlineAssessment:  "unknown",
		}

		if plan.TargetAt == nil {
			forecast.DeadlineAssessment = "not_set"
		}

		if forecast.UnplacedTasks == 0 {
			forecast.State = "all_tasks_placed"
			forecast.CandidateCompletion = completion

			if plan.TargetAt != nil && completion != nil {
				if completion.After(*plan.TargetAt) {
					forecast.DeadlineAssessment = "after_target"
				} else {
					forecast.DeadlineAssessment = "within_target"
				}
			}
		}

		out.Forecasts = append(out.Forecasts, forecast)

		if scenario.Kind == "likely" {
			likelyDecisions = decisions
		}

		if forecast.DeadlineAssessment == "after_target" {
			out.Recommendations = append(
				out.Recommendations,
				"The "+scenario.Kind+
					" scenario completes after the target. Review scope, capacity or the target date.",
			)
		}
	}

	if plan.TargetAt != nil &&
		!plan.TargetAt.After(horizon.Start) {
		out.State = "deadline_elapsed"

		out.Recommendations = append(
			out.Recommendations,
			"The original deadline has passed. Forecasts remain advisory; choose a revised target.",
		)

		return out, nil
	}

	end := horizon.End

	if plan.TargetAt != nil && plan.TargetAt.Before(end) {
		end = *plan.TargetAt
	}

	out.Through = end

	decisions := likelyDecisions

	if !end.Equal(horizon.End) {
		window := scheduling.Interval{
			Start: horizon.Start,
			End:   end,
		}

		available := reviewedAvailableWindows(
			window,
			free,
			reserved,
		)

		decisions, err = allocateReviewedScenario(
			ctx,
			plan,
			reviewGraph,
			window,
			available,
			plan.TargetAt,
			"likely",
		)
		if err != nil {
			return ReviewedSchedule{}, err
		}
	}

	focusLimit := false
	fragmentation := false

	for _, decision := range decisions {
		out.Placements = append(
			out.Placements,
			ReviewedPlacement{
				TaskID:      reviewGraph.Local[decision.TaskID],
				Title:       decision.Title,
				Reason:      decision.Reason,
				Block:       decision.Block,
				Preparation: decision.Preparation,
				Recovery:    decision.Recovery,
			},
		)

		if decision.Reason == string(scheduling.PlacementFocusLimit) {
			focusLimit = true
		}

		if decision.Reason == string(scheduling.PlacementNoCapacity) ||
			decision.Reason == string(scheduling.PlacementRestSpace) {
			fragmentation = true
		}
	}

	placed, completion := summarizeReviewedDecisions(decisions)

	out.PlacedTasks = placed
	out.UnplacedTasks = len(plan.Proposal.Tasks) - placed

	switch {
	case out.UnplacedTasks == 0 && placed > 0:
		out.State = "all_tasks_placed"
		out.CandidateCompletion = completion

		out.Recommendations = append(
			out.Recommendations,
			"The likely scenario fits within the reviewed capacity. Confirm external constraints before approval.",
		)

	case !out.CompleteHorizon:
		out.State = "partial_horizon"

		out.Recommendations = append(
			out.Recommendations,
			"Some work remains outside the verified planning window. This is not proof of project infeasibility.",
		)

	default:
		out.State = "unplaced_work"

		out.Recommendations = append(
			out.Recommendations,
			"Review scope, dependency sequence, available working hours or the target date.",
		)
	}

	if focusLimit {
		out.Recommendations = append(
			out.Recommendations,
			"Split tasks exceeding the maximum focus duration into independently reviewable work packages.",
		)
	}

	if fragmentation {
		out.Recommendations = append(
			out.Recommendations,
			"Review fragmented availability and preparation or recovery time. Total free minutes alone do not establish feasibility.",
		)
	}

	if plan.TargetAt == nil {
		out.Recommendations = append(
			out.Recommendations,
			"No deadline was confirmed. Forecasts apply only to the verified calendar horizon.",
		)
	}

	return out, nil
}

func allocateReviewedScenario(
	ctx context.Context,
	plan ReviewPlan,
	reviewGraph reviewedGraph,
	horizon scheduling.Interval,
	available []scheduling.Interval,
	deadline *time.Time,
	kind string,
) ([]scheduling.SlotDecision, error) {
	critical := make(map[string]bool)

	for _, item := range plan.Criticality {
		critical[item.TaskID] = item.Critical
	}

	tasks := make(
		[]scheduling.SlotTask,
		0,
		len(plan.Proposal.Tasks),
	)

	for _, item := range plan.Proposal.Tasks {
		minutes, err := scenarioTaskMinutes(
			plan.Review,
			item.LocalID,
			kind,
		)
		if err != nil {
			return nil, err
		}

		estimate, err := task.NewLikelyDurationEstimate(minutes)
		if err != nil {
			return nil, err
		}

		area, err := LifeAreaForTask(
			plan.Review,
			item.LocalID,
		)
		if err != nil {
			return nil, err
		}

		candidate, err := task.NewTask(
			reviewGraph.IDs[item.LocalID],
			task.TaskCreateParams{
				Title:       item.Title,
				Description: item.Description,
				Type:        task.TaskTypeTask,
				Priority:    task.TaskPriority3,
				Estimate:    estimate,
				LifeAreaID:  area,
			},
			horizon.Start,
		)
		if err != nil {
			return nil, err
		}

		priority := scheduling.PriorityCandidate{
			Task: candidate,
		}

		// Keep the likely scenario's criticality-based ordering
		// evidence consistent across duration scenarios.
		if critical[item.LocalID] {
			priority.DelayRisk = &scheduling.LevelEvidence{
				Level:    3,
				Evidence: "Zero total float in the likely reviewed dependency graph.",
			}
		}

		tasks = append(tasks, scheduling.SlotTask{
			Candidate: priority,
			Estimate:  estimate,
			Deadline:  deadline,
		})
	}

	return scheduling.PlanSlotsWithPolicy(
		ctx,
		horizon,
		available,
		tasks,
		reviewGraph.Dependencies,
		scheduling.FocusPolicy{
			MaxFocusMinutes:     plan.Review.MaxFocusMinutes,
			BufferBeforeMinutes: plan.Review.BufferBeforeMinutes,
			BreakAfterMinutes:   plan.Review.BreakAfterMinutes,
		},
	)
}

func summarizeReviewedDecisions(
	decisions []scheduling.SlotDecision,
) (int, *time.Time) {
	placed := 0

	var completion time.Time

	for _, decision := range decisions {
		if decision.Block == nil {
			continue
		}

		placed++

		if decision.Block.End.After(completion) {
			completion = decision.Block.End
		}
	}

	if placed != len(decisions) ||
		placed == 0 ||
		completion.IsZero() {
		return placed, nil
	}

	return placed, &completion
}

func reviewedAvailableWindows(
	horizon scheduling.Interval,
	free []scheduling.Interval,
	reserved []scheduling.Interval,
) []scheduling.Interval {
	windows := make(
		[]scheduling.Interval,
		0,
		len(free),
	)

	for _, window := range free {
		if window.Start.Before(horizon.Start) {
			window.Start = horizon.Start
		}

		if window.End.After(horizon.End) {
			window.End = horizon.End
		}

		if window.Start.Before(window.End) {
			windows = append(windows, window)
		}
	}

	for _, reservation := range reserved {
		if !reservation.Start.Before(reservation.End) {
			continue
		}

		next := make(
			[]scheduling.Interval,
			0,
			len(windows)+1,
		)

		for _, window := range windows {
			if !window.Start.Before(reservation.End) ||
				!reservation.Start.Before(window.End) {
				next = append(next, window)
				continue
			}

			if window.Start.Before(reservation.Start) {
				next = append(next, scheduling.Interval{
					Start: window.Start,
					End:   reservation.Start,
				})
			}

			if reservation.End.Before(window.End) {
				next = append(next, scheduling.Interval{
					Start: reservation.End,
					End:   window.End,
				})
			}
		}

		windows = next
	}

	return windows
}
