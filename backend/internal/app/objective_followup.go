package app

import (
	"context"
	"encoding/json"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type ObjectiveFollowupItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	ProjectID string `json:"project_id"`
}

type ObjectiveFollowupPage struct {
	Items   []ObjectiveFollowupItem `json:"items"`
	HasMore bool                    `json:"has_more"`
}

type ObjectiveFollowupReview struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	ProjectID string `json:"project_id"`
	Revision  int64  `json:"revision"`

	ShareTaskChanges bool `json:"share_task_changes"`
	ShareDeadline    bool `json:"share_deadline"`

	ManualReassessment bool `json:"manual_reassessment"`
	DeadlineSuggestion bool `json:"deadline_suggestion"`

	Kind          string `json:"kind,omitempty"`
	RequestDigest string `json:"request_digest,omitempty"`

	SharedInput *semantic.EvaluationRequestDocumentV2 `json:"shared_input,omitempty"`

	LastSuggestionRevision int64           `json:"last_suggestion_revision,omitempty"`
	LastSuggestion         json.RawMessage `json:"last_suggestion,omitempty"`
}

func (s *DurableObjectiveService) ListFollowups(
	ctx context.Context,
	limit, offset int,
) (ObjectiveFollowupPage, error) {
	result := ObjectiveFollowupPage{
		Items: make([]ObjectiveFollowupItem, 0, limit),
	}

	keys, err := s.List(ctx)
	if err != nil {
		return result, err
	}

	skipped := 0

	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		aggregate, err := s.Load(ctx, key)
		if err != nil {
			return result, err
		}

		if aggregate.Draft.Status != drafts.Approved ||
			aggregate.Approval == nil {

			continue
		}

		if skipped < offset {
			skipped++
			continue
		}

		if len(result.Items) == limit {
			result.HasMore = true
			break
		}

		intake, err := readIntake(aggregate)
		if err != nil {
			return result, err
		}

		result.Items = append(
			result.Items,
			ObjectiveFollowupItem{
				ID:        key.String(),
				Title:     intake.Evaluation.TaskTitle,
				ProjectID: aggregate.Approval.ProjectID.String(),
			},
		)
	}

	return result, nil
}

func (s *DurableObjectiveService) SetFollowupSharing(
	ctx context.Context,
	key id.UUID,
	revision int64,
	shareTaskChanges bool,
	shareDeadline bool,
) error {
	aggregate, err := s.Load(ctx, key)
	if err != nil {
		return err
	}

	if aggregate.Draft.Status != drafts.Approved ||
		aggregate.Approval == nil {

		return drafts.ErrResolved
	}

	if aggregate.Draft.CurrentRevision != revision {
		return drafts.ErrStale
	}

	intake, err := readIntake(aggregate)
	if err != nil {
		return err
	}

	if intake.ShareTaskChanges == shareTaskChanges &&
		intake.ShareDeadline == shareDeadline {

		return nil
	}

	intake.ShareTaskChanges = shareTaskChanges
	intake.ShareDeadline = shareDeadline

	_, err = s.Edit(
		ctx,
		key,
		revision,
		"user",
		intake,
	)

	return err
}

func (s *DurableObjectiveService) ReviewFollowup(
	ctx context.Context,
	key id.UUID,
	kind string,
) (ObjectiveFollowupReview, error) {
	var result ObjectiveFollowupReview

	aggregate, err := s.Load(ctx, key)
	if err != nil {
		return result, err
	}

	if aggregate.Draft.Status != drafts.Approved ||
		aggregate.Approval == nil {

		return result, drafts.ErrResolved
	}

	// Eligibility evaluation is local. It may append a recorded
	// manual-change revision but never contacts a provider.
	eligibility, err := s.Eligibility(ctx, key)
	if err != nil {
		return result, err
	}

	aggregate, err = s.Load(ctx, key)
	if err != nil {
		return result, err
	}

	if aggregate.Draft.CurrentRevision != eligibility.Revision {
		return result, drafts.ErrStale
	}

	intake, err := readIntake(aggregate)
	if err != nil {
		return result, err
	}

	result = ObjectiveFollowupReview{
		ID:                 key.String(),
		Title:              intake.Evaluation.TaskTitle,
		ProjectID:          aggregate.Approval.ProjectID.String(),
		Revision:           aggregate.Draft.CurrentRevision,
		ShareTaskChanges:   intake.ShareTaskChanges,
		ShareDeadline:      intake.ShareDeadline,
		ManualReassessment: eligibility.ManualReassessment,
		DeadlineSuggestion: eligibility.DeadlineSuggestion,
	}

	// Display follow-up suggestions as historical proposals,
	// never as changes already made to the canonical project.
latestSuggestion:
	for index := len(aggregate.Revisions) - 1; index >= 0; index-- {
		current := aggregate.Revisions[index]

		if current.Number <= aggregate.Approval.ApprovedRevision {
			break
		}

		if current.ProposalJSON == "" {
			continue
		}

		switch current.Kind {
		case drafts.DailyAIUpdated,
			drafts.DeadlineSuggestion,
			drafts.CombinedUpdate:

			result.LastSuggestionRevision = current.Number

			// Keep the native response within its bounded size.
			if len(current.ProposalJSON) <= 2<<20 {
				result.LastSuggestion = json.RawMessage(
					current.ProposalJSON,
				)
			}

			break latestSuggestion
		}

		if result.LastSuggestionRevision != 0 {
			break
		}
	}

	switch kind {
	case "":
		return result, nil

	case "manual_change":
		if !eligibility.ManualReassessment {
			return result, ErrObjectiveNotEligible
		}

	case "deadline_suggestion":
		if !eligibility.DeadlineSuggestion {
			return result, ErrObjectiveNotEligible
		}

		state, err := s.repo.ApprovedState(ctx, aggregate)
		if err != nil {
			return result, err
		}

		intake.Deadline = deadlineFromFact(state.Root)

		if !deadlineApproaching(
			intake.Deadline,
			aggregate.Draft.Timezone,
			s.now(),
		) {
			return result, ErrObjectiveNotEligible
		}

		raw, err := json.Marshal(intake.Deadline)
		if err != nil {
			return result, err
		}

		if drafts.HashJSON(
			"deadline-v1:"+string(raw),
		) != eligibility.DeadlineKey {

			return result, drafts.ErrStale
		}

	default:
		return result, drafts.ErrInvalid
	}

	request, err := objectiveRequest(
		intake,
		kind == "deadline_suggestion",
	)
	if err != nil {
		return result, err
	}

	document, err := request.Document()
	if err != nil {
		return result, err
	}

	result.Kind = kind
	result.RequestDigest = request.DigestHex()
	result.SharedInput = &document

	return result, nil
}
