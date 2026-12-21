package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CaptureReviewReport struct {
	Plan          intake.ReviewPlan        `json:"plan"`
	CapacityState string                   `json:"capacity_state"`
	Schedule      *intake.ReviewedSchedule `json:"schedule,omitempty"`

	EstimateSuggestions []intake.EstimateSuggestion `json:"estimate_suggestions"`
	EstimateEvidenceAt  time.Time                   `json:"estimate_evidence_at"`
}

func (a *Application) ReviewCapture(
	ctx context.Context,
	key id.UUID,
	zone string,
	input intake.ReviewInput,
) (CaptureReviewReport, error) {
	var out CaptureReviewReport

	if ctx == nil ||
		a == nil ||
		a.Capture() == nil ||
		key.IsZero() {
		return out, intake.ErrInvalidInput
	}

	if err := ctx.Err(); err != nil {
		return out, err
	}

	item, err := a.Capture().GetCaptureItem(ctx, key)
	if err != nil {
		return out, err
	}

	if item == nil || item.ID() != key {
		return out, intake.ErrInvalidInput
	}

	out.Plan, err = intake.PrepareCaptureReview(
		item,
		zone,
		input,
		time.Now().UTC(),
	)
	if err != nil {
		return CaptureReviewReport{}, err
	}

	if err := a.validateReviewLifeAreas(
		ctx,
		out.Plan.Review,
	); err != nil {
		return CaptureReviewReport{}, err
	}

	var history []estimation.CompletedEffort

	if len(out.Plan.MissingEstimates) != 0 &&
		len(out.Plan.Review.TaskLifeAreas) != 0 {
		history, err = a.executionHistory(ctx, nil)
		if err != nil {
			return CaptureReviewReport{}, err
		}
	}

	out.EstimateSuggestions, err = intake.ReviewEstimateSuggestions(
		out.Plan,
		history,
	)
	if err != nil {
		return CaptureReviewReport{}, err
	}

	out.EstimateEvidenceAt = time.Now().UTC()

	service, err := a.graphReadModelService()

	if errors.Is(err, ErrGraphIntelligenceUnavailable) {
		out.CapacityState = "read_model_unavailable"
		return out, nil
	}

	if err != nil {
		return CaptureReviewReport{}, err
	}

	source, err := service.LoadDashboardSource(
		ctx,
		readmodel.DashboardQuery{
			Limit:        1,
			HorizonDays:  30,
			LookbackDays: 1,
		},
	)

	if errors.Is(err, readmodel.ErrDashboardUnavailable) {
		out.CapacityState = "read_model_unavailable"
		return out, nil
	}

	if err != nil {
		return CaptureReviewReport{}, err
	}

	horizon := scheduling.Interval{
		Start: source.AsOf,
		End:   source.CapacityThrough,
	}

	configured := false

	for _, rule := range source.Rules {
		if !rule.IsArchived() {
			configured = true
			break
		}
	}

	var free []scheduling.Interval

	if configured {
		free, err = scheduling.FreeIntervals(
			horizon,
			source.Rules,
			source.Blocks,
		)
		if err != nil {
			return CaptureReviewReport{}, err
		}
	}

	schedule, err := intake.PreviewReviewedSchedule(
		ctx,
		out.Plan,
		horizon,
		configured,
		free,
		source.Reserved,
	)
	if err != nil {
		return CaptureReviewReport{}, err
	}

	out.CapacityState = "checked"
	out.Schedule = &schedule

	return out, nil
}

func (a *Application) validateReviewLifeAreas(
	ctx context.Context,
	input intake.ReviewInput,
) error {
	if len(input.TaskLifeAreas) == 0 {
		return nil
	}

	service := a.LifeAreas()

	if service == nil {
		return errors.New(
			"life area service is unavailable",
		)
	}

	checked := make(map[id.UUID]bool)

	for key := range input.TaskLifeAreas {
		area, err := intake.LifeAreaForTask(input, key)
		if err != nil {
			return err
		}

		if area == nil || checked[*area] {
			continue
		}

		record, err := service.GetLifeArea(ctx, *area)
		if err != nil {
			return err
		}

		if record == nil || record.IsArchived() {
			return fmt.Errorf(
				"selected life area is unavailable for task %s",
				key,
			)
		}

		checked[*area] = true
	}

	return nil
}

func (a *Application) ApproveCaptureReview(
	ctx context.Context,
	command approval.CaptureApprovalCommand,
) (approval.CommitResult, error) {
	service := a.ProposalApproval()

	if service == nil {
		return approval.CommitResult{},
			approval.ErrCaptureApprovalUnavailable
	}

	return service.ApproveCaptureReview(ctx, command)
}
