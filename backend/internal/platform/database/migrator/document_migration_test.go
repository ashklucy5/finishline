package migrator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ariga.io/atlas/sql/migrate"
	atlassqlite "ariga.io/atlas/sql/sqlite"

	"github.com/ashklucy5/finishline/backend/internal/buildinfo"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestPhase8DProtectedMigrationUpgrade(t *testing.T) {
	database, key, databasePath, ctx :=
		newRecoveryTestDatabase(t)

	const baselineVersion = "20261220134329"

	// Reconstruct the accepted database using the existing
	// Atlas-generated migration history.
	func() {
		directory, err := openEmbeddedDirectory()
		if err != nil {
			t.Fatal(err)
		}
		defer directory.Close()

		driver, err := atlassqlite.Open(database.Writer())
		if err != nil {
			t.Fatal(err)
		}

		store, err := NewRevisionStore(database.Writer())
		if err != nil {
			t.Fatal(err)
		}

		if err := store.EnsureSchema(ctx); err != nil {
			t.Fatal(err)
		}

		executor, err := migrate.NewExecutor(
			driver,
			directory,
			store,
			migrate.WithOperatorVersion(buildinfo.Version),
			migrate.WithExecOrder(migrate.ExecOrderLinear),
		)
		if err != nil {
			t.Fatal(err)
		}

		if err := executor.ExecuteN(ctx, 17); err != nil {
			t.Fatal(err)
		}
	}()

	projectID := id.UUID{1}
	noteID := id.UUID{2}
	attachmentID := id.UUID{3}

	checksum := strings.Repeat("a", 64)
	at := time.Now().UnixMilli()

	exec := func(
		db *sqlite.Database,
		query string,
		args ...any,
	) {
		t.Helper()

		if _, err := db.Writer().ExecContext(
			ctx,
			query,
			args...,
		); err != nil {
			t.Fatal(err)
		}
	}

	assertBaseline := func(db *sqlite.Database) {
		t.Helper()

		var title, body, filename, hash string

		err := db.Reader().QueryRowContext(ctx, `
			SELECT
				p.title,
				n.body,
				a.file_name,
				a.sha256
			FROM attachment_metadata a
			JOIN notes n ON n.id = a.note_id
			JOIN projects p ON p.id = n.project_id
			WHERE a.id = ?
		`, attachmentID.Bytes()).Scan(
			&title,
			&body,
			&filename,
			&hash,
		)

		if err != nil {
			t.Fatal(err)
		}

		if title != "Baseline project" ||
			body != "Preserve original note content" ||
			filename != "baseline.txt" ||
			hash != checksum {
			t.Fatal("existing project, note or attachment changed")
		}
	}

	assertRevisionCount := func(
		db *sqlite.Database,
		expected int,
	) {
		t.Helper()

		store, err := NewRevisionStore(db.Writer())
		if err != nil {
			t.Fatal(err)
		}

		revisions, err := store.ReadRevisions(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if len(revisions) != expected {
			t.Fatalf(
				"revision count = %d, expected %d",
				len(revisions),
				expected,
			)
		}

		if revisions[16].Version != baselineVersion {
			t.Fatal("accepted migration baseline changed")
		}
	}

	assertDocumentTables := func(
		db *sqlite.Database,
		expected int,
	) {
		t.Helper()

		var count int

		err := db.Reader().QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM sqlite_schema
			WHERE type = 'table'
			  AND name IN ('documents', 'document_chunks')
		`).Scan(&count)

		if err != nil {
			t.Fatal(err)
		}

		if count != expected {
			t.Fatalf(
				"document table count = %d, expected %d",
				count,
				expected,
			)
		}
	}

	exec(database, `
		INSERT INTO projects(
			id, title, created_at_ms, updated_at_ms
		) VALUES (?, ?, ?, ?)
	`,
		projectID.Bytes(),
		"Baseline project",
		at,
		at,
	)

	exec(database, `
		INSERT INTO notes(
			id, owner_type, project_id,
			title, body, created_at_ms, updated_at_ms
		) VALUES (?, 'project', ?, ?, ?, ?, ?)
	`,
		noteID.Bytes(),
		projectID.Bytes(),
		"Baseline note",
		"Preserve original note content",
		at,
		at,
	)

	exec(database, `
		INSERT INTO attachment_metadata(
			id, note_id, file_name, relative_path,
			mime_type, size_bytes, sha256, created_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		attachmentID.Bytes(),
		noteID.Bytes(),
		"baseline.txt",
		"attachments/"+attachmentID.String()+".flatt",
		"text/plain",
		3,
		checksum,
		at,
	)

	assertRevisionCount(database, 17)
	assertDocumentTables(database, 0)
	assertBaseline(database)

	t.Log("BASELINE_17_REVISIONS=PASS")

	// Perform the upgrade through the existing protected
	// FINISHLINE migration system.
	recoveryDirectory := filepath.Join(
		t.TempDir(),
		".recovery",
	)

	point, err := Begin(
		ctx,
		database,
		recoveryDirectory,
	)
	if err != nil {
		t.Fatal(err)
	}

	applied, err := Apply(ctx, database.Writer(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if applied.RevisionCount < 18 {
		t.Fatal("document intelligence migration not applied")
	}

	assertDocumentTables(database, 2)
	assertBaseline(database)

	t.Log("PROTECTED_DOCUMENT_MIGRATION=PASS")
	t.Log("EXISTING_DATA_PRESERVED=PASS")

	// Verify cascade deletion within a disposable transaction.
	func() {
		tx, err := database.Writer().BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()

		_, err = tx.ExecContext(ctx, `
			INSERT INTO documents(
				id, source_revision, source_sha256,
				extractor_version, extractor, status,
				extracted_runes, chunk_count, processed_at_ms
			) VALUES (
				?, 1, ?, 1, 'text_utf8',
				'indexed', 3, 1, ?
			)
		`, attachmentID.Bytes(), checksum, at)

		if err != nil {
			t.Fatal(err)
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO document_chunks(
				document_id, ordinal,
				start_rune, end_rune, body
			) VALUES (?, 0, 0, 3, 'abc')
		`, attachmentID.Bytes())

		if err != nil {
			t.Fatal(err)
		}

		_, err = tx.ExecContext(ctx, `
			DELETE FROM attachment_metadata
			WHERE id = ?
		`, attachmentID.Bytes())

		if err != nil {
			t.Fatal(err)
		}

		var docs, chunks int

		err = tx.QueryRowContext(ctx, `
			SELECT
				(SELECT COUNT(*) FROM documents WHERE id = ?),
				(SELECT COUNT(*) FROM document_chunks WHERE document_id = ?)
		`,
			attachmentID.Bytes(),
			attachmentID.Bytes(),
		).Scan(&docs, &chunks)

		if err != nil {
			t.Fatal(err)
		}

		if docs != 0 || chunks != 0 {
			t.Fatal("document cascade deletion failed")
		}
	}()

	assertBaseline(database)

	t.Log("DOCUMENT_CASCADE_DELETE=PASS")

	// Rehearse an interrupted/failed upgrade by restoring
	// the verified pre-migration recovery snapshot.
	backupPath := point.BackupPath()

	if err := point.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("recovery snapshot missing: %v", err)
	}

	restored, err := sqlite.Open(
		ctx,
		sqlite.Config{
			Path:           databasePath,
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()

	assertRevisionCount(restored, 17)
	assertDocumentTables(restored, 0)
	assertBaseline(restored)

	t.Log("DOCUMENT_MIGRATION_ROLLBACK=PASS")
	t.Log("RECOVERY_SNAPSHOT_PRESERVED=PASS")

	// Repeat the upgrade and commit its recovery point.
	secondPoint, err := Begin(
		ctx,
		restored,
		recoveryDirectory,
	)
	if err != nil {
		t.Fatal(err)
	}

	reapplied, err := Apply(ctx, restored.Writer(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if reapplied != applied {
		t.Fatal("migration result changed after recovery")
	}

	assertDocumentTables(restored, 2)
	assertBaseline(restored)

	commit, err := secondPoint.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !commit.DatabaseChanged || commit.SnapshotPath == "" {
		t.Fatal("pre-upgrade recovery evidence was not retained")
	}

	if _, err := os.Stat(commit.SnapshotPath); err != nil {
		t.Fatal(err)
	}

	// Repeated startup must not execute another migration.
	repeated, err := Apply(ctx, restored.Writer(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if repeated != reapplied {
		t.Fatal("migration execution is not idempotent")
	}

	t.Log("DOCUMENT_MIGRATION_REAPPLY=PASS")
	t.Log("DOCUMENT_MIGRATION_IDEMPOTENCY=PASS")
	t.Logf("FINAL_MIGRATION_REVISION_COUNT=%d", repeated.RevisionCount)
}
