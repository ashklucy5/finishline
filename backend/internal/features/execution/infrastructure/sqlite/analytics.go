package sqlite

import (
	"context"
	"database/sql"
	"sort"
	"strings"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Analytics reads all facts from one SQLite snapshot.
// It never reconciles execution records, infers unobserved effort,
// or reads the event log.
func (r *Repository) Analytics(
	ctx context.Context,
	q execution.AnalyticsQuery,
) (execution.AnalyticsSnapshot, error) {
	if ctx == nil {
		return execution.AnalyticsSnapshot{}, execution.ErrInvalid
	}

	tx, err := r.reader.BeginTx(ctx, &sql.TxOptions{
		ReadOnly: true,
	})
	if err != nil {
		return execution.AnalyticsSnapshot{}, err
	}
	defer tx.Rollback()

	// Establish the WAL read snapshot before sampling the reporting clock.
	var marker int
	if err := tx.QueryRowContext(
		ctx,
		"SELECT 1 FROM sqlite_schema LIMIT 1",
	).Scan(&marker); err != nil {
		return execution.AnalyticsSnapshot{}, err
	}

	out, err := execution.NewAnalyticsSnapshot(q, r.now())
	if err != nil {
		return execution.AnalyticsSnapshot{}, err
	}

	if out.Query.ProjectID != nil {
		var found int

		err = tx.QueryRowContext(
			ctx,
			"SELECT 1 FROM projects WHERE id=?",
			out.Query.ProjectID.Bytes(),
		).Scan(&found)

		if err == sql.ErrNoRows {
			return execution.AnalyticsSnapshot{}, execution.ErrNotFound
		}
		if err != nil {
			return execution.AnalyticsSnapshot{}, err
		}
	}

	// At most 90 civil-day boundaries.
	// No SQL date conversions or fixed 24h assumptions.
	values := make([]string, len(out.Days))
	args := make([]any, 0, len(values)*3+4)

	for i, day := range out.Days {
		values[i] = "(?,?,?)"

		args = append(
			args,
			i,
			day.Start.UnixMilli(),
			day.End.UnixMilli(),
		)
	}

	args = append(
		args,
		out.AsOf.UnixMilli(),
		argID(out.Query.ProjectID),
		out.Days[0].Start.UnixMilli(),
		out.Days[len(out.Days)-1].End.UnixMilli(),
	)

	prefix := "WITH days(n,lo,hi) AS (VALUES " +
		strings.Join(values, ",") +
		"), bounds(as_of,project_id,lo,hi) AS (VALUES (?,?,?,?)) "

	tasks := map[id.UUID]execution.TaskExecutionEvidence{}

	// Working intervals are clipped to the local-day boundary and the
	// observation clock. Pauses and unobserved crash downtime are excluded.
	err = analyticsRows(ctx, tx, prefix+`
		, segments AS MATERIALIZED (
		    SELECT g.started_at_ms AS start_ms,
		           MIN(g.observed_through_ms,b.as_of) AS end_ms
		    FROM bounds b
		    JOIN focus_segments g
		      ON g.started_at_ms<MIN(b.hi,b.as_of)
		     AND g.observed_through_ms>b.lo
		     AND g.observed_through_ms>g.started_at_ms
		    JOIN focus_sessions f ON f.id=g.session_id
		    JOIN tasks t ON t.id=f.task_id
		    WHERE b.as_of>b.lo
		      AND (b.project_id IS NULL OR t.project_id=b.project_id)
		)
		SELECT d.n,
		       SUM(MIN(g.end_ms,d.hi)-MAX(g.start_ms,d.lo))
		FROM segments g
		JOIN days d
		  ON g.start_ms<d.hi AND g.end_ms>d.lo
		GROUP BY d.n
	`, args, func(rows *sql.Rows) error {
		var day int
		var value int64

		if err := rows.Scan(&day, &value); err != nil {
			return err
		}

		out.Days[day].Metrics.ObservedFocusMillis = value
		return nil
	})
	if err != nil {
		return execution.AnalyticsSnapshot{}, err
	}

	// Only the latest explicit review is used.
	// End-day attribution avoids inventing a distribution of
	// confirmed effort across midnight.
	err = analyticsRows(ctx, tx, prefix+`
		, sessions AS MATERIALIZED (
		    SELECT f.id,f.task_id,f.status,f.ended_at_ms
		    FROM bounds b
		    JOIN focus_sessions f
		      ON f.ended_at_ms>=b.lo
		     AND f.ended_at_ms<b.hi
		     AND f.ended_at_ms<=b.as_of
		     AND f.status IN ('ended','interrupted')
		)
		SELECT d.n,t.id,t.title,
		       (t.deleted_at_ms IS NULL
		        AND t.status IN ('ready','in_progress','on_hold')),
		       COUNT(*),
		       SUM(CASE WHEN f.status='interrupted' THEN 1 ELSE 0 END),
		       COUNT(v.version),
		       COALESCE(SUM(v.confirmed_effort_ms),0),
		       SUM(CASE WHEN v.outcome='blocked' THEN 1 ELSE 0 END)
		FROM days d
		CROSS JOIN bounds b
		JOIN sessions f
		  ON f.ended_at_ms>=d.lo AND f.ended_at_ms<d.hi
		JOIN tasks t ON t.id=f.task_id
		LEFT JOIN focus_session_reviews v
		  ON v.session_id=f.id
		 AND v.version=(
		     SELECT MAX(x.version)
		     FROM focus_session_reviews x
		     WHERE x.session_id=f.id
		       AND x.reviewed_at_ms<=b.as_of
		 )
		WHERE b.project_id IS NULL OR t.project_id=b.project_id
		GROUP BY d.n,t.id,t.title,t.deleted_at_ms,t.status
	`, args, func(rows *sql.Rows) error {
		var day int
		var raw []byte
		var title string
		var active bool
		var m execution.ExecutionMetrics

		if err := rows.Scan(
			&day,
			&raw,
			&title,
			&active,
			&m.EndedSessions,
			&m.InterruptedSessions,
			&m.ReviewedSessions,
			&m.ConfirmedSessionMillis,
			&m.BlockedSessions,
		); err != nil {
			return err
		}

		out.Days[day].Metrics.Add(m)

		if active && m.BlockedSessions > 0 {
			key, err := uid(raw)
			if err != nil {
				return err
			}

			v := tasks[key]
			v.TaskID = key
			v.Title = title
			v.BlockedSessions += m.BlockedSessions
			tasks[key] = v
		}

		return nil
	})
	if err != nil {
		return execution.AnalyticsSnapshot{}, err
	}

	// Group by promised end date, including only commitments already due.
	// An overdue but unresolved record is NOT classified as missed.
	err = analyticsRows(ctx, tx, prefix+`
		SELECT d.n,t.id,t.title,
		       (t.deleted_at_ms IS NULL
		        AND t.status IN ('ready','in_progress','on_hold')),
		       COUNT(*),
		       SUM(CASE WHEN c.status='fulfilled' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN c.status='missed' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN c.status='postponed' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN c.status='cancelled' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN c.status='committed' THEN 1 ELSE 0 END),
		       SUM(
		           CASE WHEN c.status IN ('missed','postponed')
		             AND c.resolved_at_ms > COALESCE(
		                 (
		                     SELECT MAX(a.reviewed_at_ms)
		                     FROM accountability_reviews a
		                     WHERE a.task_id=c.task_id
		                       AND a.reviewed_at_ms<=b.as_of
		                 ),
		                 -1
		             )
		           THEN 1 ELSE 0 END
		       )
		FROM days d
		CROSS JOIN bounds b
		JOIN commitments c
		  ON c.end_at_ms>=d.lo
		 AND c.end_at_ms<d.hi
		 AND c.end_at_ms<=b.as_of
		 AND c.created_at_ms<=b.as_of
		 AND c.status IN (
		     'committed','fulfilled','missed','postponed','cancelled'
		 )
		JOIN tasks t ON t.id=c.task_id
		WHERE b.project_id IS NULL OR t.project_id=b.project_id
		GROUP BY d.n,t.id,t.title,t.deleted_at_ms,t.status
	`, args, func(rows *sql.Rows) error {
		var day int
		var raw []byte
		var title string
		var active bool
		var setbacks int64
		var m execution.ExecutionMetrics

		if err := rows.Scan(
			&day,
			&raw,
			&title,
			&active,
			&m.CommitmentsDue,
			&m.Fulfilled,
			&m.Missed,
			&m.Postponed,
			&m.Cancelled,
			&m.OverdueOpen,
			&setbacks,
		); err != nil {
			return err
		}

		out.Days[day].Metrics.Add(m)

		if active && m.Missed+m.Postponed > 0 {
			key, err := uid(raw)
			if err != nil {
				return err
			}

			v := tasks[key]
			v.TaskID = key
			v.Title = title
			v.Missed += m.Missed
			v.Postponed += m.Postponed
			v.SetbacksAfterLastReview += setbacks
			tasks[key] = v
		}

		return nil
	})
	if err != nil {
		return execution.AnalyticsSnapshot{}, err
	}

	for _, task := range tasks {
		out.Tasks = append(out.Tasks, task)
	}

	sort.Slice(out.Tasks, func(i, j int) bool {
		return out.Tasks[i].TaskID.String() <
			out.Tasks[j].TaskID.String()
	})

	if err := tx.Commit(); err != nil {
		return execution.AnalyticsSnapshot{}, err
	}

	return out, nil
}

func analyticsRows(
	ctx context.Context,
	tx *sql.Tx,
	query string,
	args []any,
	scan func(*sql.Rows) error,
) error {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}

	return rows.Err()
}
