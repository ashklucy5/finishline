package sqlite

import (
	"context"
	"database/sql"
	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"time"
)

const focusCols = `id,task_id,commitment_id,life_area_id,task_type,planned_minutes,status,lease_token,lease_expires_at_ms,started_at_ms,ended_at_ms,last_observed_at_ms,updated_at_ms,revision,(SELECT COALESCE(SUM(observed_through_ms-started_at_ms),0) FROM focus_segments WHERE session_id=focus_sessions.id)`

func scanFocus(row scanner) (d.FocusSession, error) {
	var v d.FocusSession
	var raw, t, c, a, token []byte
	var planned, expiry, ended sql.NullInt64
	var start, observed, updated int64
	e := row.Scan(&raw, &t, &c, &a, &v.TaskType, &planned, &v.Status, &token, &expiry, &start, &ended, &observed, &updated, &v.Revision, &v.ActiveMillis)
	if e != nil {
		return v, fetchErr(e)
	}
	if v.ID, e = uid(raw); e != nil {
		return v, e
	}
	if v.TaskID, e = uid(t); e != nil {
		return v, e
	}
	if v.CommitmentID, e = nullableID(c); e != nil {
		return v, e
	}
	if v.LifeAreaID, e = nullableID(a); e != nil {
		return v, e
	}
	if v.LeaseToken, e = nullableID(token); e != nil {
		return v, e
	}
	v.PlannedMinutes = intPtr(planned)
	v.LeaseExpires = timePtr(expiry)
	v.Ended = timePtr(ended)
	v.Started = timeAt(start)
	v.Observed = timeAt(observed)
	v.Updated = timeAt(updated)
	return v, nil
}
func loadFocus(ctx context.Context, q queries, key id.UUID) (d.FocusSession, error) {
	return scanFocus(q.QueryRowContext(ctx, "SELECT "+focusCols+" FROM focus_sessions WHERE id=?", key.Bytes()))
}
func (r *Repository) GetFocus(ctx context.Context, key id.UUID) (d.FocusSession, error) {
	return loadFocus(ctx, r.reader, key)
}
func (r *Repository) ListFocus(ctx context.Context, taskID *id.UUID, limit int) ([]d.FocusSession, error) {
	if e := validLimit(limit); e != nil {
		return nil, e
	}
	s := "SELECT " + focusCols + " FROM focus_sessions"
	var args []any
	if taskID != nil {
		s += " WHERE task_id=?"
		args = append(args, taskID.Bytes())
	}
	s += " ORDER BY started_at_ms DESC,id DESC LIMIT ?"
	args = append(args, limit)
	rows, e := r.reader.QueryContext(ctx, s, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []d.FocusSession{}
	for rows.Next() {
		v, e := scanFocus(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func insertSegment(ctx context.Context, tx *sql.Tx, key id.UUID, at time.Time) error {
	_, e := tx.ExecContext(ctx, `INSERT INTO focus_segments(session_id,sequence,started_at_ms,observed_through_ms) SELECT ?,COALESCE(MAX(sequence),0)+1,?,? FROM focus_segments WHERE session_id=?`, key.Bytes(), at.UnixMilli(), at.UnixMilli(), key.Bytes())
	return e
}
func (r *Repository) StartFocus(ctx context.Context, cmd d.StartFocusCommand) (out d.FocusSession, err error) {
	if cmd.TaskID.IsZero() || !d.Minutes(cmd.PlannedMinutes, 1) {
		return out, d.ErrInvalid
	}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		t, e := task(ctx, tx, cmd.TaskID)
		if e != nil {
			return e
		}
		if e = requireTask(t, cmd.TaskRevision); e != nil {
			return e
		}
		active, e := exists(ctx, tx, `SELECT 1 FROM focus_sessions WHERE active_slot=1`)
		if e != nil {
			return e
		}
		if active {
			return d.ErrState
		}
		if cmd.CommitmentID != nil {
			c, e := loadCommit(ctx, tx, *cmd.CommitmentID)
			if e != nil {
				return e
			}
			if c.TaskID != cmd.TaskID || c.Status != "committed" || now.Before(c.Start) || !now.Before(c.End) {
				return d.ErrState
			}
		}
		key, e := id.NewUUIDv7At(now)
		if e != nil {
			return e
		}
		token, e := id.NewUUIDv7At(now)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO focus_sessions(id,task_id,commitment_id,life_area_id,task_type,planned_minutes,status,active_slot,lease_token,lease_expires_at_ms,started_at_ms,last_observed_at_ms,updated_at_ms,revision) VALUES(?,?,?,?,?,?,'running',1,?,?,?,?,?,1)`, key.Bytes(), cmd.TaskID.Bytes(), argID(cmd.CommitmentID), argID(t.area), t.typ, cmd.PlannedMinutes, token.Bytes(), now.Add(d.FocusLease).UnixMilli(), now.UnixMilli(), now.UnixMilli(), now.UnixMilli())
		if e != nil {
			return e
		}
		if e = insertSegment(ctx, tx, key, now); e != nil {
			return e
		}
		out, e = loadFocus(ctx, tx, key)
		if e != nil {
			return e
		}
		return event(ctx, tx, "focus_session", key, "focus_started", 1, now, map[string]any{"task_id": cmd.TaskID, "commitment_id": cmd.CommitmentID})
	})
	return
}
func changeSegment(ctx context.Context, tx *sql.Tx, key id.UUID, at time.Time, reason string) error {
	if reason == "" {
		return affected(tx.ExecContext(ctx, `UPDATE focus_segments SET observed_through_ms=? WHERE session_id=? AND ended_at_ms IS NULL AND observed_through_ms<=?`, at.UnixMilli(), key.Bytes(), at.UnixMilli()))
	}
	return affected(tx.ExecContext(ctx, `UPDATE focus_segments SET observed_through_ms=?,ended_at_ms=?,end_reason=? WHERE session_id=? AND ended_at_ms IS NULL AND observed_through_ms<=?`, at.UnixMilli(), at.UnixMilli(), reason, key.Bytes(), at.UnixMilli()))
}
func (r *Repository) ChangeFocus(ctx context.Context, cmd d.FocusCommand) (out d.FocusSession, err error) {
	if !d.IsOneOf(cmd.Action, "heartbeat", "pause", "resume", "end", "interrupt") || cmd.Token.IsZero() {
		return out, d.ErrInvalid
	}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		v, e := loadFocus(ctx, tx, cmd.ID)
		if e != nil {
			return e
		}
		if v.Revision != cmd.Revision {
			return d.ErrStale
		}
		if v.LeaseToken == nil || *v.LeaseToken != cmd.Token || v.LeaseExpires == nil || !now.Before(*v.LeaseExpires) || now.Before(v.Updated) {
			return d.ErrLease
		}
		if !d.IsOneOf(v.Status, "running", "paused") {
			return d.ErrState
		}
		t, e := task(ctx, tx, v.TaskID)
		if e != nil {
			return e
		}
		if !executable(t) {
			return d.ErrState
		}
		if cmd.Action == "pause" && v.Status != "running" || cmd.Action == "resume" && v.Status != "paused" {
			return d.ErrState
		}
		status := v.Status
		var active, token, expiry, ended any = 1, cmd.Token.Bytes(), now.Add(d.FocusLease).UnixMilli(), nil
		if cmd.Action == "resume" {
			t, e := task(ctx, tx, v.TaskID)
			if e != nil {
				return e
			}
			if !executable(t) {
				return d.ErrState
			}
			if e = insertSegment(ctx, tx, v.ID, now); e != nil {
				return e
			}
			status = "running"
		} else if v.Status == "running" {
			reason := ""
			switch cmd.Action {
			case "pause":
				reason = "paused"
				status = "paused"
			case "end":
				reason = "ended"
			case "interrupt":
				reason = "interrupted"
			}
			if e = changeSegment(ctx, tx, v.ID, now, reason); e != nil {
				return e
			}
		}
		if cmd.Action == "end" || cmd.Action == "interrupt" {
			status = "ended"
			if cmd.Action == "interrupt" {
				status = "interrupted"
			}
			active, token, expiry, ended = nil, nil, nil, now.UnixMilli()
		}
		if e = affected(tx.ExecContext(ctx, `UPDATE focus_sessions SET status=?,active_slot=?,lease_token=?,lease_expires_at_ms=?,ended_at_ms=?,last_observed_at_ms=?,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, status, active, token, expiry, ended, now.UnixMilli(), now.UnixMilli(), v.ID.Bytes(), v.Revision)); e != nil {
			return e
		}
		out, e = loadFocus(ctx, tx, v.ID)
		if e != nil {
			return e
		}
		if cmd.Action == "heartbeat" {
			return nil
		}
		return event(ctx, tx, "focus_session", v.ID, "focus_"+cmd.Action, out.Revision, now, map[string]any{"active_millis": out.ActiveMillis, "status": out.Status})
	})
	return
}
func (r *Repository) RecoverExpiredFocus(ctx context.Context) (count int, err error) {
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		keys, e := readIDs(ctx, tx, `SELECT f.id FROM focus_sessions f JOIN tasks t ON t.id=f.task_id WHERE f.active_slot=1 AND (f.lease_expires_at_ms<=? OR t.deleted_at_ms IS NOT NULL OR t.status IN ('completed','cancelled','on_hold'))`, now.UnixMilli())
		if e != nil {
			return e
		}
		for _, key := range keys {
			v, e := loadFocus(ctx, tx, key)
			if e != nil {
				return e
			}
			if v.Status == "running" {
				if e = changeSegment(ctx, tx, key, v.Observed, "interrupted"); e != nil {
					return e
				}
			}
			if e = affected(tx.ExecContext(ctx, `UPDATE focus_sessions SET status='interrupted',active_slot=NULL,lease_token=NULL,lease_expires_at_ms=NULL,ended_at_ms=last_observed_at_ms,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, now.UnixMilli(), key.Bytes(), v.Revision)); e != nil {
				return e
			}
			if e = event(ctx, tx, "focus_session", key, "focus_lease_recovered", v.Revision+1, now, map[string]any{"observed_through": v.Observed, "active_millis": v.ActiveMillis}); e != nil {
				return e
			}
			count++
		}
		return nil
	})
	return
}
func (r *Repository) ReviewFocus(ctx context.Context, cmd d.ReviewCommand) (out d.SessionReview, err error) {
	if cmd.ExpectedVersion < 0 || !d.IsOneOf(cmd.Outcome, "progressed", "blocked", "finished_work", "abandoned", "interrupted") || cmd.ConfirmedMillis < 0 || !d.Minutes(cmd.RemainingMinutes, 0) || !d.Text(cmd.Obstacles, 4000, false) || !d.Text(cmd.ProgressNote, 4000, false) || !d.Text(cmd.NextAction, 2000, false) {
		return out, d.ErrInvalid
	}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		v, e := loadFocus(ctx, tx, cmd.SessionID)
		if e != nil {
			return e
		}
		if v.Ended == nil || now.Before(*v.Ended) || cmd.ConfirmedMillis > v.ActiveMillis {
			return d.ErrEvidence
		}
		var current int64
		if e = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM focus_session_reviews WHERE session_id=?`, v.ID.Bytes()).Scan(&current); e != nil {
			return e
		}
		if current != cmd.ExpectedVersion {
			return d.ErrStale
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO focus_session_reviews(session_id,version,outcome,confirmed_effort_ms,remaining_minutes,obstacles,progress_note,next_action,reviewed_at_ms) VALUES(?,?,?,?,?,?,?,?,?)`, v.ID.Bytes(), current+1, cmd.Outcome, cmd.ConfirmedMillis, cmd.RemainingMinutes, cmd.Obstacles, cmd.ProgressNote, cmd.NextAction, now.UnixMilli())
		if e != nil {
			return e
		}
		out = d.SessionReview{SessionID: v.ID, Version: current + 1, Outcome: cmd.Outcome, ConfirmedMillis: cmd.ConfirmedMillis, RemainingMinutes: cmd.RemainingMinutes, Obstacles: cmd.Obstacles, ProgressNote: cmd.ProgressNote, NextAction: cmd.NextAction, ReviewedAt: now}
		return event(ctx, tx, "focus_session_review", v.ID, "focus_review_recorded", out.Version, now, out)
	})
	return
}
func (r *Repository) ListReviews(ctx context.Context, key id.UUID) ([]d.SessionReview, error) {
	rows, e := r.reader.QueryContext(ctx, `SELECT version,outcome,confirmed_effort_ms,remaining_minutes,obstacles,progress_note,next_action,reviewed_at_ms FROM focus_session_reviews WHERE session_id=? ORDER BY version DESC LIMIT 200`, key.Bytes())
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []d.SessionReview{}
	for rows.Next() {
		v := d.SessionReview{SessionID: key}
		var remaining sql.NullInt64
		var at int64
		if e = rows.Scan(&v.Version, &v.Outcome, &v.ConfirmedMillis, &remaining, &v.Obstacles, &v.ProgressNote, &v.NextAction, &at); e != nil {
			return nil, e
		}
		v.RemainingMinutes = intPtr(remaining)
		v.ReviewedAt = timeAt(at)
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *Repository) CompletedEffort(
	ctx context.Context,
) ([]d.EffortObservation, error) {
	rows, err := r.reader.QueryContext(ctx, `
		SELECT
			f.task_id,
			MIN(f.life_area_id),
			MIN(f.task_type),
			SUM(v.confirmed_effort_ms),
			(
				SELECT MAX(c.decided_at_ms)
				FROM task_completion_decisions c
				WHERE c.task_id = f.task_id
			)
		FROM focus_sessions f
		JOIN tasks t
			ON t.id = f.task_id
		LEFT JOIN focus_session_reviews v
			ON v.session_id = f.id
			AND v.version = (
				SELECT MAX(x.version)
				FROM focus_session_reviews x
				WHERE x.session_id = f.id
			)
		WHERE t.status = 'completed'
			AND EXISTS (
				SELECT 1
				FROM task_completion_decisions c
				WHERE c.task_id = t.id
			)
		GROUP BY f.task_id
		HAVING COUNT(*) = SUM(
			CASE
				WHEN f.status IN ('ended', 'interrupted')
					AND f.life_area_id IS NOT NULL
					AND v.outcome IN ('progressed', 'finished_work')
					AND v.confirmed_effort_ms > 0
				THEN 1
				ELSE 0
			END
		)
			AND COUNT(DISTINCT hex(f.life_area_id)) = 1
			AND COUNT(DISTINCT f.task_type) = 1
		ORDER BY f.task_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]d.EffortObservation, 0)

	for rows.Next() {
		var (
			rawID        []byte
			rawArea      []byte
			taskType     string
			effortMillis int64
			completedAt  sql.NullInt64
		)

		if err := rows.Scan(
			&rawID,
			&rawArea,
			&taskType,
			&effortMillis,
			&completedAt,
		); err != nil {
			return nil, err
		}

		taskID, err := uid(rawID)
		if err != nil {
			return nil, err
		}

		areaID, err := uid(rawArea)
		if err != nil {
			return nil, err
		}

		if effortMillis <= 0 ||
			effortMillis > int64(5256000)*60000 {
			continue
		}

		observation := d.EffortObservation{
			TaskID:        taskID,
			LifeAreaID:    areaID,
			TaskType:      taskType,
			ActiveMinutes: int((effortMillis + 59999) / 60000),
		}

		if completedAt.Valid && completedAt.Int64 > 0 {
			observation.CompletedAt = timeAt(
				completedAt.Int64,
			)
		}

		out = append(out, observation)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}
