package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const recentMemoryLimit = 5

func (r *Repository) ReadContext(
	ctx context.Context,
	search domain.ContextSearch,
) (domain.ContextSnapshot, error) {
	if err := validateContext(ctx); err != nil {
		return domain.ContextSnapshot{}, err
	}

	q, err := search.Query.Normalize()
	if err != nil {
		return domain.ContextSnapshot{}, err
	}

	tx, err := r.reader.BeginTx(ctx, &sql.TxOptions{
		ReadOnly: true,
	})
	if err != nil {
		return domain.ContextSnapshot{}, err
	}
	defer tx.Rollback()

	var marker int
	if err := tx.QueryRowContext(
		ctx,
		"SELECT 1 FROM sqlite_schema LIMIT 1",
	).Scan(&marker); err != nil {
		return domain.ContextSnapshot{}, err
	}

	out := domain.ContextSnapshot{
		Query:          q,
		AsOf:           time.Now().UTC().Truncate(time.Millisecond),
		SearchTerms:    append([]string{}, search.Terms...),
		TermsTruncated: search.TermsTruncated,
		Goals:          []domain.ContextGoal{},
		Deliverables:   []domain.ContextDeliverable{},
		Criteria:       []domain.ContextCriterion{},
		Dependencies:   []domain.ContextDependency{},
		RecentNotes: domain.MemoryPage{
			Items: []domain.MemoryItem{},
		},
		RecentDecisions: domain.MemoryPage{
			Items: []domain.MemoryItem{},
		},
		Matches: domain.MemoryPage{
			Items: []domain.MemoryItem{},
		},
	}

	if q.TaskID != nil {
		out.Task, err = contextTask(ctx, tx, *q.TaskID)
		if err != nil {
			return domain.ContextSnapshot{}, err
		}

		if q.ProjectID != nil &&
			(out.Task.ProjectID == nil ||
				*q.ProjectID != *out.Task.ProjectID) {
			return domain.ContextSnapshot{}, domain.ErrContextScope
		}

		q.ProjectID = out.Task.ProjectID
		out.Query.ProjectID = q.ProjectID
	}

	if q.ProjectID != nil {
		out.Project, err = contextProject(ctx, tx, *q.ProjectID)
		if err != nil {
			return domain.ContextSnapshot{}, err
		}
	}

	if out.Task != nil &&
		out.Task.ParentID != nil &&
		out.Project != nil {

		var exists int

		err = tx.QueryRowContext(ctx, `
			SELECT 1
			FROM tasks
			WHERE id = ?
			  AND project_id = ?
			  AND deleted_at_ms IS NULL
		`,
			out.Task.ParentID.Bytes(),
			q.ProjectID.Bytes(),
		).Scan(&exists)

		if err == nil {
			out.Parent, err = contextTask(
				ctx, tx, *out.Task.ParentID,
			)
		}

		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return domain.ContextSnapshot{}, err
		}
	}

	out.RecentNotes, err = readMemory(
		ctx, tx, q, "note", "",
		min(q.Limit, recentMemoryLimit),
	)
	if err != nil {
		return domain.ContextSnapshot{}, err
	}

	out.RecentDecisions, err = readMemory(
		ctx, tx, q, "project_decision", "",
		min(q.Limit, recentMemoryLimit),
	)
	if err != nil {
		return domain.ContextSnapshot{}, err
	}

	if search.MatchExpression != "" {
		out.Matches, err = readMemory(
			ctx, tx, q, "",
			search.MatchExpression, q.Limit,
		)
		if err != nil {
			return domain.ContextSnapshot{}, err
		}
	}
	if err := readContextDocuments(
		ctx,
		tx,
		&out,
		search.MatchExpression,
	); err != nil {
		return domain.ContextSnapshot{}, err
	}

	if err := readContextGoals(ctx, tx, &out); err != nil {
		return domain.ContextSnapshot{}, err
	}

	if err := readContextDeliverables(ctx, tx, &out); err != nil {
		return domain.ContextSnapshot{}, err
	}

	if out.Task != nil {
		if err := readContextTaskFacts(ctx, tx, &out); err != nil {
			return domain.ContextSnapshot{}, err
		}

		if err := readContextExecution(ctx, tx, &out); err != nil {
			return domain.ContextSnapshot{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.ContextSnapshot{}, err
	}

	return out, nil
}

func contextTask(
	ctx context.Context,
	tx *sql.Tx,
	key id.UUID,
) (*domain.ContextEntity, error) {
	var v domain.ContextEntity
	var project, parent []byte
	var updated int64

	err := tx.QueryRowContext(ctx, `
		SELECT project_id, parent_task_id,
		       substr(title, 1, 200), status,
		       substr(description, 1, 800),
		       revision, updated_at_ms
		FROM tasks
		WHERE id = ?
		  AND deleted_at_ms IS NULL
	`, key.Bytes()).Scan(
		&project,
		&parent,
		&v.Title,
		&v.Status,
		&v.DescriptionExcerpt,
		&v.Revision,
		&updated,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrContextNotFound
	}
	if err != nil {
		return nil, err
	}

	v.ID = key
	v.UpdatedAt = time.UnixMilli(updated).UTC()

	v.ProjectID, err = contextOptionalID(project)
	if err != nil {
		return nil, err
	}

	v.ParentID, err = contextOptionalID(parent)
	if err != nil {
		return nil, err
	}

	return &v, nil
}

func contextProject(
	ctx context.Context,
	tx *sql.Tx,
	key id.UUID,
) (*domain.ContextEntity, error) {
	var v domain.ContextEntity
	var updated int64

	err := tx.QueryRowContext(ctx, `
		SELECT substr(title, 1, 200),
		       status,
		       substr(description, 1, 800),
		       revision,
		       updated_at_ms
		FROM projects
		WHERE id = ?
		  AND deleted_at_ms IS NULL
	`, key.Bytes()).Scan(
		&v.Title,
		&v.Status,
		&v.DescriptionExcerpt,
		&v.Revision,
		&updated,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrContextNotFound
	}
	if err != nil {
		return nil, err
	}

	v.ID = key
	v.UpdatedAt = time.UnixMilli(updated).UTC()

	return &v, nil
}

// Canonical records determine scope. FTS never decides ownership.
const contextRecords = `
WITH scope(project_id, task_id) AS (VALUES (?, ?)),
scoped_notes AS (
	SELECT n.*
	FROM scope b
	JOIN notes n ON n.project_id = b.project_id
	WHERE n.archived_at_ms IS NULL

	UNION ALL

	SELECT n.*
	FROM scope b
	JOIN tasks t ON t.project_id = b.project_id
	JOIN notes n ON n.task_id = t.id
	WHERE t.deleted_at_ms IS NULL
	  AND n.archived_at_ms IS NULL

	UNION ALL

	SELECT n.*
	FROM scope b
	JOIN notes n ON n.task_id = b.task_id
	WHERE b.project_id IS NULL
	  AND n.archived_at_ms IS NULL
),
records AS (
	SELECT
		'note' AS kind,
		n.id,
		COALESCE(n.project_id, n.task_id) AS owner_id,
		CASE
			WHEN n.task_id = b.task_id THEN 0
			WHEN n.task_id IS NOT NULL AND (
				n.task_id = (
					SELECT parent_task_id
					FROM tasks
					WHERE id = b.task_id
				)
				OR EXISTS (
					SELECT 1
					FROM task_dependencies d
					WHERE d.successor_task_id = b.task_id
					  AND d.predecessor_task_id = n.task_id
				)
			) THEN 2
			WHEN n.project_id = b.project_id THEN 3
			ELSE 4
		END AS tier,
		n.title,
		n.body,
		'' AS decision,
		'' AS rationale,
		n.revision,
		n.updated_at_ms
	FROM scoped_notes n
	CROSS JOIN scope b

	UNION ALL

	SELECT
		'project_decision',
		d.id,
		d.project_id,
		1,
		d.title,
		trim(
			COALESCE(d.context, '') || ' ' ||
			COALESCE(d.decision, '') || ' ' ||
			COALESCE(d.rationale, '') || ' ' ||
			COALESCE(d.consequences, '')
		),
		d.decision,
		d.rationale,
		d.revision,
		d.updated_at_ms
	FROM scope b
	JOIN project_decisions d ON d.project_id = b.project_id
	WHERE d.archived_at_ms IS NULL
)
`

const contextProjection = `
SELECT
	r.kind,
	r.id,
	r.owner_id,
	r.tier,
	substr(r.title, 1, 200),
	substr(r.body, 1, 800),
	substr(r.decision, 1, 600),
	substr(r.rationale, 1, 600),
	r.revision,
	r.updated_at_ms,
	(
		length(r.title) > 200 OR
		length(r.body) > 800 OR
		length(r.decision) > 600 OR
		length(r.rationale) > 600
	),
	(
		SELECT COUNT(*)
		FROM attachment_metadata a
		WHERE r.kind = 'note'
		  AND a.note_id = r.id
		  AND a.lifecycle_state = 'active'
	),
	(
		SELECT COUNT(*)
		FROM attachment_metadata a
		WHERE r.kind = 'note'
		  AND a.note_id = r.id
		  AND a.lifecycle_state <> 'active'
	),
`

func readMemory(
	ctx context.Context,
	tx *sql.Tx,
	q domain.ContextQuery,
	kind, match string,
	limit int,
) (domain.MemoryPage, error) {
	out := domain.MemoryPage{
		Items: []domain.MemoryItem{},
	}

	args := []any{
		contextIDArg(q.ProjectID),
		contextIDArg(q.TaskID),
	}

	var statement string

	if match == "" {
		statement = contextRecords + contextProjection + `
			'', NULL
			FROM records r
			WHERE r.kind = ?
			ORDER BY r.tier, r.updated_at_ms DESC, r.id
			LIMIT ?
		`

		args = append(args, kind, limit+1)
	} else {
		// Validate indexed content against current canonical content.
		statement = contextRecords + contextProjection + `
			snippet(search_index, 4, '[', ']', ' ... ', 24),
			bm25(search_index, 0, 0, 0, 4, 1) *
				CASE r.tier
					WHEN 0 THEN 1.5
					WHEN 1 THEN 1.3
					WHEN 2 THEN 1.2
					WHEN 3 THEN 1.0
					ELSE 0.8
				END AS score
			FROM search_index
			JOIN records r
			  ON r.kind = search_index.entity_type
			 AND lower(hex(r.id)) = search_index.entity_id
			WHERE search_index MATCH ?
			  AND search_index.title = r.title
			  AND search_index.body = r.body
			ORDER BY score, r.tier, r.updated_at_ms DESC, r.id
			LIMIT ?
		`

		args = append(args, match, limit+1)
	}

	err := contextRows(ctx, tx, statement, args, func(rows *sql.Rows) error {
		var v domain.MemoryItem
		var raw, owner []byte
		var tier int
		var updated int64
		var rank sql.NullFloat64

		if err := rows.Scan(
			&v.Kind,
			&raw,
			&owner,
			&tier,
			&v.Title,
			&v.Excerpt,
			&v.Decision,
			&v.Rationale,
			&v.Revision,
			&updated,
			&v.Truncated,
			&v.RecordedAttachments,
			&v.UnavailableAttachments,
			&v.MatchSnippet,
			&rank,
		); err != nil {
			return err
		}

		var err error

		v.ID, err = contextID(raw)
		if err != nil {
			return err
		}

		v.OwnerID, err = contextID(owner)
		if err != nil {
			return err
		}

		switch tier {
		case 0:
			v.Relationship = "direct_task"
		case 1:
			v.Relationship = "project_decision"
		case 2:
			v.Relationship = "related_task"
		case 3:
			v.Relationship = "project_note"
		case 4:
			v.Relationship = "other_project_task"
		default:
			return domain.ErrInvalidContext
		}

		v.UpdatedAt = time.UnixMilli(updated).UTC()

		if rank.Valid {
			n := rank.Float64
			v.LexicalRank = &n
		}

		out.Items = append(out.Items, v)
		return nil
	})

	if err != nil {
		return domain.MemoryPage{}, err
	}

	if len(out.Items) > limit {
		out.HasMore = true
		out.Items = out.Items[:limit]
	}

	return out, nil
}

func contextRows(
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

func contextID(raw []byte) (id.UUID, error) {
	var key id.UUID

	if len(raw) != len(key) {
		return key, domain.ErrInvalidContext
	}

	copy(key[:], raw)

	if key.IsZero() {
		return key, domain.ErrInvalidContext
	}

	return key, nil
}

func contextOptionalID(raw []byte) (*id.UUID, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	key, err := contextID(raw)
	if err != nil {
		return nil, err
	}

	return &key, nil
}

func contextIDArg(key *id.UUID) any {
	if key == nil {
		return nil
	}

	return key.Bytes()
}

func contextInt(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}

	n := v.Int64
	return &n
}

func contextTime(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}

	at := time.UnixMilli(v.Int64).UTC()
	return &at
}
