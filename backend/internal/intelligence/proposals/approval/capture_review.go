package approval

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrCaptureApprovalConfirmation = errors.New(
		"explicit capture approval confirmation is required",
	)

	ErrReviewDigestConflict = errors.New(
		"review identity or content no longer matches",
	)

	ErrCaptureApprovalUnavailable = errors.New(
		"reviewed capture approval is unavailable",
	)
)

type CaptureApprovalCommand struct {
	CaptureID        id.UUID
	ProposalID       id.UUID
	ExpectedRevision int64
	ReviewDigest     string

	TimeZone string
	Input    intake.ReviewInput

	Actor      string
	OccurredAt time.Time
	Confirmed  bool
}

type CaptureApprovalEvidence struct {
	ReviewVersion  int    `json:"review_version"`
	Digest         string `json:"digest"`
	CaptureID      string `json:"capture_id"`
	SourceRevision int64  `json:"source_revision_ms"`
	SourceSHA256   string `json:"source_sha256"`

	TimeZone string             `json:"timezone"`
	Input    intake.ReviewInput `json:"input"`

	DependencyPatternVersion int                          `json:"dependency_pattern_version"`
	Dependencies             []intake.SuggestedDependency `json:"dependencies"`

	KnownWorkMinutes    int                     `json:"known_work_minutes"`
	CriticalPathMinutes *int64                  `json:"critical_path_minutes,omitempty"`
	Scenarios           []intake.EffortScenario `json:"scenarios,omitempty"`
}

type ReviewedCaptureRepository interface {
	CommitReviewedCapture(
		context.Context,
		CaptureApprovalCommand,
	) (CommitResult, error)
}

func NormalizeCaptureApprovalCommand(
	command CaptureApprovalCommand,
) (CaptureApprovalCommand, error) {
	if !command.Confirmed {
		return CaptureApprovalCommand{},
			ErrCaptureApprovalConfirmation
	}

	if command.CaptureID.IsZero() ||
		command.ProposalID.IsZero() ||
		command.ExpectedRevision < 1 {
		return CaptureApprovalCommand{}, ErrInvalidApproval
	}

	if command.OccurredAt.IsZero() {
		return CaptureApprovalCommand{},
			ErrInvalidApprovalTimestamp
	}

	command.Actor = strings.TrimSpace(command.Actor)

	if command.Actor == "" ||
		len([]rune(command.Actor)) > 128 {
		return CaptureApprovalCommand{},
			ErrInvalidApprovalActor
	}

	if len(command.ReviewDigest) != 64 ||
		command.ReviewDigest != strings.ToLower(command.ReviewDigest) {
		return CaptureApprovalCommand{}, ErrReviewDigestConflict
	}

	if _, err := hex.DecodeString(command.ReviewDigest); err != nil {
		return CaptureApprovalCommand{}, ErrReviewDigestConflict
	}

	if command.TimeZone == "" ||
		command.TimeZone == "Local" {
		return CaptureApprovalCommand{}, intake.ErrInvalidInput
	}

	if _, err := time.LoadLocation(command.TimeZone); err != nil {
		return CaptureApprovalCommand{}, err
	}

	input, err := intake.NormalizeReviewInput(command.Input)
	if err != nil {
		return CaptureApprovalCommand{}, err
	}

	command.Input = input
	command.OccurredAt = command.OccurredAt.UTC()

	return command, nil
}

func (s *Service) ApproveCaptureReview(
	ctx context.Context,
	command CaptureApprovalCommand,
) (CommitResult, error) {
	if ctx == nil || s == nil || s.repository == nil {
		return CommitResult{}, ErrInvalidApproval
	}

	if err := ctx.Err(); err != nil {
		return CommitResult{}, err
	}

	command, err := NormalizeCaptureApprovalCommand(command)
	if err != nil {
		return CommitResult{}, err
	}

	repository, ok := s.repository.(ReviewedCaptureRepository)
	if !ok {
		return CommitResult{}, ErrCaptureApprovalUnavailable
	}

	return repository.CommitReviewedCapture(ctx, command)
}

func PrepareReviewedCaptureCommit(
	item *capture.CaptureItem,
	command CaptureApprovalCommand,
) (CommitRequest, error) {
	command, err := NormalizeCaptureApprovalCommand(command)
	if err != nil {
		return CommitRequest{}, err
	}

	if item == nil ||
		item.ID() != command.CaptureID ||
		item.Status() != capture.StatusInbox ||
		command.OccurredAt.Before(item.UpdatedAt()) {
		return CommitRequest{}, ErrSourceRevisionConflict
	}

	plan, err := intake.PrepareCaptureReview(
		item,
		command.TimeZone,
		command.Input,
		command.OccurredAt,
	)
	if err != nil {
		return CommitRequest{}, err
	}

	if plan.Digest != command.ReviewDigest ||
		plan.Proposal.ID != command.ProposalID.String() ||
		plan.Proposal.Revision != command.ExpectedRevision {
		return CommitRequest{}, ErrReviewDigestConflict
	}

	if len(plan.Proposal.Tasks) == 0 ||
		len(plan.MissingEstimates) != 0 ||
		plan.CriticalPathMinutes == nil ||
		plan.Graph.CriticalPathState != "estimated" {
		return CommitRequest{}, ErrProposalNeedsClarification
	}

	for _, gap := range plan.Proposal.FactGaps {
		if gap.RequiredForInstantiation {
			return CommitRequest{},
				ErrProposalNeedsClarification
		}
	}

	review, err := proposals.NewProposalReviewFromDocument(
		plan.Proposal,
		proposals.StartReviewParams{
			StartedAt: command.OccurredAt,
			Actor:     command.Actor,
		},
	)
	if err != nil {
		return CommitRequest{}, err
	}

	ready, err := review.MarkReadyForApproval(
		proposals.ReadyForApprovalCommand{
			ExpectedRevision: command.ExpectedRevision,
			OccurredAt:       command.OccurredAt,
			Actor:            command.Actor,
		},
	)
	if err != nil {
		return CommitRequest{}, err
	}

	approved, err := ready.MarkApproved(
		proposals.MarkApprovedCommand{
			ExpectedRevision: command.ExpectedRevision,
			OccurredAt:       command.OccurredAt,
			Actor:            command.Actor,
		},
	)
	if err != nil {
		return CommitRequest{}, err
	}

	evidence := &CaptureApprovalEvidence{
		ReviewVersion:  plan.Version,
		Digest:         plan.Digest,
		CaptureID:      plan.Source.ID,
		SourceRevision: plan.Source.RevisionMarker,
		SourceSHA256:   plan.Source.Digest,

		TimeZone: plan.TimeZone,
		Input:    plan.Review,

		DependencyPatternVersion: plan.Graph.PatternVersion,

		Dependencies: append(
			[]intake.SuggestedDependency{},
			plan.Graph.Dependencies...,
		),

		KnownWorkMinutes:    plan.KnownWorkMinutes,
		CriticalPathMinutes: plan.CriticalPathMinutes,

		Scenarios: append(
			[]intake.EffortScenario(nil),
			plan.Scenarios...,
		),
	}

	view := approved.Inspect()

	request, err := buildCommitRequest(
		command.ProposalID,
		view.Proposal,
		view.Events,
		command.Actor,
		command.OccurredAt,
		evidence,
	)
	if err != nil {
		return CommitRequest{}, err
	}

	taskIDs := make(map[string]id.UUID, len(request.Tasks))

	for _, item := range request.Tasks {
		taskIDs[item.LocalID] = item.Task.ID()
	}

	request.Dependencies = make(
		[]task.TaskDependency,
		0,
		len(evidence.Dependencies),
	)

	for _, edge := range evidence.Dependencies {
		from, fromOK := taskIDs[edge.Predecessor]
		to, toOK := taskIDs[edge.Successor]

		if !fromOK || !toOK {
			return CommitRequest{}, fmt.Errorf(
				"%w: dependency references unknown task",
				ErrInvalidApprovalPlan,
			)
		}

		dependency, err := task.NewTaskDependency(
			from,
			to,
			edge.Type,
			edge.LagMinutes,
		)
		if err != nil {
			return CommitRequest{}, err
		}

		request.Dependencies = append(
			request.Dependencies,
			*dependency,
		)
	}

	return request, nil
}
