package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// ensureDocumentProjection initializes rebuildable derived FTS5 data.
//
// Canonical document tables are managed exclusively by Atlas.
// This function runs inside the existing protected Search
// initialization transaction.
func ensureDocumentProjection(
	ctx context.Context,
	tx *sql.Tx,
) error {
	statements := []string{
		`
		CREATE VIRTUAL TABLE IF NOT EXISTS document_search USING fts5(
			document_id UNINDEXED,
			ordinal UNINDEXED,
			body,
			tokenize = 'unicode61 remove_diacritics 2'
		)
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_document_search_insert
		AFTER INSERT ON document_chunks
		BEGIN
			INSERT INTO document_search(
				rowid,
				document_id,
				ordinal,
				body
			) VALUES (
				NEW.rowid,
				lower(hex(NEW.document_id)),
				NEW.ordinal,
				NEW.body
			);
		END
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_document_search_delete
		AFTER DELETE ON document_chunks
		BEGIN
			DELETE FROM document_search
			WHERE rowid = OLD.rowid;
		END
		`,
		`
		CREATE TRIGGER IF NOT EXISTS trg_document_search_update
		AFTER UPDATE ON document_chunks
		BEGIN
			DELETE FROM document_search
			WHERE rowid = OLD.rowid;

			INSERT INTO document_search(
				rowid,
				document_id,
				ordinal,
				body
			) VALUES (
				NEW.rowid,
				lower(hex(NEW.document_id)),
				NEW.ordinal,
				NEW.body
			);
		END
		`,
		// Remove any outdated or orphaned projection rows.
		`
		DELETE FROM document_search
		WHERE NOT EXISTS (
			SELECT 1
			FROM document_chunks c
			WHERE c.rowid = document_search.rowid
			  AND lower(hex(c.document_id)) = document_search.document_id
			  AND c.ordinal = document_search.ordinal
			  AND c.body = document_search.body
		)
		`,
		// Backfill missing projection rows without rebuilding
		// existing valid entries.
		`
		INSERT INTO document_search(
			rowid,
			document_id,
			ordinal,
			body
		)
		SELECT
			c.rowid,
			lower(hex(c.document_id)),
			c.ordinal,
			c.body
		FROM document_chunks c
		WHERE NOT EXISTS (
			SELECT 1
			FROM document_search f
			WHERE f.rowid = c.rowid
		)
		`,
	}

	for i, statement := range statements {
		if _, err := tx.ExecContext(
			ctx,
			statement,
		); err != nil {
			return fmt.Errorf(
				"initialize document FTS projection step %d: %w",
				i+1,
				err,
			)
		}
	}

	return nil
}
