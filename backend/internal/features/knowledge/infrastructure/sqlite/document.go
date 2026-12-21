package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const documentOwnerJoins = `
	FROM attachment_metadata a
	JOIN notes n ON n.id = a.note_id
	LEFT JOIN projects p ON p.id = n.project_id
	LEFT JOIN tasks t ON t.id = n.task_id
	LEFT JOIN projects tp ON tp.id = t.project_id
	LEFT JOIN documents d ON d.id = a.id
`

const documentEligible = `
	a.lifecycle_state = 'active'
	AND n.archived_at_ms IS NULL
	AND (
		(
			n.owner_type = 'project'
			AND p.id IS NOT NULL
			AND p.deleted_at_ms IS NULL
		)
		OR (
			n.owner_type = 'task'
			AND t.id IS NOT NULL
			AND t.deleted_at_ms IS NULL
			AND (
				t.project_id IS NULL
				OR (
					tp.id IS NOT NULL
					AND tp.deleted_at_ms IS NULL
				)
			)
		)
	)
`

type documentStateReader interface {
	QueryRowContext(
		context.Context,
		string,
		...any,
	) *sql.Row
}

func (r *Repository) ReadDocumentState(
	ctx context.Context,
	key id.UUID,
) (domain.DocumentIndex, error) {
	if err := validateContext(ctx); err != nil {
		return domain.DocumentIndex{}, err
	}

	if key.IsZero() {
		return domain.DocumentIndex{}, domain.ErrDocumentInvalid
	}

	return readDocumentState(ctx, r.reader, key)
}

func readDocumentState(
	ctx context.Context,
	q documentStateReader,
	key id.UUID,
) (domain.DocumentIndex, error) {
	var v domain.DocumentIndex
	var noteRaw []byte
	var at int64

	err := q.QueryRowContext(ctx, `
		SELECT
			a.note_id,
			a.file_name,
			a.revision,
			a.sha256,
			a.lifecycle_state,
			CASE WHEN `+documentEligible+` THEN 1 ELSE 0 END,
			COALESCE(d.source_revision, 0),
			COALESCE(d.source_sha256, ''),
			COALESCE(d.extractor_version, 0),
			COALESCE(d.extractor, ''),
			COALESCE(d.status, ''),
			COALESCE(d.reason_code, ''),
			COALESCE(d.extracted_runes, 0),
			COALESCE(d.chunk_count, 0),
			COALESCE(d.processed_at_ms, 0),
			COALESCE(d.revision, 0)
		`+documentOwnerJoins+`
		WHERE a.id = ?
	`, key.Bytes()).Scan(
		&noteRaw,
		&v.FileName,
		&v.AttachmentRevision,
		&v.AttachmentSHA256,
		&v.AttachmentState,
		&v.Eligible,
		&v.SourceRevision,
		&v.SourceSHA256,
		&v.ExtractorVersion,
		&v.Extractor,
		&v.StoredStatus,
		&v.ReasonCode,
		&v.ExtractedRunes,
		&v.ChunkCount,
		&at,
		&v.Revision,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.DocumentIndex{}, ports.ErrAttachmentNotFound
	}

	if err != nil {
		return domain.DocumentIndex{}, err
	}

	v.AttachmentID = key

	v.NoteID, err = uuidFromBytes(noteRaw)
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	if v.Revision > 0 {
		processed := time.UnixMilli(at).UTC()
		v.ProcessedAt = &processed
	}

	switch {
	case !v.Eligible:
		v.Status = "unavailable"

	case v.Revision == 0:
		v.Status = "not_indexed"

	case v.SourceRevision != v.AttachmentRevision ||
		v.SourceSHA256 != v.AttachmentSHA256 ||
		v.ExtractorVersion != documenttext.EngineVersion:

		v.Status = "stale"

	default:
		v.Status = v.StoredStatus
		v.Current = true
	}

	return v, nil
}

func (r *Repository) PendingDocumentIDs(
	ctx context.Context,
	limit int,
) ([]id.UUID, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	if limit < 1 || limit > 21 {
		return nil, domain.ErrDocumentInvalid
	}

	rows, err := r.reader.QueryContext(ctx, `
		SELECT a.id
		`+documentOwnerJoins+`
		WHERE (`+documentEligible+`)
		  AND (
			d.id IS NULL
			OR d.source_revision <> a.revision
			OR d.source_sha256 <> a.sha256
			OR d.extractor_version <> ?
		  )
		ORDER BY a.created_at_ms, a.id
		LIMIT ?
	`, documenttext.EngineVersion, limit)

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

		key, err := uuidFromBytes(raw)
		if err != nil {
			return nil, err
		}

		out = append(out, key)
	}

	return out, rows.Err()
}

func (r *Repository) CommitDocument(
	ctx context.Context,
	source domain.AttachmentSnapshot,
	expected int64,
	value documenttext.Result,
	now time.Time,
) (domain.DocumentIndex, error) {
	if err := validateContext(ctx); err != nil {
		return domain.DocumentIndex{}, err
	}

	if source.ID.IsZero() ||
		expected < 0 ||
		now.IsZero() ||
		now.UnixMilli() < 0 {

		return domain.DocumentIndex{}, domain.ErrDocumentInvalid
	}

	if err := documenttext.ValidateResult(value); err != nil {
		return domain.DocumentIndex{}, err
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return domain.DocumentIndex{}, err
	}
	defer tx.Rollback()

	current, err := readDocumentState(
		ctx,
		tx,
		source.ID,
	)
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	if !current.Eligible {
		return domain.DocumentIndex{}, domain.ErrDocumentUnavailable
	}

	if current.NoteID != source.NoteID ||
		current.AttachmentRevision != source.Revision ||
		current.AttachmentSHA256 != source.SHA256 ||
		current.Revision != expected {

		return domain.DocumentIndex{}, ports.ErrRevisionConflict
	}

	// Remove the previous derived representation.
	if _, err = tx.ExecContext(ctx, `
		DELETE FROM document_chunks
		WHERE document_id = ?
	`, source.ID.Bytes()); err != nil {
		return domain.DocumentIndex{}, err
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO documents(
			id,
			source_revision,
			source_sha256,
			extractor_version,
			extractor,
			status,
			reason_code,
			extracted_runes,
			chunk_count,
			processed_at_ms,
			revision
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			source_revision = excluded.source_revision,
			source_sha256 = excluded.source_sha256,
			extractor_version = excluded.extractor_version,
			extractor = excluded.extractor,
			status = excluded.status,
			reason_code = excluded.reason_code,
			extracted_runes = excluded.extracted_runes,
			chunk_count = excluded.chunk_count,
			processed_at_ms = excluded.processed_at_ms,
			revision = excluded.revision
		WHERE documents.revision = ?
	`,
		source.ID.Bytes(),
		source.Revision,
		source.SHA256,
		value.ExtractorVersion,
		value.Extractor,
		value.Status,
		value.ReasonCode,
		value.ExtractedRunes,
		len(value.Chunks),
		now.UnixMilli(),
		expected+1,
		expected,
	)

	if err != nil {
		return domain.DocumentIndex{}, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	if affected != 1 {
		return domain.DocumentIndex{}, ports.ErrRevisionConflict
	}

	if len(value.Chunks) > 0 {
		stmt, err := tx.PrepareContext(ctx, `
			INSERT INTO document_chunks(
				document_id,
				ordinal,
				start_rune,
				end_rune,
				body
			) VALUES (?, ?, ?, ?, ?)
		`)
		if err != nil {
			return domain.DocumentIndex{}, err
		}
		defer stmt.Close()

		for _, chunk := range value.Chunks {
			if _, err := stmt.ExecContext(
				ctx,
				source.ID.Bytes(),
				chunk.Ordinal,
				chunk.StartRune,
				chunk.EndRune,
				chunk.Body,
			); err != nil {

				return domain.DocumentIndex{}, err
			}
		}

		if err := stmt.Close(); err != nil {
			return domain.DocumentIndex{}, err
		}
	}

	out, err := readDocumentState(
		ctx,
		tx,
		source.ID,
	)
	if err != nil {
		return domain.DocumentIndex{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.DocumentIndex{}, err
	}

	return out, nil
}
