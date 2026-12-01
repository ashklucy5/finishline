package sqlite

import (
	"database/sql"
	"testing"
	"time"
)

func assertIntPragma(
	t *testing.T,
	conn *sql.Conn,
	name string,
	expected int64,
) {
	t.Helper()

	var actual int64

	if err := conn.QueryRowContext(
		databaseTestContext(t),
		"PRAGMA "+name,
	).Scan(&actual); err != nil {
		t.Fatalf("read PRAGMA %s: %v", name, err)
	}

	if actual != expected {
		t.Fatalf(
			"PRAGMA %s = %d, want %d",
			name,
			actual,
			expected,
		)
	}
}

func assertTextPragma(
	t *testing.T,
	conn *sql.Conn,
	name string,
	expected string,
) {
	t.Helper()

	var actual string

	if err := conn.QueryRowContext(
		databaseTestContext(t),
		"PRAGMA "+name,
	).Scan(&actual); err != nil {
		t.Fatalf("read PRAGMA %s: %v", name, err)
	}

	if actual != expected {
		t.Fatalf(
			"PRAGMA %s = %q, want %q",
			name,
			actual,
			expected,
		)
	}
}

func TestDatabaseConnectionConfiguration(t *testing.T) {
	const (
		readerPoolSize = 2
		busyTimeout    = 5 * time.Second
	)

	key := newDatabaseTestKey(t)

	ctx := databaseTestContext(t)

	database, err := Open(
		ctx,
		Config{
			Path:           t.TempDir() + "/configuration.db",
			Key:            key,
			ReaderPoolSize: readerPoolSize,
			BusyTimeout:    busyTimeout,
		},
	)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	if got := database.Writer().Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("writer maximum connections = %d, want 1", got)
	}

	if got := database.Reader().Stats().MaxOpenConnections; got != readerPoolSize {
		t.Fatalf(
			"reader maximum connections = %d, want %d",
			got,
			readerPoolSize,
		)
	}

	writerConn, err := database.Writer().Conn(ctx)
	if err != nil {
		t.Fatalf("acquire writer connection: %v", err)
	}
	defer func() {
		if err := writerConn.Close(); err != nil {
			t.Errorf("release writer connection: %v", err)
		}
	}()

	t.Run("writer", func(t *testing.T) {
		assertTextPragma(t, writerConn, "journal_mode", "wal")
		assertIntPragma(t, writerConn, "foreign_keys", 1)
		assertIntPragma(t, writerConn, "busy_timeout", 5000)
		assertIntPragma(t, writerConn, "synchronous", 2)
		assertIntPragma(t, writerConn, "query_only", 0)
	})

	// Verify actual foreign-key enforcement on the writer.
	_, err = writerConn.ExecContext(ctx, `
		CREATE TABLE config_fk_parent (
			id INTEGER PRIMARY KEY
		)
	`)
	if err != nil {
		t.Fatalf("create parent table: %v", err)
	}

	_, err = writerConn.ExecContext(ctx, `
		CREATE TABLE config_fk_child (
			parent_id INTEGER NOT NULL,
			FOREIGN KEY(parent_id)
				REFERENCES config_fk_parent(id)
		)
	`)
	if err != nil {
		t.Fatalf("create child table: %v", err)
	}

	_, err = writerConn.ExecContext(
		ctx,
		"INSERT INTO config_fk_child(parent_id) VALUES(?)",
		999,
	)
	if err == nil {
		t.Fatal("writer accepted a row with an invalid foreign key")
	}

	_, err = writerConn.ExecContext(ctx, `
		CREATE TABLE config_reader_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create reader probe table: %v", err)
	}

	if _, err := writerConn.ExecContext(
		ctx,
		"INSERT INTO config_reader_probe(id, value) VALUES(1, 'original')",
	); err != nil {
		t.Fatalf("insert reader probe: %v", err)
	}

	// Hold both connections simultaneously so database/sql
	// must provide two separate physical reader connections.
	readers := make([]*sql.Conn, 0, readerPoolSize)

	defer func() {
		for _, reader := range readers {
			if err := reader.Close(); err != nil {
				t.Errorf("release reader connection: %v", err)
			}
		}
	}()

	for i := 0; i < readerPoolSize; i++ {
		reader, err := database.Reader().Conn(ctx)
		if err != nil {
			t.Fatalf("acquire reader connection %d: %v", i, err)
		}

		readers = append(readers, reader)
	}

	for i, reader := range readers {
		t.Run(
			"reader_"+string(rune('1'+i)),
			func(t *testing.T) {
				assertTextPragma(t, reader, "journal_mode", "wal")
				assertIntPragma(t, reader, "foreign_keys", 1)
				assertIntPragma(t, reader, "busy_timeout", 5000)
				assertIntPragma(t, reader, "synchronous", 2)
				assertIntPragma(t, reader, "query_only", 1)

				// A reader must not modify canonical data.
				_, err := reader.ExecContext(
					databaseTestContext(t),
					"UPDATE config_reader_probe SET value = 'modified' WHERE id = 1",
				)
				if err == nil {
					t.Fatal("reader connection unexpectedly allowed a write")
				}

				var actual string
				if err := reader.QueryRowContext(
					databaseTestContext(t),
					"SELECT value FROM config_reader_probe WHERE id = 1",
				).Scan(&actual); err != nil {
					t.Fatalf("read probe record: %v", err)
				}

				if actual != "original" {
					t.Fatalf(
						"reader probe value = %q, want original",
						actual,
					)
				}
			},
		)
	}

	t.Log("WRITER_POOL_SIZE=1 PASS")
	t.Log("BOUNDED_READER_POOL PASS")
	t.Log("ALL_CONNECTIONS_FOREIGN_KEYS=PASS")
	t.Log("ALL_CONNECTIONS_BUSY_TIMEOUT=PASS")
	t.Log("ALL_CONNECTIONS_SYNCHRONOUS_FULL=PASS")
	t.Log("READER_QUERY_ONLY_ENFORCED=PASS")
	t.Log("WRITER_FOREIGN_KEY_CONSTRAINT=PASS")
}
