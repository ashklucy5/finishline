package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"github.com/ashklucy5/finishline/backend/internal/shared/workingtime"
)

// reviewedScheduleSource contains only the persisted scheduling
// evidence needed by the execution transaction.
//
// Full schedule snapshot validation remains the responsibility
// of the schedule-version persistence boundary.
type reviewedScheduleSource struct {
	ProjectID        id.UUID              `json:"project_id"`
	GraphRevision    int64                `json:"graph_revision"`
	AlgorithmVersion string               `json:"algorithm_version"`
	PriorityVersion  string               `json:"priority_version"`
	Horizon          workingtime.Interval `json:"horizon"`
}

func validateReviewedWorkSlot(
	ctx context.Context,
	tx *sql.Tx,
	command execution.CommitCommand,
	raw string,
) error {
	if command.Plan == nil {
		return execution.ErrInvalid
	}

	plan := command.Plan

	var snapshot reviewedScheduleSource

	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return execution.ErrInvalid
	}

	if snapshot.ProjectID != plan.ProjectID ||
		snapshot.GraphRevision < 1 ||
		strings.TrimSpace(snapshot.AlgorithmVersion) == "" ||
		strings.TrimSpace(snapshot.PriorityVersion) == "" ||
		snapshot.Horizon.Start.IsZero() ||
		snapshot.Horizon.End.IsZero() ||
		!snapshot.Horizon.Start.Before(snapshot.Horizon.End) ||
		command.Start.Before(snapshot.Horizon.Start) ||
		command.End.After(snapshot.Horizon.End) {
		return execution.ErrInvalid
	}

	loc, err := execution.Zone(plan.Zone)
	if err != nil {
		return err
	}

	const dateFormat = "2006-01-02"

	if snapshot.Horizon.Start.In(loc).Format(dateFormat) != plan.Date ||
		snapshot.Horizon.End.Add(-time.Nanosecond).
			In(loc).Format(dateFormat) != plan.Date {
		return execution.ErrInvalid
	}

	var currentGraphRevision int64

	if err := tx.QueryRowContext(
		ctx,
		`SELECT graph_revision
		 FROM projects
		 WHERE id = ?
		   AND deleted_at_ms IS NULL`,
		plan.ProjectID.Bytes(),
	).Scan(&currentGraphRevision); err != nil {
		return fetchErr(err)
	}

	if currentGraphRevision != snapshot.GraphRevision {
		return execution.ErrStale
	}

	var latestVersion int64

	if err := tx.QueryRowContext(
		ctx,
		`SELECT MAX(version)
		 FROM schedule_plan_versions
		 WHERE project_id = ?
		   AND plan_date = ?
		   AND time_zone = ?`,
		plan.ProjectID.Bytes(),
		plan.Date,
		plan.Zone,
	).Scan(&latestVersion); err != nil {
		return err
	}

	if latestVersion != plan.Version {
		return execution.ErrStale
	}

	rows, err := tx.QueryContext(
		ctx,
		`SELECT weekday, start_time, end_time, timezone,
		        effective_from, effective_until
		 FROM availability_rules
		 WHERE deleted_at_ms IS NULL
		 ORDER BY id`,
	)
	if err != nil {
		return err
	}

	defer rows.Close()

	var rules []workingtime.Rule

	for rows.Next() {
		var rule workingtime.Rule
		var weekday int
		var until sql.NullString

		if err := rows.Scan(
			&weekday,
			&rule.StartTime,
			&rule.EndTime,
			&rule.TimeZone,
			&rule.EffectiveFrom,
			&until,
		); err != nil {
			return err
		}

		rule.Weekday = time.Weekday(weekday)

		if until.Valid {
			value := until.String
			rule.EffectiveUntil = &value
		}

		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	if err := rows.Close(); err != nil {
		return err
	}

	free, err := workingtime.FreeIntervals(
		workingtime.Interval{
			Start: command.Start,
			End:   command.End,
		},
		rules,
		nil,
	)
	if err != nil {
		return err
	}

	for _, window := range free {
		if !command.Start.Before(window.Start) &&
			!command.End.After(window.End) {
			return nil
		}
	}

	return execution.ErrConflict
}
