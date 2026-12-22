package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const commitmentCols = `id,task_id,supersedes_id,plan_project_id,plan_date,plan_time_zone,plan_version,time_zone,start_at_ms,end_at_ms,status,resolution_reason,resolved_at_ms,remaining_minutes,created_at_ms,updated_at_ms,revision`

func scanCommitment(row scanner) (d.Commitment, error) {
	var c d.Commitment
	var key, taskID, prev, project []byte
	var date, zone, reason sql.NullString
	var ver, resolved, remaining sql.NullInt64
	var start, end, created, updated int64
	err := row.Scan(&key, &taskID, &prev, &project, &date, &zone, &ver, &c.Zone, &start, &end, &c.Status, &reason, &resolved, &remaining, &created, &updated, &c.Revision)
	if err != nil {
		return c, fetchErr(err)
	}
	if c.ID, err = uid(key); err != nil {
		return c, err
	}
	if c.TaskID, err = uid(taskID); err != nil {
		return c, err
	}
	if c.Supersedes, err = nullableID(prev); err != nil {
		return c, err
	}
	if len(project) > 0 {
		p, e := uid(project)
		if e != nil {
			return c, e
		}
		c.Plan = &d.PlanRef{ProjectID: p, Date: date.String, Zone: zone.String, Version: ver.Int64}
	}
	c.Start = timeAt(start)
	c.End = timeAt(end)
	c.CreatedAt = timeAt(created)
	c.UpdatedAt = timeAt(updated)
	c.Reason = reason.String
	c.ResolvedAt = timePtr(resolved)
	c.RemainingMinutes = intPtr(remaining)
	return c, nil
}
func loadCommit(ctx context.Context, q queries, key id.UUID) (d.Commitment, error) {
	return scanCommitment(q.QueryRowContext(ctx, "SELECT "+commitmentCols+" FROM commitments WHERE id=?", key.Bytes()))
}
func (r *Repository) GetCommitment(ctx context.Context, key id.UUID) (d.Commitment, error) {
	return loadCommit(ctx, r.reader, key)
}
func listCommit(ctx context.Context, q queries, s string, args ...any) ([]d.Commitment, error) {
	rows, err := q.QueryContext(ctx, "SELECT "+commitmentCols+" FROM commitments "+s, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []d.Commitment{}
	for rows.Next() {
		v, err := scanCommitment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *Repository) ListCommitments(ctx context.Context, taskID *id.UUID, limit int) ([]d.Commitment, error) {
	if err := validLimit(limit); err != nil {
		return nil, err
	}
	if taskID == nil {
		return listCommit(ctx, r.reader, "ORDER BY created_at_ms DESC,id DESC LIMIT ?", limit)
	}
	return listCommit(ctx, r.reader, "WHERE task_id=? ORDER BY created_at_ms DESC,id DESC LIMIT ?", taskID.Bytes(), limit)
}
func (r *Repository) ActiveCommitments(ctx context.Context, start, end time.Time) ([]d.Commitment, error) {
	if !end.After(start) {
		return nil, d.ErrInvalid
	}
	return listCommit(ctx, r.reader, `WHERE status='committed' AND start_at_ms<? AND end_at_ms>? AND task_id IN (SELECT id FROM tasks WHERE deleted_at_ms IS NULL AND status NOT IN ('completed','cancelled')) ORDER BY start_at_ms,id`, end.UnixMilli(), start.UnixMilli())
}
func insertCommit(ctx context.Context, tx *sql.Tx, now time.Time, cmd d.CommitCommand, previous *id.UUID) (d.Commitment, error) {
	var out d.Commitment
	if cmd.TaskID.IsZero() || !d.ValidWindow(cmd.Start, cmd.End, now, cmd.Zone) || cmd.Start.UnixMilli() >= cmd.End.UnixMilli() {
		return out, d.ErrInvalid
	}
	t, err := task(ctx, tx, cmd.TaskID)
	if err != nil {
		return out, err
	}
	if err := requireTask(t, cmd.TaskRevision); err != nil {
		return out, err
	}
	var pp, pd, pz, pv any
	if cmd.Plan != nil {
		p := cmd.Plan
		if t.project == nil || *t.project != p.ProjectID || p.Version < 1 || p.Zone != cmd.Zone {
			return out, d.ErrInvalid
		}
		var raw string
		var format int
		err := tx.QueryRowContext(ctx, `SELECT snapshot_format,snapshot_json FROM schedule_plan_versions WHERE project_id=? AND plan_date=? AND time_zone=? AND version=?`, p.ProjectID.Bytes(), p.Date, p.Zone, p.Version).Scan(&format, &raw)
		if err != nil {
			return out, fetchErr(err)
		}
		var saved struct {
			Tasks []struct {
				TaskID   id.UUID `json:"task_id"`
				Revision int64   `json:"revision"`
			} `json:"tasks"`
			Decisions []struct {
				TaskID id.UUID
				Block  *struct{ Start, End time.Time }
			} `json:"decisions"`
		}
		if format != 1 || json.Unmarshal([]byte(raw), &saved) != nil {
			return out, d.ErrInvalid
		}
		taskMatch, blockMatch := false, false
		for _, v := range saved.Tasks {
			if v.TaskID == cmd.TaskID && v.Revision == cmd.TaskRevision {
				taskMatch = true
			}
		}
		for _, v := range saved.Decisions {
			if v.TaskID == cmd.TaskID && v.Block != nil && v.Block.Start.Equal(cmd.Start) && v.Block.End.Equal(cmd.End) {
				blockMatch = true
			}
		}
		if !taskMatch || !blockMatch {
			return out, d.ErrStale
		}
		if err := validateReviewedWorkSlot(
			ctx,
			tx,
			cmd,
			raw,
		); err != nil {
			return out, err
		}
		pp = p.ProjectID.Bytes()
		pd = p.Date
		pz = p.Zone
		pv = p.Version
	}
	for _, query := range []string{`SELECT 1 FROM commitments c JOIN tasks t ON t.id=c.task_id WHERE c.status='committed' AND c.start_at_ms<? AND c.end_at_ms>? AND t.deleted_at_ms IS NULL AND t.status NOT IN ('completed','cancelled') LIMIT 1`, `SELECT 1 FROM calendar_blocks WHERE deleted_at_ms IS NULL AND start_at_ms<? AND end_at_ms>? LIMIT 1`} {
		found, err := exists(ctx, tx, query, cmd.End.UnixMilli(), cmd.Start.UnixMilli())
		if err != nil {
			return out, err
		}
		if found {
			return out, d.ErrConflict
		}
	}
	key, err := id.NewUUIDv7At(now)
	if err != nil {
		return out, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO commitments(id,task_id,supersedes_id,plan_project_id,plan_date,plan_time_zone,plan_version,time_zone,start_at_ms,end_at_ms,status,created_at_ms,updated_at_ms,revision) VALUES(?,?,?,?,?,?,?,?,?,?,'committed',?,?,1)`, key.Bytes(), cmd.TaskID.Bytes(), argID(previous), pp, pd, pz, pv, cmd.Zone, cmd.Start.UnixMilli(), cmd.End.UnixMilli(), now.UnixMilli(), now.UnixMilli())
	if err != nil {
		return out, err
	}
	out, err = loadCommit(ctx, tx, key)
	if err != nil {
		return out, err
	}
	return out, event(ctx, tx, "commitment", key, "commitment_created", 1, now, out)
}
func (r *Repository) CreateCommitment(ctx context.Context, cmd d.CommitCommand) (out d.Commitment, err error) {
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		var e error
		out, e = insertCommit(ctx, tx, now, cmd, nil)
		return e
	})
	return
}
func resolve(ctx context.Context, tx *sql.Tx, now time.Time, c d.Commitment, status, reason string, remaining *int) error {
	if c.Status != "committed" || now.Before(c.UpdatedAt) || !d.IsOneOf(status, "fulfilled", "missed", "postponed", "cancelled") || !d.Text(reason, 2000, status != "fulfilled") || !d.Minutes(remaining, 0) || (remaining != nil && !d.IsOneOf(status, "missed", "postponed")) {
		return d.ErrState
	}
	if status == "fulfilled" && now.Before(c.Start) || status == "missed" && now.Before(c.End) {
		return d.ErrState
	}
	if err := affected(tx.ExecContext(ctx, `UPDATE commitments SET status=?,resolution_reason=?,resolved_at_ms=?,remaining_minutes=?,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=? AND status='committed'`, status, optionalText(reason), now.UnixMilli(), remaining, now.UnixMilli(), c.ID.Bytes(), c.Revision)); err != nil {
		return err
	}
	return event(ctx, tx, "commitment", c.ID, "commitment_"+status, c.Revision+1, now, map[string]any{"task_id": c.TaskID, "reason": reason, "remaining_minutes": remaining})
}
func (r *Repository) ResolveCommitment(ctx context.Context, cmd d.ResolveCommand) (out d.Commitment, err error) {
	if cmd.Status == "postponed" {
		return out, d.ErrInvalid
	}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		c, e := loadCommit(ctx, tx, cmd.ID)
		if e != nil {
			return e
		}
		if cmd.Revision != c.Revision {
			return d.ErrStale
		}
		if e = resolve(ctx, tx, now, c, cmd.Status, cmd.Reason, cmd.RemainingMinutes); e != nil {
			return e
		}
		out, e = loadCommit(ctx, tx, cmd.ID)
		return e
	})
	return
}
func (r *Repository) PostponeCommitment(ctx context.Context, cmd d.PostponeCommand) (out d.Commitment, err error) {
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		c, e := loadCommit(ctx, tx, cmd.ID)
		if e != nil {
			return e
		}
		if c.Revision != cmd.Revision {
			return d.ErrStale
		}
		if cmd.Start.Before(c.Start) || !cmd.Start.After(c.Start) {
			return d.ErrInvalid
		}
		if e = resolve(ctx, tx, now, c, "postponed", cmd.Reason, cmd.RemainingMinutes); e != nil {
			return e
		}
		out, e = insertCommit(ctx, tx, now, d.CommitCommand{TaskID: c.TaskID, TaskRevision: cmd.TaskRevision, Zone: cmd.Zone, Start: cmd.Start, End: cmd.End}, &c.ID)
		return e
	})
	return
}
func (r *Repository) ResolveExpiredCommitments(ctx context.Context) (count int, err error) {
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		keys, e := readIDs(ctx, tx, `SELECT c.id FROM commitments c JOIN tasks t ON t.id=c.task_id WHERE c.status='committed' AND (c.end_at_ms<=? OR t.deleted_at_ms IS NOT NULL OR t.status IN ('completed','cancelled')) ORDER BY c.end_at_ms,c.id LIMIT 200`, now.UnixMilli())
		if e != nil {
			return e
		}
		for _, key := range keys {
			c, e := loadCommit(ctx, tx, key)
			if e != nil {
				return e
			}
			t, e := task(ctx, tx, c.TaskID)
			if e != nil {
				return e
			}
			status, reason := "missed", "Commitment window ended without confirmed fulfillment."
			if !openTask(t) {
				status, reason = "cancelled", "Task closed before explicit commitment confirmation."
			} else {
				active, e := exists(ctx, tx, `SELECT 1 FROM focus_sessions WHERE commitment_id=? AND status IN ('running','paused') LIMIT 1`, key.Bytes())
				if e != nil {
					return e
				}
				if active {
					continue
				}
			}
			if e := resolve(ctx, tx, now, c, status, reason, nil); e != nil {
				return e
			}
			count++
		}
		return nil
	})
	return
}
func (r *Repository) AddAccountability(ctx context.Context, cmd d.AccountabilityCommand) (out d.AccountabilityReview, err error) {
	if cmd.TaskID.IsZero() || !d.IsOneOf(cmd.Decision, "continue", "reduce_scope", "renegotiate", "defer", "cancel", "revise_plan") || !d.Text(cmd.Reason, 4000, true) || !d.Text(cmd.NextAction, 2000, false) {
		return out, d.ErrInvalid
	}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		if _, e := task(ctx, tx, cmd.TaskID); e != nil {
			return e
		}
		if cmd.CommitmentID != nil {
			c, e := loadCommit(ctx, tx, *cmd.CommitmentID)
			if e != nil {
				return e
			}
			if c.TaskID != cmd.TaskID {
				return d.ErrInvalid
			}
		}
		key, e := id.NewUUIDv7At(now)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO accountability_reviews(id,task_id,commitment_id,decision,reason,next_action,reviewed_at_ms) VALUES(?,?,?,?,?,?,?)`, key.Bytes(), cmd.TaskID.Bytes(), argID(cmd.CommitmentID), cmd.Decision, cmd.Reason, cmd.NextAction, now.UnixMilli())
		if e != nil {
			return e
		}
		out = d.AccountabilityReview{ID: key, TaskID: cmd.TaskID, CommitmentID: cmd.CommitmentID, Decision: cmd.Decision, Reason: cmd.Reason, NextAction: cmd.NextAction, ReviewedAt: now}
		return event(ctx, tx, "accountability_review", key, "accountability_review_recorded", 1, now, out)
	})
	return
}
func (r *Repository) Accountability(ctx context.Context, key id.UUID) (out d.AccountabilitySummary, err error) {
	out.TaskID = key
	out.Reviews = []d.AccountabilityReview{}
	if _, err = task(ctx, r.reader, key); err != nil {
		return
	}
	err = r.reader.QueryRowContext(ctx, `SELECT COALESCE(SUM(status='fulfilled'),0),COALESCE(SUM(status='missed'),0),COALESCE(SUM(status='postponed'),0),COALESCE(SUM(status='cancelled'),0),COALESCE(SUM(status='committed'),0) FROM commitments WHERE task_id=?`, key.Bytes()).Scan(&out.Fulfilled, &out.Missed, &out.Postponed, &out.Cancelled, &out.Committed)
	if err != nil {
		return
	}
	out.RepeatedPostponement = out.Postponed >= 2
	rows, e := r.reader.QueryContext(ctx, `SELECT id,commitment_id,decision,reason,next_action,reviewed_at_ms FROM accountability_reviews WHERE task_id=? ORDER BY reviewed_at_ms DESC,id DESC LIMIT 200`, key.Bytes())
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var v d.AccountabilityReview
		var raw, c []byte
		var at int64
		v.TaskID = key
		if e = rows.Scan(&raw, &c, &v.Decision, &v.Reason, &v.NextAction, &at); e != nil {
			rows.Close()
			return out, e
		}
		v.ID, e = uid(raw)
		if e != nil {
			rows.Close()
			return out, e
		}
		v.CommitmentID, e = nullableID(c)
		if e != nil {
			rows.Close()
			return out, e
		}
		v.ReviewedAt = timeAt(at)
		out.Reviews = append(out.Reviews, v)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return out, e
	}
	var remaining sql.NullInt64
	e = r.reader.QueryRowContext(ctx, `SELECT remaining_minutes FROM (SELECT remaining_minutes,resolved_at_ms AS at FROM commitments WHERE task_id=? AND remaining_minutes IS NOT NULL UNION ALL SELECT v.remaining_minutes,v.reviewed_at_ms AS at FROM focus_session_reviews v JOIN focus_sessions f ON f.id=v.session_id WHERE f.task_id=? AND v.remaining_minutes IS NOT NULL AND v.version=(SELECT MAX(x.version) FROM focus_session_reviews x WHERE x.session_id=v.session_id)) ORDER BY at DESC LIMIT 1`, key.Bytes(), key.Bytes()).Scan(&remaining)
	if e != nil && e != sql.ErrNoRows {
		return out, e
	}
	out.LatestRemainingMinutes = intPtr(remaining)
	return out, nil
}
