package sqlite

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository struct {
	reader *sql.DB
}

func NewRepository(reader *sql.DB) (*Repository, error) {
	if reader == nil {
		return nil, errors.New("search reader database is required")
	}

	return &Repository{reader: reader}, nil
}

// EnsureSchema initializes the rebuildable FTS5 projection.
//
// Canonical tables remain managed by Atlas. The FTS5 projection and
// synchronization triggers are managed here because they are derived data.
//
// Trigger replacement is transactional. This also upgrades databases that
// already contain the previous trigger definitions.
func EnsureSchema(
	ctx context.Context,
	writer *sql.DB,
) error {
	if ctx == nil {
		return errors.New("search initialization context is required")
	}
	if writer == nil {
		return errors.New("search writer database is required")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	tx, err := writer.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin Search projection initialization: %w", err)
	}
	defer tx.Rollback()

	exec := func(stage, statement string) error {
		if err := ctx.Err(); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", stage, err)
		}

		return nil
	}

	if err := exec(
		"create FTS5 search projection",
		`
		CREATE VIRTUAL TABLE IF NOT EXISTS search_index USING fts5(
			entity_type UNINDEXED,
			entity_id UNINDEXED,
			owner_id UNINDEXED,
			title,
			body,
			tokenize = 'unicode61 remove_diacritics 2'
		);
		`,
	); err != nil {
		return err
	}

	// Replace the old update/delete triggers atomically.
	//
	// The previous implementation used the special FTS5 'delete' command
	// while selecting from the same virtual table. The projection is a
	// normal content-bearing FTS5 table, so ordinary DELETE is appropriate.
	legacyTriggers := []string{
		"trg_search_projects_update",
		"trg_search_projects_delete",
		"trg_search_tasks_update",
		"trg_search_tasks_delete",
		"trg_search_notes_update",
		"trg_search_notes_delete",
		"trg_search_decisions_update",
		"trg_search_decisions_delete",
	}

	for _, trigger := range legacyTriggers {
		if err := exec(
			"replace Search trigger "+trigger,
			"DROP TRIGGER IF EXISTS "+trigger+";",
		); err != nil {
			return err
		}
	}

	statements := []string{
		`
		CREATE TRIGGER IF NOT EXISTS trg_search_projects_insert
		AFTER INSERT ON projects
		WHEN NEW.deleted_at_ms IS NULL
		BEGIN
			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			VALUES(
				'project',
				lower(hex(NEW.id)),
				lower(hex(NEW.id)),
				NEW.title,
				COALESCE(NEW.description, '')
			);
		END;
		`,
		`
		CREATE TRIGGER trg_search_projects_update
		AFTER UPDATE ON projects
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'project'
			  AND entity_id = lower(hex(OLD.id));

			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			SELECT
				'project',
				lower(hex(NEW.id)),
				lower(hex(NEW.id)),
				NEW.title,
				COALESCE(NEW.description, '')
			WHERE NEW.deleted_at_ms IS NULL;
		END;
		`,
		`
		CREATE TRIGGER trg_search_projects_delete
		AFTER DELETE ON projects
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'project'
			  AND entity_id = lower(hex(OLD.id));
		END;
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_search_tasks_insert
		AFTER INSERT ON tasks
		WHEN NEW.deleted_at_ms IS NULL
		BEGIN
			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			VALUES(
				'task',
				lower(hex(NEW.id)),
				CASE
					WHEN NEW.project_id IS NULL
					THEN lower(hex(NEW.id))
					ELSE lower(hex(NEW.project_id))
				END,
				NEW.title,
				COALESCE(NEW.description, '')
			);
		END;
		`,
		`
		CREATE TRIGGER trg_search_tasks_update
		AFTER UPDATE ON tasks
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'task'
			  AND entity_id = lower(hex(OLD.id));

			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			SELECT
				'task',
				lower(hex(NEW.id)),
				CASE
					WHEN NEW.project_id IS NULL
					THEN lower(hex(NEW.id))
					ELSE lower(hex(NEW.project_id))
				END,
				NEW.title,
				COALESCE(NEW.description, '')
			WHERE NEW.deleted_at_ms IS NULL;
		END;
		`,
		`
		CREATE TRIGGER trg_search_tasks_delete
		AFTER DELETE ON tasks
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'task'
			  AND entity_id = lower(hex(OLD.id));
		END;
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_search_notes_insert
		AFTER INSERT ON notes
		WHEN NEW.archived_at_ms IS NULL
		BEGIN
			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			VALUES(
				'note',
				lower(hex(NEW.id)),
				lower(hex(COALESCE(NEW.project_id, NEW.task_id))),
				NEW.title,
				NEW.body
			);
		END;
		`,
		`
		CREATE TRIGGER trg_search_notes_update
		AFTER UPDATE ON notes
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'note'
			  AND entity_id = lower(hex(OLD.id));

			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			SELECT
				'note',
				lower(hex(NEW.id)),
				lower(hex(COALESCE(NEW.project_id, NEW.task_id))),
				NEW.title,
				NEW.body
			WHERE NEW.archived_at_ms IS NULL;
		END;
		`,
		`
		CREATE TRIGGER trg_search_notes_delete
		AFTER DELETE ON notes
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'note'
			  AND entity_id = lower(hex(OLD.id));
		END;
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_search_decisions_insert
		AFTER INSERT ON project_decisions
		WHEN NEW.archived_at_ms IS NULL
		BEGIN
			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			VALUES(
				'project_decision',
				lower(hex(NEW.id)),
				lower(hex(NEW.project_id)),
				NEW.title,
				trim(
					COALESCE(NEW.context, '') || ' ' ||
					COALESCE(NEW.decision, '') || ' ' ||
					COALESCE(NEW.rationale, '') || ' ' ||
					COALESCE(NEW.consequences, '')
				)
			);
		END;
		`,
		`
		CREATE TRIGGER trg_search_decisions_update
		AFTER UPDATE ON project_decisions
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'project_decision'
			  AND entity_id = lower(hex(OLD.id));

			INSERT INTO search_index(
				entity_type, entity_id, owner_id, title, body
			)
			SELECT
				'project_decision',
				lower(hex(NEW.id)),
				lower(hex(NEW.project_id)),
				NEW.title,
				trim(
					COALESCE(NEW.context, '') || ' ' ||
					COALESCE(NEW.decision, '') || ' ' ||
					COALESCE(NEW.rationale, '') || ' ' ||
					COALESCE(NEW.consequences, '')
				)
			WHERE NEW.archived_at_ms IS NULL;
		END;
		`,
		`
		CREATE TRIGGER trg_search_decisions_delete
		AFTER DELETE ON project_decisions
		BEGIN
			DELETE FROM search_index
			WHERE entity_type = 'project_decision'
			  AND entity_id = lower(hex(OLD.id));
		END;
		`,
	}

	for _, statement := range statements {
		if err := exec(
			"install Search synchronization trigger",
			statement,
		); err != nil {
			return err
		}
	}

	// Backfill records that existed before the FTS5 projection was installed.
	// NOT EXISTS keeps repeated initialization idempotent.
	backfill := []string{
		`
		INSERT INTO search_index(
			entity_type, entity_id, owner_id, title, body
		)
		SELECT
			'project',
			lower(hex(id)),
			lower(hex(id)),
			title,
			COALESCE(description, '')
		FROM projects p
		WHERE deleted_at_ms IS NULL
		  AND NOT EXISTS (
			SELECT 1
			FROM search_index s
			WHERE s.entity_type = 'project'
			  AND s.entity_id = lower(hex(p.id))
		  );
		`,
		`
		INSERT INTO search_index(
			entity_type, entity_id, owner_id, title, body
		)
		SELECT
			'task',
			lower(hex(id)),
			CASE
				WHEN project_id IS NULL
				THEN lower(hex(id))
				ELSE lower(hex(project_id))
			END,
			title,
			COALESCE(description, '')
		FROM tasks t
		WHERE deleted_at_ms IS NULL
		  AND NOT EXISTS (
			SELECT 1
			FROM search_index s
			WHERE s.entity_type = 'task'
			  AND s.entity_id = lower(hex(t.id))
		  );
		`,
		`
		INSERT INTO search_index(
			entity_type, entity_id, owner_id, title, body
		)
		SELECT
			'note',
			lower(hex(id)),
			lower(hex(COALESCE(project_id, task_id))),
			title,
			body
		FROM notes n
		WHERE archived_at_ms IS NULL
		  AND NOT EXISTS (
			SELECT 1
			FROM search_index s
			WHERE s.entity_type = 'note'
			  AND s.entity_id = lower(hex(n.id))
		  );
		`,
		`
		INSERT INTO search_index(
			entity_type, entity_id, owner_id, title, body
		)
		SELECT
			'project_decision',
			lower(hex(id)),
			lower(hex(project_id)),
			title,
			trim(
				COALESCE(context, '') || ' ' ||
				COALESCE(decision, '') || ' ' ||
				COALESCE(rationale, '') || ' ' ||
				COALESCE(consequences, '')
			)
		FROM project_decisions d
		WHERE archived_at_ms IS NULL
		  AND NOT EXISTS (
			SELECT 1
			FROM search_index s
			WHERE s.entity_type = 'project_decision'
			  AND s.entity_id = lower(hex(d.id))
		  );
		`,
	}

	for _, statement := range backfill {
		if err := exec(
			"backfill FTS5 search projection",
			statement,
		); err != nil {
			return err
		}
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := ensureDocumentProjection(ctx, tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit Search projection initialization: %w", err)
	}

	return nil
}

func (r *Repository) Search(
	ctx context.Context,
	matchExpression string,
	entityType domain.EntityType,
	limit int,
	offset int,
) ([]domain.SearchResult, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	rows, err := r.reader.QueryContext(ctx, `
		SELECT
			entity_type,
			entity_id,
			owner_id,
			title,
			snippet(search_index, 4, '[', ']', ' ... ', 16),
			body,
			bm25(search_index)
		FROM search_index
		WHERE search_index MATCH ?
		  AND (? = '' OR entity_type = ?)
		ORDER BY bm25(search_index), entity_type, entity_id
		LIMIT ? OFFSET ?;
	`,
		matchExpression,
		string(entityType),
		string(entityType),
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("execute FTS5 search: %w", err)
	}

	return scanSearchResults(rows)
}

func (r *Repository) FindDuplicateCandidates(
	ctx context.Context,
	matchExpression string,
	limit int,
) ([]domain.SearchResult, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}

	rows, err := r.reader.QueryContext(ctx, `
		SELECT
			entity_type,
			entity_id,
			owner_id,
			title,
			snippet(search_index, 4, '[', ']', ' ... ', 24),
			body,
			bm25(search_index)
		FROM search_index
		WHERE search_index MATCH ?
		  AND entity_type IN ('task', 'note')
		ORDER BY bm25(search_index), entity_type, entity_id
		LIMIT ?;
	`, matchExpression, limit)
	if err != nil {
		return nil, fmt.Errorf(
			"query FTS5 duplicate candidates: %w",
			err,
		)
	}

	return scanSearchResults(rows)
}

func scanSearchResults(rows *sql.Rows) ([]domain.SearchResult, error) {
	defer rows.Close()

	results := make([]domain.SearchResult, 0)

	for rows.Next() {
		var (
			entityType string
			entityHex  string
			ownerHex   string
			title      string
			preview    string
			content    string
			rank       float64
		)

		if err := rows.Scan(
			&entityType,
			&entityHex,
			&ownerHex,
			&title,
			&preview,
			&content,
			&rank,
		); err != nil {
			return nil, fmt.Errorf("scan FTS5 result: %w", err)
		}

		entityID, err := uuidFromHex(entityHex)
		if err != nil {
			return nil, fmt.Errorf("decode search entity ID: %w", err)
		}

		var ownerID *id.UUID

		if ownerHex != "" {
			decoded, err := uuidFromHex(ownerHex)
			if err != nil {
				return nil, fmt.Errorf("decode search owner ID: %w", err)
			}
			ownerID = &decoded
		}

		result, err := domain.NewSearchResult(
			domain.EntityType(entityType),
			entityID,
			ownerID,
			title,
			preview,
			content,
			rank,
		)
		if err != nil {
			return nil, fmt.Errorf("validate FTS5 result: %w", err)
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate FTS5 results: %w", err)
	}

	return results, nil
}

func uuidFromHex(value string) (id.UUID, error) {
	decoded, err := hex.DecodeString(value)
	if err != nil {
		return id.UUID{}, err
	}

	if len(decoded) != 16 {
		return id.UUID{}, fmt.Errorf(
			"UUID hex value must contain 16 bytes, got %d",
			len(decoded),
		)
	}

	var result id.UUID
	copy(result[:], decoded)

	return result, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("search repository context cannot be nil")
	}

	return ctx.Err()
}
