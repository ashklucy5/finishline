package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	sqlite3 "github.com/0xCarbon/go-sqlite3"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func wipe(data []byte) {
	for i := range data {
		data[i] = 0
	}
}

func openDatabase(name, path string) (*sql.DB, error) {
	db, err := sql.Open(name, path)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("database ping: %w", err)
	}

	return db, nil
}

func main() {
	fmt.Println("===== FINISHLINE SQLCIPHER EXPERIMENT =====")

	testDir := "testdata"

	check(os.MkdirAll(testDir, 0700))

	dbPath := filepath.Join(
		testDir,
		"finishline-encrypted-test.db",
	)

	// Remove only previous experimental database files.
	for _, suffix := range []string{"", "-wal", "-shm"} {
		err := os.Remove(dbPath + suffix)

		if err != nil && !os.IsNotExist(err) {
			panic(err)
		}
	}

	// Generate independent random 256-bit keys.
	key := make([]byte, 32)
	wrongKey := make([]byte, 32)

	_, err := rand.Read(key)
	check(err)

	_, err = rand.Read(wrongKey)
	check(err)

	defer wipe(key)
	defer wipe(wrongKey)

	// Register the encrypted database driver.
	sql.Register(
		"finishline_sqlcipher_correct",
		&sqlite3.SQLiteDriver{
			EncryptionKeyBytes: key,
		},
	)

	fmt.Println("\n[1] Creating encrypted database")

	db, err := openDatabase(
		"finishline_sqlcipher_correct",
		dbPath,
	)
	check(err)

	var cipherVersion string

	err = db.QueryRow(
		"PRAGMA cipher_version",
	).Scan(&cipherVersion)
	check(err)

	if strings.TrimSpace(cipherVersion) == "" {
		panic("SQLCipher codec is not active")
	}

	fmt.Println("CIPHER_VERSION=" + cipherVersion)

	fmt.Println("\n[2] Enabling WAL mode")

	var journalMode string

	err = db.QueryRow(
		"PRAGMA journal_mode=WAL",
	).Scan(&journalMode)
	check(err)

	if !strings.EqualFold(journalMode, "wal") {
		panic("WAL mode was not enabled")
	}

	fmt.Println("JOURNAL_MODE=" + journalMode)

	fmt.Println("\n[3] Creating table and inserting record")

	_, err = db.Exec(`
        CREATE TABLE test_records (
            id INTEGER PRIMARY KEY,
            value TEXT NOT NULL
        )
    `)
	check(err)

	_, err = db.Exec(
		"INSERT INTO test_records(value) VALUES(?)",
		"FINISHLINE_PRIVATE_TEST_RECORD",
	)
	check(err)

	var value string

	err = db.QueryRow(
		"SELECT value FROM test_records WHERE id = 1",
	).Scan(&value)
	check(err)

	if value != "FINISHLINE_PRIVATE_TEST_RECORD" {
		panic("Retrieved record does not match")
	}

	fmt.Println("RECORD_INSERT_READ=PASS")

	fmt.Println("\n[4] Checkpointing WAL")

	var busy, logFrames, checkpointed int

	err = db.QueryRow(
		"PRAGMA wal_checkpoint(TRUNCATE)",
	).Scan(&busy, &logFrames, &checkpointed)
	check(err)

	if busy != 0 {
		panic("WAL checkpoint remained busy")
	}

	check(db.Close())

	fmt.Println("WAL_CHECKPOINT=PASS")

	fmt.Println("\n[5] Checking encrypted database header")

	file, err := os.Open(dbPath)
	check(err)

	header := make([]byte, 16)

	_, err = io.ReadFull(file, header)
	check(err)

	check(file.Close())

	sqliteMagic := []byte("SQLite format 3\x00")

	if bytes.Equal(header, sqliteMagic) {
		panic("Plaintext SQLite header detected")
	}

	fmt.Println("ENCRYPTED_HEADER=PASS")

	fmt.Println("\n[6] Reopening with correct key")

	db, err = openDatabase(
		"finishline_sqlcipher_correct",
		dbPath,
	)
	check(err)

	var reopenedValue string

	err = db.QueryRow(
		"SELECT value FROM test_records WHERE id = 1",
	).Scan(&reopenedValue)
	check(err)

	if reopenedValue != value {
		panic("Reopened database record mismatch")
	}

	check(db.Close())

	fmt.Println("CORRECT_KEY_REOPEN=PASS")

	fmt.Println("\n[7] Testing incorrect key")

	sql.Register(
		"finishline_sqlcipher_wrong",
		&sqlite3.SQLiteDriver{
			EncryptionKeyBytes: wrongKey,
		},
	)

	wrongDB, err := sql.Open(
		"finishline_sqlcipher_wrong",
		dbPath,
	)
	check(err)

	wrongDB.SetMaxOpenConns(1)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	wrongErr := wrongDB.PingContext(ctx)

	cancel()

	check(wrongDB.Close())

	if wrongErr == nil {
		panic("Incorrect encryption key was accepted")
	}

	fmt.Println("WRONG_KEY_REJECTED=PASS")

	fmt.Println("\n===== SQLCIPHER EXPERIMENT PASSED =====")
}
