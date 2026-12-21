package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	d "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// LatestCommitmentRemaining returns only explicit remaining effort from the
// latest focus session linked to this exact commitment and Task.
// A newer unreviewed session or a review with null remaining effort must
// not silently fall back to older evidence. Zero is a known value.
func (r *Repository) LatestCommitmentRemaining(
	ctx context.Context,
	commitmentID, taskID id.UUID,
) (*int, time.Time, error) {
	if ctx == nil || commitmentID.IsZero() || taskID.IsZero() {
		return nil, time.Time{}, d.ErrInvalid
	}

	var minutes, reviewedAt sql.NullInt64
	var sameStart int

	err := r.reader.QueryRowContext(ctx, `
		SELECT v.remaining_minutes, v.reviewed_at_ms,
		       (SELECT COUNT(*) FROM focus_sessions x
		        WHERE x.commitment_id = f.commitment_id
		          AND x.task_id = f.task_id
		          AND x.started_at_ms = f.started_at_ms)
		FROM focus_sessions f
		LEFT JOIN focus_session_reviews v
		  ON v.session_id = f.id
		 AND f.status IN ('ended', 'interrupted')
		 AND v.version = (
		     SELECT MAX(x.version)
		     FROM focus_session_reviews x
		     WHERE x.session_id = f.id
		 )
		WHERE f.commitment_id = ? AND f.task_id = ?
		ORDER BY f.started_at_ms DESC, f.id DESC
		LIMIT 1
	`, commitmentID.Bytes(), taskID.Bytes()).Scan(
		&minutes,
		&reviewedAt,
		&sameStart,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, nil
	}
	if err != nil {
		return nil, time.Time{}, err
	}

	// Millisecond ties cannot establish which session was last.
	if sameStart != 1 || !minutes.Valid {
		return nil, time.Time{}, nil
	}

	if !reviewedAt.Valid ||
		minutes.Int64 < 0 ||
		minutes.Int64 > 5256000 {
		return nil, time.Time{}, d.ErrEvidence
	}

	value := int(minutes.Int64)
	return &value, timeAt(reviewedAt.Int64), nil
}
