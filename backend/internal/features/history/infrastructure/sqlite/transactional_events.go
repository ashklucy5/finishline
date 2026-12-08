package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/history/ports"
)

// AppendInTransaction records a History event using the caller's transaction.
func AppendInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	event *domain.Event,
) error {
	if ctx == nil {
		return errors.New("History context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if tx == nil {
		return errors.New("History transaction is required")
	}
	if event == nil {
		return errors.New("History event is required")
	}

	s := event.Snapshot()

	const query = `
		INSERT INTO domain_events (
			id,
			aggregate_type,
			aggregate_id,
			event_type,
			event_version,
			source_revision,
			payload_json,
			occurred_at_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?);
	`

	_, err := tx.ExecContext(
		ctx,
		query,
		s.ID.Bytes(),
		string(s.AggregateType),
		s.AggregateID.Bytes(),
		s.EventType,
		s.EventVersion,
		s.SourceRevision,
		string(s.Payload),
		s.OccurredAt.UTC().UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf("append History event %s: %w", s.EventType, err)
	}

	return nil
}

// FindByIdempotencyKeyInTransaction retrieves an event using a JSON
// idempotency_key in its payload. The lookup participates in the caller's
// transaction.
func FindByIdempotencyKeyInTransaction(
	ctx context.Context,
	tx *sql.Tx,
	eventType string,
	idempotencyKey string,
) (*domain.Event, error) {
	if ctx == nil {
		return nil, errors.New("History context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if tx == nil {
		return nil, errors.New("History transaction is required")
	}

	eventType = strings.TrimSpace(eventType)
	idempotencyKey = strings.TrimSpace(idempotencyKey)

	if eventType == "" || idempotencyKey == "" {
		return nil, errors.New("History event type and idempotency key are required")
	}

	query := `
		SELECT ` + eventColumns + `
		FROM domain_events
		WHERE event_type = ?
		  AND json_extract(payload_json, '$.idempotency_key') = ?
		ORDER BY occurred_at_ms ASC, id ASC
		LIMIT 1;
	`

	event, err := scanEvent(
		tx.QueryRowContext(
			ctx,
			query,
			eventType,
			idempotencyKey,
		),
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ports.ErrHistoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find History event by idempotency key: %w", err)
	}

	return event, nil
}
