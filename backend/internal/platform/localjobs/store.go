package localjobs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	jobs "github.com/ashklucy5/finishline/backend/internal/shared/localjobs"
)

const leaseDuration = 2 * time.Minute

type Store struct {
	writer *sql.DB
	reader *sql.DB
	clock  clock.Clock
}

var _ jobs.Store = (*Store)(nil)

func NewStore(
	writer *sql.DB,
	reader *sql.DB,
	c clock.Clock,
) (*Store, error) {
	if writer == nil || reader == nil || c == nil {
		return nil, errors.New(
			"local job storage and clock are required",
		)
	}

	return &Store{
		writer: writer,
		reader: reader,
		clock:  c,
	}, nil
}

// EnqueueDocumentTx writes an outbox job in the caller's transaction.
// The composite identity prevents duplicate processing requests.
// Cancelled unavailable sources can be reactivated by reconciliation.
func EnqueueDocumentTx(
	ctx context.Context,
	tx *sql.Tx,
	subject id.UUID,
	revision int64,
	processor int,
	at time.Time,
) (bool, error) {
	if ctx == nil ||
		tx == nil ||
		subject.IsZero() ||
		revision < 1 ||
		processor < 1 ||
		at.IsZero() ||
		at.UnixMilli() < 0 {

		return false, errors.New("invalid document job")
	}

	key, err := id.NewUUIDv7At(at)
	if err != nil {
		return false, err
	}

	ms := at.UnixMilli()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO local_jobs (
			id,
			job_type,
			payload_version,
			subject_id,
			source_revision,
			processor_version,
			status,
			available_at_ms,
			attempt_count,
			max_attempts,
			last_error_code,
			created_at_ms,
			updated_at_ms
		) VALUES (
			?, ?, ?, ?, ?, ?,
			'pending', ?, 0, 5, '', ?, ?
		)
		ON CONFLICT (
			job_type,
			payload_version,
			subject_id,
			source_revision,
			processor_version
		)
		DO UPDATE SET
			status = 'pending',
			attempt_count = 0,
			available_at_ms = excluded.available_at_ms,
			updated_at_ms = excluded.updated_at_ms,
			finished_at_ms = NULL,
			last_error_code = ''
		WHERE local_jobs.status = 'cancelled'
			AND local_jobs.last_error_code = 'source_unavailable'
	`,
		key.Bytes(),
		jobs.DocumentIndex,
		jobs.DocumentPayloadVersion,
		subject.Bytes(),
		revision,
		processor,
		ms,
		ms,
		ms,
	)
	if err != nil {
		return false, err
	}

	n, err := result.RowsAffected()
	return n == 1, err
}

const columns = `
	id,
	job_type,
	payload_version,
	subject_id,
	source_revision,
	processor_version,
	status,
	available_at_ms,
	lease_until_ms,
	attempt_count,
	max_attempts,
	last_error_code,
	created_at_ms,
	updated_at_ms,
	finished_at_ms
`

type scanner interface {
	Scan(...any) error
}

func scanJob(row scanner) (jobs.Job, error) {
	var j jobs.Job
	var key, subject []byte
	var lease, finished sql.NullInt64

	err := row.Scan(
		&key,
		&j.Kind,
		&j.PayloadVersion,
		&subject,
		&j.SourceRevision,
		&j.ProcessorVersion,
		&j.Status,
		&j.AvailableAtMS,
		&lease,
		&j.Attempts,
		&j.MaxAttempts,
		&j.LastErrorCode,
		&j.CreatedAtMS,
		&j.UpdatedAtMS,
		&finished,
	)
	if err != nil {
		return j, err
	}

	if len(key) != 16 || len(subject) != 16 {
		return jobs.Job{}, errors.New(
			"invalid stored job identity",
		)
	}

	copy(j.ID[:], key)
	copy(j.SubjectID[:], subject)

	if lease.Valid {
		j.LeaseUntilMS = &lease.Int64
	}

	if finished.Valid {
		j.FinishedAtMS = &finished.Int64
	}

	return j, nil
}

func (s *Store) ClaimDocument(
	ctx context.Context,
) (*jobs.Lease, error) {
	if ctx == nil {
		return nil, errors.New(
			"job context is required",
		)
	}

	tx, err := s.writer.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	at := s.clock.Now()
	ms := at.UnixMilli()

	if ms < 0 {
		return nil, errors.New("invalid job clock")
	}

	// Exhausted expired leases become terminal, including
	// leases abandoned by a previous process.
	_, err = tx.ExecContext(ctx, `
		UPDATE local_jobs
		SET
			status = 'failed',
			lease_token = NULL,
			lease_until_ms = NULL,
			last_error_code = 'lease_expired',
			updated_at_ms = ?,
			finished_at_ms = ?
		WHERE id IN (
			SELECT id
			FROM local_jobs
			WHERE job_type = ?
				AND status = 'leased'
				AND lease_until_ms <= ?
				AND attempt_count >= max_attempts
			ORDER BY lease_until_ms, id
			LIMIT 100
		)
	`,
		ms,
		ms,
		jobs.DocumentIndex,
		ms,
	)
	if err != nil {
		return nil, err
	}

	token, err := id.NewUUIDv7At(at)
	if err != nil {
		return nil, err
	}

	j, err := scanJob(tx.QueryRowContext(ctx, `
		UPDATE local_jobs
		SET
			status = 'leased',
			attempt_count = attempt_count + 1,
			lease_token = ?,
			lease_until_ms = ?,
			updated_at_ms = ?,
			last_error_code = ''
		WHERE id = (
			SELECT id
			FROM local_jobs
			WHERE job_type = ?
				AND attempt_count < max_attempts
				AND (
					(
						status = 'pending'
						AND available_at_ms <= ?
					)
					OR (
						status = 'leased'
						AND lease_until_ms <= ?
					)
				)
			ORDER BY available_at_ms, id
			LIMIT 1
		)
		RETURNING `+columns,
		token.Bytes(),
		at.Add(leaseDuration).UnixMilli(),
		ms,
		jobs.DocumentIndex,
		ms,
		ms,
	))

	if errors.Is(err, sql.ErrNoRows) {
		return nil, tx.Commit()
	}

	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &jobs.Lease{
		Job:   j,
		Token: token,
	}, nil
}

func validOutcome(status, code string) bool {
	switch status {
	case jobs.Completed:
		return code == ""

	case jobs.Cancelled:
		return code == "source_unavailable" ||
			code == "source_changed" ||
			code == "unsupported_payload"

	case jobs.Retry, jobs.Failed:
		return code == "handler_failed" ||
			code == "handler_timeout" ||
			code == "attachment_read" ||
			code == "attachment_integrity"

	default:
		return false
	}
}

func (s *Store) Finish(
	ctx context.Context,
	lease jobs.Lease,
	outcome string,
	code string,
) (string, error) {
	if ctx == nil {
		return "", errors.New(
			"job context is required",
		)
	}

	j := lease.Job

	if j.ID.IsZero() ||
		lease.Token.IsZero() ||
		j.Attempts < 1 ||
		j.Attempts > j.MaxAttempts ||
		j.MaxAttempts > 10 ||
		!validOutcome(outcome, code) {

		return "", errors.New("invalid job outcome")
	}

	tx, err := s.writer.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	at := s.clock.Now()
	ms := at.UnixMilli()

	if ms < 0 {
		return "", errors.New("invalid job clock")
	}

	status := outcome
	available := ms
	var finished any = ms

	if outcome == jobs.Retry {
		if j.Attempts >= j.MaxAttempts {
			status = jobs.Failed
		} else {
			status = jobs.Pending

			delay := 30 * time.Second *
				time.Duration(1<<(j.Attempts-1))

			if delay > 30*time.Minute {
				delay = 30 * time.Minute
			}

			available = at.Add(delay).UnixMilli()
			finished = nil
		}
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE local_jobs
		SET
			status = ?,
			last_error_code = ?,
			available_at_ms = ?,
			updated_at_ms = ?,
			finished_at_ms = ?,
			lease_token = NULL,
			lease_until_ms = NULL
		WHERE id = ?
			AND status = 'leased'
			AND lease_token = ?
			AND lease_until_ms > ?
			AND attempt_count = ?
			AND max_attempts = ?
	`,
		status,
		code,
		available,
		ms,
		finished,
		j.ID.Bytes(),
		lease.Token.Bytes(),
		ms,
		j.Attempts,
		j.MaxAttempts,
	)
	if err != nil {
		return "", err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return "", err
	}

	if n != 1 {
		return "", jobs.ErrLeaseLost
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return status, nil
}

func (s *Store) List(
	ctx context.Context,
	limit int,
) ([]jobs.Job, error) {
	if ctx == nil || limit < 1 || limit > 100 {
		return nil, errors.New(
			"job list context and limit 1..100 required",
		)
	}

	rows, err := s.reader.QueryContext(ctx, `
		SELECT `+columns+`
		FROM local_jobs
		ORDER BY created_at_ms DESC, id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]jobs.Job, 0)

	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, j)
	}

	return out, rows.Err()
}
