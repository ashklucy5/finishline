package dispatcher

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"

	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
)

type objectiveFollowupInput struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

type objectiveFollowupSharingInput struct {
	ID               string `json:"id"`
	Revision         int64  `json:"revision"`
	ShareTaskChanges bool   `json:"share_task_changes"`
	ShareDeadline    bool   `json:"share_deadline"`
	Confirmed        bool   `json:"confirmed"`
}

type objectiveFollowupEvaluationInput struct {
	ID            string `json:"id"`
	Revision      int64  `json:"revision"`
	Kind          string `json:"kind"`
	RequestDigest string `json:"request_digest"`
	Confirmed     bool   `json:"confirmed"`

	Grant draftsqlite.FreeAllocation `json:"grant"`
}

func followupError(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded):
		return err

	case errors.Is(err, drafts.ErrInvalid):
		return errInvalidArgument

	case errors.Is(err, drafts.ErrNotFound):
		return bridgeFailure(protocol.CodeNotFound)

	case errors.Is(err, drafts.ErrStale),
		errors.Is(err, drafts.ErrOperationActive),
		errors.Is(err, drafts.ErrProposalMismatch):
		return bridgeFailure(protocol.CodeConflict)

	case errors.Is(err, app.ErrAIProviderRuntimeUnavailable):
		return bridgeFailure(protocol.CodeUnavailable)

	default:
		return bridgeFailure(protocol.CodeFailedPrecondition)
	}
}

func registerObjectiveFollowup(
	handlers map[string]Handler,
	application *app.Application,
) {
	handlers["objective.followup.list"] = typed(
		func(
			ctx context.Context,
			input pageInput,
		) (app.ObjectiveFollowupPage, error) {
			limit, offset, err := input.bounds()
			if err != nil {
				return app.ObjectiveFollowupPage{}, err
			}

			if limit > 50 {
				return app.ObjectiveFollowupPage{},
					errInvalidArgument
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return app.ObjectiveFollowupPage{},
					followupError(err)
			}

			result, err := service.ListFollowups(
				ctx,
				limit,
				offset,
			)

			return result, followupError(err)
		},
	)

	handlers["objective.followup.review"] = typed(
		func(
			ctx context.Context,
			input objectiveFollowupInput,
		) (app.ObjectiveFollowupReview, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return app.ObjectiveFollowupReview{}, err
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return app.ObjectiveFollowupReview{},
					followupError(err)
			}

			result, err := service.ReviewFollowup(
				ctx,
				key,
				input.Kind,
			)

			return result, followupError(err)
		},
	)

	handlers["objective.followup.sharing"] = typed(
		func(
			ctx context.Context,
			input objectiveFollowupSharingInput,
		) (object, error) {
			if !input.Confirmed || input.Revision < 1 {
				return nil, errInvalidArgument
			}

			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return nil, followupError(err)
			}

			err = service.SetFollowupSharing(
				ctx,
				key,
				input.Revision,
				input.ShareTaskChanges,
				input.ShareDeadline,
			)

			if err != nil {
				return nil, followupError(err)
			}

			return object{"saved": true}, nil
		},
	)

	handlers["objective.followup.evaluate"] = typed(
		func(
			ctx context.Context,
			input objectiveFollowupEvaluationInput,
		) (object, error) {
			if !input.Confirmed || input.Revision < 1 {
				return nil, errInvalidArgument
			}

			if input.Kind != "manual_change" &&
				input.Kind != "deadline_suggestion" {

				return nil, errInvalidArgument
			}

			digest, err := hex.DecodeString(input.RequestDigest)

			if err != nil || len(digest) != 32 {
				return nil, errInvalidArgument
			}

			// Groq is reserved for initial evaluation.
			switch input.Grant.Provider {
			case "openrouter", "huggingface", "deepseek":
			default:
				return nil, errInvalidArgument
			}

			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return nil, followupError(err)
			}

			review, err := service.ReviewFollowup(
				ctx,
				key,
				input.Kind,
			)
			if err != nil {
				return nil, followupError(err)
			}

			if review.Revision != input.Revision ||
				review.RequestDigest != input.RequestDigest {

				return nil, bridgeFailure(protocol.CodeConflict)
			}

			result, err := service.Evaluate(
				ctx,
				app.DurableEvaluationCommand{
					DraftID:               key,
					ExpectedRevision:      input.Revision,
					ExpectedRequestDigest: input.RequestDigest,
					Kind:                  input.Kind,
					Actor:                 "user",

					Grants: []draftsqlite.FreeAllocation{
						input.Grant,
					},
				},
			)

			if err != nil {
				return nil, followupError(err)
			}

			return object{
				"id":       key.String(),
				"revision": result.Draft.CurrentRevision,
				"status":   result.Draft.Status,
			}, nil
		},
	)
}
