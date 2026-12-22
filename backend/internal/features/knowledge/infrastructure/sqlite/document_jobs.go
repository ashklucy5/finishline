package sqlite

import (
	"context"
	"errors"
	"time"

	jobstore "github.com/ashklucy5/finishline/backend/internal/platform/localjobs"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	jobs "github.com/ashklucy5/finishline/backend/internal/shared/localjobs"
)

// QueuePendingDocumentJobs reconciles attachments created before
// durable document processing was introduced.
//
// It also discovers sources made eligible again and sources
// requiring a newer document processor version.
//
// Terminal failed jobs are not silently reset.
func (r *Repository) QueuePendingDocumentJobs(
	ctx context.Context,
	limit int,
	at time.Time,
) (int, error) {
	if err := validateContext(ctx); err != nil {
		return 0, err
	}

	if limit < 1 || limit > 100 {
		return 0, errors.New(
			"invalid document job reconciliation limit",
		)
	}

	tx, err := r.writer.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT a.id, a.revision
		`+documentOwnerJoins+`
		WHERE (`+documentEligible+`)
			AND (
				d.id IS NULL
				OR d.source_revision <> a.revision
				OR d.source_sha256 <> a.sha256
				OR d.extractor_version <> ?
			)
			AND NOT EXISTS (
				SELECT 1
				FROM local_jobs j
				WHERE j.job_type = ?
					AND j.payload_version = ?
					AND j.subject_id = a.id
					AND j.source_revision = a.revision
					AND j.processor_version = ?
					AND NOT (
						j.status = 'cancelled'
						AND j.last_error_code = 'source_unavailable'
					)
			)
		ORDER BY a.created_at_ms, a.id
		LIMIT ?
	`,
		documenttext.EngineVersion,
		jobs.DocumentIndex,
		jobs.DocumentPayloadVersion,
		documenttext.EngineVersion,
		limit,
	)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type source struct {
		key id.UUID
		rev int64
	}

	var sources []source

	for rows.Next() {
		var raw []byte
		var entry source

		if err := rows.Scan(&raw, &entry.rev); err != nil {
			return 0, err
		}

		entry.key, err = uuidFromBytes(raw)
		if err != nil {
			return 0, err
		}

		sources = append(sources, entry)
	}

	if err := rows.Err(); err != nil {
		return 0, err
	}

	if err := rows.Close(); err != nil {
		return 0, err
	}

	count := 0

	for _, entry := range sources {
		added, err := jobstore.EnqueueDocumentTx(
			ctx,
			tx,
			entry.key,
			entry.rev,
			documenttext.EngineVersion,
			at,
		)
		if err != nil {
			return 0, err
		}

		if added {
			count++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return count, nil
}
