package sqlite

import (
	"database/sql"
	"sync"
	"testing"
)

func TestWriterTransactionCommitAndRollback(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)

	database := openTestDatabase(
		t,
		t.TempDir()+"/transaction.db",
		key,
	)

	_, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE transaction_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create transaction probe: %v", err)
	}

	// Commit two records atomically.
	commitTx, err := database.Writer().BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin commit transaction: %v", err)
	}
	defer commitTx.Rollback()

	for _, id := range []int{1, 2} {
		if _, err := commitTx.ExecContext(
			ctx,
			"INSERT INTO transaction_probe(id, value) VALUES(?, ?)",
			id,
			"committed",
		); err != nil {
			t.Fatalf("insert committed record %d: %v", id, err)
		}
	}

	if err := commitTx.Commit(); err != nil {
		t.Fatalf("commit transaction: %v", err)
	}

	// Insert a third record and explicitly roll back.
	rollbackTx, err := database.Writer().BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin rollback transaction: %v", err)
	}

	if _, err := rollbackTx.ExecContext(
		ctx,
		"INSERT INTO transaction_probe(id, value) VALUES(?, ?)",
		3,
		"must-be-rolled-back",
	); err != nil {
		rollbackTx.Rollback()
		t.Fatalf("insert rollback record: %v", err)
	}

	if err := rollbackTx.Rollback(); err != nil {
		t.Fatalf("rollback transaction: %v", err)
	}

	var committedCount int
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM transaction_probe WHERE id IN (1, 2)",
	).Scan(&committedCount); err != nil {
		t.Fatalf("count committed records: %v", err)
	}

	if committedCount != 2 {
		t.Fatalf("committed record count = %d, want 2", committedCount)
	}

	var rolledBackCount int
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM transaction_probe WHERE id = 3",
	).Scan(&rolledBackCount); err != nil {
		t.Fatalf("count rolled-back records: %v", err)
	}

	if rolledBackCount != 0 {
		t.Fatalf("rolled-back record count = %d, want 0", rolledBackCount)
	}

	t.Log("TRANSACTION_COMMIT=PASS")
	t.Log("TRANSACTION_ROLLBACK=PASS")
	t.Log("TRANSACTION_ATOMICITY=PASS")
}

func TestWALReaderSnapshotConsistency(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)

	database := openTestDatabase(
		t,
		t.TempDir()+"/wal-snapshot.db",
		key,
	)

	_, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE wal_snapshot_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create WAL snapshot table: %v", err)
	}

	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO wal_snapshot_probe(id, value) VALUES(1, 'first')",
	); err != nil {
		t.Fatalf("insert initial record: %v", err)
	}

	readerConn, err := database.Reader().Conn(ctx)
	if err != nil {
		t.Fatalf("acquire reader connection: %v", err)
	}
	defer readerConn.Close()

	readerTx, err := readerConn.BeginTx(
		ctx,
		&sql.TxOptions{ReadOnly: true},
	)
	if err != nil {
		t.Fatalf("begin reader snapshot: %v", err)
	}
	defer readerTx.Rollback()

	// This query establishes the WAL read snapshot.
	var initialCount int
	if err := readerTx.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM wal_snapshot_probe",
	).Scan(&initialCount); err != nil {
		t.Fatalf("read initial snapshot: %v", err)
	}

	if initialCount != 1 {
		t.Fatalf("initial snapshot count = %d, want 1", initialCount)
	}

	// A writer must be able to commit while the reader
	// retains its existing WAL snapshot.
	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO wal_snapshot_probe(id, value) VALUES(2, 'second')",
	); err != nil {
		t.Fatalf("writer blocked by WAL reader: %v", err)
	}

	// The existing reader transaction must still see its
	// original snapshot.
	var snapshotCount int
	if err := readerTx.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM wal_snapshot_probe",
	).Scan(&snapshotCount); err != nil {
		t.Fatalf("read retained snapshot: %v", err)
	}

	if snapshotCount != initialCount {
		t.Fatalf(
			"reader snapshot changed from %d to %d",
			initialCount,
			snapshotCount,
		)
	}

	if err := readerTx.Commit(); err != nil {
		t.Fatalf("commit reader transaction: %v", err)
	}

	// A new read after ending the transaction must see
	// the writer's committed record.
	var latestCount int
	if err := readerConn.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM wal_snapshot_probe",
	).Scan(&latestCount); err != nil {
		t.Fatalf("read latest snapshot: %v", err)
	}

	if latestCount != 2 {
		t.Fatalf("latest snapshot count = %d, want 2", latestCount)
	}

	t.Log("WAL_READER_SNAPSHOT_STABILITY=PASS")
	t.Log("WAL_WRITER_CONCURRENT_COMMIT=PASS")
	t.Log("WAL_SNAPSHOT_REFRESH=PASS")
}

func TestWALCheckpointAfterWrites(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)

	database := openTestDatabase(
		t,
		t.TempDir()+"/wal-checkpoint.db",
		key,
	)

	_, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE wal_checkpoint_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create checkpoint table: %v", err)
	}

	tx, err := database.Writer().BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin checkpoint transaction: %v", err)
	}
	defer tx.Rollback()

	for i := 1; i <= 32; i++ {
		if _, err := tx.ExecContext(
			ctx,
			"INSERT INTO wal_checkpoint_probe(id, value) VALUES(?, ?)",
			i,
			"checkpoint-test",
		); err != nil {
			t.Fatalf("insert checkpoint record %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("commit checkpoint records: %v", err)
	}

	var busy, logFrames, checkpointedFrames int

	if err := database.Writer().QueryRowContext(
		ctx,
		"PRAGMA wal_checkpoint(TRUNCATE)",
	).Scan(&busy, &logFrames, &checkpointedFrames); err != nil {
		t.Fatalf("execute WAL checkpoint: %v", err)
	}

	if busy != 0 {
		t.Fatalf("WAL checkpoint busy result = %d, want 0", busy)
	}

	var journalMode string
	if err := database.Writer().QueryRowContext(
		ctx,
		"PRAGMA journal_mode",
	).Scan(&journalMode); err != nil {
		t.Fatalf("verify journal mode after checkpoint: %v", err)
	}

	if journalMode != "wal" {
		t.Fatalf("journal mode after checkpoint = %q, want wal", journalMode)
	}

	var recordCount int
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM wal_checkpoint_probe",
	).Scan(&recordCount); err != nil {
		t.Fatalf("verify checkpointed records: %v", err)
	}

	if recordCount != 32 {
		t.Fatalf("record count after checkpoint = %d, want 32", recordCount)
	}

	t.Logf(
		"WAL_CHECKPOINT=PASS (log=%d checkpointed=%d)",
		logFrames,
		checkpointedFrames,
	)
	t.Log("WAL_MODE_PRESERVED=PASS")
	t.Log("CHECKPOINTED_DATA_PERSISTENCE=PASS")
}

func TestConcurrentReadersAndWriter(t *testing.T) {
	key := newDatabaseTestKey(t)
	ctx := databaseTestContext(t)

	database := openTestDatabase(
		t,
		t.TempDir()+"/concurrency.db",
		key,
	)

	_, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE concurrency_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create concurrency table: %v", err)
	}

	const (
		readerCount = 4
		readCount   = 100
		writeCount  = 100
	)

	start := make(chan struct{})
	errorsFound := make(chan error, readerCount+1)

	var wg sync.WaitGroup
	wg.Add(readerCount + 1)

	// Start multiple independent readers.
	for readerID := 0; readerID < readerCount; readerID++ {
		go func() {
			defer wg.Done()
			<-start

			for i := 0; i < readCount; i++ {
				var count int

				if err := database.Reader().QueryRowContext(
					ctx,
					"SELECT COUNT(*) FROM concurrency_probe",
				).Scan(&count); err != nil {
					errorsFound <- err
					return
				}

				if count < 0 || count > writeCount {
					errorsFound <- &unexpectedCountError{
						count: count,
					}
					return
				}
			}
		}()
	}

	// Run writes concurrently with the readers.
	go func() {
		defer wg.Done()
		<-start

		for i := 1; i <= writeCount; i++ {
			if _, err := database.Writer().ExecContext(
				ctx,
				"INSERT INTO concurrency_probe(id, value) VALUES(?, ?)",
				i,
				"concurrent-write",
			); err != nil {
				errorsFound <- err
				return
			}
		}
	}()

	close(start)
	wg.Wait()
	close(errorsFound)

	for err := range errorsFound {
		t.Errorf("concurrent database operation failed: %v", err)
	}

	var finalCount int
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM concurrency_probe",
	).Scan(&finalCount); err != nil {
		t.Fatalf("read final concurrency count: %v", err)
	}

	if finalCount != writeCount {
		t.Fatalf(
			"final record count = %d, want %d",
			finalCount,
			writeCount,
		)
	}

	t.Log("CONCURRENT_READS_AND_WRITES=PASS")
	t.Log("NO_LOST_WRITES=PASS")
	t.Log("FINAL_RECORD_COUNT=100")
}

type unexpectedCountError struct {
	count int
}

func (e *unexpectedCountError) Error() string {
	return "unexpected concurrent read count"
}
