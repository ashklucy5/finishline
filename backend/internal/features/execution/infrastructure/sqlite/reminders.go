package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"time"
)

const ruleCols = `id,task_id,commitment_id,kind,time_zone,custom_due_at_ms,commitment_offset_minutes,enabled,quiet_start_minute,quiet_end_minute,max_retries,max_escalations,escalation_minutes,created_at_ms,updated_at_ms,revision`
const reminderCols = `id,rule_id,task_id,occurrence_key,rule_revision,due_at_ms,available_at_ms,status,lease_token,lease_expires_at_ms,attempt_count,escalation_level,registered_at_ms,delivered_at_ms,resolved_at_ms,last_error,created_at_ms,updated_at_ms,revision`
const pendingStates = "('pending','leased','registered','snoozed','retry')"

func scanRule(row scanner) (d.ReminderRule, error) {
	var v d.ReminderRule
	var raw, t, c []byte
	var due, offset, qs, qe, es sql.NullInt64
	var enabled int
	var created, updated int64
	e := row.Scan(&raw, &t, &c, &v.Kind, &v.Zone, &due, &offset, &enabled, &qs, &qe, &v.MaxRetries, &v.MaxEscalations, &es, &created, &updated, &v.Revision)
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
	v.DueAt = timePtr(due)
	v.OffsetMinutes = intPtr(offset)
	v.Enabled = enabled == 1
	v.QuietStart = intPtr(qs)
	v.QuietEnd = intPtr(qe)
	v.EscalationMinutes = intPtr(es)
	v.CreatedAt = timeAt(created)
	v.UpdatedAt = timeAt(updated)
	return v, nil
}
func readRule(ctx context.Context, q queries, key id.UUID) (d.ReminderRule, error) {
	return scanRule(q.QueryRowContext(ctx, "SELECT "+ruleCols+" FROM reminder_rules WHERE id=?", key.Bytes()))
}
func listRules(ctx context.Context, q queries, tail string, args ...any) ([]d.ReminderRule, error) {
	rows, e := q.QueryContext(ctx, "SELECT "+ruleCols+" FROM reminder_rules "+tail, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []d.ReminderRule{}
	for rows.Next() {
		v, e := scanRule(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *Repository) ListRules(ctx context.Context, taskID *id.UUID, limit int) ([]d.ReminderRule, error) {
	if e := validLimit(limit); e != nil {
		return nil, e
	}
	if taskID == nil {
		return listRules(ctx, r.reader, "ORDER BY created_at_ms DESC,id DESC LIMIT ?", limit)
	}
	return listRules(ctx, r.reader, "WHERE task_id=? ORDER BY created_at_ms DESC,id DESC LIMIT ?", taskID.Bytes(), limit)
}
func scanReminder(row scanner) (d.Reminder, error) {
	var v d.Reminder
	var raw, rule, taskID, token []byte
	var expiry, registered, delivered, resolved sql.NullInt64
	var msg sql.NullString
	var due, available, created, updated int64
	e := row.Scan(&raw, &rule, &taskID, &v.OccurrenceKey, &v.RuleRevision, &due, &available, &v.Status, &token, &expiry, &v.Attempts, &v.Escalation, &registered, &delivered, &resolved, &msg, &created, &updated, &v.Revision)
	if e != nil {
		return v, fetchErr(e)
	}
	if v.ID, e = uid(raw); e != nil {
		return v, e
	}
	if v.RuleID, e = uid(rule); e != nil {
		return v, e
	}
	if v.TaskID, e = uid(taskID); e != nil {
		return v, e
	}
	if v.LeaseToken, e = nullableID(token); e != nil {
		return v, e
	}
	v.Due = timeAt(due)
	v.Available = timeAt(available)
	v.LeaseExpires = timePtr(expiry)
	v.Registered = timePtr(registered)
	v.Delivered = timePtr(delivered)
	v.Resolved = timePtr(resolved)
	v.LastError = msg.String
	v.Created = timeAt(created)
	v.Updated = timeAt(updated)
	return v, nil
}
func loadReminder(ctx context.Context, q queries, key id.UUID) (d.Reminder, error) {
	return scanReminder(q.QueryRowContext(ctx, "SELECT "+reminderCols+" FROM reminder_instances WHERE id=?", key.Bytes()))
}
func (r *Repository) GetReminder(ctx context.Context, key id.UUID) (d.Reminder, error) {
	return loadReminder(ctx, r.reader, key)
}
func listReminders(ctx context.Context, q queries, tail string, args ...any) ([]d.Reminder, error) {
	rows, e := q.QueryContext(ctx, "SELECT "+reminderCols+" FROM reminder_instances "+tail, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []d.Reminder{}
	for rows.Next() {
		v, e := scanReminder(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (r *Repository) ListReminders(ctx context.Context, taskID *id.UUID, status string, limit int) ([]d.Reminder, error) {
	if e := validLimit(limit); e != nil {
		return nil, e
	}
	s := "WHERE 1=1"
	args := []any{}
	if taskID != nil {
		s += " AND task_id=?"
		args = append(args, taskID.Bytes())
	}
	if status != "" {
		if !d.IsOneOf(status, "pending", "leased", "registered", "delivered", "snoozed", "retry", "acknowledged", "dismissed", "cancelled", "failed") {
			return nil, d.ErrInvalid
		}
		s += " AND status=?"
		args = append(args, status)
	}
	s += " ORDER BY available_at_ms,id LIMIT ?"
	args = append(args, limit)
	return listReminders(ctx, r.reader, s, args...)
}
func mandatory(kind string) bool { return d.IsOneOf(kind, "deadline_before", "deadline_after") }
func validRule(c d.ReminderRuleCommand) bool {
	if c.TaskID.IsZero() || !d.IsOneOf(c.Kind, "custom", "commitment_before") || c.MaxRetries < 0 || c.MaxRetries > 10 || c.MaxEscalations < 0 || c.MaxEscalations > 10 {
		return false
	}
	if _, e := d.Zone(c.Zone); e != nil {
		return false
	}
	if (c.QuietStart == nil) != (c.QuietEnd == nil) {
		return false
	}
	if c.QuietStart != nil && (*c.QuietStart < 0 || *c.QuietStart > 1439 || *c.QuietEnd < 0 || *c.QuietEnd > 1439 || *c.QuietStart == *c.QuietEnd) {
		return false
	}
	if c.MaxEscalations == 0 && c.EscalationMinutes != nil || c.MaxEscalations > 0 && (c.EscalationMinutes == nil || !d.Minutes(c.EscalationMinutes, 1)) {
		return false
	}
	if c.Kind == "custom" {
		return c.CommitmentID == nil && c.OffsetMinutes == nil && c.DueAt != nil && d.ValidTime(*c.DueAt)
	}
	return !c.DescendantsOnly && c.CommitmentID != nil && c.DueAt == nil && c.OffsetMinutes != nil && d.Minutes(c.OffsetMinutes, 0)
}
func insertRule(ctx context.Context, tx *sql.Tx, now time.Time, c d.ReminderRuleCommand) (d.ReminderRule, error) {
	var out d.ReminderRule
	key, e := id.NewUUIDv7At(now)
	if e != nil {
		return out, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO reminder_rules(id,task_id,commitment_id,kind,time_zone,custom_due_at_ms,commitment_offset_minutes,enabled,quiet_start_minute,quiet_end_minute,max_retries,max_escalations,escalation_minutes,created_at_ms,updated_at_ms,revision) VALUES(?,?,?,?,?,?,?,1,?,?,?,?,?,?,?,1)`, key.Bytes(), c.TaskID.Bytes(), argID(c.CommitmentID), c.Kind, c.Zone, argTime(c.DueAt), c.OffsetMinutes, c.QuietStart, c.QuietEnd, c.MaxRetries, c.MaxEscalations, c.EscalationMinutes, now.UnixMilli(), now.UnixMilli())
	if e != nil {
		return out, e
	}
	out, e = readRule(ctx, tx, key)
	if e != nil {
		return out, e
	}
	return out, event(ctx, tx, "reminder_rule", key, "reminder_rule_created", 1, now, out)
}
func (r *Repository) AddReminderRules(ctx context.Context, c d.ReminderRuleCommand) (out []d.ReminderRule, err error) {
	if !validRule(c) {
		return nil, d.ErrInvalid
	}
	out = []d.ReminderRule{}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		if _, e := task(ctx, tx, c.TaskID); e != nil {
			return e
		}
		if c.CommitmentID != nil {
			v, e := loadCommit(ctx, tx, *c.CommitmentID)
			if e != nil {
				return e
			}
			if v.Status != "committed" || v.TaskID != c.TaskID {
				return d.ErrState
			}
		}
		keys := []id.UUID{c.TaskID}
		var e error
		if c.DescendantsOnly {
			keys, e = readIDs(ctx, tx, `WITH RECURSIVE descendants(id) AS (SELECT id FROM tasks WHERE parent_task_id=? UNION SELECT t.id FROM tasks t JOIN descendants x ON t.parent_task_id=x.id) SELECT id FROM descendants WHERE id<>? ORDER BY id`, c.TaskID.Bytes(), c.TaskID.Bytes())
			if e != nil {
				return e
			}
		}
		for _, key := range keys {
			t, e := task(ctx, tx, key)
			if e != nil {
				return e
			}
			if !openTask(t) {
				if c.DescendantsOnly {
					continue
				}
				return d.ErrState
			}
			cmd := c
			cmd.TaskID = key
			v, e := insertRule(ctx, tx, now, cmd)
			if e != nil {
				return e
			}
			out = append(out, v)
			if _, e = reconcileRule(ctx, tx, now, v, t); e != nil {
				return e
			}
		}
		return nil
	})
	return
}
func cancelPending(ctx context.Context, tx *sql.Tx, now time.Time, rule id.UUID, keep, reason string) (int, error) {
	tail := "WHERE rule_id=? AND status IN " + pendingStates
	args := []any{rule.Bytes()}
	if keep != "" {
		tail += " AND occurrence_key<>?"
		args = append(args, keep)
	}
	rows, e := listReminders(ctx, tx, tail, args...)
	if e != nil {
		return 0, e
	}
	for _, v := range rows {
		if e := affected(tx.ExecContext(ctx, `UPDATE reminder_instances SET status='cancelled',lease_token=NULL,lease_expires_at_ms=NULL,resolved_at_ms=?,last_error=?,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, now.UnixMilli(), reason, now.UnixMilli(), v.ID.Bytes(), v.Revision)); e != nil {
			return 0, e
		}
		if e := event(ctx, tx, "reminder", v.ID, "reminder_cancelled", v.Revision+1, now, map[string]string{"reason": reason}); e != nil {
			return 0, e
		}
	}
	return len(rows), nil
}
func (r *Repository) SetRuleEnabled(ctx context.Context, key id.UUID, revision int64, enabled bool) (out d.ReminderRule, err error) {
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		v, e := readRule(ctx, tx, key)
		if e != nil {
			return e
		}
		if v.Revision != revision {
			return d.ErrStale
		}
		if mandatory(v.Kind) {
			return d.ErrState
		}
		if v.Enabled == enabled {
			out = v
			return nil
		}
		set := 0
		if enabled {
			set = 1
		}
		if e = affected(tx.ExecContext(ctx, `UPDATE reminder_rules SET enabled=?,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, set, now.UnixMilli(), key.Bytes(), revision)); e != nil {
			return e
		}
		out, e = readRule(ctx, tx, key)
		if e != nil {
			return e
		}
		if e = event(ctx, tx, "reminder_rule", key, "reminder_rule_enabled_changed", out.Revision, now, out); e != nil {
			return e
		}
		if !enabled {
			_, e = cancelPending(ctx, tx, now, key, "", "rule_disabled")
			return e
		}
		t, e := task(ctx, tx, out.TaskID)
		if e != nil {
			return e
		}
		_, e = reconcileRule(ctx, tx, now, out, t)
		return e
	})
	return
}
func quietAvailable(at time.Time, v d.ReminderRule) time.Time {
	if mandatory(v.Kind) || v.QuietStart == nil || v.QuietEnd == nil {
		return at
	}
	loc, e := time.LoadLocation(v.Zone)
	if e != nil {
		return at
	}
	local := at.In(loc)
	m := local.Hour()*60 + local.Minute()
	s, z := *v.QuietStart, *v.QuietEnd
	in := s < z && m >= s && m < z || s > z && (m >= s || m < z)
	if !in {
		return at
	}
	day := local
	if s > z && m >= s {
		day = day.AddDate(0, 0, 1)
	}
	next := time.Date(day.Year(), day.Month(), day.Day(), z/60, z%60, 0, 0, loc)
	if next.Before(at) {
		return at.Add(time.Hour)
	}
	return next.UTC()
}
func ruleDue(ctx context.Context, tx *sql.Tx, now time.Time, v d.ReminderRule, t taskState) (time.Time, string, bool, error) {
	if !v.Enabled || !openTask(t) {
		return time.Time{}, "", false, nil
	}
	loc, e := d.Zone(v.Zone)
	if e != nil {
		return time.Time{}, "", false, e
	}
	var due time.Time
	var key string
	switch v.Kind {
	case "deadline_before", "deadline_after":
		if t.parent != nil || t.deadlineKind == "" {
			return due, "", false, nil
		}
		var target time.Time
		var identity string
		if t.dueAt != nil {
			target = *t.dueAt
			identity = fmt.Sprintf("%s:%d:%s", t.deadlineKind, target.UnixMilli(), v.Zone)
			if v.Kind == "deadline_after" {
				due = target.In(loc).AddDate(0, 0, 1)
			}
		} else if t.dueDate != "" {
			day, e := time.ParseInLocation("2006-01-02", t.dueDate, loc)
			if e != nil {
				return due, "", false, e
			}
			target = day.AddDate(0, 0, 1)
			identity = t.deadlineKind + ":" + t.dueDate + ":" + v.Zone
			if v.Kind == "deadline_after" {
				next := day.AddDate(0, 0, 1)
				due = time.Date(next.Year(), next.Month(), next.Day(), 9, 0, 0, 0, loc)
			}
		} else {
			return due, "", false, nil
		}
		if v.Kind == "deadline_before" {
			if !now.Before(target) {
				return due, "", false, nil
			}
			due = target.Add(-10 * time.Minute)
		}
		key = v.Kind + ":" + identity
	case "custom":
		if v.DueAt == nil {
			return due, "", false, d.ErrInvalid
		}
		due = *v.DueAt
		key = fmt.Sprintf("custom:%d", due.UnixMilli())
	case "commitment_before":
		if v.CommitmentID == nil || v.OffsetMinutes == nil {
			return due, "", false, d.ErrInvalid
		}
		c, e := loadCommit(ctx, tx, *v.CommitmentID)
		if e != nil {
			return due, "", false, e
		}
		if c.Status != "committed" || !now.Before(c.End) {
			return due, "", false, nil
		}
		due = c.Start.Add(-time.Duration(*v.OffsetMinutes) * time.Minute)
		key = fmt.Sprintf("commitment:%s:%d", c.ID.String(), due.UnixMilli())
	default:
		return due, "", false, d.ErrInvalid
	}
	if !d.ValidTime(due) {
		return time.Time{}, "", false, nil
	}
	return due.UTC(), key, true, nil
}
func ensureInstance(ctx context.Context, tx *sql.Tx, now time.Time, v d.ReminderRule, due time.Time, key string, level int) (int, error) {
	row := tx.QueryRowContext(ctx, "SELECT "+reminderCols+" FROM reminder_instances WHERE rule_id=? AND occurrence_key=? AND escalation_level=?", v.ID.Bytes(), key, level)
	old, e := scanReminder(row)
	if e == nil {
		// Re-enable a previously cancelled but never delivered occurrence only.
		if old.Status == "cancelled" && old.Delivered == nil && d.IsOneOf(old.LastError, "rule_disabled", "superseded_occurrence", "task_or_schedule_closed") {
			if e = affected(tx.ExecContext(ctx, `UPDATE reminder_instances SET status='pending',rule_revision=?,available_at_ms=?,resolved_at_ms=NULL,last_error=NULL,registered_at_ms=NULL,attempt_count=0,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, v.Revision, quietAvailable(due, v).UnixMilli(), now.UnixMilli(), old.ID.Bytes(), old.Revision)); e != nil {
				return 0, e
			}
			return 1, event(ctx, tx, "reminder", old.ID, "reminder_reactivated", old.Revision+1, now, map[string]string{"occurrence": key})
		}
		return 0, nil
	}
	if e != d.ErrNotFound {
		return 0, e
	}
	rid, e := id.NewUUIDv7At(now)
	if e != nil {
		return 0, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO reminder_instances(id,rule_id,task_id,occurrence_key,rule_revision,due_at_ms,available_at_ms,status,escalation_level,created_at_ms,updated_at_ms,revision) VALUES(?,?,?,?,?,?,?,'pending',?,?,?,1)`, rid.Bytes(), v.ID.Bytes(), v.TaskID.Bytes(), key, v.Revision, due.UnixMilli(), quietAvailable(due, v).UnixMilli(), level, now.UnixMilli(), now.UnixMilli())
	if e != nil {
		return 0, e
	}
	return 1, event(ctx, tx, "reminder", rid, "reminder_scheduled", 1, now, map[string]any{"occurrence": key, "due": due, "escalation": level})
}
func reconcileRule(ctx context.Context, tx *sql.Tx, now time.Time, v d.ReminderRule, t taskState) (int, error) {
	due, key, valid, e := ruleDue(ctx, tx, now, v, t)
	if e != nil {
		return 0, e
	}
	if !valid {
		return cancelPending(ctx, tx, now, v.ID, "", "task_or_schedule_closed")
	}
	n, e := cancelPending(ctx, tx, now, v.ID, key, "superseded_occurrence")
	if e != nil {
		return 0, e
	}
	k, e := ensureInstance(ctx, tx, now, v, due, key, 0)
	if e != nil {
		return 0, e
	}
	n += k
	if v.MaxEscalations > 0 && v.EscalationMinutes != nil {
		closed, e := exists(ctx, tx, `SELECT 1 FROM reminder_instances WHERE rule_id=? AND occurrence_key=? AND status IN ('acknowledged','dismissed') LIMIT 1`, v.ID.Bytes(), key)
		if e != nil {
			return 0, e
		}
		if closed {
			return n, nil
		}
		delivered, e := listReminders(ctx, tx, "WHERE rule_id=? AND occurrence_key=? AND status='delivered' AND escalation_level<? ORDER BY escalation_level DESC LIMIT 1", v.ID.Bytes(), key, v.MaxEscalations)
		if e != nil {
			return 0, e
		}
		if len(delivered) == 1 && delivered[0].Delivered != nil {
			next := delivered[0].Delivered.Add(time.Duration(*v.EscalationMinutes) * time.Minute)
			if !now.Before(next) {
				k, e := ensureInstance(ctx, tx, now, v, next, key, delivered[0].Escalation+1)
				if e != nil {
					return 0, e
				}
				n += k
			}
		}
	}
	return n, nil
}
func retryReminder(ctx context.Context, tx *sql.Tx, now time.Time, v d.Reminder, rule d.ReminderRule, msg string) error {
	status := "retry"
	var resolved any
	available := quietAvailable(now.Add(time.Minute), rule)
	if available.Before(v.Due) {
		available = v.Due
	}
	if v.Attempts > rule.MaxRetries {
		status = "failed"
		resolved = now.UnixMilli()
	}
	if e := affected(tx.ExecContext(ctx, `UPDATE reminder_instances SET status=?,lease_token=NULL,lease_expires_at_ms=NULL,available_at_ms=?,resolved_at_ms=?,last_error=?,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, status, available.UnixMilli(), resolved, msg, now.UnixMilli(), v.ID.Bytes(), v.Revision)); e != nil {
		return e
	}
	return event(ctx, tx, "reminder", v.ID, "reminder_"+status, v.Revision+1, now, map[string]string{"reason": msg})
}
func (r *Repository) ReconcileReminders(ctx context.Context, zone string) (count int, err error) {
	if _, e := d.Zone(zone); e != nil {
		return 0, e
	}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		keys, e := readIDs(ctx, tx, `SELECT id FROM tasks WHERE parent_task_id IS NULL AND deleted_at_ms IS NULL AND status NOT IN ('completed','cancelled') AND deadline_kind IS NOT NULL AND (due_at_ms IS NOT NULL OR due_date IS NOT NULL) ORDER BY id`)
		if e != nil {
			return e
		}
		for _, key := range keys {
			z := zone
			var ownZone string
			e = tx.QueryRowContext(ctx, `SELECT timezone FROM ai_objective_drafts WHERE id=? AND status='approved'`, key.Bytes()).Scan(&ownZone)
			if e == nil {
				if _, e := d.Zone(ownZone); e == nil {
					z = ownZone
				}
			} else if e != sql.ErrNoRows {
				return e
			}
			for _, kind := range []string{"deadline_before", "deadline_after"} {
				old, e := listRules(ctx, tx, "WHERE task_id=? AND kind=?", key.Bytes(), kind)
				if e != nil {
					return e
				}
				if len(old) == 0 {
					_, e = insertRule(ctx, tx, now, d.ReminderRuleCommand{TaskID: key, Kind: kind, Zone: z, MaxRetries: 3})
					if e != nil {
						return e
					}
					count++
				} else if old[0].Zone != z {
					if e = affected(tx.ExecContext(ctx, `UPDATE reminder_rules SET time_zone=?,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, z, now.UnixMilli(), old[0].ID.Bytes(), old[0].Revision)); e != nil {
						return e
					}
					count++
					if e = event(ctx, tx, "reminder_rule", old[0].ID, "reminder_zone_changed", old[0].Revision+1, now, map[string]string{"zone": z}); e != nil {
						return e
					}
				}
			}
		}
		rules, e := listRules(ctx, tx, "ORDER BY id")
		if e != nil {
			return e
		}
		for _, v := range rules {
			t, e := task(ctx, tx, v.TaskID)
			if e != nil {
				return e
			}
			n, e := reconcileRule(ctx, tx, now, v, t)
			if e != nil {
				return e
			}
			count += n
		}
		expired, e := listReminders(ctx, tx, "WHERE status='leased' AND lease_expires_at_ms<=? ORDER BY id", now.UnixMilli())
		if e != nil {
			return e
		}
		for _, v := range expired {
			rule, e := readRule(ctx, tx, v.RuleID)
			if e != nil {
				return e
			}
			if e = retryReminder(ctx, tx, now, v, rule, "delivery_lease_expired"); e != nil {
				return e
			}
			count++
		}
		return nil
	})
	return
}
func (r *Repository) ClaimReminders(ctx context.Context, through time.Time, limit int) (out []d.Reminder, err error) {
	if e := validLimit(limit); e != nil {
		return nil, e
	}
	out = []d.Reminder{}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		if !d.ValidTime(through) || through.Before(now.Add(-time.Minute)) || through.After(now.AddDate(0, 0, 7)) {
			return d.ErrInvalid
		}
		if through.Before(now) {
			through = now
		}
		due, e := listReminders(ctx, tx, `WHERE status IN ('pending','retry','snoozed') AND available_at_ms<=? ORDER BY available_at_ms,id LIMIT ?`, through.UnixMilli(), limit)
		if e != nil {
			return e
		}
		for _, v := range due {
			rule, e := readRule(ctx, tx, v.RuleID)
			if e != nil {
				return e
			}
			t, e := task(ctx, tx, v.TaskID)
			if e != nil {
				return e
			}
			_, key, valid, e := ruleDue(ctx, tx, now, rule, t)
			if e != nil {
				return e
			}
			if !valid || key != v.OccurrenceKey {
				continue
			}
			token, e := id.NewUUIDv7At(now)
			if e != nil {
				return e
			}
			if e = affected(tx.ExecContext(ctx, `UPDATE reminder_instances SET status='leased',lease_token=?,lease_expires_at_ms=?,attempt_count=attempt_count+1,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, token.Bytes(), now.Add(d.ReminderLease).UnixMilli(), now.UnixMilli(), v.ID.Bytes(), v.Revision)); e != nil {
				return e
			}
			fresh, e := loadReminder(ctx, tx, v.ID)
			if e != nil {
				return e
			}
			out = append(out, fresh)
			if e = event(ctx, tx, "reminder", v.ID, "reminder_claimed", fresh.Revision, now, map[string]int{"attempt": fresh.Attempts}); e != nil {
				return e
			}
		}
		return nil
	})
	return
}
func (r *Repository) ChangeReminder(ctx context.Context, c d.ReminderCommand) (out d.Reminder, err error) {
	if !d.IsOneOf(c.Action, "registered", "delivered", "retry", "snooze", "acknowledge", "dismiss") {
		return out, d.ErrInvalid
	}
	err = r.tx(ctx, func(tx *sql.Tx, now time.Time) error {
		v, e := loadReminder(ctx, tx, c.ID)
		if e != nil {
			return e
		}
		if v.Revision != c.Revision {
			return d.ErrStale
		}
		rule, e := readRule(ctx, tx, v.RuleID)
		if e != nil {
			return e
		}
		if now.Before(v.Updated) || d.IsOneOf(v.Status, "acknowledged", "dismissed", "cancelled", "failed") {
			return d.ErrState
		}
		if v.Status == "leased" && (c.Token == nil || v.LeaseToken == nil || *c.Token != *v.LeaseToken || v.LeaseExpires == nil || !now.Before(*v.LeaseExpires)) {
			return d.ErrLease
		}
		if d.IsOneOf(c.Action, "registered", "delivered", "retry") {
			t, e := task(ctx, tx, v.TaskID)
			if e != nil {
				return e
			}
			_, key, valid, e := ruleDue(ctx, tx, now, rule, t)
			if e != nil {
				return e
			}
			if !valid || key != v.OccurrenceKey {
				return d.ErrState
			}
		}
		var registered, delivered, resolved any = argTime(v.Registered), argTime(v.Delivered), nil
		status := v.Status
		available := v.Available
		switch c.Action {
		case "registered":
			if v.Status != "leased" {
				return d.ErrState
			}
			status = "registered"
			registered = now.UnixMilli()
		case "delivered":
			if !d.IsOneOf(v.Status, "leased", "registered") || now.Before(v.Available) {
				return d.ErrState
			}
			status = "delivered"
			delivered = now.UnixMilli()
		case "retry":
			if !d.IsOneOf(v.Status, "leased", "registered") || !d.Text(c.Error, 1000, true) {
				return d.ErrInvalid
			}
			if e = retryReminder(ctx, tx, now, v, rule, c.Error); e != nil {
				return e
			}
			out, e = loadReminder(ctx, tx, v.ID)
			return e
		case "snooze":
			if c.Until == nil || !d.ValidTime(*c.Until) || !c.Until.After(now) || c.Until.Before(v.Due) || !d.IsOneOf(v.Status, "delivered", "registered", "pending", "retry", "snoozed") {
				return d.ErrInvalid
			}
			status = "snoozed"
			available = quietAvailable(*c.Until, rule)
			registered = nil
		case "acknowledge":
			if v.Status != "delivered" {
				return d.ErrState
			}
			status = "acknowledged"
			resolved = now.UnixMilli()
		case "dismiss":
			if !d.IsOneOf(v.Status, "delivered", "registered", "pending", "retry", "snoozed") {
				return d.ErrState
			}
			status = "dismissed"
			resolved = now.UnixMilli()
		}
		if e = affected(tx.ExecContext(ctx, `UPDATE reminder_instances SET status=?,available_at_ms=?,lease_token=NULL,lease_expires_at_ms=NULL,registered_at_ms=?,delivered_at_ms=?,resolved_at_ms=?,last_error=NULL,updated_at_ms=?,revision=revision+1 WHERE id=? AND revision=?`, status, available.UnixMilli(), registered, delivered, resolved, now.UnixMilli(), v.ID.Bytes(), v.Revision)); e != nil {
			return e
		}
		out, e = loadReminder(ctx, tx, v.ID)
		if e != nil {
			return e
		}
		if e = event(ctx, tx, "reminder", v.ID, "reminder_"+c.Action, out.Revision, now, map[string]string{"status": status}); e != nil {
			return e
		}
		if d.IsOneOf(status, "acknowledged", "dismissed") {
			siblings, e := listReminders(ctx, tx, "WHERE rule_id=? AND occurrence_key=? AND id<>? AND status IN "+pendingStates, v.RuleID.Bytes(), v.OccurrenceKey, v.ID.Bytes())
			if e != nil {
				return e
			}
			for _, s := range siblings {
				if e = affected(tx.ExecContext(ctx, `UPDATE reminder_instances SET status='cancelled',lease_token=NULL,lease_expires_at_ms=NULL,resolved_at_ms=?,updated_at_ms=?,last_error='occurrence_resolved',revision=revision+1 WHERE id=? AND revision=?`, now.UnixMilli(), now.UnixMilli(), s.ID.Bytes(), s.Revision)); e != nil {
					return e
				}
				if e = event(ctx, tx, "reminder", s.ID, "reminder_cancelled", s.Revision+1, now, map[string]string{"reason": "occurrence_resolved"}); e != nil {
					return e
				}
			}
		}
		return nil
	})
	return
}
