package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestIndependentHandlesSerializeWriters(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)
	path := t.TempDir() + "/independent-handles.db"

	first := openTestDatabase(t, path, key)
	second := openTestDatabase(t, path, key)

	_, err := first.Writer().ExecContext(ctx, `
		CREATE TABLE independent_writer_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create independent writer table: %v", err)
	}

	// Acquire an immediate write transaction on the first handle.
	firstTx, err := first.Writer().BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin first writer transaction: %v", err)
	}
	defer firstTx.Rollback()

	if _, err := firstTx.ExecContext(
		ctx,
		"INSERT INTO independent_writer_probe(id, value) VALUES(1, 'first')",
	); err != nil {
		t.Fatalf("insert through first handle: %v", err)
	}

	started := make(chan struct{})
	result := make(chan error, 1)

	startTime := time.Now()

	go func() {
		close(started)

		_, err := second.Writer().ExecContext(
			ctx,
			"INSERT INTO independent_writer_probe(id, value) VALUES(2, 'second')",
		)

		result <- err
	}()

	<-started

	// Confirm that the second writer has not bypassed
	// the first handle's active write transaction.
	select {
	case err := <-result:
		t.Fatalf("second writer completed while first transaction held lock: %v", err)

	case <-time.After(300 * time.Millisecond):
	}

	// Release the first writer before the busy timeout expires.
	if err := firstTx.Commit(); err != nil {
		t.Fatalf("commit first writer transaction: %v", err)
	}

	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("second writer failed after lock release: %v", err)
		}

	case <-time.After(3 * time.Second):
		t.Fatal("second writer did not resume after first transaction committed")
	}

	elapsed := time.Since(startTime)

	var count int
	if err := first.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM independent_writer_probe",
	).Scan(&count); err != nil {
		t.Fatalf("count independent writer records: %v", err)
	}

	if count != 2 {
		t.Fatalf("record count = %d, want 2", count)
	}

	t.Logf("INDEPENDENT_HANDLE_WRITE_SERIALIZATION=PASS (%s)", elapsed)
	t.Log("SECOND_WRITER_RESUMES_AFTER_RELEASE=PASS")
	t.Log("NO_LOST_WRITES=PASS")
}

func TestIndependentHandlesRespectBusyTimeout(t *testing.T) {
	key := newDatabaseTestKey(t)
	path := t.TempDir() + "/busy-timeout.db"

	ctx, cancel := context.WithTimeout(
		context.Background(),
		12*time.Second,
	)
	defer cancel()

	first := openTestDatabase(t, path, key)
	second := openTestDatabase(t, path, key)

	_, err := first.Writer().ExecContext(ctx, `
		CREATE TABLE busy_timeout_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create busy timeout table: %v", err)
	}

	firstTx, err := first.Writer().BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin lock-holding transaction: %v", err)
	}
	defer firstTx.Rollback()

	if _, err := firstTx.ExecContext(
		ctx,
		"INSERT INTO busy_timeout_probe(id, value) VALUES(1, 'uncommitted')",
	); err != nil {
		t.Fatalf("insert lock-holding record: %v", err)
	}

	started := make(chan struct{})
	result := make(chan error, 1)

	startTime := time.Now()

	go func() {
		close(started)

		_, err := second.Writer().ExecContext(
			ctx,
			"INSERT INTO busy_timeout_probe(id, value) VALUES(2, 'blocked')",
		)

		result <- err
	}()

	<-started

	// Ensure the second handle cannot write while the
	// first transaction continues holding its write lock.
	select {
	case err := <-result:
		t.Fatalf("second writer completed before timeout: %v", err)

	case <-time.After(300 * time.Millisecond):
	}

	var writeErr error

	select {
	case writeErr = <-result:

	case <-time.After(8 * time.Second):
		t.Fatal("second writer exceeded the expected busy timeout")
	}

	elapsed := time.Since(startTime)

	if writeErr == nil {
		t.Fatal("second writer unexpectedly succeeded while lock remained held")
	}

	message := strings.ToLower(writeErr.Error())

	if !strings.Contains(message, "locked") &&
		!strings.Contains(message, "busy") {
		t.Fatalf("expected SQLite lock/busy error, received: %v", writeErr)
	}

	// The configured busy timeout is five seconds.
	// Allow reasonable scheduling variation.
	if elapsed < 4*time.Second || elapsed > 8*time.Second {
		t.Fatalf(
			"lock wait duration = %s, expected approximately 5 seconds",
			elapsed,
		)
	}

	if err := firstTx.Rollback(); err != nil &&
		!errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("rollback lock-holding transaction: %v", err)
	}

	var count int
	if err := first.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM busy_timeout_probe",
	).Scan(&count); err != nil {
		t.Fatalf("verify database after contention: %v", err)
	}

	if count != 0 {
		t.Fatalf(
			"record count after rollback = %d, want 0",
			count,
		)
	}

	t.Logf("BUSY_TIMEOUT_ENFORCED=PASS (%s)", elapsed)
	t.Logf("SQLITE_BUSY_ERROR=PASS (%v)", writeErr)
	t.Log("NO_PARTIAL_WRITE_AFTER_CONTENTION=PASS")
}
