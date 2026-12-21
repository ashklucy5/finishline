package approval

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	projectdomain "github.com/ashklucy5/finishline/backend/internal/features/projects/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) (*Service, error) {
	if repository == nil {
		return nil, errors.New("proposal approval repository is required")
	}

	return &Service{repository: repository}, nil
}

func (s *Service) Approve(
	ctx context.Context,
	review *proposals.ProposalReview,
	command ApproveProposalCommand,
) (ApprovalOutcome, error) {
	if ctx == nil {
		return ApprovalOutcome{}, errors.New("approval context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return ApprovalOutcome{}, err
	}
	if s == nil || s.repository == nil {
		return ApprovalOutcome{}, ErrInvalidApproval
	}
	if review == nil ||
		review.Status() != proposals.ReviewStatusReadyForApproval {
		return ApprovalOutcome{}, ErrProposalNotReady
	}
	if command.ExpectedRevision < 1 {
		return ApprovalOutcome{}, proposals.ErrStaleProposalRevision
	}
	if command.OccurredAt.IsZero() {
		return ApprovalOutcome{}, ErrInvalidApprovalTimestamp
	}
	if strings.TrimSpace(command.Actor) == "" ||
		len([]rune(strings.TrimSpace(command.Actor))) > 128 {
		return ApprovalOutcome{}, ErrInvalidApprovalActor
	}

	proposal := review.Proposal()
	if proposal == nil {
		return ApprovalOutcome{}, ErrInvalidApproval
	}

	document := proposal.Document()

	if document.Revision != command.ExpectedRevision {
		return ApprovalOutcome{}, proposals.ErrStaleProposalRevision
	}

	proposalID, err := id.Parse(document.ID)
	if err != nil || proposalID.IsZero() {
		return ApprovalOutcome{}, ErrInvalidApproval
	}

	for _, gap := range document.FactGaps {
		if gap.RequiredForInstantiation {
			return ApprovalOutcome{}, ErrProposalNeedsClarification
		}
	}

	approvedReview, err := review.MarkApproved(
		proposals.MarkApprovedCommand{
			ExpectedRevision: command.ExpectedRevision,
			OccurredAt:       command.OccurredAt,
			Actor:            command.Actor,
		},
	)
	if err != nil {
		return ApprovalOutcome{}, fmt.Errorf("prepare approved review: %w", err)
	}

	approvedView := approvedReview.Inspect()
	approvedEvent := approvedView.Events[len(approvedView.Events)-1]

	request, err := buildCommitRequest(
		proposalID,
		document,
		approvedView.Events,
		approvedEvent.Actor,
		approvedEvent.OccurredAt,
		nil,
	)
	if err != nil {
		return ApprovalOutcome{}, err
	}

	result, err := s.repository.Commit(ctx, request)
	if err != nil {
		return ApprovalOutcome{}, fmt.Errorf("commit approved proposal: %w", err)
	}

	return ApprovalOutcome{
		Result: result,
		Review: approvedReview,
	}, nil
}

func buildCommitRequest(
	proposalID id.UUID,
	document proposals.ProposalDocument,
	reviewEvents []proposals.ReviewEvent,
	actor string,
	committedAt time.Time,
	captureReview *CaptureApprovalEvidence,
) (CommitRequest, error) {
	projectID, err := id.NewUUIDv7At(committedAt)
	if err != nil {
		return CommitRequest{}, fmt.Errorf("generate Project ID: %w", err)
	}

	timezone := "UTC"

	var targetDate *time.Time

	if captureReview != nil {
		timezone = captureReview.TimeZone

		if captureReview.Input.TargetDate != "" {
			date, err := time.Parse(
				"2006-01-02",
				captureReview.Input.TargetDate,
			)
			if err != nil {
				return CommitRequest{}, err
			}

			targetDate = &date
		}
	}

	project, err := projectdomain.NewProject(
		projectID,
		projectdomain.CreateParams{
			Title:       document.Objective.Title,
			Description: document.Objective.Description,
			Priority:    projectdomain.DefaultPriority,
			Timezone:    timezone,
			TargetDate:  targetDate,
		},
		committedAt,
	)
	if err != nil {
		return CommitRequest{}, fmt.Errorf("construct approved Project: %w", err)
	}

	milestoneIDs := make(map[string]id.UUID, len(document.Milestones))
	milestones := make([]MilestoneCommit, 0, len(document.Milestones))

	for _, item := range document.Milestones {
		milestoneID, err := id.NewUUIDv7At(committedAt)
		if err != nil {
			return CommitRequest{}, fmt.Errorf("generate Milestone ID: %w", err)
		}

		milestone, err := projectdomain.NewMilestone(
			milestoneID,
			projectdomain.MilestoneCreateParams{
				ProjectID:   projectID,
				Title:       item.Title,
				Description: item.Description,
				Sequence:    item.Sequence,
			},
			committedAt,
		)
		if err != nil {
			return CommitRequest{}, fmt.Errorf(
				"construct Milestone %s: %w",
				item.LocalID,
				err,
			)
		}

		milestoneIDs[item.LocalID] = milestoneID

		milestones = append(milestones, MilestoneCommit{
			LocalID:   item.LocalID,
			Milestone: milestone,
		})
	}

	tasks := make([]TaskCommit, 0, len(document.Tasks))

	for _, item := range document.Tasks {
		taskID, err := id.NewUUIDv7At(committedAt)
		if err != nil {
			return CommitRequest{}, fmt.Errorf("generate Task ID: %w", err)
		}

		projectIDCopy := projectID
		var milestoneID *id.UUID

		if item.MilestoneLocalID != "" {
			value, exists := milestoneIDs[item.MilestoneLocalID]
			if !exists {
				return CommitRequest{}, fmt.Errorf(
					"%w: Task %s references unknown Milestone %s",
					ErrInvalidApprovalPlan,
					item.LocalID,
					item.MilestoneLocalID,
				)
			}

			milestoneCopy := value
			milestoneID = &milestoneCopy
		}

		var estimate *taskdomain.DurationEstimate
		var lifeAreaID *id.UUID

		if captureReview != nil {
			estimate, err = intake.EstimateForTask(
				captureReview.Input,
				item.LocalID,
			)
			if err != nil {
				return CommitRequest{}, err
			}

			if estimate == nil {
				return CommitRequest{}, ErrProposalNeedsClarification
			}

			lifeAreaID, err = intake.LifeAreaForTask(
				captureReview.Input,
				item.LocalID,
			)
			if err != nil {
				return CommitRequest{}, err
			}
		}

		task, err := taskdomain.NewTask(
			taskID,
			taskdomain.TaskCreateParams{
				ProjectID:   &projectIDCopy,
				MilestoneID: milestoneID,
				LifeAreaID:  lifeAreaID,
				Title:       item.Title,
				Description: item.Description,
				Type:        taskdomain.TaskTypeTask,
				Priority:    taskdomain.TaskPriority3,
				Estimate:    estimate,
			},
			committedAt,
		)
		if err != nil {
			return CommitRequest{}, fmt.Errorf(
				"construct Task %s: %w",
				item.LocalID,
				err,
			)
		}

		tasks = append(tasks, TaskCommit{
			LocalID:       item.LocalID,
			Task:          task,
			Position:      item.Position,
			ActivityLevel: item.ActivityLevel,
			FactKeys:      append([]string(nil), item.FactKeys...),
		})
	}

	return CommitRequest{
		ProposalID:       proposalID,
		ProposalRevision: document.Revision,
		Actor:            actor,
		CommittedAt:      committedAt.UTC(),
		Proposal:         document,
		ReviewEvents:     append([]proposals.ReviewEvent(nil), reviewEvents...),
		Project:          project,
		Milestones:       milestones,
		Tasks:            tasks,
		CaptureReview:    captureReview,
	}, nil
}
