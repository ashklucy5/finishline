package sqlite

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

const databaseTestTimeout = 15 * time.Second

func newDatabaseTestKey(t *testing.T) []byte {
	t.Helper()

	key := make([]byte, databaseKeySize)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate database test key: %v", err)
	}

	t.Cleanup(func() {
		clear(key)
	})

	return key
}

func openTestDatabase(
	t *testing.T,
	path string,
	key []byte,
) *Database {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		databaseTestTimeout,
	)
	defer cancel()

	database, err := Open(
		ctx,
		Config{
			Path:           path,
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	)
	if err != nil {
		t.Fatalf("open SQLCipher database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close SQLCipher database: %v", err)
		}
	})

	return database
}

func databaseTestContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		databaseTestTimeout,
	)
	t.Cleanup(cancel)

	return ctx
}

func TestOpenSQLCipherRoundTripAndEncryptedHeader(t *testing.T) {
	key := newDatabaseTestKey(t)
	databasePath := filepath.Join(
		t.TempDir(),
		"finishline-encrypted.db",
	)
	ctx := databaseTestContext(t)

	database := openTestDatabase(t, databasePath, key)

	if database.CipherVersion() == "" {
		t.Fatal("SQLCipher version must not be empty")
	}
	t.Logf("SQLCIPHER_VERSION=%s", database.CipherVersion())

	_, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE driver_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create encrypted test table: %v", err)
	}

	const expectedValue = "FINISHLINE_SQLCIPHER_ROUND_TRIP"

	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO driver_probe(id, value) VALUES(?, ?)",
		1,
		expectedValue,
	); err != nil {
		t.Fatalf("insert encrypted test record: %v", err)
	}

	var actualValue string
	if err := database.Reader().QueryRowContext(
		ctx,
		"SELECT value FROM driver_probe WHERE id = ?",
		1,
	).Scan(&actualValue); err != nil {
		t.Fatalf("read encrypted test record through reader pool: %v", err)
	}

	if actualValue != expectedValue {
		t.Fatalf(
			"read value = %q, want %q",
			actualValue,
			expectedValue,
		)
	}

	var integrityResult string
	if err := database.Writer().QueryRowContext(
		ctx,
		"PRAGMA integrity_check",
	).Scan(&integrityResult); err != nil {
		t.Fatalf("run SQLite integrity_check: %v", err)
	}

	if integrityResult != "ok" {
		t.Fatalf(
			"SQLite integrity_check = %q, want %q",
			integrityResult,
			"ok",
		)
	}

	var checkpointBusy, walFrames, checkpointedFrames int
	if err := database.Writer().QueryRowContext(
		ctx,
		"PRAGMA wal_checkpoint(TRUNCATE)",
	).Scan(
		&checkpointBusy,
		&walFrames,
		&checkpointedFrames,
	); err != nil {
		t.Fatalf("checkpoint WAL before inspecting database file: %v", err)
	}
	if checkpointBusy != 0 {
		t.Fatalf("WAL checkpoint reported busy status %d", checkpointBusy)
	}

	if err := database.Close(); err != nil {
		t.Fatalf("close database before reopen: %v", err)
	}

	databaseFile, err := os.Open(databasePath)
	if err != nil {
		t.Fatalf("open encrypted database file: %v", err)
	}

	header := make([]byte, 16)
	if _, err := io.ReadFull(databaseFile, header); err != nil {
		_ = databaseFile.Close()
		t.Fatalf("read encrypted database header: %v", err)
	}
	if err := databaseFile.Close(); err != nil {
		t.Fatalf("close encrypted database file: %v", err)
	}

	const sqlitePlaintextHeader = "SQLite format 3\x00"
	if bytes.Equal(header, []byte(sqlitePlaintextHeader)) {
		t.Fatal("database file contains the plaintext SQLite header")
	}
	t.Log("ENCRYPTED_DATABASE_HEADER=PASS")

	reopenedDatabase := openTestDatabase(t, databasePath, key)

	var reopenedValue string
	if err := reopenedDatabase.Reader().QueryRowContext(
		ctx,
		"SELECT value FROM driver_probe WHERE id = ?",
		1,
	).Scan(&reopenedValue); err != nil {
		t.Fatalf("read record after correct-key reopen: %v", err)
	}

	if reopenedValue != expectedValue {
		t.Fatalf(
			"reopened value = %q, want %q",
			reopenedValue,
			expectedValue,
		)
	}

	t.Log("CORRECT_KEY_READ_WRITE_REOPEN=PASS")
	t.Log("SQLITE_INTEGRITY_CHECK=PASS")
}

func TestOpenRejectsWrongKey(t *testing.T) {
	correctKey := newDatabaseTestKey(t)
	wrongKey := newDatabaseTestKey(t)

	if bytes.Equal(correctKey, wrongKey) {
		wrongKey[0] ^= 0xff
	}

	databasePath := filepath.Join(
		t.TempDir(),
		"wrong-key-probe.db",
	)
	ctx := databaseTestContext(t)

	database := openTestDatabase(t, databasePath, correctKey)

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE protected_records (
			id INTEGER PRIMARY KEY,
			secret TEXT NOT NULL
		)
	`); err != nil {
		t.Fatalf("create protected table: %v", err)
	}

	if _, err := database.Writer().ExecContext(
		ctx,
		"INSERT INTO protected_records(id, secret) VALUES(?, ?)",
		1,
		"must-not-be-readable-with-another-key",
	); err != nil {
		t.Fatalf("insert protected record: %v", err)
	}

	if err := database.Close(); err != nil {
		t.Fatalf("close correctly keyed database: %v", err)
	}

	wrongKeyDatabase, err := Open(
		ctx,
		Config{
			Path:           databasePath,
			Key:            wrongKey,
			ReaderPoolSize: 1,
			BusyTimeout:    5 * time.Second,
		},
	)

	if wrongKeyDatabase != nil {
		if closeErr := wrongKeyDatabase.Close(); closeErr != nil {
			t.Errorf("close database opened with wrong key: %v", closeErr)
		}
	}
	if err == nil {
		t.Fatal("database accepted an incorrect SQLCipher key")
	}

	t.Log("WRONG_KEY_REJECTED=PASS")
}

func TestOpenRejectsInvalidKeyLength(t *testing.T) {
	ctx := databaseTestContext(t)

	for _, keyLength := range []int{0, 16, 31, 33, 48, 80} {
		t.Run(strconv.Itoa(keyLength), func(t *testing.T) {
			key := make([]byte, keyLength)

			database, err := Open(
				ctx,
				Config{
					Path: filepath.Join(
						t.TempDir(),
						"invalid-key.db",
					),
					Key: key,
				},
			)
			if err == nil {
				if database != nil {
					_ = database.Close()
				}
				t.Fatalf("Open accepted key length %d", keyLength)
			}

			if database != nil {
				t.Fatalf("Open returned a database with key length %d", keyLength)
			}
		})
	}
}
