package dispatcher

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
)

type executionListInput struct {
	TaskID *string `json:"task_id"`
	Limit  int     `json:"limit"`
}

type focusStartInput struct {
	TaskID         string  `json:"task_id"`
	TaskRevision   int64   `json:"task_revision"`
	CommitmentID   *string `json:"commitment_id"`
	PlannedMinutes *int    `json:"planned_minutes"`
}

type focusChangeInput struct {
	revisionInput
	Token  string `json:"token"`
	Action string `json:"action"`
}

type focusReviewInput struct {
	SessionID        string `json:"session_id"`
	ExpectedVersion  int64  `json:"expected_version"`
	Outcome          string `json:"outcome"`
	ConfirmedMillis  int64  `json:"confirmed_ms"`
	RemainingMinutes *int   `json:"remaining_minutes"`
	Obstacles        string `json:"obstacles"`
	ProgressNote     string `json:"progress_note"`
	NextAction       string `json:"next_action"`
}

type executionPlanInput struct {
	ProjectID string `json:"project_id"`
	Date      string `json:"date"`
	TimeZone  string `json:"timezone"`
	Version   int64  `json:"version"`
}

type commitmentCreateInput struct {
	TaskID       string              `json:"task_id"`
	TaskRevision int64               `json:"task_revision"`
	TimeZone     string              `json:"timezone"`
	Start        time.Time           `json:"start"`
	End          time.Time           `json:"end"`
	Plan         *executionPlanInput `json:"plan"`
	Confirmed    bool                `json:"confirmed"`
}

type commitmentResolveInput struct {
	revisionInput
	Status           string `json:"status"`
	Reason           string `json:"reason"`
	RemainingMinutes *int   `json:"remaining_minutes"`
	Confirmed        bool   `json:"confirmed"`
}

type commitmentPostponeInput struct {
	revisionInput
	TaskRevision     int64     `json:"task_revision"`
	TimeZone         string    `json:"timezone"`
	Start            time.Time `json:"start"`
	End              time.Time `json:"end"`
	Reason           string    `json:"reason"`
	RemainingMinutes *int      `json:"remaining_minutes"`
	Confirmed        bool      `json:"confirmed"`
}

type localJobListInput struct {
	Limit int `json:"limit"`
}

func focusOutput(
	value execution.FocusSession,
	includeLease bool,
) object {
	result := object{
		"id":              value.ID.String(),
		"task_id":         value.TaskID.String(),
		"commitment_id":   stringID(value.CommitmentID),
		"life_area_id":    stringID(value.LifeAreaID),
		"task_type":       value.TaskType,
		"planned_minutes": value.PlannedMinutes,
		"status":          value.Status,
		"lease_expires":   value.LeaseExpires,
		"started_at":      value.Started,
		"observed_at":     value.Observed,
		"updated_at":      value.Updated,
		"ended_at":        value.Ended,
		"revision":        value.Revision,
		"active_ms":       value.ActiveMillis,
	}

	if includeLease {
		result["lease_token"] = stringID(value.LeaseToken)
	}

	return result
}

func sessionReviewOutput(value execution.SessionReview) object {
	return object{
		"session_id":        value.SessionID.String(),
		"version":           value.Version,
		"outcome":           value.Outcome,
		"confirmed_ms":      value.ConfirmedMillis,
		"remaining_minutes": value.RemainingMinutes,
		"obstacles":         value.Obstacles,
		"progress_note":     value.ProgressNote,
		"next_action":       value.NextAction,
		"reviewed_at":       value.ReviewedAt,
	}
}

func commitmentOutput(value execution.Commitment) object {
	var plan any

	if value.Plan != nil {
		plan = object{
			"project_id": value.Plan.ProjectID.String(),
			"date":       value.Plan.Date,
			"timezone":   value.Plan.Zone,
			"version":    value.Plan.Version,
		}
	}

	return object{
		"id":                value.ID.String(),
		"task_id":           value.TaskID.String(),
		"supersedes":        stringID(value.Supersedes),
		"plan":              plan,
		"timezone":          value.Zone,
		"start":             value.Start,
		"end":               value.End,
		"status":            value.Status,
		"reason":            value.Reason,
		"resolved_at":       value.ResolvedAt,
		"remaining_minutes": value.RemainingMinutes,
		"created_at":        value.CreatedAt,
		"updated_at":        value.UpdatedAt,
		"revision":          value.Revision,
	}
}

func boundedExecutionLimit(value int) (int, error) {
	if value == 0 {
		return 50, nil
	}

	if value < 1 || value > 200 {
		return 0, errInvalidArgument
	}

	return value, nil
}

func registerExecution(
	handlers map[string]Handler,
	a *app.Application,
) {
	handlers["local_jobs.list"] = typed(
		func(ctx context.Context, input localJobListInput) ([]object, error) {
			limit, err := boundedExecutionLimit(input.Limit)
			if err != nil {
				return nil, err
			}

			jobs, err := a.ListLocalJobs(ctx, limit)
			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(jobs))

			for _, j := range jobs {
				result = append(result, object{
					"id":                j.ID.String(),
					"job_type":          j.Kind,
					"subject_id":        j.SubjectID.String(),
					"payload_version":   j.PayloadVersion,
					"source_revision":   j.SourceRevision,
					"processor_version": j.ProcessorVersion,
					"status":            j.Status,
					"available_at_ms":   j.AvailableAtMS,
					"lease_until_ms":    j.LeaseUntilMS,
					"attempt_count":     j.Attempts,
					"max_attempts":      j.MaxAttempts,
					"last_error_code":   j.LastErrorCode,
					"created_at_ms":     j.CreatedAtMS,
					"updated_at_ms":     j.UpdatedAtMS,
					"finished_at_ms":    j.FinishedAtMS,
				})
			}

			return result, nil
		},
	)

	repo, err := a.Execution()
	if err != nil || repo == nil {
		return
	}

	handlers["focus.start"] = typed(
		func(ctx context.Context, input focusStartInput) (object, error) {
			taskID, err := parseID(input.TaskID)
			if err != nil || input.TaskRevision < 1 {
				return nil, errInvalidArgument
			}

			commitmentID, err := optionalID(input.CommitmentID)
			if err != nil {
				return nil, err
			}

			value, err := repo.StartFocus(
				ctx,
				execution.StartFocusCommand{
					TaskID:         taskID,
					TaskRevision:   input.TaskRevision,
					CommitmentID:   commitmentID,
					PlannedMinutes: input.PlannedMinutes,
				},
			)

			if err != nil {
				return nil, err
			}

			return focusOutput(value, true), nil
		},
	)

	handlers["focus.get"] = typed(
		func(ctx context.Context, input identityInput) (object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			value, err := repo.GetFocus(ctx, key)
			if err != nil {
				return nil, err
			}

			return focusOutput(value, false), nil
		},
	)

	handlers["focus.list"] = typed(
		func(ctx context.Context, input executionListInput) ([]object, error) {
			key, err := optionalID(input.TaskID)
			if err != nil {
				return nil, err
			}

			limit, err := boundedExecutionLimit(input.Limit)
			if err != nil {
				return nil, err
			}

			items, err := repo.ListFocus(ctx, key, limit)
			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(items))

			for _, value := range items {
				result = append(
					result,
					focusOutput(value, false),
				)
			}

			return result, nil
		},
	)

	handlers["focus.change"] = typed(
		func(ctx context.Context, input focusChangeInput) (object, error) {
			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return nil, err
			}

			token, err := parseID(input.Token)
			if err != nil {
				return nil, err
			}

			switch input.Action {
			case "heartbeat", "pause", "resume", "end", "interrupt":
			default:
				return nil, errInvalidArgument
			}

			value, err := repo.ChangeFocus(
				ctx,
				execution.FocusCommand{
					ID:       key,
					Token:    token,
					Revision: input.Revision,
					Action:   input.Action,
				},
			)

			if err != nil {
				return nil, err
			}

			return focusOutput(value, true), nil
		},
	)

	handlers["focus.review"] = typed(
		func(ctx context.Context, input focusReviewInput) (object, error) {
			key, err := parseID(input.SessionID)
			if err != nil || input.ExpectedVersion < 0 {
				return nil, errInvalidArgument
			}

			value, err := repo.ReviewFocus(
				ctx,
				execution.ReviewCommand{
					SessionID:        key,
					ExpectedVersion:  input.ExpectedVersion,
					Outcome:          input.Outcome,
					ConfirmedMillis:  input.ConfirmedMillis,
					RemainingMinutes: input.RemainingMinutes,
					Obstacles:        input.Obstacles,
					ProgressNote:     input.ProgressNote,
					NextAction:       input.NextAction,
				},
			)

			if err != nil {
				return nil, err
			}

			return sessionReviewOutput(value), nil
		},
	)

	handlers["focus.reviews"] = typed(
		func(ctx context.Context, input identityInput) ([]object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			items, err := repo.ListReviews(ctx, key)
			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(items))

			for _, value := range items {
				result = append(
					result,
					sessionReviewOutput(value),
				)
			}

			return result, nil
		},
	)

	handlers["commitment.create"] = typed(
		func(ctx context.Context, input commitmentCreateInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := parseID(input.TaskID)
			if err != nil || input.TaskRevision < 1 {
				return nil, errInvalidArgument
			}

			var plan *execution.PlanRef

			if input.Plan != nil {
				projectID, err := parseID(input.Plan.ProjectID)
				if err != nil {
					return nil, err
				}

				plan = &execution.PlanRef{
					ProjectID: projectID,
					Date:      input.Plan.Date,
					Zone:      input.Plan.TimeZone,
					Version:   input.Plan.Version,
				}
			}

			value, err := repo.CreateCommitment(
				ctx,
				execution.CommitCommand{
					TaskID:       key,
					TaskRevision: input.TaskRevision,
					Plan:         plan,
					Zone:         input.TimeZone,
					Start:        input.Start,
					End:          input.End,
				},
			)

			if err != nil {
				return nil, err
			}

			return commitmentOutput(value), nil
		},
	)

	handlers["commitment.get"] = typed(
		func(ctx context.Context, input identityInput) (object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			value, err := repo.GetCommitment(ctx, key)
			if err != nil {
				return nil, err
			}

			return commitmentOutput(value), nil
		},
	)

	handlers["commitment.list"] = typed(
		func(ctx context.Context, input executionListInput) ([]object, error) {
			key, err := optionalID(input.TaskID)
			if err != nil {
				return nil, err
			}

			limit, err := boundedExecutionLimit(input.Limit)
			if err != nil {
				return nil, err
			}

			items, err := repo.ListCommitments(ctx, key, limit)
			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(items))

			for _, value := range items {
				result = append(
					result,
					commitmentOutput(value),
				)
			}

			return result, nil
		},
	)

	handlers["commitment.resolve"] = typed(
		func(ctx context.Context, input commitmentResolveInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return nil, err
			}

			value, err := repo.ResolveCommitment(
				ctx,
				execution.ResolveCommand{
					ID:               key,
					Revision:         input.Revision,
					Status:           input.Status,
					Reason:           input.Reason,
					RemainingMinutes: input.RemainingMinutes,
				},
			)

			if err != nil {
				return nil, err
			}

			return commitmentOutput(value), nil
		},
	)

	handlers["commitment.postpone"] = typed(
		func(ctx context.Context, input commitmentPostponeInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := validateRevision(input.revisionInput)
			if err != nil || input.TaskRevision < 1 {
				return nil, errInvalidArgument
			}

			value, err := repo.PostponeCommitment(
				ctx,
				execution.PostponeCommand{
					ID:               key,
					Revision:         input.Revision,
					TaskRevision:     input.TaskRevision,
					Zone:             input.TimeZone,
					Start:            input.Start,
					End:              input.End,
					Reason:           input.Reason,
					RemainingMinutes: input.RemainingMinutes,
				},
			)

			if err != nil {
				return nil, err
			}

			return commitmentOutput(value), nil
		},
	)
}
