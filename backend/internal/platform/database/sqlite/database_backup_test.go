package sqlite

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBackupToCreatesEncryptedRestorableSnapshot(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)

	sourcePath := filepath.Join(
		t.TempDir(),
		"source.db",
	)

	source := openTestDatabase(t, sourcePath, key)

	_, err := source.Writer().ExecContext(ctx, `
		CREATE TABLE backup_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create backup test table: %v", err)
	}

	const expected = "FINISHLINE_ENCRYPTED_BACKUP"

	if _, err := source.Writer().ExecContext(
		ctx,
		"INSERT INTO backup_probe(id, value) VALUES(1, ?)",
		expected,
	); err != nil {
		t.Fatalf("insert backup test record: %v", err)
	}

	backupPath := filepath.Join(
		t.TempDir(),
		"finishline-backup.db",
	)

	if err := source.BackupTo(ctx, backupPath); err != nil {
		t.Fatalf("create database backup: %v", err)
	}

	info, err := os.Stat(backupPath)
	if err != nil {
		t.Fatalf("inspect backup file: %v", err)
	}

	if info.Size() == 0 {
		t.Fatal("backup file is empty")
	}

	// Verify the snapshot is encrypted, not a plaintext SQLite file.
	header := make([]byte, 16)

	file, err := os.Open(backupPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := file.Read(header); err != nil {
		file.Close()
		t.Fatalf("read backup header: %v", err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if string(header) == "SQLite format 3\x00" {
		t.Fatal("backup contains a plaintext SQLite header")
	}

	// Restore by opening the snapshot with the original database key.
	restored, err := Open(
		ctx,
		Config{
			Path:           backupPath,
			Key:            key,
			ReaderPoolSize: 1,
		},
	)
	if err != nil {
		t.Fatalf("open encrypted backup: %v", err)
	}
	defer restored.Close()

	var actual string

	if err := restored.Reader().QueryRowContext(
		ctx,
		"SELECT value FROM backup_probe WHERE id = 1",
	).Scan(&actual); err != nil {
		t.Fatalf("read restored record: %v", err)
	}

	if actual != expected {
		t.Fatalf("restored value = %q, want %q", actual, expected)
	}

	// Do not overwrite an existing backup.
	err = source.BackupTo(ctx, backupPath)

	if !errors.Is(err, ErrBackupDestinationExists) {
		t.Fatalf(
			"second backup error = %v, want ErrBackupDestinationExists",
			err,
		)
	}
}
