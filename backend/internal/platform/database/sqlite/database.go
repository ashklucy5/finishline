package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	sqlite3 "github.com/0xCarbon/go-sqlite3"
)

const (
	databaseKeySize = 32

	defaultReaderPoolSize = 4
	defaultBusyTimeout    = 5 * time.Second
)

type Config struct {
	Path           string
	Key            []byte
	ReaderPoolSize int
	BusyTimeout    time.Duration
}

type Database struct {
	path          string
	cipherVersion string

	writer *sql.DB
	reader *sql.DB

	// The driver retains this key while connections are alive.
	// It is cleared only after both pools have closed.
	key []byte

	// Coordinates database shutdown with active backup operations.
	lifecycleMu sync.RWMutex

	// Prevents multiple simultaneous backup operations.
	backupMu sync.Mutex

	closeOnce sync.Once
	closeErr  error
}

func Open(
	ctx context.Context,
	cfg Config,
) (*Database, error) {
	if ctx == nil {
		return nil, errors.New(
			"database context cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if strings.TrimSpace(cfg.Path) == "" {
		return nil, errors.New(
			"database path is required",
		)
	}

	if len(cfg.Key) != databaseKeySize {
		return nil, fmt.Errorf(
			"database key must contain exactly %d bytes",
			databaseKeySize,
		)
	}

	if cfg.ReaderPoolSize <= 0 {
		cfg.ReaderPoolSize = defaultReaderPoolSize
	}

	if cfg.BusyTimeout <= 0 {
		cfg.BusyTimeout = defaultBusyTimeout
	}

	databasePath, err := filepath.Abs(cfg.Path)
	if err != nil {
		return nil, fmt.Errorf(
			"resolve database path: %w",
			err,
		)
	}

	if err := os.MkdirAll(
		filepath.Dir(databasePath),
		0700,
	); err != nil {
		return nil, fmt.Errorf(
			"create database directory: %w",
			err,
		)
	}

	// Keep a private copy because the SQLCipher driver
	// references the key while opening pooled connections.
	key := append([]byte(nil), cfg.Key...)

	sqliteDriver := &sqlite3.SQLiteDriver{
		EncryptionKeyBytes: key,
	}

	writer := sql.OpenDB(&connector{
		sqliteDriver: sqliteDriver,
		dsn: buildDSN(
			databasePath,
			cfg.BusyTimeout,
			false,
		),
	})

	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)
	writer.SetConnMaxLifetime(0)

	var reader *sql.DB

	cleanup := func() {
		if reader != nil {
			_ = reader.Close()
		}

		_ = writer.Close()
		clear(key)
	}

	if err := writer.PingContext(ctx); err != nil {
		cleanup()

		return nil, fmt.Errorf(
			"open encrypted database: %w",
			err,
		)
	}

	cipherVersion, err := verifyCipher(ctx, writer)
	if err != nil {
		cleanup()
		return nil, err
	}

	var journalMode string

	if err := writer.QueryRowContext(
		ctx,
		"PRAGMA journal_mode",
	).Scan(&journalMode); err != nil {
		cleanup()

		return nil, fmt.Errorf(
			"read database journal mode: %w",
			err,
		)
	}

	if !strings.EqualFold(journalMode, "wal") {
		cleanup()

		return nil, fmt.Errorf(
			"expected WAL journal mode, received %q",
			journalMode,
		)
	}

	var foreignKeys int

	if err := writer.QueryRowContext(
		ctx,
		"PRAGMA foreign_keys",
	).Scan(&foreignKeys); err != nil {
		cleanup()

		return nil, fmt.Errorf(
			"read foreign key configuration: %w",
			err,
		)
	}

	if foreignKeys != 1 {
		cleanup()

		return nil, errors.New(
			"SQLite foreign key enforcement is disabled",
		)
	}

	// The reader pool has its own connection limit and
	// cannot execute database mutations.
	reader = sql.OpenDB(&connector{
		sqliteDriver: sqliteDriver,
		dsn: buildDSN(
			databasePath,
			cfg.BusyTimeout,
			true,
		),
	})

	reader.SetMaxOpenConns(cfg.ReaderPoolSize)
	reader.SetMaxIdleConns(cfg.ReaderPoolSize)
	reader.SetConnMaxLifetime(0)

	if err := reader.PingContext(ctx); err != nil {
		cleanup()

		return nil, fmt.Errorf(
			"initialize database reader pool: %w",
			err,
		)
	}

	if _, err := verifyCipher(ctx, reader); err != nil {
		cleanup()

		return nil, fmt.Errorf(
			"verify encrypted reader pool: %w",
			err,
		)
	}

	var queryOnly int

	if err := reader.QueryRowContext(
		ctx,
		"PRAGMA query_only",
	).Scan(&queryOnly); err != nil {
		cleanup()

		return nil, fmt.Errorf(
			"read reader pool configuration: %w",
			err,
		)
	}

	if queryOnly != 1 {
		cleanup()

		return nil, errors.New(
			"database reader pool is not query-only",
		)
	}

	return &Database{
		path:          databasePath,
		cipherVersion: cipherVersion,
		writer:        writer,
		reader:        reader,
		key:           key,
	}, nil
}

func buildDSN(
	path string,
	busyTimeout time.Duration,
	readOnly bool,
) string {
	parameters := url.Values{}

	parameters.Set(
		"_busy_timeout",
		strconv.FormatInt(
			busyTimeout.Milliseconds(),
			10,
		),
	)

	parameters.Set("_foreign_keys", "on")
	parameters.Set("_synchronous", "FULL")

	if readOnly {
		parameters.Set("_query_only", "on")
	} else {
		parameters.Set("_journal_mode", "WAL")
		parameters.Set("_txlock", "immediate")
	}

	return path + "?" + parameters.Encode()
}

func verifyCipher(
	ctx context.Context,
	db *sql.DB,
) (string, error) {
	var version string

	if err := db.QueryRowContext(
		ctx,
		"PRAGMA cipher_version",
	).Scan(&version); err != nil {
		return "", fmt.Errorf(
			"verify SQLCipher: %w",
			err,
		)
	}

	version = strings.TrimSpace(version)

	if version == "" {
		return "", errors.New(
			"SQLCipher encryption codec is not active",
		)
	}

	return version, nil
}

// Writer returns the single-connection write pool.
func (d *Database) Writer() *sql.DB {
	return d.writer
}

// Reader returns the bounded query-only connection pool.
func (d *Database) Reader() *sql.DB {
	return d.reader
}

func (d *Database) Path() string {
	return d.path
}

func (d *Database) CipherVersion() string {
	return d.cipherVersion
}

func (d *Database) Close() error {
	if d == nil {
		return nil
	}

	// Wait for active backup operations before closing
	// database connections and clearing the encryption key.
	d.lifecycleMu.Lock()
	defer d.lifecycleMu.Unlock()

	d.closeOnce.Do(func() {
		var closeErrors []error

		if d.reader != nil {
			if err := d.reader.Close(); err != nil {
				closeErrors = append(
					closeErrors,
					fmt.Errorf(
						"close reader pool: %w",
						err,
					),
				)
			}
		}

		if d.writer != nil {
			if err := d.writer.Close(); err != nil {
				closeErrors = append(
					closeErrors,
					fmt.Errorf(
						"close writer pool: %w",
						err,
					),
				)
			}
		}

		clear(d.key)
		d.key = nil

		d.closeErr = errors.Join(closeErrors...)
	})

	return d.closeErr
}
