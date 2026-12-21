package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/execution/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"time"
)

type Repository struct {
	writer, reader *sql.DB
	clock          clock.Clock
}

var _ ports.Repository = (*Repository)(nil)

func NewRepository(w, r *sql.DB, c clock.Clock) (*Repository, error) {
	if w == nil || r == nil || c == nil {
		return nil, d.ErrInvalid
	}
	return &Repository{w, r, c}, nil
}
func (r *Repository) now() time.Time { return time.UnixMilli(r.clock.Now().UnixMilli()).UTC() }
func (r *Repository) tx(ctx context.Context, f func(*sql.Tx, time.Time) error) error {
	if ctx == nil {
		return d.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	t, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer t.Rollback()
	if err = f(t, r.now()); err != nil {
		return err
	}
	return t.Commit()
}

type scanner interface{ Scan(...any) error }
type queries interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func uid(b []byte) (id.UUID, error) {
	var v id.UUID
	if len(b) != 16 {
		return v, d.ErrInvalid
	}
	copy(v[:], b)
	if v.IsZero() {
		return v, d.ErrInvalid
	}
	return v, nil
}
func nullableID(b []byte) (*id.UUID, error) {
	if len(b) == 0 {
		return nil, nil
	}
	v, err := uid(b)
	return &v, err
}
func argID(v *id.UUID) any {
	if v == nil {
		return nil
	}
	return v.Bytes()
}
func timeAt(v int64) time.Time { return time.UnixMilli(v).UTC() }
func timePtr(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}
	t := timeAt(v.Int64)
	return &t
}
func intPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}
func argTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UnixMilli()
}
func optionalText(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func fetchErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return d.ErrNotFound
	}
	return err
}
func affected(v sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := v.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return d.ErrStale
	}
	return nil
}
func exists(ctx context.Context, q queries, query string, args ...any) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, query, args...).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
func event(ctx context.Context, tx *sql.Tx, kind string, key id.UUID, typ string, rev int64, at time.Time, payload any) error {
	eid, err := id.NewUUIDv7At(at)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO domain_events(id,aggregate_type,aggregate_id,event_type,event_version,source_revision,payload_json,occurred_at_ms) VALUES(?,?,?,?,1,?,?,?)`, eid.Bytes(), kind, key.Bytes(), typ, rev, string(raw), at.UnixMilli())
	return err
}

type taskState struct {
	status, typ           string
	revision              int64
	project, area, parent *id.UUID
	archived              bool
	deadlineKind, dueDate string
	dueAt                 *time.Time
}

func task(ctx context.Context, q queries, key id.UUID) (taskState, error) {
	var s taskState
	var p, a, parent []byte
	var deleted, due sql.NullInt64
	var k, date sql.NullString
	err := q.QueryRowContext(ctx, `SELECT status,task_type,revision,project_id,life_area_id,parent_task_id,deleted_at_ms,deadline_kind,due_at_ms,due_date FROM tasks WHERE id=?`, key.Bytes()).Scan(&s.status, &s.typ, &s.revision, &p, &a, &parent, &deleted, &k, &due, &date)
	if err != nil {
		return s, fetchErr(err)
	}
	if s.project, err = nullableID(p); err != nil {
		return s, err
	}
	if s.area, err = nullableID(a); err != nil {
		return s, err
	}
	if s.parent, err = nullableID(parent); err != nil {
		return s, err
	}
	s.archived = deleted.Valid
	s.deadlineKind = k.String
	s.dueDate = date.String
	s.dueAt = timePtr(due)
	return s, nil
}
func executable(t taskState) bool { return !t.archived && d.IsOneOf(t.status, "ready", "in_progress") }
func openTask(t taskState) bool   { return !t.archived && !d.IsOneOf(t.status, "completed", "cancelled") }
func requireTask(t taskState, rev int64) error {
	if rev < 1 || t.revision != rev {
		return d.ErrStale
	}
	if !executable(t) {
		return d.ErrState
	}
	return nil
}
func validLimit(n int) error {
	if n < 1 || n > d.PageLimit {
		return d.ErrInvalid
	}
	return nil
}
func readIDs(ctx context.Context, q queries, query string, args ...any) ([]id.UUID, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []id.UUID{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		v, err := uid(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
