package scheduling

import (
	"context"
	"errors"
	"time"
)

const MaxScheduleVersionPageSize = 200

var (
	ErrScheduleVersionNotFound = errors.New(
		"schedule plan version not found",
	)

	ErrScheduleVersionExhausted = errors.New(
		"schedule plan version sequence exhausted",
	)

	ErrInvalidScheduleVersionPage = errors.New(
		"invalid schedule plan version page",
	)
)

// ScheduleVersionRepository stores historical previews,
// not approved plans.
//
// Append allocates a version atomically.
//
// A successful call always creates a new version;
// retries are not implicitly idempotent.
type ScheduleVersionRepository interface {
	Append(
		context.Context,
		SchedulePlanKey,
		time.Time,
		ScheduleSnapshot,
	) (SchedulePlanVersion, error)

	FindByVersion(
		context.Context,
		SchedulePlanKey,
		int64,
	) (SchedulePlanVersion, error)

	Latest(
		context.Context,
		SchedulePlanKey,
	) (SchedulePlanVersion, error)

	// List returns newest first.
	//
	// beforeVersion=0 starts at the latest version.
	// Otherwise, only versions strictly below
	// beforeVersion are returned.
	List(
		context.Context,
		SchedulePlanKey,
		int64,
		int,
	) ([]SchedulePlanVersion, error)
}
