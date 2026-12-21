package migrator

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
)

func newRecoveryTestDatabase(
	t *testing.T,
) (*sqlite.Database, []byte, string, context.Context) {
	t.Helper()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate SQLCipher test key: %v", err)
	}
	t.Cleanup(func() {
		clear(key)
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	t.Cleanup(cancel)

	databasePath := filepath.Join(t.TempDir(), "finishline.db")
	database, err := sqlite.Open(
		ctx,
		sqlite.Config{
			Path:           databasePath,
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		t.Fatalf("open recovery test database: %v", err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close recovery test database: %v", err)
		}
	})

	return database, key, databasePath, ctx
}

func TestRecoveryPointRollbackRestoresDatabase(t *testing.T) {
	database, key, databasePath, ctx := newRecoveryTestDatabase(t)

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE recovery_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`); err != nil {
		t.Fatalf("create baseline table: %v", err)
	}
	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO recovery_probe(id, value) VALUES(1, 'baseline')",
	); err != nil {
		t.Fatalf("insert baseline record: %v", err)
	}

	recoveryDirectory := filepath.Join(t.TempDir(), ".recovery")
	point, err := Begin(ctx, database, recoveryDirectory)
	if err != nil {
		t.Fatalf("begin recovery point: %v", err)
	}
	backupPath := point.BackupPath()

	if _, err := database.Writer().ExecContext(
		ctx,
		"UPDATE recovery_probe SET value = 'partial' WHERE id = 1",
	); err != nil {
		t.Fatalf("apply partial data change: %v", err)
	}
	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE partial_recovery_probe (
			id INTEGER PRIMARY KEY
		)
	`); err != nil {
		t.Fatalf("apply partial schema change: %v", err)
	}

	if err := point.Rollback(ctx); err != nil {
		t.Fatalf("rollback recovery point: %v", err)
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
		t.Fatalf("reopen database after rollback: %v", err)
	}
	defer restored.Close()

	var actual string
	if err := restored.Reader().QueryRowContext(
		ctx,
		"SELECT value FROM recovery_probe WHERE id = 1",
	).Scan(&actual); err != nil {
		t.Fatalf("read baseline record after rollback: %v", err)
	}
	if actual != "baseline" {
		t.Fatalf("restored record = %q, want baseline", actual)
	}

	var partialTableCount int
	if err := restored.Reader().QueryRowContext(
		ctx,
		`
		SELECT COUNT(*)
		FROM sqlite_master
		WHERE type = 'table'
		  AND name = 'partial_recovery_probe'
		`,
	).Scan(&partialTableCount); err != nil {
		t.Fatalf("inspect partial table after rollback: %v", err)
	}
	if partialTableCount != 0 {
		t.Fatal("partial schema change remained after rollback")
	}

	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("verified recovery snapshot was not preserved: %v", err)
	}

	t.Log("BEGIN_RECOVERY_POINT=PASS")
	t.Log("ROLLBACK_RESTORES_SCHEMA=PASS")
	t.Log("ROLLBACK_RESTORES_DATA=PASS")
	t.Log("RECOVERY_SNAPSHOT_RETAINED=PASS")
}

func TestRecoverPendingRestoresAfterInterruptedStartup(t *testing.T) {
	database, key, databasePath, ctx := newRecoveryTestDatabase(t)

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE interrupted_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`); err != nil {
		t.Fatalf("create baseline table: %v", err)
	}
	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO interrupted_probe(id, value) VALUES(1, 'before-interruption')",
	); err != nil {
		t.Fatalf("insert baseline record: %v", err)
	}

	recoveryDirectory := filepath.Join(t.TempDir(), ".recovery")
	point, err := Begin(ctx, database, recoveryDirectory)
	if err != nil {
		t.Fatalf("begin recovery point: %v", err)
	}
	backupPath := point.BackupPath()

	if _, err := database.Writer().ExecContext(
		ctx,
		"UPDATE interrupted_probe SET value = 'partial' WHERE id = 1",
	); err != nil {
		t.Fatalf("apply partial data change: %v", err)
	}
	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE interrupted_partial_probe (
			id INTEGER PRIMARY KEY
		)
	`); err != nil {
		t.Fatalf("apply partial schema change: %v", err)
	}

	// Simulate process termination while a migration is in progress.
	if err := database.Close(); err != nil {
		t.Fatalf("close database to simulate process termination: %v", err)
	}

	// Simulate an interruption during the file swap: the main database file
	// is absent, while the durable pending marker and snapshot remain.
	if err := os.Remove(databasePath); err != nil {
		t.Fatalf("simulate missing database file: %v", err)
	}

	recovered, err := RecoverPending(
		ctx,
		databasePath,
		key,
		recoveryDirectory,
	)
	if err != nil {
		t.Fatalf("recover interrupted startup: %v", err)
	}
	if !recovered {
		t.Fatal("pending recovery marker was not detected")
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
		t.Fatalf("open database after crash recovery: %v", err)
	}
	defer restored.Close()

	var actual string
	if err := restored.Reader().QueryRowContext(
		ctx,
		"SELECT value FROM interrupted_probe WHERE id = 1",
	).Scan(&actual); err != nil {
		t.Fatalf("read baseline record after crash recovery: %v", err)
	}
	if actual != "before-interruption" {
		t.Fatalf("restored value = %q, want before-interruption", actual)
	}

	var partialTableCount int
	if err := restored.Reader().QueryRowContext(
		ctx,
		`
		SELECT COUNT(*)
		FROM sqlite_master
		WHERE type = 'table'
		  AND name = 'interrupted_partial_probe'
		`,
	).Scan(&partialTableCount); err != nil {
		t.Fatalf("inspect partial table after crash recovery: %v", err)
	}
	if partialTableCount != 0 {
		t.Fatal("partial table remained after crash recovery")
	}

	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("recovery snapshot was not preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(recoveryDirectory, pendingRecoveryMarkerName)); !os.IsNotExist(err) {
		t.Fatalf("pending recovery marker was not removed: %v", err)
	}

	t.Log("DURABLE_PENDING_RECOVERY_MARKER=PASS")
	t.Log("RECOVERY_BEFORE_SQLITE_OPEN=PASS")
	t.Log("MISSING_DATABASE_FILE_RECOVERED=PASS")
	t.Log("INTERRUPTED_SCHEMA_AND_DATA_RESTORED=PASS")
}

func TestRecoveryPointCommitRemovesSnapshotWhenDatabaseUnchanged(t *testing.T) {
	database, _, _, ctx := newRecoveryTestDatabase(t)

	point, err := Begin(
		ctx,
		database,
		filepath.Join(t.TempDir(), ".recovery"),
	)
	if err != nil {
		t.Fatalf("begin recovery point: %v", err)
	}

	backupPath := point.BackupPath()
	result, err := point.Commit(ctx)
	if err != nil {
		t.Fatalf("commit unchanged recovery point: %v", err)
	}

	if result.DatabaseChanged {
		t.Fatal("unchanged database was reported as modified")
	}
	if result.SnapshotPath != "" && result.CleanupWarning == nil {
		t.Fatalf("unused snapshot path unexpectedly retained: %q", result.SnapshotPath)
	}
	if _, err := os.Stat(backupPath); err == nil {
		t.Fatal("unused recovery snapshot was not removed")
	} else if !os.IsNotExist(err) {
		t.Fatalf("inspect unused recovery snapshot: %v", err)
	}

	t.Log("UNCHANGED_DATABASE_SNAPSHOT_CLEANUP=PASS")
}

func TestRecoveryPointCommitRetainsSnapshotAfterSchemaChange(t *testing.T) {
	database, _, _, ctx := newRecoveryTestDatabase(t)

	point, err := Begin(
		ctx,
		database,
		filepath.Join(t.TempDir(), ".recovery"),
	)
	if err != nil {
		t.Fatalf("begin recovery point: %v", err)
	}

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE committed_recovery_probe (
			id INTEGER PRIMARY KEY
		)
	`); err != nil {
		t.Fatalf("apply schema change: %v", err)
	}

	result, err := point.Commit(ctx)
	if err != nil {
		t.Fatalf("commit changed recovery point: %v", err)
	}
	if !result.DatabaseChanged {
		t.Fatal("schema change was not detected")
	}
	if result.SnapshotPath == "" {
		t.Fatal("recovery snapshot was not retained")
	}
	if _, err := os.Stat(result.SnapshotPath); err != nil {
		t.Fatalf("retained recovery snapshot is missing: %v", err)
	}

	t.Log("CHANGED_DATABASE_DETECTED=PASS")
	t.Log("PREVIOUS_SCHEMA_SNAPSHOT_RETAINED=PASS")
}
