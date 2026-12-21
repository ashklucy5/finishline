package sqlite

import (
	"encoding/json"
	"reflect"
	"sort"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	approval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"

	historydomain "github.com/ashklucy5/finishline/backend/internal/features/history/domain"
)

type approvalEventPayload struct {
	SchemaVersion    int                               `json:"schema_version"`
	IdempotencyKey   string                            `json:"idempotency_key"`
	ProposalID       string                            `json:"proposal_id"`
	ProposalRevision int64                             `json:"proposal_revision"`
	Actor            string                            `json:"actor"`
	CommittedAt      string                            `json:"committed_at"`
	ProjectID        string                            `json:"project_id"`
	Proposal         proposals.ProposalDocument        `json:"proposal"`
	ReviewEvents     []proposals.ReviewEvent           `json:"review_events"`
	Milestones       []milestoneMapping                `json:"milestones"`
	Tasks            []taskMapping                     `json:"tasks"`
	CaptureReview    *approval.CaptureApprovalEvidence `json:"capture_review,omitempty"`
}

type milestoneMapping struct {
	LocalID  string `json:"local_id"`
	ID       string `json:"id"`
	Sequence int    `json:"sequence"`
}

type taskMapping struct {
	LocalID          string                  `json:"local_id"`
	ID               string                  `json:"id"`
	MilestoneLocalID string                  `json:"milestone_local_id,omitempty"`
	Position         int                     `json:"position"`
	ActivityLevel    templates.ActivityLevel `json:"activity_level"`
	FactKeys         []string                `json:"fact_keys,omitempty"`
}

func makeApprovalEventPayload(
	request approval.CommitRequest,
) approvalEventPayload {
	payload := approvalEventPayload{
		SchemaVersion:    1,
		IdempotencyKey:   request.ProposalID.String(),
		ProposalID:       request.ProposalID.String(),
		ProposalRevision: request.ProposalRevision,
		Actor:            request.Actor,
		CommittedAt:      request.CommittedAt.UTC().Format(time.RFC3339Nano),
		ProjectID:        request.Project.ID().String(),
		Proposal:         request.Proposal,
		ReviewEvents:     cloneReviewEvents(request.ReviewEvents),
		Milestones:       make([]milestoneMapping, 0, len(request.Milestones)),
		Tasks:            make([]taskMapping, 0, len(request.Tasks)),
		CaptureReview:    request.CaptureReview,
	}

	for _, item := range request.Milestones {
		payload.Milestones = append(payload.Milestones, milestoneMapping{
			LocalID:  item.LocalID,
			ID:       item.Milestone.ID().String(),
			Sequence: item.Milestone.Sequence(),
		})
	}

	for _, item := range request.Tasks {
		proposalTask := findProposalTask(request.Proposal.Tasks, item.LocalID)

		payload.Tasks = append(payload.Tasks, taskMapping{
			LocalID:          item.LocalID,
			ID:               item.Task.ID().String(),
			MilestoneLocalID: proposalTask.MilestoneLocalID,
			Position:         item.Position,
			ActivityLevel:    item.ActivityLevel,
			FactKeys:         append([]string(nil), item.FactKeys...),
		})
	}

	sort.Slice(payload.Milestones, func(i, j int) bool {
		return payload.Milestones[i].LocalID < payload.Milestones[j].LocalID
	})

	sort.Slice(payload.Tasks, func(i, j int) bool {
		return payload.Tasks[i].LocalID < payload.Tasks[j].LocalID
	})

	return payload
}

func findProposalTask(values []proposals.Task, localID string) proposals.Task {
	for _, value := range values {
		if value.LocalID == localID {
			return value
		}
	}
	return proposals.Task{}
}

func cloneReviewEvents(values []proposals.ReviewEvent) []proposals.ReviewEvent {
	result := append([]proposals.ReviewEvent(nil), values...)

	for i := range result {
		result[i].ChangedItemIDs = append(
			[]string(nil),
			values[i].ChangedItemIDs...,
		)
	}

	return result
}

func decodeApprovalEvent(
	event *historydomain.Event,
	expectedProposalID id.UUID,
	expectedRevision int64,
	expectedCapture *approval.CaptureApprovalCommand,
) (approval.CommitResult, error) {
	if event == nil {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	snapshot := event.Snapshot()

	if snapshot.EventType != proposalApprovedEventType ||
		snapshot.AggregateType != historydomain.AggregateProject {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	var payload approvalEventPayload

	if err := json.Unmarshal(snapshot.Payload, &payload); err != nil {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	if payload.SchemaVersion != 1 ||
		payload.IdempotencyKey != expectedProposalID.String() ||
		payload.ProposalID != expectedProposalID.String() {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	if payload.ProposalRevision != expectedRevision {
		return approval.CommitResult{}, approval.ErrProposalAlreadyApproved
	}

	if expectedCapture == nil {
		if payload.CaptureReview != nil {
			return approval.CommitResult{},
				approval.ErrProposalAlreadyApproved
		}
	} else {
		review := payload.CaptureReview

		if review == nil ||
			review.CaptureID != expectedCapture.CaptureID.String() ||
			review.Digest != expectedCapture.ReviewDigest ||
			review.TimeZone != expectedCapture.TimeZone ||
			!reflect.DeepEqual(review.Input, expectedCapture.Input) {
			return approval.CommitResult{},
				approval.ErrReviewDigestConflict
		}
	}

	if payload.Proposal.ID != payload.ProposalID ||
		payload.Proposal.Revision != payload.ProposalRevision ||
		payload.Proposal.SchemaVersion != proposals.CurrentSchemaVersion ||
		payload.Actor == "" {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	committedAt, err := time.Parse(time.RFC3339Nano, payload.CommittedAt)
	if err != nil {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	projectID, err := id.Parse(payload.ProjectID)
	if err != nil || projectID != snapshot.AggregateID {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	milestoneIDs := make(map[string]string, len(payload.Milestones))
	localIDs := make(map[string]struct{})

	for _, item := range payload.Milestones {
		if !validLocalID(item.LocalID) {
			return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
		}
		if _, exists := localIDs[item.LocalID]; exists {
			return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
		}
		if _, err := id.Parse(item.ID); err != nil {
			return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
		}

		localIDs[item.LocalID] = struct{}{}
		milestoneIDs[item.LocalID] = item.ID
	}

	taskIDs := make(map[string]string, len(payload.Tasks))

	for _, item := range payload.Tasks {
		if !validLocalID(item.LocalID) ||
			!item.ActivityLevel.IsValid() ||
			item.Position < 0 ||
			!validFactKeys(item.FactKeys) {
			return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
		}

		if _, exists := localIDs[item.LocalID]; exists {
			return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
		}
		if _, err := id.Parse(item.ID); err != nil {
			return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
		}

		if item.MilestoneLocalID != "" {
			if _, exists := milestoneIDs[item.MilestoneLocalID]; !exists {
				return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
			}
		}

		localIDs[item.LocalID] = struct{}{}
		taskIDs[item.LocalID] = item.ID
	}

	if len(milestoneIDs) != len(payload.Proposal.Milestones) ||
		len(taskIDs) != len(payload.Proposal.Tasks) ||
		len(payload.ReviewEvents) == 0 {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	last := payload.ReviewEvents[len(payload.ReviewEvents)-1]

	if last.Kind != proposals.ReviewEventApproved ||
		last.ProposalRevision != payload.ProposalRevision {
		return approval.CommitResult{}, approval.ErrApprovalEventCorrupt
	}

	return approval.CommitResult{
		ProposalID:       payload.ProposalID,
		ProposalRevision: payload.ProposalRevision,
		ProjectID:        payload.ProjectID,
		MilestoneIDs:     milestoneIDs,
		TaskIDs:          taskIDs,
		CommittedAt:      committedAt.UTC(),
		AlreadyCommitted: true,
	}, nil
}

func resultFromPayload(
	payload approvalEventPayload,
	alreadyCommitted bool,
) approval.CommitResult {
	committedAt, _ := time.Parse(time.RFC3339Nano, payload.CommittedAt)

	milestoneIDs := make(map[string]string, len(payload.Milestones))
	taskIDs := make(map[string]string, len(payload.Tasks))

	for _, item := range payload.Milestones {
		milestoneIDs[item.LocalID] = item.ID
	}

	for _, item := range payload.Tasks {
		taskIDs[item.LocalID] = item.ID
	}

	return approval.CommitResult{
		ProposalID:       payload.ProposalID,
		ProposalRevision: payload.ProposalRevision,
		ProjectID:        payload.ProjectID,
		MilestoneIDs:     milestoneIDs,
		TaskIDs:          taskIDs,
		CommittedAt:      committedAt.UTC(),
		AlreadyCommitted: alreadyCommitted,
	}
}
