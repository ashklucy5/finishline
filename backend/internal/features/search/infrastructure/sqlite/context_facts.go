package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
)

func readContextGoals(
	ctx context.Context,
	tx *sql.Tx,
	out *domain.ContextSnapshot,
) error {
	q := out.Query

	err := contextRows(ctx, tx, `
		SELECT g.id,
		       substr(g.title, 1, 200),
		       g.status,
		       substr(g.outcome, 1, 600),
		       substr(g.success_criteria, 1, 800),
		       g.revision,
		       tg.task_id IS NOT NULL,
		       gp.project_id IS NOT NULL,
		       gp.contribution_weight
		FROM goals g
		LEFT JOIN task_goal_links tg
		  ON tg.goal_id = g.id AND tg.task_id = ?
		LEFT JOIN goal_projects gp
		  ON gp.goal_id = g.id AND gp.project_id = ?
		WHERE g.deleted_at_ms IS NULL
		  AND (tg.task_id IS NOT NULL OR gp.project_id IS NOT NULL)
		ORDER BY (tg.task_id IS NOT NULL) DESC, g.priority, g.id
		LIMIT ?
	`, []any{
		contextIDArg(q.TaskID),
		contextIDArg(q.ProjectID),
		q.Limit + 1,
	}, func(rows *sql.Rows) error {
		var v domain.ContextGoal
		var raw []byte
		var weight sql.NullFloat64

		if err := rows.Scan(
			&raw,
			&v.Title,
			&v.Status,
			&v.Outcome,
			&v.SuccessCriteria,
			&v.Revision,
			&v.DirectTask,
			&v.LinkedProject,
			&weight,
		); err != nil {
			return err
		}

		key, err := contextID(raw)
		if err != nil {
			return err
		}

		v.ID = key

		if weight.Valid {
			n := weight.Float64
			v.ContributionWeight = &n
		}

		out.Goals = append(out.Goals, v)
		return nil
	})

	if err != nil {
		return err
	}

	if len(out.Goals) > q.Limit {
		out.GoalsTruncated = true
		out.Goals = out.Goals[:q.Limit]
	}

	return nil
}

func readContextDeliverables(
	ctx context.Context,
	tx *sql.Tx,
	out *domain.ContextSnapshot,
) error {
	q := out.Query

	if q.ProjectID == nil {
		return nil
	}

	err := contextRows(ctx, tx, `
		SELECT d.id,
		       substr(d.title, 1, 200),
		       d.status,
		       substr(d.acceptance_criteria, 1, 800),
		       COALESCE(l.role, 'project'),
		       d.revision
		FROM deliverables d
		LEFT JOIN task_deliverable_links l
		  ON l.deliverable_id = d.id AND l.task_id = ?
		WHERE d.deleted_at_ms IS NULL
		  AND d.project_id = ?
		  AND (? IS NULL OR l.task_id IS NOT NULL)
		ORDER BY
			(d.status = 'rejected') DESC,
			(d.status = 'accepted'),
			d.id
		LIMIT ?
	`, []any{
		contextIDArg(q.TaskID),
		q.ProjectID.Bytes(),
		contextIDArg(q.TaskID),
		q.Limit + 1,
	}, func(rows *sql.Rows) error {
		var v domain.ContextDeliverable
		var raw []byte

		if err := rows.Scan(
			&raw,
			&v.Title,
			&v.Status,
			&v.AcceptanceCriteria,
			&v.Role,
			&v.Revision,
		); err != nil {
			return err
		}

		key, err := contextID(raw)
		if err != nil {
			return err
		}

		v.ID = key
		out.Deliverables = append(out.Deliverables, v)

		return nil
	})

	if err != nil {
		return err
	}

	if len(out.Deliverables) > q.Limit {
		out.DeliverablesTruncated = true
		out.Deliverables = out.Deliverables[:q.Limit]
	}

	return nil
}

func readContextTaskFacts(
	ctx context.Context,
	tx *sql.Tx,
	out *domain.ContextSnapshot,
) error {
	q := out.Query
	key := out.Task.ID.Bytes()

	err := contextRows(ctx, tx, `
		SELECT id,
		       substr(title, 1, 200),
		       substr(description, 1, 600),
		       status,
		       substr(evidence, 1, 800),
		       substr(waiver_reason, 1, 800),
		       required,
		       revision,
		       SUM(required = 1 AND status = 'open') OVER()
		FROM task_definition_items
		WHERE task_id = ?
		ORDER BY
			(required = 1 AND status = 'open') DESC,
			position, created_at_ms, id
		LIMIT ?
	`, []any{key, q.Limit + 1}, func(rows *sql.Rows) error {
		var v domain.ContextCriterion
		var raw []byte

		if err := rows.Scan(
			&raw,
			&v.Title,
			&v.Description,
			&v.Status,
			&v.Evidence,
			&v.WaiverReason,
			&v.Required,
			&v.Revision,
			&out.OpenRequiredCriteria,
		); err != nil {
			return err
		}

		key, err := contextID(raw)
		if err != nil {
			return err
		}

		v.ID = key
		out.Criteria = append(out.Criteria, v)

		return nil
	})

	if err != nil {
		return err
	}

	if len(out.Criteria) > q.Limit {
		out.CriteriaTruncated = true
		out.Criteria = out.Criteria[:q.Limit]
	}

	const dependencyLimit = 100

	// Outside-scope dependencies are retained as unverified identities.
	// Their titles, states and descriptions are not exposed.
	err = contextRows(ctx, tx, `
		WITH scope(project_id) AS (VALUES (?))
		SELECT d.predecessor_task_id,
		       d.dependency_type,
		       d.lag_minutes,
		       (
		         b.project_id IS NOT NULL
		         AND p.project_id = b.project_id
		         AND p.deleted_at_ms IS NULL
		       ) AS local,
		       CASE
		         WHEN b.project_id IS NOT NULL
		          AND p.project_id = b.project_id
		          AND p.deleted_at_ms IS NULL
		         THEN substr(p.title, 1, 200)
		         ELSE ''
		       END,
		       CASE
		         WHEN b.project_id IS NOT NULL
		          AND p.project_id = b.project_id
		          AND p.deleted_at_ms IS NULL
		         THEN p.status
		         ELSE ''
		       END,
		       CASE
		         WHEN b.project_id IS NOT NULL
		          AND p.project_id = b.project_id
		          AND p.deleted_at_ms IS NULL
		         THEN p.revision
		         ELSE 0
		       END
		FROM task_dependencies d
		JOIN tasks p ON p.id = d.predecessor_task_id
		CROSS JOIN scope b
		WHERE d.successor_task_id = ?
		ORDER BY d.predecessor_task_id
		LIMIT ?
	`, []any{
		contextIDArg(q.ProjectID),
		key,
		dependencyLimit + 1,
	}, func(rows *sql.Rows) error {
		var v domain.ContextDependency
		var raw []byte
		var local sql.NullBool

		if err := rows.Scan(
			&raw,
			&v.Type,
			&v.LagMinutes,
			&local,
			&v.Title,
			&v.Status,
			&v.Revision,
		); err != nil {
			return err
		}

		k, err := contextID(raw)
		if err != nil {
			return err
		}

		v.PredecessorID = k
		v.InScope = local.Valid && local.Bool

		out.Dependencies = append(out.Dependencies, v)

		return nil
	})

	if err != nil {
		return err
	}

	if len(out.Dependencies) > dependencyLimit {
		out.DependenciesTruncated = true
		out.Dependencies = out.Dependencies[:dependencyLimit]
	}

	return nil
}

func readContextExecution(
	ctx context.Context,
	tx *sql.Tx,
	out *domain.ContextSnapshot,
) error {
	key := out.Task.ID.Bytes()

	var f domain.ContextFocus
	var raw []byte
	var started int64
	var ended, version, confirmed, remaining, reviewed sql.NullInt64
	var outcome, obstacles, progress, next string

	err := tx.QueryRowContext(ctx, `
		SELECT f.id,
		       f.status,
		       f.started_at_ms,
		       f.ended_at_ms,
		       f.revision,
		       (
		         SELECT COUNT(*)
		         FROM focus_sessions x
		         WHERE x.task_id = f.task_id
		           AND x.started_at_ms = f.started_at_ms
		       ) > 1,
		       v.version,
		       COALESCE(v.outcome, ''),
		       v.confirmed_effort_ms,
		       v.remaining_minutes,
		       COALESCE(substr(v.obstacles, 1, 800), ''),
		       COALESCE(substr(v.progress_note, 1, 800), ''),
		       COALESCE(substr(v.next_action, 1, 800), ''),
		       v.reviewed_at_ms
		FROM focus_sessions f
		LEFT JOIN focus_session_reviews v
		  ON v.session_id = f.id
		 AND v.version = (
		     SELECT MAX(x.version)
		     FROM focus_session_reviews x
		     WHERE x.session_id = f.id
		 )
		WHERE f.task_id = ?
		ORDER BY f.started_at_ms DESC, f.id DESC
		LIMIT 1
	`, key).Scan(
		&raw,
		&f.Status,
		&started,
		&ended,
		&f.Revision,
		&f.StartTimeAmbiguous,
		&version,
		&outcome,
		&confirmed,
		&remaining,
		&obstacles,
		&progress,
		&next,
		&reviewed,
	)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if err == nil {
		f.ID, err = contextID(raw)
		if err != nil {
			return err
		}

		f.StartedAt = time.UnixMilli(started).UTC()
		f.EndedAt = contextTime(ended)

		if version.Valid {
			if !reviewed.Valid || !confirmed.Valid {
				return domain.ErrInvalidContext
			}

			f.Review = &domain.ContextReview{
				Version:          version.Int64,
				Outcome:          outcome,
				ConfirmedMillis:  confirmed.Int64,
				RemainingMinutes: contextInt(remaining),
				Obstacles:        obstacles,
				Progress:         progress,
				NextAction:       next,
				ReviewedAt:       time.UnixMilli(reviewed.Int64).UTC(),
			}
		}

		out.LatestFocus = &f
	}

	var account domain.ContextAccountability
	var at int64

	err = tx.QueryRowContext(ctx, `
		SELECT id,
		       decision,
		       substr(reason, 1, 800),
		       substr(next_action, 1, 800),
		       reviewed_at_ms
		FROM accountability_reviews
		WHERE task_id = ?
		ORDER BY reviewed_at_ms DESC, id DESC
		LIMIT 1
	`, key).Scan(
		&raw,
		&account.Decision,
		&account.Reason,
		&account.NextAction,
		&at,
	)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if err == nil {
		account.ID, err = contextID(raw)
		if err != nil {
			return err
		}

		account.ReviewedAt = time.UnixMilli(at).UTC()
		out.LatestAccountability = &account
	}

	var c domain.ContextCommitment
	var start, end int64

	err = tx.QueryRowContext(ctx, `
		SELECT id,
		       status,
		       COALESCE(substr(resolution_reason, 1, 800), ''),
		       start_at_ms,
		       end_at_ms,
		       revision,
		       remaining_minutes
		FROM commitments
		WHERE task_id = ?
		ORDER BY created_at_ms DESC, id DESC
		LIMIT 1
	`, key).Scan(
		&raw,
		&c.Status,
		&c.Reason,
		&start,
		&end,
		&c.Revision,
		&remaining,
	)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if err == nil {
		c.ID, err = contextID(raw)
		if err != nil {
			return err
		}

		c.Start = time.UnixMilli(start).UTC()
		c.End = time.UnixMilli(end).UTC()
		c.RemainingMinutes = contextInt(remaining)

		out.LatestCommitment = &c
	}

	return nil
}
