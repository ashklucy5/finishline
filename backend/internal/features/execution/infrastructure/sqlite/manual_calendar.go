package sqlite

import (
	"context"
	"database/sql"
	"time"

	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// validManualCalendarWindow validates a user-selected calendar interval.
// Generated and reviewed schedules continue using d.ValidWindow.
func validManualCalendarWindow(
	start time.Time,
	end time.Time,
	now time.Time,
	zone string,
) bool {
	if _, err := d.Zone(zone); err != nil {
		return false
	}

	if !d.ValidTime(start) || !d.ValidTime(end) {
		return false
	}

	if start.UnixMilli() >= end.UnixMilli() {
		return false
	}

	if start.Before(now.Truncate(time.Minute)) {
		return false
	}

	return end.After(now)
}

// manualCalendarConflict prevents overlapping commitments for the same
// task and respects explicitly protected calendar periods.
func manualCalendarConflict(
	ctx context.Context,
	tx *sql.Tx,
	cmd d.CommitCommand,
) (bool, error) {
	const query = `
		SELECT 1
		FROM commitments
		WHERE task_id = ?
		  AND status = 'committed'
		  AND start_at_ms < ?
		  AND end_at_ms > ?

		UNION ALL

		SELECT 1
		FROM calendar_blocks
		WHERE deleted_at_ms IS NULL
		  AND block_type IN ('protected_time', 'unavailable')
		  AND start_at_ms < ?
		  AND end_at_ms > ?

		LIMIT 1
	`

	start := cmd.Start.UnixMilli()
	end := cmd.End.UnixMilli()

	return exists(
		ctx,
		tx,
		query,
		cmd.TaskID.Bytes(),
		end,
		start,
		end,
		start,
	)
}

func insertManualCalendarCommitment(
	ctx context.Context,
	tx *sql.Tx,
	now time.Time,
	cmd d.CommitCommand,
	previous *id.UUID,
) (d.Commitment, error) {
	var out d.Commitment

	// Reviewed schedules must always use the original strict path.
	if cmd.Plan != nil {
		return insertCommit(ctx, tx, now, cmd, previous)
	}

	if cmd.TaskID.IsZero() ||
		!validManualCalendarWindow(
			cmd.Start,
			cmd.End,
			now,
			cmd.Zone,
		) {
		return out, d.ErrInvalid
	}

	current, err := task(ctx, tx, cmd.TaskID)
	if err != nil {
		return out, err
	}

	if err := requireTask(current, cmd.TaskRevision); err != nil {
		return out, err
	}

	conflict, err := manualCalendarConflict(ctx, tx, cmd)
	if err != nil {
		return out, err
	}

	if conflict {
		return out, d.ErrConflict
	}

	key, err := id.NewUUIDv7At(now)
	if err != nil {
		return out, err
	}

	const query = `
		INSERT INTO commitments (
			id,
			task_id,
			supersedes_id,
			plan_project_id,
			plan_date,
			plan_time_zone,
			plan_version,
			time_zone,
			start_at_ms,
			end_at_ms,
			status,
			created_at_ms,
			updated_at_ms,
			revision
		)
		VALUES (
			?, ?, ?,
			NULL, NULL, NULL, NULL,
			?, ?, ?,
			'committed',
			?, ?,
			1
		)
	`

	_, err = tx.ExecContext(
		ctx,
		query,
		key.Bytes(),
		cmd.TaskID.Bytes(),
		argID(previous),
		cmd.Zone,
		cmd.Start.UnixMilli(),
		cmd.End.UnixMilli(),
		now.UnixMilli(),
		now.UnixMilli(),
	)
	if err != nil {
		return out, err
	}

	out, err = loadCommit(ctx, tx, key)
	if err != nil {
		return out, err
	}

	err = event(
		ctx,
		tx,
		"commitment",
		key,
		"commitment_created",
		1,
		now,
		out,
	)

	return out, err
}

// CreateCalendarCommitment creates an explicitly confirmed manual booking.
func (r *Repository) CreateCalendarCommitment(
	ctx context.Context,
	cmd d.CommitCommand,
) (d.Commitment, error) {
	if cmd.Plan != nil {
		return r.CreateCommitment(ctx, cmd)
	}

	var out d.Commitment

	err := r.tx(
		ctx,
		func(tx *sql.Tx, now time.Time) error {
			var err error

			out, err = insertManualCalendarCommitment(
				ctx,
				tx,
				now,
				cmd,
				nil,
			)

			return err
		},
	)

	if err != nil {
		return d.Commitment{}, err
	}

	return out, nil
}

// PostponeCalendarCommitment moves a manual booking atomically.
// A failed replacement leaves the original commitment unchanged.
func (r *Repository) PostponeCalendarCommitment(
	ctx context.Context,
	cmd d.PostponeCommand,
) (d.Commitment, error) {
	var out d.Commitment

	err := r.tx(
		ctx,
		func(tx *sql.Tx, now time.Time) error {
			current, err := loadCommit(ctx, tx, cmd.ID)
			if err != nil {
				return err
			}

			if current.Revision != cmd.Revision {
				return d.ErrStale
			}

			if !cmd.Start.After(current.Start) {
				return d.ErrInvalid
			}

			if err := resolve(
				ctx,
				tx,
				now,
				current,
				"postponed",
				cmd.Reason,
				cmd.RemainingMinutes,
			); err != nil {
				return err
			}

			next := d.CommitCommand{
				TaskID:       current.TaskID,
				TaskRevision: cmd.TaskRevision,
				Zone:         cmd.Zone,
				Start:        cmd.Start,
				End:          cmd.End,
			}

			if current.Plan != nil {
				out, err = insertCommit(
					ctx,
					tx,
					now,
					next,
					&current.ID,
				)
			} else {
				out, err = insertManualCalendarCommitment(
					ctx,
					tx,
					now,
					next,
					&current.ID,
				)
			}

			return err
		},
	)

	if err != nil {
		return d.Commitment{}, err
	}

	return out, nil
}
