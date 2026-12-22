package sqlite

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBackupCancelsWhileWaitingForAnotherBackup(t *testing.T) {
	db := openTestDatabase(
		t,
		filepath.Join(t.TempDir(), "source.db"),
		newDatabaseTestKey(t),
	)

	setupCtx := databaseTestContext(t)

	_, err := db.Writer().ExecContext(
		setupCtx,
		"CREATE TABLE backup_reliability_probe (id INTEGER PRIMARY KEY)",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Writer().ExecContext(
		setupCtx,
		"INSERT INTO backup_reliability_probe(id) VALUES(1)",
	)
	if err != nil {
		t.Fatal(err)
	}

	destination := filepath.Join(
		t.TempDir(),
		"cancelled.db",
	)

	db.backupMu.Lock()

	locked := true

	defer func() {
		if locked {
			db.backupMu.Unlock()
		}
	}()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- db.BackupTo(ctx, destination)
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf(
				"backup error = %v, want deadline exceeded",
				err,
			)
		}

	case <-time.After(3 * time.Second):
		db.backupMu.Unlock()
		locked = false

		<-done

		t.Fatal("backup ignored cancellation while waiting")
	}

	db.backupMu.Unlock()
	locked = false

	if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf(
			"cancelled backup unexpectedly published a file: %v",
			err,
		)
	}

	if err := db.BackupTo(
		databaseTestContext(t),
		destination,
	); err != nil {
		t.Fatalf(
			"backup could not retry after cancellation: %v",
			err,
		)
	}

	if err := db.VerifyBackup(
		databaseTestContext(t),
		destination,
	); err != nil {
		t.Fatalf(
			"retry did not produce a valid encrypted snapshot: %v",
			err,
		)
	}

	t.Log("BACKUP_CANCELLATION=PASS")
	t.Log("BACKUP_RETRY_INTEGRITY=PASS")
}

func TestBackupPublicationNeverOverwritesExistingFile(t *testing.T) {
	dir := t.TempDir()

	first := filepath.Join(dir, "first.tmp")
	second := filepath.Join(dir, "second.tmp")
	destination := filepath.Join(dir, "final.db")

	if err := os.WriteFile(
		first,
		[]byte("first"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		second,
		[]byte("second"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	results := make(chan error, 2)

	for _, source := range []string{first, second} {
		go func(path string) {
			<-start

			results <- publishDatabaseBackup(
				path,
				destination,
			)
		}(source)
	}

	close(start)

	successes := 0
	conflicts := 0

	for range 2 {
		err := <-results

		switch {
		case err == nil:
			successes++

		case errors.Is(err, ErrBackupDestinationExists):
			conflicts++

		default:
			t.Fatalf(
				"unexpected publication outcome: %v",
				err,
			)
		}
	}

	if successes != 1 || conflicts != 1 {
		t.Fatalf(
			"successes=%d conflicts=%d",
			successes,
			conflicts,
		)
	}

	published, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}

	if string(published) != "first" &&
		string(published) != "second" {
		t.Fatal(
			"publication did not preserve a complete source file",
		)
	}

	if err := publishDatabaseBackup(
		first,
		destination,
	); !errors.Is(err, ErrBackupDestinationExists) {
		t.Fatalf(
			"replacement attempt error = %v",
			err,
		)
	}

	after, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}

	if string(after) != string(published) {
		t.Fatal("existing publication was overwritten")
	}

	t.Log("CONCURRENT_BACKUP_PUBLICATION=PASS")
	t.Log("EXISTING_BACKUP_PRESERVED=PASS")
}
func TestBackupPublicationFailureDoesNotCreateDestination(t *testing.T) {
	directory := t.TempDir()

	source := filepath.Join(directory, "missing.tmp")
	destination := filepath.Join(directory, "backup.db")

	err := publishDatabaseBackup(source, destination)

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf(
			"publication error = %v, want source not found",
			err,
		)
	}

	if _, err := os.Lstat(destination); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf(
			"failed publication created a destination: %v",
			err,
		)
	}
}
