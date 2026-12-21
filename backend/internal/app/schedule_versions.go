package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
)

var ErrScheduleVersionsUnavailable = errors.New(
	"schedule version service is unavailable",
)

type scheduleVersionService struct {
	repository scheduling.ScheduleVersionRepository
	proposals  rescheduling.ProposalRepository
	clock      clock.Clock
}

// SetScheduleVersions installs the dependencies once during bootstrap,
// before publishing the Application to callers.
func (a *Application) SetScheduleVersions(
	repository scheduling.ScheduleVersionRepository,
	c clock.Clock,
) error {
	if a == nil {
		return errors.New("application is required")
	}

	if repository == nil || c == nil {
		return errors.New(
			"schedule version repository and clock are required",
		)
	}

	if a.scheduleVersions != nil {
		return errors.New(
			"schedule version service is already configured",
		)
	}

	a.scheduleVersions = &scheduleVersionService{
		repository: repository,
		clock:      c,
	}

	return nil
}

func (a *Application) scheduleVersionDependencies(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
) (*scheduleVersionService, error) {
	if a == nil || a.scheduleVersions == nil {
		return nil, ErrScheduleVersionsUnavailable
	}

	if ctx == nil {
		return nil, errors.New(
			"schedule version context is required",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := key.Validate(); err != nil {
		return nil, err
	}

	return a.scheduleVersions, nil
}

// CreateProjectScheduleVersion calculates once and appends a historical preview.
// It does not approve a plan or guarantee freshness at commit time.
func (a *Application) CreateProjectScheduleVersion(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	options SlotPreviewOptions,
) (scheduling.SchedulePlanVersion, error) {
	service, err := a.scheduleVersionDependencies(
		ctx,
		key,
	)
	if err != nil {
		return scheduling.SchedulePlanVersion{}, err
	}

	snapshot, err := a.PreviewProjectScheduleSnapshot(
		ctx,
		key,
		options,
	)
	if err != nil {
		return scheduling.SchedulePlanVersion{}, fmt.Errorf(
			"calculate schedule version: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return scheduling.SchedulePlanVersion{}, err
	}

	return service.repository.Append(
		ctx,
		key,
		service.clock.Now(),
		snapshot,
	)
}

// GetProjectScheduleVersion retrieves one exact historical version.
func (a *Application) GetProjectScheduleVersion(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	version int64,
) (scheduling.SchedulePlanVersion, error) {
	service, err := a.scheduleVersionDependencies(
		ctx,
		key,
	)
	if err != nil {
		return scheduling.SchedulePlanVersion{}, err
	}

	if version < 1 {
		return scheduling.SchedulePlanVersion{},
			scheduling.ErrInvalidScheduleVersion
	}

	return service.repository.FindByVersion(
		ctx,
		key,
		version,
	)
}

// LatestProjectScheduleVersion retrieves the newest saved version.
func (a *Application) LatestProjectScheduleVersion(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
) (scheduling.SchedulePlanVersion, error) {
	service, err := a.scheduleVersionDependencies(
		ctx,
		key,
	)
	if err != nil {
		return scheduling.SchedulePlanVersion{}, err
	}

	return service.repository.Latest(
		ctx,
		key,
	)
}

// ListProjectScheduleVersions returns newest-first historical versions
// using the existing cursor-based pagination contract.
func (a *Application) ListProjectScheduleVersions(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	beforeVersion int64,
	limit int,
) ([]scheduling.SchedulePlanVersion, error) {
	service, err := a.scheduleVersionDependencies(
		ctx,
		key,
	)
	if err != nil {
		return nil, err
	}

	if beforeVersion < 0 ||
		limit < 1 ||
		limit > scheduling.MaxScheduleVersionPageSize {
		return nil, scheduling.ErrInvalidScheduleVersionPage
	}

	return service.repository.List(
		ctx,
		key,
		beforeVersion,
		limit,
	)
}

// CompareProjectScheduleVersions uses saved records only.
// It is safe to compare historical versions even when current
// planning inputs have changed.
func (a *Application) CompareProjectScheduleVersions(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	baselineVersion int64,
	targetVersion int64,
) (scheduling.ScheduleComparison, error) {
	if baselineVersion < 1 || targetVersion < 1 {
		return scheduling.ScheduleComparison{},
			scheduling.ErrInvalidScheduleVersion
	}

	baseline, err := a.GetProjectScheduleVersion(
		ctx,
		key,
		baselineVersion,
	)
	if err != nil {
		return scheduling.ScheduleComparison{}, fmt.Errorf(
			"load baseline schedule version: %w",
			err,
		)
	}

	target := baseline

	if targetVersion != baselineVersion {
		target, err = a.GetProjectScheduleVersion(
			ctx,
			key,
			targetVersion,
		)
		if err != nil {
			return scheduling.ScheduleComparison{}, fmt.Errorf(
				"load target schedule version: %w",
				err,
			)
		}
	}

	return scheduling.CompareScheduleVersions(
		baseline,
		target,
	)
}
