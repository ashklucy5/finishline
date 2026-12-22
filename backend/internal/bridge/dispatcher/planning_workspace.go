package dispatcher

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const planningReviewLead = 15 * time.Minute

type planningKeyInput struct {
	ProjectID string `json:"project_id"`
	Date      string `json:"date"`
	TimeZone  string `json:"timezone"`
}

type planningVersionInput struct {
	planningKeyInput
	Version int64 `json:"version"`
}

type planningHistoryInput struct {
	planningKeyInput
	Before int64 `json:"before_version"`
}

type planningGenerateInput struct {
	planningKeyInput

	Start               string `json:"start"`
	MaxFocusMinutes     int    `json:"max_focus_minutes"`
	BufferBeforeMinutes int    `json:"buffer_before_minutes"`
	BreakAfterMinutes   int    `json:"break_after_minutes"`
}

type planningCompareInput struct {
	planningKeyInput
	Baseline int64 `json:"baseline"`
	Target   int64 `json:"target"`
}

type planningProposalInput struct {
	planningGenerateInput
	Baseline         int64  `json:"baseline"`
	TaskID           string `json:"task_id"`
	RemainingMinutes int    `json:"remaining_minutes"`
	Confirmed        bool   `json:"confirmed"`
}

type planningApprovalInput struct {
	ID               string `json:"id"`
	Digest           string `json:"digest"`
	Strategy         string `json:"strategy"`
	Reason           string `json:"reason"`
	AcceptIncomplete bool   `json:"accept_incomplete"`
	Confirmed        bool   `json:"confirmed"`
}

func (input planningKeyInput) key() (scheduling.SchedulePlanKey, error) {
	key, err := parseID(input.ProjectID)
	if err != nil {
		return scheduling.SchedulePlanKey{}, err
	}

	result := scheduling.SchedulePlanKey{
		ProjectID: key,
		PlanDate:  input.Date,
		TimeZone:  input.TimeZone,
	}

	if err := result.Validate(); err != nil {
		return scheduling.SchedulePlanKey{}, errInvalidArgument
	}

	return result, nil
}

func (input planningGenerateInput) options(
	now time.Time,
) (scheduling.SchedulePlanKey, app.SlotPreviewOptions, error) {
	var options app.SlotPreviewOptions

	key, err := input.key()
	if err != nil {
		return key, options, err
	}

	loc, err := planningLocation(key.TimeZone)
	if err != nil {
		return key, options, err
	}

	horizon, err := planningDay(key.PlanDate, loc)
	if err != nil {
		return key, options, err
	}

	if input.Start != "" {
		horizon.Start, err = planningWall(input.Start, loc)
		if err != nil {
			return key, options, err
		}
	} else {
		earliest := now.Truncate(time.Minute).Add(planningReviewLead)

		if horizon.Start.Before(earliest) {
			horizon.Start = earliest
		}
	}

	if horizon.Start.In(loc).Format(planningDateFormat) != key.PlanDate ||
		!horizon.Start.After(now) ||
		!horizon.End.After(horizon.Start) {
		return key, options, bridgeFailure(protocol.CodeFailedPrecondition)
	}

	if input.MaxFocusMinutes < 0 ||
		input.MaxFocusMinutes > 1440 ||
		input.BufferBeforeMinutes < 0 ||
		input.BufferBeforeMinutes > 1440 ||
		input.BreakAfterMinutes < 0 ||
		input.BreakAfterMinutes > 1440 {
		return key, options, errInvalidArgument
	}

	options = app.SlotPreviewOptions{
		Horizon:  horizon,
		TimeZone: key.TimeZone,
		Focus: scheduling.FocusPolicy{
			MaxFocusMinutes:     input.MaxFocusMinutes,
			BufferBeforeMinutes: input.BufferBeforeMinutes,
			BreakAfterMinutes:   input.BreakAfterMinutes,
		},
	}

	return key, options, nil
}

func planningSnapshotOutput(
	snapshot scheduling.ScheduleSnapshot,
	loc *time.Location,
) object {
	revisions := make(map[id.UUID]int64, len(snapshot.Tasks))
	deadlines := make(map[id.UUID]*time.Time, len(snapshot.Tasks))

	for _, input := range snapshot.Tasks {
		revisions[input.TaskID] = input.Revision
		deadlines[input.TaskID] = input.EffectiveDeadline
	}

	decisions := make([]object, 0, len(snapshot.Decisions))

	for _, decision := range snapshot.Decisions {
		var deadline any

		if value := deadlines[decision.TaskID]; value != nil {
			deadline = value.In(loc).Format("Jan 02, 15:04 -07:00")
		}

		decisions = append(decisions, object{
			"task_id":            decision.TaskID.String(),
			"task_revision":      revisions[decision.TaskID],
			"title":              decision.Title,
			"reason":             decision.Reason,
			"effective_deadline": deadline,
			"block":              planningInterval(decision.Block, loc),
			"preparation":        planningInterval(decision.Preparation, loc),
			"recovery":           planningInterval(decision.Recovery, loc),
		})
	}

	f := snapshot.Feasibility

	findings := make([]object, 0, len(f.Findings))

	for _, finding := range f.Findings {
		findings = append(findings, object{
			"task_id":    finding.TaskID.String(),
			"title":      finding.Title,
			"reason":     finding.Reason,
			"detail":     finding.Detail,
			"suggestion": finding.Suggestion,
		})
	}

	return object{
		"graph_revision":    snapshot.GraphRevision,
		"algorithm_version": snapshot.AlgorithmVersion,
		"horizon":           planningInterval(&snapshot.Horizon, loc),
		"decisions":         decisions,
		"feasibility": object{
			"working_ms":       f.Working.Milliseconds(),
			"available_ms":     f.Available.Milliseconds(),
			"calendar_busy_ms": f.CalendarBusy.Milliseconds(),
			"work_ms":          f.Work.Milliseconds(),
			"preparation_ms":   f.Preparation.Milliseconds(),
			"recovery_ms":      f.Recovery.Milliseconds(),
			"remaining_ms":     f.Remaining.Milliseconds(),
			"scheduled":        f.Scheduled,
			"zero_duration":    f.ZeroDuration,
			"excluded":         f.Excluded,
			"unscheduled":      f.Unscheduled,
			"findings":         findings,
		},
	}
}

func planningVersionOutput(
	value scheduling.SchedulePlanVersion,
) (object, error) {
	snapshot, err := value.Snapshot()
	if err != nil {
		return nil, err
	}

	key := value.Key()
	loc, err := planningLocation(key.TimeZone)
	if err != nil {
		return nil, err
	}

	return object{
		"project_id": key.ProjectID.String(),
		"date":       key.PlanDate,
		"timezone":   key.TimeZone,
		"version":    value.Version(),
		"created_at": value.CreatedAt(),
		"snapshot":   planningSnapshotOutput(snapshot, loc),
	}, nil
}

func planningTotalsOutput(value scheduling.ScheduleTotals) object {
	return object{
		"working_ms":     value.Working.Milliseconds(),
		"available_ms":   value.Available.Milliseconds(),
		"work_ms":        value.Work.Milliseconds(),
		"preparation_ms": value.Preparation.Milliseconds(),
		"recovery_ms":    value.Recovery.Milliseconds(),
		"remaining_ms":   value.Remaining.Milliseconds(),
		"scheduled":      value.Scheduled,
		"unscheduled":    value.Unscheduled,
		"excluded":       value.Excluded,
	}
}

func planningRecordOutput(
	value *scheduling.ScheduleTaskRecord,
	loc *time.Location,
) any {
	if value == nil {
		return nil
	}

	return object{
		"title":       value.Input.Title,
		"state":       value.State,
		"reason":      value.Decision.Reason,
		"block":       planningInterval(value.Decision.Block, loc),
		"preparation": planningInterval(value.Decision.Preparation, loc),
		"recovery":    planningInterval(value.Decision.Recovery, loc),
	}
}

func planningComparisonOutput(
	value scheduling.ScheduleComparison,
	loc *time.Location,
) object {
	changes := make([]object, 0, len(value.Tasks))

	for _, change := range value.Tasks {
		var startDelta, finishDelta any

		if change.StartDelta != nil {
			startDelta = change.StartDelta.Milliseconds()
		}

		if change.FinishDelta != nil {
			finishDelta = change.FinishDelta.Milliseconds()
		}

		changes = append(changes, object{
			"task_id":         change.TaskID.String(),
			"kinds":           change.Kinds,
			"before":          planningRecordOutput(change.Before, loc),
			"after":           planningRecordOutput(change.After, loc),
			"start_delta_ms":  startDelta,
			"finish_delta_ms": finishDelta,
		})
	}

	return object{
		"baseline": value.BaselineVersion,
		"target":   value.TargetVersion,
		"before":   planningTotalsOutput(value.Before),
		"after":    planningTotalsOutput(value.After),
		"delta":    planningTotalsOutput(value.Delta),
		"changes":  changes,
		"counts":   value.Counts,
	}
}

func planningProposalOutput(value rescheduling.Proposal) (object, error) {
	doc, err := value.Document()
	if err != nil {
		return nil, err
	}

	key := doc.Source.Key

	loc, err := planningLocation(key.TimeZone)
	if err != nil {
		return nil, err
	}

	candidates := make([]object, 0, len(doc.Candidates))

	for _, candidate := range doc.Candidates {
		alternative := candidate.Alternative

		reviews := make([]object, 0, len(alternative.Reviews))

		for _, review := range alternative.Reviews {
			reviews = append(reviews, object{
				"task_id": review.TaskID.String(),
				"kind":    review.Kind,
			})
		}

		candidates = append(candidates, object{
			"strategy":                alternative.Strategy,
			"missed_task_scheduled":   alternative.MissedTaskScheduled,
			"known_remaining_ms":      alternative.KnownRemainingWork.Milliseconds(),
			"known_unscheduled_ms":    alternative.KnownUnscheduledWork.Milliseconds(),
			"unknown_remaining_tasks": alternative.UnknownRemainingTasks,
			"incomplete": alternative.Snapshot.Feasibility.Unscheduled > 0 ||
				!alternative.MissedTaskScheduled,
			"reviews":    reviews,
			"snapshot":   planningSnapshotOutput(alternative.Snapshot, loc),
			"comparison": planningComparisonOutput(candidate.Comparison, loc),
		})
	}

	impact := doc.Impact

	risks := make([]object, 0)

	if doc.DeadlineRisk != nil {
		for _, risk := range doc.DeadlineRisk.Tasks {
			if !risk.Affected {
				continue
			}

			var slack any

			if risk.Margin.Slack != nil {
				slack = risk.Margin.Slack.Milliseconds()
			}

			risks = append(risks, object{
				"title":    risk.Title,
				"status":   risk.Margin.Status,
				"slack_ms": slack,
				"kind":     "task",
			})
		}

		for _, risk := range doc.DeadlineRisk.Milestones {
			var slack any

			if risk.Margin.Slack != nil {
				slack = risk.Margin.Slack.Milliseconds()
			}

			risks = append(risks, object{
				"title":    risk.Title,
				"status":   risk.Margin.Status,
				"slack_ms": slack,
				"kind":     "milestone",
			})
		}
	}

	return object{
		"id":         doc.ID.String(),
		"digest":     value.Digest(),
		"created_at": doc.CreatedAt,
		"project_id": key.ProjectID.String(),
		"date":       key.PlanDate,
		"timezone":   key.TimeZone,
		"baseline":   doc.Source.LatestVersion,
		"impact": object{
			"task_id": impact.Observation.TaskID.String(),
			"remaining_ms": impact.Observation.RemainingWork.
				Milliseconds(),
			"affected_tasks":         len(impact.Dependents),
			"graph_revision_changed": impact.GraphRevisionChanged,
			"deadline_impossible":    impact.HistoricalDeadlineImpossible,
			"remaining_exceeds_historical_capacity": impact.
				RemainingWorkExceedsHistoricalCapacity,
			"missed_block": planningInterval(&impact.MissedBlock, loc),
		},
		"risk_available":         doc.DeadlineRisk != nil,
		"missing_risk_estimates": len(doc.MissingRiskEstimates),
		"risks":                  risks,
		"candidates":             candidates,
	}, nil
}

func planningScheduleError(err error) error {
	switch {
	case err == nil:
		return nil

	case matchesAny(
		err,
		scheduling.ErrInvalidSchedulePlanKey,
		scheduling.ErrInvalidScheduleVersion,
		rescheduling.ErrInvalidProposal,
		rescheduling.ErrInvalidMissedWork,
		rescheduling.ErrInvalidReplanInput,
	):
		return errInvalidArgument

	case matchesAny(
		err,
		scheduling.ErrScheduleVersionNotFound,
		rescheduling.ErrProposalNotFound,
	):
		return bridgeFailure(protocol.CodeNotFound)

	case matchesAny(
		err,
		rescheduling.ErrStaleProposal,
		rescheduling.ErrAlreadyApproved,
	):
		return bridgeFailure(protocol.CodeConflict)

	case matchesAny(
		err,
		rescheduling.ErrExpiredPlan,
		rescheduling.ErrIncompletePlan,
	):
		return bridgeFailure(protocol.CodeFailedPrecondition)

	case matchesAny(
		err,
		app.ErrScheduleVersionsUnavailable,
		app.ErrReschedulingUnavailable,
	):
		return bridgeFailure(protocol.CodeUnavailable)

	default:
		return err
	}
}

// Approval evidence is read from the existing canonical history service.
// Unknown approval metadata is never interpreted as a rejected plan.
func planningHistory(
	ctx context.Context,
	a *app.Application,
	input planningHistoryInput,
) (object, error) {
	key, err := input.key()
	if err != nil || input.Before < 0 {
		return nil, errInvalidArgument
	}

	const pageLimit = 30

	versions, err := a.ListProjectScheduleVersions(
		ctx,
		key,
		input.Before,
		pageLimit,
	)
	if err != nil {
		return nil, planningScheduleError(err)
	}

	approved := make(map[int64]rescheduling.ApprovalResult)
	proposals := make([]object, 0)
	proposalApprovals := make(map[id.UUID]int64)

	incompleteHistory := false

	history := a.History()

	if history == nil {
		incompleteHistory = true
	} else {
		const scanLimit = 1000

		for offset := 0; offset < scanLimit; offset += planningPageSize {
			events, err := history.ListProjectHistory(
				ctx,
				key.ProjectID,
				planningPageSize,
				offset,
			)
			if err != nil {
				return nil, err
			}

			for _, event := range events {
				switch event.EventType() {
				case "schedule.rescheduling_approved":
					var payload struct {
						Result rescheduling.ApprovalResult `json:"result"`
					}

					if err := json.Unmarshal(event.Payload(), &payload); err != nil {
						return nil, err
					}

					if payload.Result.Key == key {
						approved[payload.Result.Version] = payload.Result

						proposalApprovals[payload.Result.Command.ProposalID] =
							payload.Result.Version
					}

				case "schedule.rescheduling_proposed":
					proposal, err := rescheduling.RestoreProposal(
						string(event.Payload()),
					)
					if err != nil {
						return nil, err
					}

					doc, err := proposal.Document()
					if err != nil {
						return nil, err
					}

					if doc.Source.Key == key {
						proposals = append(proposals, object{
							"id":         doc.ID.String(),
							"created_at": doc.CreatedAt,
							"baseline":   doc.Source.LatestVersion,
						})
					}
				}
			}

			if len(events) < planningPageSize {
				break
			}

			if offset+planningPageSize == scanLimit {
				incompleteHistory = true
			}
		}
	}

	for _, item := range proposals {
		proposalID, err := parseID(item["id"].(string))
		if err != nil {
			return nil, err
		}

		if version, exists := proposalApprovals[proposalID]; exists {
			item["approved_version"] = version
		}
	}

	result := make([]object, 0, len(versions))

	var next int64

	for _, version := range versions {
		snapshot, err := version.Snapshot()
		if err != nil {
			return nil, err
		}

		item := object{
			"version":     version.Version(),
			"created_at":  version.CreatedAt(),
			"scheduled":   snapshot.Feasibility.Scheduled,
			"unscheduled": snapshot.Feasibility.Unscheduled,
			"approved":    false,
		}

		if approval, exists := approved[version.Version()]; exists {
			item["approved"] = true
			item["approval_reason"] = approval.Command.Reason
			item["strategy"] = approval.Command.Strategy
		}

		result = append(result, item)
	}

	if len(versions) == pageLimit {
		next = versions[len(versions)-1].Version()
	}

	return object{
		"versions":           result,
		"proposals":          proposals,
		"next_before":        next,
		"history_incomplete": incompleteHistory,
	}, nil
}

func registerPlanningWorkspace(
	handlers map[string]Handler,
	a *app.Application,
) {
	registerPlanningCalendar(handlers, a)

	handlers["planning.version.create"] = typed(
		func(ctx context.Context, input planningGenerateInput) (object, error) {
			key, options, err := input.options(time.Now().UTC())
			if err != nil {
				return nil, err
			}

			value, err := a.CreateProjectScheduleVersion(ctx, key, options)
			if err != nil {
				return nil, planningScheduleError(err)
			}

			return planningVersionOutput(value)
		},
	)

	handlers["planning.version.get"] = typed(
		func(ctx context.Context, input planningVersionInput) (object, error) {
			key, err := input.key()
			if err != nil || input.Version < 1 {
				return nil, errInvalidArgument
			}

			value, err := a.GetProjectScheduleVersion(ctx, key, input.Version)
			if err != nil {
				return nil, planningScheduleError(err)
			}

			return planningVersionOutput(value)
		},
	)

	handlers["planning.history"] = typed(
		func(ctx context.Context, input planningHistoryInput) (object, error) {
			return planningHistory(ctx, a, input)
		},
	)

	handlers["planning.compare"] = typed(
		func(ctx context.Context, input planningCompareInput) (object, error) {
			key, err := input.key()
			if err != nil || input.Baseline < 1 || input.Target < 1 {
				return nil, errInvalidArgument
			}

			loc, err := planningLocation(key.TimeZone)
			if err != nil {
				return nil, err
			}

			value, err := a.CompareProjectScheduleVersions(
				ctx,
				key,
				input.Baseline,
				input.Target,
			)
			if err != nil {
				return nil, planningScheduleError(err)
			}

			return planningComparisonOutput(value, loc), nil
		},
	)

	handlers["planning.proposal.create"] = typed(
		func(ctx context.Context, input planningProposalInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(protocol.CodeFailedPrecondition)
			}

			taskID, err := parseID(input.TaskID)

			if err != nil ||
				input.Baseline < 1 ||
				input.RemainingMinutes < 1 ||
				input.RemainingMinutes > 5256000 {
				return nil, errInvalidArgument
			}

			now := time.Now().UTC()

			key, options, err := input.options(now)
			if err != nil {
				return nil, err
			}

			latest, err := a.LatestProjectScheduleVersion(ctx, key)
			if err != nil {
				return nil, planningScheduleError(err)
			}

			if latest.Version() != input.Baseline {
				return nil, bridgeFailure(protocol.CodeConflict)
			}

			value, err := a.CreateProjectReschedulingProposal(
				ctx,
				key,
				rescheduling.MissedWork{
					TaskID:        taskID,
					ObservedAt:    now,
					RemainingWork: time.Duration(input.RemainingMinutes) * time.Minute,
				},
				options,
			)
			if err != nil {
				return nil, planningScheduleError(err)
			}

			return planningProposalOutput(value)
		},
	)

	handlers["planning.proposal.get"] = typed(
		func(ctx context.Context, input identityInput) (object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			value, err := a.GetProjectReschedulingProposal(ctx, key)
			if err != nil {
				return nil, planningScheduleError(err)
			}

			return planningProposalOutput(value)
		},
	)

	handlers["planning.proposal.approve"] = typed(
		func(ctx context.Context, input planningApprovalInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(protocol.CodeFailedPrecondition)
			}

			key, err := parseID(input.ID)

			if err != nil ||
				strings.TrimSpace(input.Reason) == "" ||
				len([]rune(input.Reason)) > 2000 {
				return nil, errInvalidArgument
			}

			switch rescheduling.ReplanStrategy(input.Strategy) {
			case rescheduling.StrategyPriority,
				rescheduling.StrategyDeadlineFirst,
				rescheduling.StrategyAffectedFirst:
			default:
				return nil, errInvalidArgument
			}

			result, err := a.ApproveProjectReschedulingProposal(
				ctx,
				rescheduling.ApprovalCommand{
					ProposalID:       key,
					ExpectedDigest:   input.Digest,
					Strategy:         rescheduling.ReplanStrategy(input.Strategy),
					Actor:            "local_user",
					Reason:           strings.TrimSpace(input.Reason),
					AcceptIncomplete: input.AcceptIncomplete,
				},
			)
			if err != nil {
				return nil, planningScheduleError(err)
			}

			return object{
				"project_id":       result.Key.ProjectID.String(),
				"date":             result.Key.PlanDate,
				"timezone":         result.Key.TimeZone,
				"version":          result.Version,
				"already_approved": result.AlreadyApproved,
			}, nil
		},
	)
}
