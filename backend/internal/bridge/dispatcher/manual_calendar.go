package dispatcher

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
)

type manualCalendarRepository interface {
	CreateCalendarCommitment(
		context.Context,
		execution.CommitCommand,
	) (execution.Commitment, error)

	PostponeCalendarCommitment(
		context.Context,
		execution.PostponeCommand,
	) (execution.Commitment, error)
}

func registerManualCalendar(
	handlers map[string]Handler,
	a *app.Application,
) {
	repo, err := a.Execution()
	if err != nil || repo == nil {
		return
	}

	calendar, ok := repo.(manualCalendarRepository)
	if !ok {
		return
	}

	handlers["commitment.create"] = typed(
		func(
			ctx context.Context,
			input commitmentCreateInput,
		) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			taskID, err := parseID(input.TaskID)
			if err != nil || input.TaskRevision < 1 {
				return nil, errInvalidArgument
			}

			cmd := execution.CommitCommand{
				TaskID:       taskID,
				TaskRevision: input.TaskRevision,
				Zone:         input.TimeZone,
				Start:        input.Start,
				End:          input.End,
			}

			create := calendar.CreateCalendarCommitment

			if input.Plan != nil {
				projectID, parseErr := parseID(
					input.Plan.ProjectID,
				)
				if parseErr != nil {
					return nil, parseErr
				}

				cmd.Plan = &execution.PlanRef{
					ProjectID: projectID,
					Date:      input.Plan.Date,
					Zone:      input.Plan.TimeZone,
					Version:   input.Plan.Version,
				}

				create = repo.CreateCommitment
			}

			value, createErr := create(ctx, cmd)
			if createErr != nil {
				return nil, createErr
			}

			return commitmentOutput(value), nil
		},
	)

	handlers["commitment.postpone"] = typed(
		func(
			ctx context.Context,
			input commitmentPostponeInput,
		) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := validateRevision(
				input.revisionInput,
			)
			if err != nil || input.TaskRevision < 1 {
				return nil, errInvalidArgument
			}

			cmd := execution.PostponeCommand{
				ID:               key,
				Revision:         input.Revision,
				TaskRevision:     input.TaskRevision,
				Zone:             input.TimeZone,
				Start:            input.Start,
				End:              input.End,
				Reason:           input.Reason,
				RemainingMinutes: input.RemainingMinutes,
			}

			value, postponeErr := calendar.
				PostponeCalendarCommitment(ctx, cmd)

			if postponeErr != nil {
				return nil, postponeErr
			}

			return commitmentOutput(value), nil
		},
	)
}
