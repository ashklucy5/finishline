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

	// Maintain the lifecycle -> backup lock order used by restore.
	if err := waitForBackupLock(ctx, d.lifecycleMu.TryRLock); err != nil {
		return err
	}
	defer d.lifecycleMu.RUnlock()

	if d.writer == nil || len(d.key) != databaseKeySize {
		return errors.New("database is not available for backup")
	}

	if err := waitForBackupLock(ctx, d.backupMu.TryLock); err != nil {
		return err
	}
	defer d.backupMu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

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
		_ = temporary.Close()
		_ = os.Remove(temporaryPath)

		return fmt.Errorf("secure temporary backup: %w", err)
	}

	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryPath)

		return fmt.Errorf("close temporary backup: %w", err)
	}

	defer func() {
		_ = os.Remove(temporaryPath)
		_ = removeSQLiteSidecars(temporaryPath)
	}()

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

	if err := ctx.Err(); err != nil {
		return err
	}

	return publishDatabaseBackup(
		temporaryPath,
		destination,
	)
}

// waitForBackupLock keeps cancellable callers from waiting
// indefinitely behind another backup or lifecycle operation.
func waitForBackupLock(
	ctx context.Context,
	tryLock func() bool,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if tryLock() {
		return nil
	}

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			if err := ctx.Err(); err != nil {
				return err
			}

			if tryLock() {
				return nil
			}
		}
	}
}

// publishDatabaseBackup publishes a completed encrypted snapshot
// without replacing an existing destination.
//
// The platform-specific implementation provides the atomic
// no-overwrite guarantee. The existence check alone is not
// relied upon for publication safety.
//
// Android uses no-replace rename because SELinux may prohibit
// hard-link creation within application storage.
//
// Other platforms retain hard-link publication.
func publishDatabaseBackup(
	temporaryPath string,
	destination string,
) error {
	if _, err := os.Lstat(destination); err == nil {
		return ErrBackupDestinationExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect backup destination: %w", err)
	}

	if err := publishBackupNoReplace(
		temporaryPath,
		destination,
	); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrBackupDestinationExists
		}

		return fmt.Errorf(
			"publish database backup: %w",
			err,
		)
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
		return fmt.Errorf(
			"initialize encrypted backup database: %w",
			err,
		)
	}

	if _, err := verifyCipher(ctx, backupDB); err != nil {
		return fmt.Errorf(
			"verify backup encryption: %w",
			err,
		)
	}

	sourceConn, err := d.writer.Conn(ctx)
	if err != nil {
		return fmt.Errorf(
			"acquire source database connection: %w",
			err,
		)
	}

	defer func() {
		result = errors.Join(result, sourceConn.Close())
	}()

	destinationConn, err := backupDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf(
			"acquire backup database connection: %w",
			err,
		)
	}

	defer func() {
		result = errors.Join(
			result,
			destinationConn.Close(),
		)
	}()

	// database/sql only permits use of driver connections
	// within their Raw callbacks.
	//
	// Complete and finish the native backup while both
	// callbacks remain active.
	return sourceConn.Raw(func(rawSource any) error {
		sourceSQLite, ok := rawSource.(*sqlite3.SQLiteConn)
		if !ok {
			return errors.New(
				"unexpected source SQLite connection type",
			)
		}

		return destinationConn.Raw(
			func(rawDestination any) (result error) {
				destinationSQLite, ok :=
					rawDestination.(*sqlite3.SQLiteConn)

				if !ok {
					return errors.New(
						"unexpected backup SQLite connection type",
					)
				}

				backup, err := destinationSQLite.Backup(
					"main",
					sourceSQLite,
					"main",
				)
				if err != nil {
					return fmt.Errorf(
						"initialize SQLite online backup: %w",
						err,
					)
				}

				defer func() {
					if err := backup.Finish(); err != nil {
						result = errors.Join(
							result,
							fmt.Errorf(
								"finish SQLite backup: %w",
								err,
							),
						)
					}
				}()

				for {
					if err := ctx.Err(); err != nil {
						return err
					}

					done, err := backup.Step(128)
					if err != nil {
						return fmt.Errorf(
							"copy SQLite backup pages: %w",
							err,
						)
					}

					if done {
						return nil
					}

					// Allow cancellation between backup batches.
					select {
					case <-ctx.Done():
						return ctx.Err()

					case <-time.After(5 * time.Millisecond):
					}
				}
			},
		)
	})
}

func buildBackupDSN(path string) string {
	parameters := map[string]string{
		"_busy_timeout": "5000",
		"_foreign_keys": "on",
		"_synchronous":  "FULL",
	}

	return buildDSNWithParameters(
		path,
		parameters,
	)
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
		query = append(
			query,
			key+"="+urlQueryEscape(value),
		)
	}

	return path + "?" + strings.Join(query, "&")
}

func urlQueryEscape(value string) string {
	return url.QueryEscape(value)
}
