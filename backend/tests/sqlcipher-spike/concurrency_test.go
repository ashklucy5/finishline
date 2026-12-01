package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sqlite3 "github.com/0xCarbon/go-sqlite3"
)

type cipherTestConnector struct {
	driver *sqlite3.SQLiteDriver
	dsn    string
}

func (c *cipherTestConnector) Connect(
	ctx context.Context,
) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return c.driver.Open(c.dsn)
}

func (c *cipherTestConnector) Driver() driver.Driver {
	return c.driver
}

func TestConcurrentReadersAndWriters(t *testing.T) {
	const (
		maxConnections = 12
		writerCount    = 6
		readerCount    = 4
		rowsPerWriter  = 240
		batchSize      = 20
		readerQueries  = 300
		busyTimeoutMS  = 5000
	)

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(
		t.TempDir(),
		"concurrency.db",
	)

	dsn := fmt.Sprintf(
		"%s?_busy_timeout=%d",
		dbPath,
		busyTimeoutMS,
	)

	sqliteDriver := &sqlite3.SQLiteDriver{
		EncryptionKeyBytes: key,
	}

	db := sql.OpenDB(&cipherTestConnector{
		driver: sqliteDriver,
		dsn:    dsn,
	})

	db.SetMaxOpenConns(maxConnections)
	db.SetMaxIdleConns(maxConnections)

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("database close: %v", err)
		}

		for i := range key {
			key[i] = 0
		}
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		90*time.Second,
	)
	defer cancel()

	t.Log("Opening encrypted database")

	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	var cipherVersion string

	if err := db.QueryRowContext(
		ctx,
		"PRAGMA cipher_version",
	).Scan(&cipherVersion); err != nil {
		t.Fatal(err)
	}

	if cipherVersion == "" {
		t.Fatal("SQLCipher is not active")
	}

	t.Logf("SQLCipher: %s", cipherVersion)

	// Enable WAL once during database initialization.
	var journalMode string

	if err := db.QueryRowContext(
		ctx,
		"PRAGMA journal_mode=WAL",
	).Scan(&journalMode); err != nil {
		t.Fatal(err)
	}

	if journalMode != "wal" {
		t.Fatalf("Expected WAL, got %s", journalMode)
	}

	t.Log("Journal mode: WAL")

	_, err := db.ExecContext(ctx, `
        CREATE TABLE records (
            id INTEGER PRIMARY KEY,
            writer_id INTEGER NOT NULL,
            sequence INTEGER NOT NULL,
            payload TEXT NOT NULL,
            UNIQUE(writer_id, sequence)
        )
    `)

	if err != nil {
		t.Fatal(err)
	}

	// Hold multiple independent connections simultaneously.
	// Verify that every connection receives the encryption key
	// and the configured busy timeout.
	t.Log("Checking individual pooled connections")

	held := make([]*sql.Conn, 0, maxConnections)

	defer func() {
		for _, conn := range held {
			_ = conn.Close()
		}
	}()

	for i := 0; i < maxConnections; i++ {
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatalf("connection %d: %v", i, err)
		}

		held = append(held, conn)

		var timeout int

		if err := conn.QueryRowContext(
			ctx,
			"PRAGMA busy_timeout",
		).Scan(&timeout); err != nil {
			t.Fatalf("busy timeout connection %d: %v", i, err)
		}

		if timeout != busyTimeoutMS {
			t.Fatalf(
				"connection %d: expected timeout %d, got %d",
				i,
				busyTimeoutMS,
				timeout,
			)
		}

		var version string

		if err := conn.QueryRowContext(
			ctx,
			"PRAGMA cipher_version",
		).Scan(&version); err != nil {
			t.Fatalf("cipher connection %d: %v", i, err)
		}

		if version == "" {
			t.Fatalf("SQLCipher missing on connection %d", i)
		}
	}

	stats := db.Stats()

	if stats.OpenConnections != maxConnections {
		t.Fatalf(
			"Expected %d open connections, got %d",
			maxConnections,
			stats.OpenConnections,
		)
	}

	for _, conn := range held {
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
	}

	held = nil

	t.Logf(
		"POOL_CONNECTIONS=%d",
		maxConnections,
	)

	t.Log("BUSY_TIMEOUT_ALL_CONNECTIONS=PASS")
	t.Log("ENCRYPTION_ALL_CONNECTIONS=PASS")

	// Run concurrent readers and transactional writers.
	workCtx, stopWorkers := context.WithCancel(ctx)
	defer stopWorkers()

	start := make(chan struct{})
	errors := make(chan error, writerCount+readerCount)

	var wg sync.WaitGroup
	var readOperations atomic.Int64

	reportError := func(err error) {
		errors <- err
		stopWorkers()
	}

	// Readers.
	for readerID := 0; readerID < readerCount; readerID++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			<-start

			for i := 0; i < readerQueries; i++ {
				var count int64

				err := db.QueryRowContext(
					workCtx,
					"SELECT COUNT(*) FROM records",
				).Scan(&count)

				if err != nil {
					reportError(
						fmt.Errorf("reader %d: %w", id, err),
					)
					return
				}

				readOperations.Add(1)
			}
		}(readerID)
	}

	// Writers.
	for writerID := 0; writerID < writerCount; writerID++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			<-start

			for batch := 0; batch < rowsPerWriter; batch += batchSize {
				tx, err := db.BeginTx(workCtx, nil)

				if err != nil {
					reportError(
						fmt.Errorf("writer %d begin: %w", id, err),
					)
					return
				}

				stmt, err := tx.PrepareContext(
					workCtx,
					`INSERT INTO records
                    (writer_id, sequence, payload)
                    VALUES (?, ?, ?)`,
				)

				if err != nil {
					_ = tx.Rollback()

					reportError(
						fmt.Errorf("writer %d prepare: %w", id, err),
					)
					return
				}

				for sequence := batch; sequence < batch+batchSize; sequence++ {

					payload := fmt.Sprintf(
						"writer-%d-record-%d",
						id,
						sequence,
					)

					_, err = stmt.ExecContext(
						workCtx,
						id,
						sequence,
						payload,
					)

					if err != nil {
						_ = stmt.Close()
						_ = tx.Rollback()

						reportError(
							fmt.Errorf(
								"writer %d insert %d: %w",
								id,
								sequence,
								err,
							),
						)
						return
					}
				}

				if err := stmt.Close(); err != nil {
					_ = tx.Rollback()

					reportError(
						fmt.Errorf("writer %d close: %w", id, err),
					)
					return
				}

				if err := tx.Commit(); err != nil {
					reportError(
						fmt.Errorf("writer %d commit: %w", id, err),
					)
					return
				}
			}
		}(writerID)
	}

	started := time.Now()

	close(start)

	wg.Wait()
	close(errors)

	for err := range errors {
		if err != nil {
			t.Error(err)
		}
	}

	if t.Failed() {
		return
	}

	elapsed := time.Since(started)

	// Verify the final record count.
	expectedRows := writerCount * rowsPerWriter

	var actualRows int

	if err := db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM records",
	).Scan(&actualRows); err != nil {
		t.Fatal(err)
	}

	if actualRows != expectedRows {
		t.Fatalf(
			"Expected %d records, got %d",
			expectedRows,
			actualRows,
		)
	}

	// Database integrity.
	var integrity string

	if err := db.QueryRowContext(
		ctx,
		"PRAGMA integrity_check",
	).Scan(&integrity); err != nil {
		t.Fatal(err)
	}

	if integrity != "ok" {
		t.Fatalf("Integrity check failed: %s", integrity)
	}

	// Final WAL checkpoint.
	var busy, logFrames, checkpointed int

	if err := db.QueryRowContext(
		ctx,
		"PRAGMA wal_checkpoint(TRUNCATE)",
	).Scan(&busy, &logFrames, &checkpointed); err != nil {
		t.Fatal(err)
	}

	if busy != 0 {
		t.Fatalf("WAL checkpoint busy: %d", busy)
	}

	t.Log("CONCURRENT_READERS=PASS")
	t.Log("CONCURRENT_WRITERS=PASS")
	t.Log("TRANSACTIONS=PASS")
	t.Log("RECORD_COUNT=PASS")
	t.Log("INTEGRITY_CHECK=PASS")
	t.Log("WAL_CHECKPOINT=PASS")

	t.Logf("TOTAL_RECORDS=%d", actualRows)
	t.Logf("READ_OPERATIONS=%d", readOperations.Load())
	t.Logf("ELAPSED=%s", elapsed)
	t.Logf("FINAL_POOL_STATS=%+v", db.Stats())
}
