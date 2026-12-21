package sqlite

import (
	"context"
	"database/sql"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const scopedDocuments = `
WITH scope(project_id, task_id) AS (VALUES (?, ?)),
scoped_notes AS (
	SELECT
		n.id,
		n.project_id,
		n.task_id
	FROM scope b
	JOIN notes n ON n.project_id = b.project_id
	WHERE n.archived_at_ms IS NULL

	UNION ALL

	SELECT
		n.id,
		n.project_id,
		n.task_id
	FROM scope b
	JOIN tasks t ON t.project_id = b.project_id
	JOIN notes n ON n.task_id = t.id
	WHERE t.deleted_at_ms IS NULL
	  AND n.archived_at_ms IS NULL

	UNION ALL

	SELECT
		n.id,
		n.project_id,
		n.task_id
	FROM scope b
	JOIN notes n ON n.task_id = b.task_id
	WHERE b.project_id IS NULL
	  AND n.archived_at_ms IS NULL
),
scoped_attachments AS (
	SELECT
		a.id AS attachment_id,
		a.note_id,
		a.file_name,
		d.source_revision,
		d.source_sha256,
		d.revision AS document_revision,
		d.extractor_version,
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
					FROM task_dependencies dep
					WHERE dep.successor_task_id = b.task_id
					  AND dep.predecessor_task_id = n.task_id
				)
			) THEN 1
			WHEN n.project_id = b.project_id THEN 2
			ELSE 3
		END AS tier,
		CASE
			WHEN a.lifecycle_state <> 'active'
				THEN 'unavailable'
			WHEN d.id IS NULL
				THEN 'not_indexed'
			WHEN d.source_revision <> a.revision
			  OR d.source_sha256 <> a.sha256
			  OR d.extractor_version <> ?
				THEN 'stale'
			ELSE d.status
		END AS state
	FROM scoped_notes n
	JOIN attachment_metadata a ON a.note_id = n.id
	CROSS JOIN scope b
	LEFT JOIN documents d ON d.id = a.id
)
`

func readContextDocuments(
	ctx context.Context,
	tx *sql.Tx,
	out *domain.ContextSnapshot,
	match string,
) error {
	q := out.Query

	out.DocumentMatches = domain.DocumentMatchPage{
		Items: []domain.DocumentMatch{},
	}

	args := []any{
		contextIDArg(q.ProjectID),
		contextIDArg(q.TaskID),
		documenttext.EngineVersion,
	}

	coverage := &out.DocumentCoverage

	err := tx.QueryRowContext(
		ctx,
		scopedDocuments+`
		SELECT
			COUNT(*),
			COUNT(CASE WHEN state = 'indexed' THEN 1 END),
			COUNT(CASE WHEN state = 'not_indexed' THEN 1 END),
			COUNT(CASE WHEN state = 'stale' THEN 1 END),
			COUNT(CASE WHEN state = 'empty' THEN 1 END),
			COUNT(CASE WHEN state = 'unsupported' THEN 1 END),
			COUNT(CASE WHEN state = 'rejected' THEN 1 END),
			COUNT(CASE WHEN state = 'failed' THEN 1 END),
			COUNT(CASE WHEN state = 'unavailable' THEN 1 END)
		FROM scoped_attachments
		`,
		args...,
	).Scan(
		&coverage.Total,
		&coverage.Indexed,
		&coverage.Unprocessed,
		&coverage.Stale,
		&coverage.Empty,
		&coverage.Unsupported,
		&coverage.Rejected,
		&coverage.Failed,
		&coverage.Unavailable,
	)

	if err != nil {
		return err
	}

	if match == "" || coverage.Indexed == 0 {
		return nil
	}

	const maxPassagesPerDocument = 3

	candidateLimit := q.Limit * 4
	args = append(args, match, candidateLimit+1)

	count := 0
	perDocument := map[id.UUID]int{}

	return contextRows(
		ctx,
		tx,
		scopedDocuments+`
		SELECT
			s.attachment_id,
			s.note_id,
			substr(s.file_name, 1, 200),
			s.tier,
			s.source_revision,
			s.source_sha256,
			s.document_revision,
			s.extractor_version,
			c.ordinal,
			c.start_rune,
			c.end_rune,
			c.body,
			snippet(document_search, 2, '[', ']', ' ... ', 24),
			bm25(document_search, 0, 0, 1) *
				CASE s.tier
					WHEN 0 THEN 1.5
					WHEN 1 THEN 1.2
					WHEN 2 THEN 1.0
					ELSE 0.8
				END AS score
		FROM document_search
		JOIN document_chunks c
		  ON c.rowid = document_search.rowid
		 AND lower(hex(c.document_id)) = document_search.document_id
		 AND c.ordinal = document_search.ordinal
		 AND c.body = document_search.body
		JOIN scoped_attachments s
		  ON s.attachment_id = c.document_id
		WHERE document_search MATCH ?
		  AND s.state = 'indexed'
		ORDER BY
			score,
			s.tier,
			s.attachment_id,
			c.ordinal
		LIMIT ?
		`,
		args,
		func(rows *sql.Rows) error {
			count++

			var v domain.DocumentMatch
			var attachment, note []byte
			var tier int

			if err := rows.Scan(
				&attachment,
				&note,
				&v.FileName,
				&tier,
				&v.SourceRevision,
				&v.SourceSHA256,
				&v.DocumentRevision,
				&v.ExtractorVersion,
				&v.Ordinal,
				&v.StartRune,
				&v.EndRune,
				&v.Body,
				&v.MatchSnippet,
				&v.LexicalRank,
			); err != nil {
				return err
			}

			var err error

			v.AttachmentID, err = contextID(attachment)
			if err != nil {
				return err
			}

			v.NoteID, err = contextID(note)
			if err != nil {
				return err
			}

			switch tier {
			case 0:
				v.Relationship = "direct_task"

			case 1:
				v.Relationship = "related_task"

			case 2:
				v.Relationship = "project_note"

			case 3:
				v.Relationship = "other_project_task"

			default:
				return domain.ErrInvalidContext
			}

			// Prevent one long document from consuming the
			// entire contextual memory result.
			if count > candidateLimit ||
				len(out.DocumentMatches.Items) >= q.Limit ||
				perDocument[v.AttachmentID] >= maxPassagesPerDocument {

				out.DocumentMatches.HasMore = true
				return nil
			}

			perDocument[v.AttachmentID]++

			out.DocumentMatches.Items = append(
				out.DocumentMatches.Items,
				v,
			)

			return nil
		},
	)
}
