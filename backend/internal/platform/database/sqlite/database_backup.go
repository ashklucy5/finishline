package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	sqlite3 "github.com/0xCarbon/go-sqlite3"
)

var ErrBackupDestinationExists = errors.New(
	"backup destination already exists",
)

// BackupTo creates a consistent, encrypted SQLCipher snapshot.
//
// The destination is encrypted using the same database key as
// the source. The outer portable backup archive will use a
// separate backup-purpose encryption key.
func (d *Database) BackupTo(
	ctx context.Context,
	destinationPath string,
) error {
	if d == nil {
		return errors.New("database is required")
	}

	if ctx == nil {
		return errors.New("backup context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if strings.TrimSpace(destinationPath) == "" {
		return errors.New("backup destination is required")
	}

	d.lifecycleMu.RLock()
	defer d.lifecycleMu.RUnlock()

	if d.writer == nil || len(d.key) != databaseKeySize {
		return errors.New("database is not available for backup")
	}

	d.backupMu.Lock()
	defer d.backupMu.Unlock()

	destination, err := filepath.Abs(destinationPath)
	if err != nil {
		return fmt.Errorf("resolve backup destination: %w", err)
	}

	if sameDatabasePath(d.path, destination) {
		return errors.New(
			"backup destination cannot be the source database",
		)
	}

	if _, err := os.Lstat(destination); err == nil {
		return ErrBackupDestinationExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect backup destination: %w", err)
	}

	parent := filepath.Dir(destination)

	if err := os.MkdirAll(parent, 0700); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}

	temporary, err := os.CreateTemp(
		parent,
		".finishline-backup-*.db",
	)
	if err != nil {
		return fmt.Errorf("create temporary backup: %w", err)
	}

	temporaryPath := temporary.Name()

	if err := temporary.Chmod(0600); err != nil {
		temporary.Close()
		os.Remove(temporaryPath)

		return fmt.Errorf("secure temporary backup: %w", err)
	}

	if err := temporary.Close(); err != nil {
		os.Remove(temporaryPath)

		return fmt.Errorf("close temporary backup: %w", err)
	}

	defer os.Remove(temporaryPath)

	if err := d.backupInto(ctx, temporaryPath); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	// Flush the completed snapshot before publication.
	file, err := os.OpenFile(
		temporaryPath,
		os.O_RDWR,
		0600,
	)
	if err != nil {
		return fmt.Errorf("open completed backup: %w", err)
	}

	syncErr := file.Sync()
	closeErr := file.Close()

	if syncErr != nil {
		return fmt.Errorf("synchronize backup: %w", syncErr)
	}

	if closeErr != nil {
		return fmt.Errorf("close completed backup: %w", closeErr)
	}

	if _, err := os.Lstat(destination); err == nil {
		return ErrBackupDestinationExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("recheck backup destination: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.Rename(temporaryPath, destination); err != nil {
		if _, statErr := os.Lstat(destination); statErr == nil {
			return ErrBackupDestinationExists
		}

		return fmt.Errorf("publish database backup: %w", err)
	}

	return nil
}

func (d *Database) backupInto(
	ctx context.Context,
	destinationPath string,
) (result error) {

	// The driver requires identical keys for an encrypted
	// source and destination backup.
	backupKey := append([]byte(nil), d.key...)
	defer clear(backupKey)

	backupDriver := &sqlite3.SQLiteDriver{
		EncryptionKeyBytes: backupKey,
	}

	backupDB := sql.OpenDB(&connector{
		sqliteDriver: backupDriver,
		dsn:          buildBackupDSN(destinationPath),
	})

	backupDB.SetMaxOpenConns(1)
	backupDB.SetMaxIdleConns(1)

	defer func() {
		result = errors.Join(result, backupDB.Close())
	}()

	if err := backupDB.PingContext(ctx); err != nil {
		return fmt.Errorf("initialize encrypted backup database: %w", err)
	}

	if _, err := verifyCipher(ctx, backupDB); err != nil {
		return fmt.Errorf("verify backup encryption: %w", err)
	}

	sourceConn, err := d.writer.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire source database connection: %w", err)
	}

	defer func() {
		result = errors.Join(result, sourceConn.Close())
	}()

	destinationConn, err := backupDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire backup database connection: %w", err)
	}

	defer func() {
		result = errors.Join(result, destinationConn.Close())
	}()

	var sourceSQLite *sqlite3.SQLiteConn

	if err := sourceConn.Raw(func(raw any) error {
		conn, ok := raw.(*sqlite3.SQLiteConn)
		if !ok {
			return errors.New("unexpected source SQLite connection type")
		}

		sourceSQLite = conn
		return nil
	}); err != nil {
		return fmt.Errorf("access source SQLite connection: %w", err)
	}

	var destinationSQLite *sqlite3.SQLiteConn

	if err := destinationConn.Raw(func(raw any) error {
		conn, ok := raw.(*sqlite3.SQLiteConn)
		if !ok {
			return errors.New("unexpected backup SQLite connection type")
		}

		destinationSQLite = conn
		return nil
	}); err != nil {
		return fmt.Errorf("access backup SQLite connection: %w", err)
	}

	backup, err := destinationSQLite.Backup(
		"main",
		sourceSQLite,
		"main",
	)
	if err != nil {
		return fmt.Errorf("initialize SQLite online backup: %w", err)
	}

	finished := false

	defer func() {
		if !finished {
			result = errors.Join(result, backup.Finish())
		}
	}()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		done, err := backup.Step(128)
		if err != nil {
			return fmt.Errorf("copy SQLite backup pages: %w", err)
		}

		if done {
			break
		}

		// Give concurrent application operations an opportunity
		// to proceed between backup batches.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}

	if err := backup.Finish(); err != nil {
		finished = true
		return fmt.Errorf("finish SQLite backup: %w", err)
	}

	finished = true

	return nil
}

func buildBackupDSN(path string) string {
	parameters := map[string]string{
		"_busy_timeout": "5000",
		"_foreign_keys": "on",
		"_synchronous":  "FULL",
	}

	return buildDSNWithParameters(path, parameters)
}

func sameDatabasePath(first, second string) bool {
	first = filepath.Clean(first)
	second = filepath.Clean(second)

	if runtime.GOOS == "windows" {
		return strings.EqualFold(first, second)
	}

	return first == second
}

func buildDSNWithParameters(
	path string,
	parameters map[string]string,
) string {
	// Keep URL encoding consistent with the regular database DSN.
	query := make([]string, 0, len(parameters))

	for key, value := range parameters {
		query = append(query, key+"="+urlQueryEscape(value))
	}

	return path + "?" + strings.Join(query, "&")
}

func urlQueryEscape(value string) string {
	return url.QueryEscape(value)
}
