package dispatcher

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	draftsqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/platform/backup"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

type providerManagementService interface {
	HasAIProviderCredential(context.Context, string) (bool, error)
	SaveAIProviderCredential(context.Context, string, []byte) error
	DeleteAIProviderCredential(context.Context, string) error

	VerifyAIProviderCredential(
		context.Context,
		string,
	) (semantic.ProviderCredentialVerification, error)

	AIProviderFallbackOrder(
		context.Context,
	) ([]app.AIProviderChoice, error)

	SetAIProviderFallbackOrder(
		context.Context,
		[]app.AIProviderChoice,
	) error
}

type providerSettingsEntry struct {
	Provider   string `json:"provider"`
	Configured bool   `json:"configured"`
}

type providerSettingsOutput struct {
	Providers []providerSettingsEntry `json:"providers"`
	Order     []app.AIProviderChoice  `json:"order"`
}

type providerSettingsInput struct {
	Provider  string `json:"provider"`
	Confirmed bool   `json:"confirmed"`
}

type providerSaveInput struct {
	Provider  string `json:"provider"`
	APIKey    []byte `json:"api_key"`
	Confirmed bool   `json:"confirmed"`
}

type providerOrderInput struct {
	Order     []app.AIProviderChoice `json:"order"`
	Confirmed bool                   `json:"confirmed"`
}

type managementConfirmation struct {
	Confirmed bool `json:"confirmed"`
}

type objectiveCreateInput struct {
	Title        string `json:"title"`
	Context      string `json:"context"`
	ShareContext bool   `json:"share_context"`
	Timezone     string `json:"timezone"`
}

type objectiveEvaluateInput struct {
	ID            string                       `json:"id"`
	Revision      int64                        `json:"revision"`
	RequestDigest string                       `json:"request_digest"`
	Confirmed     bool                         `json:"confirmed"`
	Grants        []draftsqlite.FreeAllocation `json:"grants"`
}

type objectiveApproveInput struct {
	ID        string `json:"id"`
	Revision  int64  `json:"revision"`
	Digest    string `json:"digest"`
	Route     string `json:"route"`
	Confirmed bool   `json:"confirmed"`
}

type objectiveRejectInput struct {
	ID        string `json:"id"`
	Revision  int64  `json:"revision"`
	Reason    string `json:"reason"`
	Confirmed bool   `json:"confirmed"`
}

func managementError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case matchesAny(
		err,
		context.Canceled,
		context.DeadlineExceeded,
	):
		return err

	case matchesAny(
		err,
		app.ErrUnsupportedAIProvider,
		security.ErrInvalidProviderCredential,
		security.ErrInvalidProviderFallbackOrder,
		semantic.ErrInvalidEvaluationRequestV2,
		drafts.ErrInvalid,
	):
		return bridgeFailure(protocol.CodeInvalidArgument)

	case matchesAny(
		err,
		security.ErrProviderCredentialNotFound,
		drafts.ErrNotFound,
	):
		return bridgeFailure(protocol.CodeNotFound)

	case matchesAny(
		err,
		drafts.ErrStale,
		drafts.ErrOperationActive,
		drafts.ErrProposalMismatch,
	):
		return bridgeFailure(protocol.CodeConflict)

	case matchesAny(
		err,
		draftsqlite.ErrFreeAllocation,
		draftsqlite.ErrBudgetExhausted,
		drafts.ErrResolved,
		app.ErrObjectiveNotEligible,
		app.ErrObjectivePrivate,
		semantic.ErrProviderCreditsExhausted,
		semantic.ErrProviderRateLimited,
	):
		return bridgeFailure(protocol.CodeFailedPrecondition)

	case errors.Is(err, semantic.ErrProviderAccessDenied):
		return bridgeFailure(protocol.CodeUnauthenticated)

	case errors.Is(err, backup.ErrAutomaticBackupBusy):
		return bridgeFailure(protocol.CodeBusy)

	case matchesAny(
		err,
		app.ErrAIProviderRuntimeUnavailable,
		security.ErrProviderCredentialStoreClosed,
		backup.ErrAutomaticBackupClosed,
	):
		return bridgeFailure(protocol.CodeUnavailable)

	default:
		// Never forward provider response bodies, secrets,
		// internal paths or arbitrary error strings.
		return bridgeFailure(protocol.CodeInternal)
	}
}

func requireManagementConfirmation(confirmed bool) error {
	if !confirmed {
		return bridgeFailure(protocol.CodePermissionDenied)
	}
	return nil
}

func readProviderSettings(
	ctx context.Context,
	service providerManagementService,
) (providerSettingsOutput, error) {
	order, err := service.AIProviderFallbackOrder(ctx)
	if err != nil {
		return providerSettingsOutput{}, managementError(err)
	}

	result := providerSettingsOutput{
		Providers: make([]providerSettingsEntry, 0),
		Order:     append([]app.AIProviderChoice{}, order...),
	}

	for _, provider := range app.DefaultAIProviderFallbackOrder {
		configured, err := service.HasAIProviderCredential(
			ctx,
			string(provider),
		)
		if err != nil {
			return providerSettingsOutput{}, managementError(err)
		}

		result.Providers = append(
			result.Providers,
			providerSettingsEntry{
				Provider:   string(provider),
				Configured: configured,
			},
		)
	}

	return result, nil
}

func registerProviderManagement(
	handlers map[string]Handler,
	service providerManagementService,
) {
	handlers["settings.provider.list"] = typed(
		func(
			ctx context.Context,
			_ struct{},
		) (providerSettingsOutput, error) {
			return readProviderSettings(ctx, service)
		},
	)

	handlers["settings.provider.save"] = typed(
		func(
			ctx context.Context,
			input providerSaveInput,
		) (providerSettingsOutput, error) {
			defer clear(input.APIKey)

			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return providerSettingsOutput{}, err
			}

			err := service.SaveAIProviderCredential(
				ctx,
				input.Provider,
				input.APIKey,
			)
			if err != nil {
				return providerSettingsOutput{}, managementError(err)
			}

			return readProviderSettings(ctx, service)
		},
	)

	handlers["settings.provider.delete"] = typed(
		func(
			ctx context.Context,
			input providerSettingsInput,
		) (providerSettingsOutput, error) {
			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return providerSettingsOutput{}, err
			}

			err := service.DeleteAIProviderCredential(
				ctx,
				input.Provider,
			)
			if err != nil {
				return providerSettingsOutput{}, managementError(err)
			}

			return readProviderSettings(ctx, service)
		},
	)

	handlers["settings.provider.verify"] = typed(
		func(
			ctx context.Context,
			input providerSettingsInput,
		) (map[string]any, error) {
			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return nil, err
			}

			result, err := service.VerifyAIProviderCredential(
				ctx,
				input.Provider,
			)
			if err != nil {
				return nil, managementError(err)
			}

			return map[string]any{
				"provider":      result.Provider,
				"status_code":   result.StatusCode,
				"authenticated": result.Authenticated,
			}, nil
		},
	)

	handlers["settings.provider.order"] = typed(
		func(
			ctx context.Context,
			input providerOrderInput,
		) (providerSettingsOutput, error) {
			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return providerSettingsOutput{}, err
			}

			err := service.SetAIProviderFallbackOrder(
				ctx,
				input.Order,
			)
			if err != nil {
				return providerSettingsOutput{}, managementError(err)
			}

			return readProviderSettings(ctx, service)
		},
	)
}

func registerManagement(
	handlers map[string]Handler,
	application *app.Application,
) {
	registerProviderManagement(handlers, application)

	handlers["settings.status"] = typed(
		func(
			_ context.Context,
			_ struct{},
		) (app.ManagementAvailability, error) {
			return application.ManagementAvailability(), nil
		},
	)

	handlers["settings.backup.check"] = typed(
		func(
			ctx context.Context,
			input managementConfirmation,
		) (map[string]any, error) {
			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return nil, err
			}

			if !application.ManagementAvailability().AutomaticBackup {
				return nil, bridgeFailure(protocol.CodeUnavailable)
			}

			created, err := application.RunAutomaticBackupOnce(ctx)
			if err != nil {
				return nil, managementError(err)
			}

			return map[string]any{
				"created": created,
			}, nil
		},
	)

	registerObjectiveManagement(handlers, application)
}

func registerObjectiveManagement(
	handlers map[string]Handler,
	application *app.Application,
) {
	handlers["objective.list"] = typed(
		func(
			ctx context.Context,
			input pageInput,
		) (map[string]any, error) {
			limit, offset, err := input.bounds()
			if err != nil {
				return nil, err
			}

			if limit > 20 {
				return nil, errInvalidArgument
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return nil, managementError(err)
			}

			ids, err := service.List(ctx)
			if err != nil {
				return nil, managementError(err)
			}

			records := make([]map[string]any, 0)

			for index := offset; index < len(ids) &&
				len(records) < limit; index++ {
				view, err := service.ReviewObjective(
					ctx,
					ids[index],
				)
				if err != nil {
					return nil, managementError(err)
				}

				records = append(
					records,
					map[string]any{
						"id":       view.ID,
						"title":    view.Title,
						"status":   view.Status,
						"revision": view.Revision,
					},
				)
			}

			return map[string]any{
				"records":  records,
				"has_more": offset+len(records) < len(ids),
			}, nil
		},
	)

	handlers["objective.get"] = typed(
		func(
			ctx context.Context,
			input identityInput,
		) (app.ObjectiveReviewView, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return app.ObjectiveReviewView{}, err
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			result, err := service.ReviewObjective(ctx, key)
			return result, managementError(err)
		},
	)

	handlers["objective.create"] = typed(
		func(
			ctx context.Context,
			input objectiveCreateInput,
		) (app.ObjectiveReviewView, error) {
			service, err := application.DurableObjectives()
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			result, err := service.CreateInitialObjective(
				ctx,
				strings.TrimSpace(input.Title),
				strings.TrimSpace(input.Context),
				input.ShareContext,
				input.Timezone,
			)

			return result, managementError(err)
		},
	)

	handlers["objective.evaluate"] = typed(
		func(
			ctx context.Context,
			input objectiveEvaluateInput,
		) (app.ObjectiveReviewView, error) {
			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return app.ObjectiveReviewView{}, err
			}

			key, err := parseID(input.ID)
			if err != nil {
				return app.ObjectiveReviewView{}, err
			}

			if input.Revision < 1 ||
				len(input.Grants) == 0 ||
				len(input.Grants) > 16 {

				return app.ObjectiveReviewView{}, errInvalidArgument
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			review, err := service.ReviewObjective(ctx, key)
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			if review.Revision != input.Revision ||
				review.RequestDigest != input.RequestDigest {

				return app.ObjectiveReviewView{},
					bridgeFailure(protocol.CodeConflict)
			}

			if review.Status != drafts.Open ||
				review.ProposalDigest != "" {

				return app.ObjectiveReviewView{},
					bridgeFailure(protocol.CodeFailedPrecondition)
			}

			_, err = service.Evaluate(
				ctx,
				app.DurableEvaluationCommand{
					DraftID:          key,
					ExpectedRevision: input.Revision,
					Kind:             "initial_evaluation",
					Actor:            "user",
					Grants:           input.Grants,
				},
			)
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			result, err := service.ReviewObjective(ctx, key)
			return result, managementError(err)
		},
	)

	handlers["objective.approve"] = typed(
		func(
			ctx context.Context,
			input objectiveApproveInput,
		) (app.ObjectiveReviewView, error) {
			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return app.ObjectiveReviewView{}, err
			}

			key, err := parseID(input.ID)
			if err != nil {
				return app.ObjectiveReviewView{}, err
			}

			raw, err := hex.DecodeString(input.Digest)
			if err != nil ||
				len(raw) != 32 ||
				input.Revision < 1 ||
				strings.TrimSpace(input.Route) == "" {

				return app.ObjectiveReviewView{}, errInvalidArgument
			}

			var digest drafts.Digest
			copy(digest[:], raw)

			service, err := application.DurableObjectives()
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			_, err = service.Approve(
				ctx,
				app.ObjectiveApprovalCommand{
					DraftID:          key,
					ExpectedRevision: input.Revision,
					ProposalDigest:   digest,
					RouteID:          input.Route,
					Actor:            "user",
				},
			)
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			result, err := service.ReviewObjective(ctx, key)
			return result, managementError(err)
		},
	)

	handlers["objective.reject"] = typed(
		func(
			ctx context.Context,
			input objectiveRejectInput,
		) (app.ObjectiveReviewView, error) {
			if err := requireManagementConfirmation(
				input.Confirmed,
			); err != nil {
				return app.ObjectiveReviewView{}, err
			}

			key, err := parseID(input.ID)
			if err != nil {
				return app.ObjectiveReviewView{}, err
			}

			if input.Revision < 1 ||
				strings.TrimSpace(input.Reason) == "" {

				return app.ObjectiveReviewView{}, errInvalidArgument
			}

			service, err := application.DurableObjectives()
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			_, err = service.Reject(
				ctx,
				key,
				input.Revision,
				"user",
				strings.TrimSpace(input.Reason),
			)
			if err != nil {
				return app.ObjectiveReviewView{}, managementError(err)
			}

			result, err := service.ReviewObjective(ctx, key)
			return result, managementError(err)
		},
	)
}
