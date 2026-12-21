package sqlite

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRestoreFromBackupRestoresVerifiedSnapshot(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)

	databasePath := filepath.Join(t.TempDir(), "finishline.db")
	database := openTestDatabase(t, databasePath, key)

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE restore_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`); err != nil {
		t.Fatalf("create original table: %v", err)
	}

	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO restore_probe(id, value) VALUES(1, 'before-migration')",
	); err != nil {
		t.Fatalf("insert original record: %v", err)
	}

	recoveryDirectory := filepath.Join(t.TempDir(), ".recovery")
	if err := os.MkdirAll(recoveryDirectory, 0700); err != nil {
		t.Fatalf("create recovery directory: %v", err)
	}

	backupPath := filepath.Join(recoveryDirectory, "before-migration.db")
	if err := database.BackupTo(ctx, backupPath); err != nil {
		t.Fatalf("create recovery snapshot: %v", err)
	}
	if err := database.VerifyBackup(ctx, backupPath); err != nil {
		t.Fatalf("verify recovery snapshot: %v", err)
	}

	if _, err := database.Writer().ExecContext(ctx, `
		UPDATE restore_probe
		SET value = 'partially-migrated'
		WHERE id = 1
	`); err != nil {
		t.Fatalf("apply partial data change: %v", err)
	}
	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE partial_migration_probe (
			id INTEGER PRIMARY KEY
		)
	`); err != nil {
		t.Fatalf("apply partial schema change: %v", err)
	}

	if err := database.RestoreFromBackup(ctx, backupPath); err != nil {
		t.Fatalf("restore verified snapshot: %v", err)
	}

	restored, err := Open(
		ctx,
		Config{
			Path:           databasePath,
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		t.Fatalf("reopen restored database: %v", err)
	}
	defer restored.Close()

	var actualValue string
	if err := restored.Reader().QueryRowContext(
		ctx,
		"SELECT value FROM restore_probe WHERE id = 1",
	).Scan(&actualValue); err != nil {
		t.Fatalf("read restored record: %v", err)
	}
	if actualValue != "before-migration" {
		t.Fatalf("restored value = %q, want before-migration", actualValue)
	}

	var partialTableCount int
	if err := restored.Reader().QueryRowContext(
		ctx,
		`
		SELECT COUNT(*)
		FROM sqlite_master
		WHERE type = 'table'
		  AND name = 'partial_migration_probe'
		`,
	).Scan(&partialTableCount); err != nil {
		t.Fatalf("inspect partial migration table: %v", err)
	}
	if partialTableCount != 0 {
		t.Fatal("partial migration table remained after restore")
	}

	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("recovery snapshot was not preserved: %v", err)
	}

	failedMigrationDirectories, err := filepath.Glob(
		filepath.Join(filepath.Dir(databasePath), ".recovery", "failed-migration-*"),
	)
	if err != nil {
		t.Fatalf("find failed-migration preservation directory: %v", err)
	}
	if len(failedMigrationDirectories) != 1 {
		t.Fatalf(
			"failed-migration preservation directories = %d, want 1",
			len(failedMigrationDirectories),
		)
	}

	t.Log("VERIFIED_SNAPSHOT_RESTORED=PASS")
	t.Log("PARTIAL_SCHEMA_CHANGE_REMOVED=PASS")
	t.Log("PARTIAL_DATA_CHANGE_REMOVED=PASS")
	t.Log("RECOVERY_SNAPSHOT_PRESERVED=PASS")
	t.Log("FAILED_DATABASE_PRESERVED=PASS")
}

func TestRestoreFromBackupRejectsInvalidSnapshotWithoutClosingDatabase(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)

	database := openTestDatabase(
		t,
		filepath.Join(t.TempDir(), "still-open.db"),
		key,
	)

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE live_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`); err != nil {
		t.Fatalf("create live probe table: %v", err)
	}

	invalidSnapshot := filepath.Join(t.TempDir(), "invalid.db")
	if err := os.WriteFile(invalidSnapshot, []byte("not a SQLCipher database"), 0600); err != nil {
		t.Fatalf("write invalid snapshot: %v", err)
	}

	if err := database.RestoreFromBackup(ctx, invalidSnapshot); err == nil {
		t.Fatal("restore accepted an invalid snapshot")
	}

	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO live_probe(id, value) VALUES(1, 'still-open')",
	); err != nil {
		t.Fatalf("live database was closed after invalid snapshot rejection: %v", err)
	}

	var actual string
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT value FROM live_probe WHERE id = 1",
	).Scan(&actual); err != nil {
		t.Fatalf("read live database after rejected restore: %v", err)
	}
	if actual != "still-open" {
		t.Fatalf("live database value = %q, want still-open", actual)
	}
}
