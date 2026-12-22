package dispatcher

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/analytics"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
)

type executionAccountabilityInput struct {
	TaskID       string  `json:"task_id"`
	CommitmentID *string `json:"commitment_id"`
	Decision     string  `json:"decision"`
	Reason       string  `json:"reason"`
	NextAction   string  `json:"next_action"`
	Confirmed    bool    `json:"confirmed"`
}

type executionInsightsInput struct {
	From      string  `json:"from"`
	Until     string  `json:"until"`
	TimeZone  string  `json:"timezone"`
	ProjectID *string `json:"project_id"`
}

type executionRecoveryInput struct {
	revisionInput

	RemainingMinutes   *int   `json:"remaining_minutes"`
	Start              string `json:"start"`
	MaxFocusMinutes    int    `json:"max_focus_minutes"`
	BufferBeforeMinutes int   `json:"buffer_before_minutes"`
	BreakAfterMinutes  int    `json:"break_after_minutes"`
	Confirmed          bool   `json:"confirmed"`
}

type reminderRuleInput struct {
	TaskID            string     `json:"task_id"`
	CommitmentID      *string    `json:"commitment_id"`
	DescendantsOnly   bool       `json:"descendants_only"`
	Kind              string     `json:"kind"`
	TimeZone          string     `json:"timezone"`
	DueAt             *time.Time `json:"due_at"`
	OffsetMinutes     *int       `json:"offset_minutes"`
	QuietStart        *int       `json:"quiet_start"`
	QuietEnd          *int       `json:"quiet_end"`
	MaxRetries        int        `json:"max_retries"`
	MaxEscalations    int        `json:"max_escalations"`
	EscalationMinutes *int       `json:"escalation_minutes"`
}

type reminderEnableInput struct {
	revisionInput

	Enabled   bool `json:"enabled"`
	Confirmed bool `json:"confirmed"`
}

type reminderListInput struct {
	TaskID *string `json:"task_id"`
	Status string  `json:"status"`
	Limit  int     `json:"limit"`
}

type reminderClaimInput struct {
	Limit int `json:"limit"`
}

type reminderDeliveryInput struct {
	revisionInput

	Token  string `json:"token"`
	Action string `json:"action"`
	Error  string `json:"error"`
}

type reminderResponseInput struct {
	revisionInput

	Action    string     `json:"action"`
	Until     *time.Time `json:"until"`
	Confirmed bool       `json:"confirmed"`
}

func accountabilityReviewOutput(
	value execution.AccountabilityReview,
) object {
	return object{
		"id":            value.ID.String(),
		"task_id":       value.TaskID.String(),
		"commitment_id": stringID(value.CommitmentID),
		"decision":      value.Decision,
		"reason":        value.Reason,
		"next_action":   value.NextAction,
		"reviewed_at":   value.ReviewedAt,
	}
}

func accountabilitySummaryOutput(
	value execution.AccountabilitySummary,
) object {
	reviews := make([]object, 0, len(value.Reviews))

	for _, review := range value.Reviews {
		reviews = append(
			reviews,
			accountabilityReviewOutput(review),
		)
	}

	return object{
		"task_id":                  value.TaskID.String(),
		"fulfilled":                value.Fulfilled,
		"missed":                   value.Missed,
		"postponed":                value.Postponed,
		"cancelled":                value.Cancelled,
		"committed":                value.Committed,
		"repeated_postponement":    value.RepeatedPostponement,
		"latest_remaining_minutes": value.LatestRemainingMinutes,
		"reviews":                  reviews,
	}
}

func executionReminderRuleOutput(
	value execution.ReminderRule,
) object {
	return object{
		"id":                 value.ID.String(),
		"task_id":            value.TaskID.String(),
		"commitment_id":      stringID(value.CommitmentID),
		"kind":               value.Kind,
		"timezone":           value.Zone,
		"due_at":             value.DueAt,
		"offset_minutes":     value.OffsetMinutes,
		"enabled":            value.Enabled,
		"quiet_start":        value.QuietStart,
		"quiet_end":          value.QuietEnd,
		"max_retries":        value.MaxRetries,
		"max_escalations":    value.MaxEscalations,
		"escalation_minutes": value.EscalationMinutes,
		"revision":           value.Revision,
	}
}

func executionReminderOutput(
	value execution.Reminder,
	includeLease bool,
) object {
	result := object{
		"id":             value.ID.String(),
		"rule_id":        value.RuleID.String(),
		"task_id":        value.TaskID.String(),
		"due_at":         value.Due,
		"available_at":   value.Available,
		"status":         value.Status,
		"attempts":       value.Attempts,
		"escalation":     value.Escalation,
		"registered_at":  value.Registered,
		"delivered_at":   value.Delivered,
		"resolved_at":    value.Resolved,
		"lease_expires":  value.LeaseExpires,
		"revision":       value.Revision,
	}

	if includeLease {
		result["lease_token"] = stringID(value.LeaseToken)
	}

	return result
}

func executionInsightsDates(
	input executionInsightsInput,
	now time.Time,
) (execution.AnalyticsQuery, error) {
	loc, err := execution.Zone(input.TimeZone)
	if err != nil {
		return execution.AnalyticsQuery{}, err
	}

	projectID, err := optionalID(input.ProjectID)
	if err != nil {
		return execution.AnalyticsQuery{}, err
	}

	from := input.From
	until := input.Until

	if from == "" && until == "" {
		today := now.In(loc)

		from = today.AddDate(0, 0, -6).Format("2006-01-02")
		until = today.AddDate(0, 0, 1).Format("2006-01-02")
	} else if from == "" || until == "" {
		return execution.AnalyticsQuery{}, errInvalidArgument
	}

	return execution.AnalyticsQuery{
		From:      from,
		Until:     until,
		Zone:      input.TimeZone,
		ProjectID: projectID,
	}, nil
}

func registerExecutionWorkspace(
	handlers map[string]Handler,
	a *app.Application,
) {
	repo, err := a.Execution()
	if err != nil || repo == nil {
		return
	}

	handlers["execution.accountability"] = typed(
		func(ctx context.Context, input identityInput) (object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			value, err := repo.Accountability(ctx, key)
			if err != nil {
				return nil, err
			}

			return accountabilitySummaryOutput(value), nil
		},
	)

	handlers["execution.accountability.review"] = typed(
		func(ctx context.Context, input executionAccountabilityInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			taskID, err := parseID(input.TaskID)
			if err != nil {
				return nil, err
			}

			commitmentID, err := optionalID(input.CommitmentID)
			if err != nil {
				return nil, err
			}

			value, err := repo.AddAccountability(
				ctx,
				execution.AccountabilityCommand{
					TaskID:       taskID,
					CommitmentID: commitmentID,
					Decision:     input.Decision,
					Reason:       input.Reason,
					NextAction:   input.NextAction,
				},
			)

			if err != nil {
				return nil, err
			}

			return accountabilityReviewOutput(value), nil
		},
	)

	handlers["execution.insights"] = typed(
		func(
			ctx context.Context,
			input executionInsightsInput,
		) (analytics.ExecutionReport, error) {
			query, err := executionInsightsDates(
				input,
				time.Now(),
			)

			if err != nil {
				return analytics.ExecutionReport{}, err
			}

			return a.ExecutionInsights(ctx, query)
		},
	)

	handlers["execution.estimate"] = typed(
		func(ctx context.Context, input identityInput) (object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			task, err := a.Tasks().GetTask(ctx, key)
			if err != nil {
				return nil, err
			}

			rows, err := repo.CompletedEffort(ctx)
			if err != nil {
				return nil, err
			}

			history := make(
				[]estimation.CompletedEffort,
				0,
				len(rows),
			)

			for _, row := range rows {
				history = append(
					history,
					estimation.CompletedEffort{
						TaskID:        row.TaskID,
						TaskType:      taskdomain.TaskType(row.TaskType),
						LifeAreaID:    row.LifeAreaID,
						ActiveMinutes: row.ActiveMinutes,
						CompletedAt:   row.CompletedAt,
					},
				)
			}

			value, err := estimation.Resolve(task, history)
			if err != nil {
				return nil, err
			}

			return object{
				"task_id":                key.String(),
				"source":                 value.Source,
				"confidence":             value.Confidence,
				"reason":                 value.Reason,
				"estimate":               estimateOutput(value.Estimate),
				"history_tasks":          value.HistoryTasks,
				"history_median_minutes": value.HistoryMedianMins,
				"history_p75_minutes":    value.HistoryP75Mins,
				"history_ewma_minutes":   value.HistoryEWMAMins,
				"history_policy":        value.HistoryPolicy,
				"read_only":              true,
			}, nil
		},
	)

	handlers["execution.recovery"] = typed(
		func(ctx context.Context, input executionRecoveryInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return nil, err
			}

			value, err := repo.GetCommitment(ctx, key)
			if err != nil {
				return nil, err
			}

			if value.Revision != input.Revision {
				return nil, execution.ErrStale
			}

			if value.Status != "missed" || value.Plan == nil {
				return nil, execution.ErrState
			}

			_, options, err := (planningGenerateInput{
				planningKeyInput: planningKeyInput{
					ProjectID: value.Plan.ProjectID.String(),
					Date:      value.Plan.Date,
					TimeZone:  value.Plan.Zone,
				},
				Start:               input.Start,
				MaxFocusMinutes:     input.MaxFocusMinutes,
				BufferBeforeMinutes: input.BufferBeforeMinutes,
				BreakAfterMinutes:   input.BreakAfterMinutes,
			}).options(time.Now().UTC())

			if err != nil {
				return nil, planningScheduleError(err)
			}

			proposal, err := a.CreateCommitmentReschedulingProposal(
				ctx,
				key,
				input.Revision,
				input.RemainingMinutes,
				options,
			)

			if err != nil {
				return nil, planningScheduleError(err)
			}

			return planningProposalOutput(proposal)
		},
	)

	handlers["reminder.rules"] = typed(
		func(ctx context.Context, input executionListInput) ([]object, error) {
			key, err := optionalID(input.TaskID)
			if err != nil {
				return nil, err
			}

			limit, err := boundedExecutionLimit(input.Limit)
			if err != nil {
				return nil, err
			}

			rows, err := repo.ListRules(ctx, key, limit)
			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(rows))

			for _, row := range rows {
				result = append(
					result,
					executionReminderRuleOutput(row),
				)
			}

			return result, nil
		},
	)

	handlers["reminder.add"] = typed(
		func(ctx context.Context, input reminderRuleInput) ([]object, error) {
			key, err := parseID(input.TaskID)
			if err != nil {
				return nil, err
			}

			commitmentID, err := optionalID(input.CommitmentID)
			if err != nil {
				return nil, err
			}

			rows, err := repo.AddReminderRules(
				ctx,
				execution.ReminderRuleCommand{
					TaskID:            key,
					CommitmentID:      commitmentID,
					DescendantsOnly:   input.DescendantsOnly,
					Kind:              input.Kind,
					Zone:              input.TimeZone,
					DueAt:             input.DueAt,
					OffsetMinutes:     input.OffsetMinutes,
					QuietStart:        input.QuietStart,
					QuietEnd:          input.QuietEnd,
					MaxRetries:        input.MaxRetries,
					MaxEscalations:    input.MaxEscalations,
					EscalationMinutes: input.EscalationMinutes,
				},
			)

			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(rows))

			for _, row := range rows {
				result = append(
					result,
					executionReminderRuleOutput(row),
				)
			}

			return result, nil
		},
	)

	handlers["reminder.enable"] = typed(
		func(ctx context.Context, input reminderEnableInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return nil, err
			}

			value, err := repo.SetRuleEnabled(
				ctx,
				key,
				input.Revision,
				input.Enabled,
			)

			if err != nil {
				return nil, err
			}

			return executionReminderRuleOutput(value), nil
		},
	)

	handlers["reminder.list"] = typed(
		func(ctx context.Context, input reminderListInput) ([]object, error) {
			key, err := optionalID(input.TaskID)
			if err != nil {
				return nil, err
			}

			limit, err := boundedExecutionLimit(input.Limit)
			if err != nil {
				return nil, err
			}

			rows, err := repo.ListReminders(
				ctx,
				key,
				input.Status,
				limit,
			)

			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(rows))

			for _, row := range rows {
				result = append(
					result,
					executionReminderOutput(row, false),
				)
			}

			return result, nil
		},
	)

	handlers["reminder.get"] = typed(
		func(ctx context.Context, input identityInput) (object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			value, err := repo.GetReminder(ctx, key)
			if err != nil {
				return nil, err
			}

			return executionReminderOutput(value, false), nil
		},
	)

	handlers["reminder.claim"] = typed(
		func(ctx context.Context, input reminderClaimInput) ([]object, error) {
			if input.Limit < 1 || input.Limit > 20 {
				return nil, errInvalidArgument
			}

			if _, err := a.RunExecutionOnce(ctx); err != nil {
				return nil, err
			}

			rows, err := repo.ClaimReminders(
				ctx,
				time.Now().UTC(),
				input.Limit,
			)

			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(rows))

			for _, row := range rows {
				result = append(
					result,
					executionReminderOutput(row, true),
				)
			}

			return result, nil
		},
	)

	handlers["reminder.delivery"] = typed(
		func(ctx context.Context, input reminderDeliveryInput) (object, error) {
			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return nil, err
			}

			token, err := parseID(input.Token)
			if err != nil {
				return nil, err
			}

			switch input.Action {
			case "delivered":
				if input.Error != "" {
					return nil, errInvalidArgument
				}
			case "retry":
				input.Error = "notification_delivery_failed"
			default:
				return nil, errInvalidArgument
			}

			value, err := repo.ChangeReminder(
				ctx,
				execution.ReminderCommand{
					ID:       key,
					Token:    &token,
					Revision: input.Revision,
					Action:   input.Action,
					Error:    input.Error,
				},
			)

			if err != nil {
				return nil, err
			}

			return executionReminderOutput(value, false), nil
		},
	)

	handlers["reminder.respond"] = typed(
		func(ctx context.Context, input reminderResponseInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return nil, err
			}

			switch input.Action {
			case "acknowledge", "dismiss":
				if input.Until != nil {
					return nil, errInvalidArgument
				}
			case "snooze":
				if input.Until == nil {
					return nil, errInvalidArgument
				}
			default:
				return nil, errInvalidArgument
			}

			value, err := repo.ChangeReminder(
				ctx,
				execution.ReminderCommand{
					ID:       key,
					Revision: input.Revision,
					Action:   input.Action,
					Until:    input.Until,
				},
			)

			if err != nil {
				return nil, err
			}

			return executionReminderOutput(value, false), nil
		},
	)
}
