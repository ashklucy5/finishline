package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/history/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	reader *sql.DB
}

func NewRepository(reader *sql.DB) (*Repository, error) {
	if reader == nil {
		return nil, errors.New("history reader database is required")
	}

	return &Repository{reader: reader}, nil
}

// EnsureTriggers installs idempotent SQLite triggers.
//
// The existing domain_events table is retained. These triggers record
// Project and Task changes in the same SQLite transaction as the
// corresponding INSERT or UPDATE.
//
// The trigger-generated event IDs are opaque 128-bit identifiers.
func EnsureTriggers(ctx context.Context, writer *sql.DB) error {
	if ctx == nil {
		return errors.New("history initialization context is required")
	}
	if writer == nil {
		return errors.New("history writer database is required")
	}

	statements := []string{
		`
		CREATE TRIGGER IF NOT EXISTS trg_history_projects_insert
		AFTER INSERT ON projects
		BEGIN
			INSERT INTO domain_events (
				id, aggregate_type, aggregate_id, event_type,
				event_version, source_revision, payload_json, occurred_at_ms
			)
			VALUES (
				randomblob(16),
				'project',
				NEW.id,
				'project.created',
				1,
				NEW.revision,
				json_object(
					'schema_version', 1,
					'project_id', lower(hex(NEW.id)),
					'title', NEW.title,
					'description', NEW.description,
					'status', NEW.status,
					'priority', NEW.priority,
					'revision', NEW.revision,
					'previous_revision', 0
				),
				NEW.created_at_ms
			);
		END;
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_history_projects_update
		AFTER UPDATE ON projects
		WHEN NEW.revision > OLD.revision
		BEGIN
			INSERT INTO domain_events (
				id, aggregate_type, aggregate_id, event_type,
				event_version, source_revision, payload_json, occurred_at_ms
			)
			VALUES (
				randomblob(16),
				'project',
				NEW.id,
				CASE
					WHEN OLD.deleted_at_ms IS NULL
						AND NEW.deleted_at_ms IS NOT NULL
						THEN 'project.archived'
					WHEN OLD.deleted_at_ms IS NOT NULL
						AND NEW.deleted_at_ms IS NULL
						THEN 'project.restored'
					WHEN OLD.status <> NEW.status
						THEN 'project.status_changed'
					ELSE 'project.updated'
				END,
				1,
				NEW.revision,
				json_object(
					'schema_version', 1,
					'project_id', lower(hex(NEW.id)),
					'title', NEW.title,
					'description', NEW.description,
					'status', NEW.status,
					'priority', NEW.priority,
					'revision', NEW.revision,
					'previous_revision', OLD.revision
				),
				NEW.updated_at_ms
			);
		END;
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_history_tasks_insert
		AFTER INSERT ON tasks
		BEGIN
			INSERT INTO domain_events (
				id, aggregate_type, aggregate_id, event_type,
				event_version, source_revision, payload_json, occurred_at_ms
			)
			VALUES (
				randomblob(16),
				'task',
				NEW.id,
				'task.created',
				1,
				NEW.revision,
				json_object(
					'schema_version', 1,
					'task_id', lower(hex(NEW.id)),
					'project_id',
						CASE WHEN NEW.project_id IS NULL
							THEN NULL
							ELSE lower(hex(NEW.project_id))
						END,
					'title', NEW.title,
					'description', NEW.description,
					'task_type', NEW.task_type,
					'status', NEW.status,
					'priority', NEW.priority,
					'revision', NEW.revision,
					'previous_revision', 0
				),
				NEW.created_at_ms
			);
		END;
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_history_tasks_update
		AFTER UPDATE ON tasks
		WHEN NEW.revision > OLD.revision
		BEGIN
			INSERT INTO domain_events (
				id, aggregate_type, aggregate_id, event_type,
				event_version, source_revision, payload_json, occurred_at_ms
			)
			VALUES (
				randomblob(16),
				'task',
				NEW.id,
				CASE
					WHEN OLD.deleted_at_ms IS NULL
						AND NEW.deleted_at_ms IS NOT NULL
						THEN 'task.archived'
					WHEN OLD.deleted_at_ms IS NOT NULL
						AND NEW.deleted_at_ms IS NULL
						THEN 'task.restored'
					WHEN OLD.status <> NEW.status
						THEN 'task.status_changed'
					ELSE 'task.updated'
				END,
				1,
				NEW.revision,
				json_object(
					'schema_version', 1,
					'task_id', lower(hex(NEW.id)),
					'project_id',
						CASE WHEN NEW.project_id IS NULL
							THEN NULL
							ELSE lower(hex(NEW.project_id))
						END,
					'title', NEW.title,
					'description', NEW.description,
					'task_type', NEW.task_type,
					'status', NEW.status,
					'priority', NEW.priority,
					'revision', NEW.revision,
					'previous_revision', OLD.revision
				),
				NEW.updated_at_ms
			);
		END;
		`,
	}

	for _, statement := range statements {
		if err := ctx.Err(); err != nil {
			return err
		}

		if _, err := writer.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("install history trigger: %w", err)
		}
	}

	return nil
}

const eventColumns = `
	id,
	aggregate_type,
	aggregate_id,
	event_type,
	event_version,
	source_revision,
	payload_json,
	occurred_at_ms
`

func (r *Repository) ListTaskEvents(
	ctx context.Context,
	taskID id.UUID,
	limit int,
	offset int,
) ([]*domain.Event, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	rows, err := r.reader.QueryContext(ctx, `
		SELECT `+eventColumns+`
		FROM domain_events
		WHERE aggregate_type = 'task'
		  AND aggregate_id = ?
		ORDER BY occurred_at_ms DESC, id DESC
		LIMIT ? OFFSET ?;
	`, taskID.Bytes(), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query Task history: %w", err)
	}

	return scanEvents(rows)
}

func (r *Repository) ListProjectEvents(
	ctx context.Context,
	projectID id.UUID,
	limit int,
	offset int,
) ([]*domain.Event, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	projectHex := fmt.Sprintf("%x", projectID.Bytes())

	rows, err := r.reader.QueryContext(ctx, `
		SELECT `+eventColumns+`
		FROM domain_events
		WHERE
			(
				aggregate_type = 'project'
				AND aggregate_id = ?
			)
			OR
			(
				aggregate_type = 'task'
				AND json_extract(payload_json, '$.project_id') = ?
			)
		ORDER BY occurred_at_ms DESC, id DESC
		LIMIT ? OFFSET ?;
	`,
		projectID.Bytes(),
		projectHex,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query Project history: %w", err)
	}

	return scanEvents(rows)
}

func scanEvents(rows *sql.Rows) ([]*domain.Event, error) {
	defer rows.Close()

	result := make([]*domain.Event, 0)

	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("scan history event: %w", err)
		}

		result = append(result, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate history events: %w", err)
	}

	return result, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (*domain.Event, error) {
	var (
		rawID          []byte
		aggregateType  string
		rawAggregateID []byte
		eventType      string
		eventVersion   int
		sourceRevision int64
		payload        string
		occurredAt     int64
	)

	if err := row.Scan(
		&rawID,
		&aggregateType,
		&rawAggregateID,
		&eventType,
		&eventVersion,
		&sourceRevision,
		&payload,
		&occurredAt,
	); err != nil {
		return nil, err
	}

	eventID, err := uuidFromBytes(rawID)
	if err != nil {
		return nil, err
	}

	aggregateID, err := uuidFromBytes(rawAggregateID)
	if err != nil {
		return nil, err
	}

	return domain.Reconstitute(domain.Snapshot{
		ID:             eventID,
		AggregateType:  domain.AggregateType(aggregateType),
		AggregateID:    aggregateID,
		EventType:      eventType,
		EventVersion:   eventVersion,
		SourceRevision: sourceRevision,
		Payload:        json.RawMessage(payload),
		OccurredAt:     time.UnixMilli(occurredAt).UTC(),
	})
}

func uuidFromBytes(raw []byte) (id.UUID, error) {
	if len(raw) != 16 {
		return id.UUID{}, fmt.Errorf(
			"UUID binary value must contain 16 bytes, got %d",
			len(raw),
		)
	}

	var value id.UUID
	copy(value[:], raw)
	return value, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("history repository context cannot be nil")
	}
	return ctx.Err()
}
