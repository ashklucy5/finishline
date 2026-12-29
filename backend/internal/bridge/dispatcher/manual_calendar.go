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

			key, err := parseID(input.TaskID)
			if err != nil || input.TaskRevision < 1 {
				return nil, errInvalidArgument
			}

			cmd := execution.CommitCommand{
				TaskID:       key,
				TaskRevision: input.TaskRevision,
				Zone:         input.TimeZone,
				Start:        input.Start,
				End:          input.End,
			}

			var value execution.Commitment

			if input.Plan != nil {
				projectID, err := parseID(
					input.Plan.ProjectID,
				)
				if err != nil {
					return nil, err
				}

				cmd.Plan = &execution.PlanRef{
					ProjectID: projectID,
					Date:      input.Plan.Date,
					Zone:      input.Plan.TimeZone,
					Version:   input.Plan.Version,
				}

				value, err = repo.CreateCommitment(
					ctx,
					cmd,
				)
			} else {
				value, err = calendar.CreateCalendarCommitment(
					ctx,
					cmd,
				)
			}

			if err != nil {
				return nil, err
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

			value, err := calendar.PostponeCalendarCommitment(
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
