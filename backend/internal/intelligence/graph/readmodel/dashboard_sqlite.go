package readmodel

import (
	"context"
	"database/sql"
	"strings"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var _ DashboardRepository = (*SQLiteRepository)(nil)

// LoadDashboardSource uses a consistent read transaction and a fixed
// number of SQL statements. It never replays the event history or
// changes canonical records.
func (r *SQLiteRepository) LoadDashboardSource(
	ctx context.Context,
	query DashboardQuery,
) (DashboardSource, error) {
	if err := validateGraphContext(ctx); err != nil {
		return DashboardSource{}, err
	}

	q, err := query.Normalize()
	if err != nil {
		return DashboardSource{}, err
	}

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return DashboardSource{}, err
	}
	defer tx.Rollback()

	var marker int
	if err := tx.QueryRowContext(
		ctx,
		"SELECT 1 FROM sqlite_schema LIMIT 1",
	).Scan(&marker); err != nil {
		return DashboardSource{}, err
	}

	now := time.Now().UTC().Truncate(time.Millisecond)

	out := DashboardSource{
		Query:           q,
		AsOf:            now,
		LookbackStart:   now.Add(-time.Duration(q.LookbackDays) * 24 * time.Hour),
		CapacityThrough: now.Add(time.Duration(q.HorizonDays) * 24 * time.Hour),
		Projects:        []DashboardProject{},
	}

	var scope any
	if q.ProjectID != nil {
		scope = q.ProjectID.Bytes()
	}

	where := ` WHERE deleted_at_ms IS NULL
		AND ((? IS NULL AND status IN ('planning','active','on_hold'))
		     OR id=?)`

	if err := tx.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM projects"+where,
		scope,
		scope,
	).Scan(&out.TotalProjects); err != nil {
		return DashboardSource{}, err
	}

	if q.ProjectID != nil && out.TotalProjects == 0 {
		return DashboardSource{}, ErrProjectNotFound
	}

	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(status='ready'),0),
		       COALESCE(SUM(status='in_progress'),0),
		       COALESCE(SUM(status='on_hold'),0),
		       COALESCE(SUM(status='completed'),0),
		       COALESCE(SUM(status='cancelled'),0),
		       COALESCE(SUM(
		           project_id IS NULL
		           AND status IN ('ready','in_progress','on_hold')
		       ),0)
		FROM tasks
		WHERE deleted_at_ms IS NULL
	`).Scan(
		&out.Tasks.Ready,
		&out.Tasks.InProgress,
		&out.Tasks.OnHold,
		&out.Tasks.Completed,
		&out.Tasks.Cancelled,
		&out.Tasks.StandaloneOpen,
	); err != nil {
		return DashboardSource{}, err
	}

	if err := tx.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM capture_items WHERE status='inbox'",
	).Scan(&out.Inbox); err != nil {
		return DashboardSource{}, err
	}

	var focus DashboardFocus
	var rawSession, rawFocusTask []byte
	var expires int64

	err = tx.QueryRowContext(ctx, `
		SELECT id,task_id,status,lease_expires_at_ms
		FROM focus_sessions
		WHERE active_slot=1
	`).Scan(
		&rawSession,
		&rawFocusTask,
		&focus.Status,
		&expires,
	)

	if err != nil && err != sql.ErrNoRows {
		return DashboardSource{}, err
	}

	if err == nil {
		focus.SessionID, err = decodeGraphUUID(rawSession)
		if err != nil {
			return DashboardSource{}, err
		}

		focus.TaskID, err = decodeGraphUUID(rawFocusTask)
		if err != nil {
			return DashboardSource{}, err
		}

		focus.LeaseExpiresAt = time.UnixMilli(expires).UTC()
		out.ActiveFocus = &focus
	}

	positions := map[id.UUID]int{}
	var projectArgs []any

	err = dashboardRows(ctx, tx, `
		SELECT id,title,status,priority,timezone,
		       start_date,target_date,revision,graph_revision,
		       (
		           SELECT COUNT(*) FROM milestones m
		           WHERE m.project_id=projects.id
		             AND m.deleted_at_ms IS NULL
		             AND m.status IN ('planned','in_progress')
		       ),
		       (
		           SELECT COUNT(*) FROM milestones m
		           WHERE m.project_id=projects.id
		             AND m.deleted_at_ms IS NULL
		             AND m.status IN ('planned','in_progress')
		             AND m.target_at_ms<=?
		       ),
		       (
		           SELECT COUNT(*) FROM milestones m
		           WHERE m.project_id=projects.id
		             AND m.deleted_at_ms IS NULL
		             AND m.status='missed'
		       ),
		       (
		           SELECT COUNT(*) FROM deliverables d
		           WHERE d.project_id=projects.id
		             AND d.deleted_at_ms IS NULL
		             AND d.status IN ('planned','in_progress')
		       ),
		       (
		           SELECT COUNT(*) FROM deliverables d
		           WHERE d.project_id=projects.id
		             AND d.deleted_at_ms IS NULL
		             AND d.status='rejected'
		       )
		FROM projects
	`+where+" ORDER BY priority,id LIMIT ?",
		[]any{now.UnixMilli(), scope, scope, q.Limit},
		func(rows *sql.Rows) error {
			var p DashboardProject
			var raw []byte
			var start, target sql.NullString

			if err := rows.Scan(
				&raw,
				&p.Project.Title,
				&p.Project.Status,
				&p.Project.Priority,
				&p.Project.Timezone,
				&start,
				&target,
				&p.Project.Revision,
				&p.GraphRevision,
				&p.Outcomes.OpenMilestones,
				&p.Outcomes.OverdueMilestones,
				&p.Outcomes.MissedMilestones,
				&p.Outcomes.PendingDeliverables,
				&p.Outcomes.RejectedDeliverables,
			); err != nil {
				return err
			}

			key, err := decodeGraphUUID(raw)
			if err != nil {
				return err
			}

			p.Project.ID = key
			p.Project.StartDate = dashboardString(start)
			p.Project.TargetDate = dashboardString(target)
			p.Tasks = []DashboardTask{}
			p.Dependencies = []DependencyEdge{}

			positions[key] = len(out.Projects)
			out.Projects = append(out.Projects, p)
			projectArgs = append(projectArgs, key.Bytes())

			return nil
		},
	)
	if err != nil {
		return DashboardSource{}, err
	}

	if len(projectArgs) > 0 {
		marks := strings.TrimSuffix(
			strings.Repeat("?,", len(projectArgs)),
			",",
		)

		args := []any{
			out.LookbackStart.UnixMilli(),
			now.UnixMilli(),
		}
		args = append(args, projectArgs...)

		// Never silently fall back to an older review.
		// A newer execution record or Task edit can invalidate
		// previously supplied remaining-effort evidence.
		err = dashboardRows(ctx, tx, `
			WITH bounds(lo,hi) AS (VALUES (?,?))
			SELECT t.project_id,t.id,t.parent_task_id,
			       t.title,t.status,t.task_type,t.priority,
			       t.estimate_minutes,t.deadline_kind,t.due_at_ms,
			       t.due_date,t.flexible_until_ms,t.revision,
			       EXISTS(
			           SELECT 1 FROM tasks child
			           WHERE child.parent_task_id=t.id
			             AND child.deleted_at_ms IS NULL
			       ),
			       (
			           f.id IS NOT NULL OR EXISTS(
			               SELECT 1 FROM commitments c
			               WHERE c.task_id=t.id
			                 AND c.status<>'committed'
			           )
			       ),
			       CASE WHEN f.status IN ('ended','interrupted')
			         AND v.remaining_minutes IS NOT NULL
			         AND v.reviewed_at_ms>=t.updated_at_ms
			         AND v.reviewed_at_ms<=b.hi
			         AND (
			             SELECT COUNT(*) FROM focus_sessions x
			             WHERE x.task_id=t.id
			               AND x.started_at_ms=f.started_at_ms
			         )=1
			         AND NOT EXISTS(
			             SELECT 1 FROM commitments c
			             WHERE c.task_id=t.id
			               AND c.resolved_at_ms>v.reviewed_at_ms
			         )
			         THEN v.remaining_minutes ELSE NULL END,
			       (
			           SELECT COUNT(*) FROM commitments c
			           WHERE c.task_id=t.id
			             AND c.status IN ('missed','postponed')
			             AND c.end_at_ms>=b.lo
			             AND c.end_at_ms<=b.hi
			             AND c.resolved_at_ms<=b.hi
			             AND c.resolved_at_ms>COALESCE(
			                 (
			                     SELECT MAX(a.reviewed_at_ms)
			                     FROM accountability_reviews a
			                     WHERE a.task_id=t.id
			                       AND a.reviewed_at_ms<=b.hi
			                 ),-1
			             )
			       ),
			       (
			           SELECT COUNT(*) FROM focus_sessions s
			           JOIN focus_session_reviews k
			             ON k.session_id=s.id
			            AND k.version=(
			                SELECT MAX(z.version)
			                FROM focus_session_reviews z
			                WHERE z.session_id=s.id
			                  AND z.reviewed_at_ms<=b.hi
			            )
			           WHERE s.task_id=t.id
			             AND s.ended_at_ms>=b.lo
			             AND s.ended_at_ms<=b.hi
			             AND k.outcome='blocked'
			       ),
			       (
			           SELECT COUNT(*) FROM focus_sessions s
			           WHERE s.task_id=t.id
			             AND s.ended_at_ms>=b.lo
			             AND s.ended_at_ms<=b.hi
			             AND NOT EXISTS(
			                 SELECT 1 FROM focus_session_reviews k
			                 WHERE k.session_id=s.id
			                   AND k.reviewed_at_ms<=b.hi
			             )
			       ),
			       (
			           SELECT COUNT(*) FROM commitments c
			           WHERE c.task_id=t.id
			             AND c.status='committed'
			             AND c.end_at_ms<=b.hi
			       )
			FROM tasks t
			CROSS JOIN bounds b
			LEFT JOIN focus_sessions f ON f.id=(
			    SELECT x.id FROM focus_sessions x
			    WHERE x.task_id=t.id
			    ORDER BY x.started_at_ms DESC,x.id DESC
			    LIMIT 1
			)
			LEFT JOIN focus_session_reviews v
			  ON v.session_id=f.id
			 AND v.version=(
			     SELECT MAX(x.version)
			     FROM focus_session_reviews x
			     WHERE x.session_id=f.id
			 )
			WHERE t.deleted_at_ms IS NULL
			  AND t.project_id IN (`+marks+`)
			ORDER BY t.project_id,t.id
		`, args, func(rows *sql.Rows) error {
			var t DashboardTask
			var rawProject, rawTask, rawParent []byte
			var estimate, due, flexible, remaining sql.NullInt64
			var date sql.NullString

			if err := rows.Scan(
				&rawProject,
				&rawTask,
				&rawParent,
				&t.Title,
				&t.Status,
				&t.TaskType,
				&t.Priority,
				&estimate,
				&t.DeadlineKind,
				&due,
				&date,
				&flexible,
				&t.Revision,
				&t.HasChildren,
				&t.HadExecution,
				&remaining,
				&t.Setbacks,
				&t.BlockedReviews,
				&t.UnreviewedSessions,
				&t.OverdueCommitments,
			); err != nil {
				return err
			}

			project, err := decodeGraphUUID(rawProject)
			if err != nil {
				return err
			}

			t.ID, err = decodeGraphUUID(rawTask)
			if err != nil {
				return err
			}

			if len(rawParent) > 0 {
				parent, err := decodeGraphUUID(rawParent)
				if err != nil {
					return err
				}
				t.ParentTaskID = &parent
			}

			t.GraphState, err = graphStateFromTaskStatus(t.Status)
			if err != nil {
				return err
			}

			t.EstimateMinutes = dashboardInt(estimate)
			t.DueAtMillis = dashboardInt(due)
			t.FlexibleUntilMS = dashboardInt(flexible)
			t.DueDate = dashboardString(date)
			t.RemainingMinutes = dashboardInt(remaining)

			i, ok := positions[project]
			if !ok {
				return ErrInvalidReadModel
			}

			out.Projects[i].Tasks = append(out.Projects[i].Tasks, t)

			return nil
		})
		if err != nil {
			return DashboardSource{}, err
		}

		// Preserve external and archived predecessor IDs.
		// Missing local predecessor evidence must not imply readiness.
		err = dashboardRows(ctx, tx, `
			SELECT t.project_id,d.predecessor_task_id,
			       d.successor_task_id,d.dependency_type,d.lag_minutes
			FROM task_dependencies d
			JOIN tasks t ON t.id=d.successor_task_id
			WHERE t.deleted_at_ms IS NULL
			  AND t.project_id IN (`+marks+`)
			ORDER BY t.project_id,d.predecessor_task_id,d.successor_task_id
		`, projectArgs, func(rows *sql.Rows) error {
			var edge DependencyEdge
			var raw, pred, succ []byte

			if err := rows.Scan(
				&raw,
				&pred,
				&succ,
				&edge.Type,
				&edge.LagMinutes,
			); err != nil {
				return err
			}

			owner, err := decodeGraphUUID(raw)
			if err != nil {
				return err
			}

			edge.PredecessorTaskID, err = decodeGraphUUID(pred)
			if err != nil {
				return err
			}

			edge.SuccessorTaskID, err = decodeGraphUUID(succ)
			if err != nil {
				return err
			}

			i, ok := positions[owner]
			if !ok {
				return ErrInvalidReadModel
			}

			out.Projects[i].Dependencies = append(
				out.Projects[i].Dependencies,
				edge,
			)

			return nil
		})
		if err != nil {
			return DashboardSource{}, err
		}
	}

	if err := loadDashboardCapacity(ctx, tx, &out); err != nil {
		return DashboardSource{}, err
	}

	if err := tx.Commit(); err != nil {
		return DashboardSource{}, err
	}

	return out, nil
}

func loadDashboardCapacity(
	ctx context.Context,
	tx *sql.Tx,
	out *DashboardSource,
) error {
	err := dashboardRows(ctx, tx, `
		SELECT id,weekday,start_time,end_time,timezone,
		       effective_from,effective_until,
		       created_at_ms,updated_at_ms,revision
		FROM availability_rules
		WHERE deleted_at_ms IS NULL
		ORDER BY id
	`, nil, func(rows *sql.Rows) error {
		var s availability.Snapshot
		var raw []byte
		var weekday int
		var until sql.NullString
		var created, updated int64

		if err := rows.Scan(
			&raw,
			&weekday,
			&s.StartTime,
			&s.EndTime,
			&s.TimeZone,
			&s.EffectiveFrom,
			&until,
			&created,
			&updated,
			&s.Revision,
		); err != nil {
			return err
		}

		key, err := decodeGraphUUID(raw)
		if err != nil {
			return err
		}

		s.ID = key
		s.Weekday = time.Weekday(weekday)
		s.EffectiveUntil = dashboardString(until)
		s.CreatedAt = time.UnixMilli(created).UTC()
		s.UpdatedAt = time.UnixMilli(updated).UTC()

		rule, err := availability.ReconstituteAvailabilityRule(s)
		if err != nil {
			return err
		}

		out.Rules = append(out.Rules, rule)
		return nil
	})
	if err != nil {
		return err
	}

	args := []any{
		out.CapacityThrough.UnixMilli(),
		out.AsOf.UnixMilli(),
	}

	err = dashboardRows(ctx, tx, `
		SELECT id,title,description,block_type,source,
		       start_at_ms,end_at_ms,time_zone,
		       created_at_ms,updated_at_ms,revision
		FROM calendar_blocks
		WHERE deleted_at_ms IS NULL
		  AND start_at_ms<?
		  AND end_at_ms>?
		ORDER BY start_at_ms,id
	`, args, func(rows *sql.Rows) error {
		var s calendar.Snapshot
		var raw []byte
		var typ, source string
		var start, end, created, updated int64

		if err := rows.Scan(
			&raw,
			&s.Title,
			&s.Description,
			&typ,
			&source,
			&start,
			&end,
			&s.TimeZone,
			&created,
			&updated,
			&s.Revision,
		); err != nil {
			return err
		}

		key, err := decodeGraphUUID(raw)
		if err != nil {
			return err
		}

		s.ID = key
		s.BlockType = calendar.CalendarBlockType(typ)
		s.Source = calendar.CalendarBlockSource(source)
		s.StartAt = time.UnixMilli(start).UTC()
		s.EndAt = time.UnixMilli(end).UTC()
		s.CreatedAt = time.UnixMilli(created).UTC()
		s.UpdatedAt = time.UnixMilli(updated).UTC()

		block, err := calendar.ReconstituteCalendarBlock(s)
		if err != nil {
			return err
		}

		out.Blocks = append(out.Blocks, block)

		return nil
	})
	if err != nil {
		return err
	}

	return dashboardRows(ctx, tx, `
		SELECT c.start_at_ms,c.end_at_ms
		FROM commitments c
		JOIN tasks t ON t.id=c.task_id
		WHERE c.status='committed'
		  AND c.start_at_ms<?
		  AND c.end_at_ms>?
		  AND t.deleted_at_ms IS NULL
		  AND t.status NOT IN ('completed','cancelled')
		ORDER BY c.start_at_ms,c.id
	`, args, func(rows *sql.Rows) error {
		var start, end int64

		if err := rows.Scan(&start, &end); err != nil {
			return err
		}

		out.Reserved = append(out.Reserved, scheduling.Interval{
			Start: time.UnixMilli(start).UTC(),
			End:   time.UnixMilli(end).UTC(),
		})

		return nil
	})
}

func dashboardRows(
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

func dashboardString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	value := v.String
	return &value
}

func dashboardInt(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	value := v.Int64
	return &value
}
