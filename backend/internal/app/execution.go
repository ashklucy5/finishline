package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	_ "time/tzdata"

	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/execution/ports"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type executionService struct {
	repo ports.Repository
	zone string
}

// SetExecution installs the local execution store before app publication.
func (a *Application) SetExecution(repo ports.Repository) error {
	if a == nil || repo == nil || a.execution != nil {
		return d.ErrInvalid
	}

	zone := os.Getenv("FINISHLINE_EXECUTION_TIME_ZONE")
	if zone == "" {
		zone = time.Local.String()
		if zone == "Local" || zone == "" {
			zone = "UTC"
		}
	}

	if _, err := d.Zone(zone); err != nil {
		return err
	}

	a.execution = &executionService{
		repo: repo,
		zone: zone,
	}
	return nil
}

func (a *Application) Execution() (ports.Repository, error) {
	if a == nil || a.execution == nil {
		return nil, errors.New("execution service is unavailable")
	}

	return a.execution.repo, nil
}

// RunExecutionOnce is also the bounded native background worker entry point.
// Nothing here contacts an AI provider or schedules an OS notification.
func (a *Application) RunExecutionOnce(ctx context.Context) (d.TickResult, error) {
	var out d.TickResult

	repo, err := a.Execution()
	if err != nil {
		return out, err
	}

	out.ExpiredFocus, err = repo.RecoverExpiredFocus(ctx)
	if err != nil {
		return out, err
	}

	out.ResolvedCommitments, err = repo.ResolveExpiredCommitments(ctx)
	if err != nil {
		return out, err
	}

	out.ReminderChanges, err = repo.ReconcileReminders(
		ctx,
		a.execution.zone,
	)

	return out, err
}

func (a *Application) runExecution(ctx context.Context) {
	if a.execution == nil {
		return
	}

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		if _, err := a.RunExecutionOnce(ctx); err != nil && ctx.Err() == nil {
			a.logger.WarnContext(
				ctx,
				"Execution reconciliation failed",
				"error",
				err,
			)
		}

		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
		}
	}
}

func (a *Application) executionHistory(
	ctx context.Context,
	history []estimation.CompletedEffort,
) ([]estimation.CompletedEffort, error) {
	if history != nil || a == nil || a.execution == nil {
		return history, nil
	}

	rows, err := a.execution.repo.CompletedEffort(ctx)
	if err != nil {
		return nil, err
	}

	history = make(
		[]estimation.CompletedEffort,
		0,
		len(rows),
	)

	for _, row := range rows {
		history = append(
			history,
			estimation.CompletedEffort{
				TaskID:        row.TaskID,
				TaskType:      task.TaskType(row.TaskType),
				LifeAreaID:    row.LifeAreaID,
				ActiveMinutes: row.ActiveMinutes,
				CompletedAt:   row.CompletedAt,
			},
		)
	}

	return history, nil
}

// Reserve actual explicit commitments from tentative capacity. A half-open
// interval touching a wall does not consume space outside its own window.
func (a *Application) executionCapacity(
	ctx context.Context,
	horizon scheduling.Interval,
	free []scheduling.Interval,
) ([]scheduling.Interval, map[id.UUID]bool, error) {
	skip := map[id.UUID]bool{}

	if a == nil || a.execution == nil {
		return free, skip, nil
	}

	rows, err := a.execution.repo.ActiveCommitments(
		ctx,
		horizon.Start,
		horizon.End,
	)
	if err != nil {
		return nil, nil, err
	}

	for _, c := range rows {
		skip[c.TaskID] = true

		next := make([]scheduling.Interval, 0, len(free)+1)

		for _, w := range free {
			if !w.Start.Before(c.End) || !c.Start.Before(w.End) {
				next = append(next, w)
				continue
			}

			if w.Start.Before(c.Start) {
				next = append(next, scheduling.Interval{
					Start: w.Start,
					End:   c.Start,
				})
			}

			if c.End.Before(w.End) {
				next = append(next, scheduling.Interval{
					Start: c.End,
					End:   w.End,
				})
			}
		}

		free = next
	}

	return free, skip, nil
}

// CreateCommitmentReschedulingProposal builds a proposal against the exact
// saved schedule linked by a missed commitment. It cannot approve the proposal,
// change the commitment, or mutate the Task.
func (a *Application) CreateCommitmentReschedulingProposal(
	ctx context.Context,
	key id.UUID,
	revision int64,
	remaining *int,
	options SlotPreviewOptions,
) (rescheduling.Proposal, error) {
	var zero rescheduling.Proposal

	if ctx == nil || key.IsZero() || revision < 1 {
		return zero, d.ErrInvalid
	}

	if err := ctx.Err(); err != nil {
		return zero, err
	}

	repo, err := a.Execution()
	if err != nil {
		return zero, err
	}

	c, err := repo.GetCommitment(ctx, key)
	if err != nil {
		return zero, err
	}

	if c.Revision != revision {
		return zero, d.ErrStale
	}

	if c.Status != "missed" || c.Plan == nil || c.ResolvedAt == nil {
		return zero, d.ErrState
	}

	plan := scheduling.SchedulePlanKey{
		ProjectID: c.Plan.ProjectID,
		PlanDate:  c.Plan.Date,
		TimeZone:  c.Plan.Zone,
	}

	service, err := a.scheduleVersionDependencies(ctx, plan)
	if err != nil {
		return zero, err
	}

	if service.proposals == nil {
		return zero, ErrReschedulingUnavailable
	}

	createdAt := service.clock.Now().UTC()

	if createdAt.IsZero() ||
		!options.Horizon.Start.After(createdAt) ||
		!options.Horizon.End.After(options.Horizon.Start) {
		return zero, rescheduling.ErrExpiredPlan
	}

	// Capture the same source stamp that will be checked transactionally
	// when the proposal is saved and approved. Do not check the baseline
	// version and then let another use case capture a different version.
	source, err := service.proposals.CaptureSource(ctx, plan)
	if err != nil {
		return zero, fmt.Errorf(
			"capture commitment rescheduling source: %w",
			err,
		)
	}

	if source.LatestVersion != c.Plan.Version {
		return zero, d.ErrStale
	}

	observedAt := *c.ResolvedAt

	if remaining == nil {
		remaining = c.RemainingMinutes
	}

	if remaining == nil {
		var reviewedAt time.Time

		remaining, reviewedAt, err = repo.LatestCommitmentRemaining(
			ctx,
			c.ID,
			c.TaskID,
		)

		if err != nil {
			return zero, err
		}

		if remaining != nil && reviewedAt.After(observedAt) {
			observedAt = reviewedAt
		}
	}

	if remaining == nil {
		return zero, d.ErrEvidence
	}

	if !d.Minutes(remaining, 0) {
		return zero, d.ErrInvalid
	}

	if *remaining == 0 {
		return zero, fmt.Errorf(
			"%w: confirmed remaining effort is zero",
			d.ErrState,
		)
	}

	options.TimeZone = plan.TimeZone

	baseline, err := service.repository.FindByVersion(
		ctx,
		plan,
		source.LatestVersion,
	)
	if err != nil {
		return zero, fmt.Errorf(
			"load commitment schedule version: %w",
			err,
		)
	}

	observation := rescheduling.MissedWork{
		TaskID:        c.TaskID,
		ObservedAt:    observedAt,
		RemainingWork: time.Duration(*remaining) * time.Minute,
	}

	input, err := a.buildProjectReplanInput(
		ctx,
		plan,
		observation,
		options,
		source,
	)
	if err != nil {
		return zero, err
	}

	proposal, err := rescheduling.BuildProposal(
		ctx,
		baseline,
		source,
		input,
		createdAt,
	)
	if err != nil {
		return zero, fmt.Errorf(
			"build commitment rescheduling proposal: %w",
			err,
		)
	}

	if err := service.proposals.SaveProposal(ctx, proposal); err != nil {
		return zero, fmt.Errorf(
			"preserve commitment rescheduling proposal: %w",
			err,
		)
	}

	return proposal, nil
}
