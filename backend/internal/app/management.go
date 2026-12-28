package app

import (
	"context"
	"encoding/hex"
	"encoding/json"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type ManagementAvailability struct {
	ProviderCredentials bool `json:"provider_credentials"`
	ObjectivePlanning   bool `json:"objective_planning"`
	AutomaticBackup     bool `json:"automatic_backup"`
}

func (a *Application) ManagementAvailability() ManagementAvailability {
	if a == nil {
		return ManagementAvailability{}
	}

	a.backgroundMu.Lock()
	defer a.backgroundMu.Unlock()

	return ManagementAvailability{
		ProviderCredentials: a.aiProviderCredentials != nil,
		ObjectivePlanning:   a.durableObjectives != nil,
		AutomaticBackup: a.automaticBackup != nil &&
			!a.backgroundClosed,
	}
}

type ObjectiveReviewView struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Status         drafts.Status   `json:"status"`
	Revision       int64           `json:"revision"`
	Timezone       string          `json:"timezone"`
	RequestDigest  string          `json:"request_digest"`
	SharedInput    any             `json:"shared_input"`
	Proposal       json.RawMessage `json:"proposal,omitempty"`
	ProposalDigest string          `json:"proposal_digest,omitempty"`
	ProjectID      string          `json:"project_id,omitempty"`
}

func (s *DurableObjectiveService) ReviewObjective(
	ctx context.Context,
	draftID id.UUID,
) (ObjectiveReviewView, error) {
	aggregate, err := s.Load(ctx, draftID)
	if err != nil {
		return ObjectiveReviewView{}, err
	}

	if len(aggregate.Revisions) == 0 {
		return ObjectiveReviewView{}, drafts.ErrInvalid
	}

	input, err := readIntake(aggregate)
	if err != nil {
		return ObjectiveReviewView{}, err
	}

	latest := aggregate.Revisions[len(aggregate.Revisions)-1]

	request, err := objectiveRequest(
		input,
		latest.Kind == drafts.DeadlineSuggestion,
	)
	if err != nil {
		return ObjectiveReviewView{}, err
	}

	document, err := request.Document()
	if err != nil {
		return ObjectiveReviewView{}, err
	}

	result := ObjectiveReviewView{
		ID:            aggregate.Draft.ID.String(),
		Title:         input.Evaluation.TaskTitle,
		Status:        aggregate.Draft.Status,
		Revision:      aggregate.Draft.CurrentRevision,
		Timezone:      aggregate.Draft.Timezone,
		RequestDigest: request.DigestHex(),
		SharedInput:   document,
	}

	if latest.ProposalDigest != nil {
		if !json.Valid([]byte(latest.ProposalJSON)) {
			return ObjectiveReviewView{}, drafts.ErrInvalid
		}

		result.Proposal = json.RawMessage(latest.ProposalJSON)
		result.ProposalDigest = hex.EncodeToString(
			latest.ProposalDigest[:],
		)
	}

	if aggregate.Approval != nil {
		result.ProjectID = aggregate.Approval.ProjectID.String()
	}

	return result, nil
}

func (s *DurableObjectiveService) CreateInitialObjective(
	ctx context.Context,
	title string,
	contextText string,
	shareContext bool,
	timezone string,
) (ObjectiveReviewView, error) {
	contextInput := semantic.EvaluationOptionalInputV2{
		State: semantic.EvaluationFieldUnknownV2,
	}

	if contextText != "" {
		contextInput.State = semantic.EvaluationFieldProvidedV2
		contextInput.Text = contextText
		contextInput.ShareWithProvider = shareContext
	}

	aggregate, err := s.Create(
		ctx,
		ObjectiveIntake{
			Evaluation: semantic.EvaluationInputV2{
				TaskTitle: title,
				Context:   contextInput,
				How: semantic.EvaluationOptionalInputV2{
					State: semantic.EvaluationFieldUnknownV2,
				},
			},
		},
		timezone,
		"user",
	)

	if err != nil {
		return ObjectiveReviewView{}, err
	}

	return s.ReviewObjective(ctx, aggregate.Draft.ID)
}
