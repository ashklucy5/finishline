package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const restoreReaderPoolSize = 1

// Validate checks the live database's SQLite integrity, foreign keys and WAL
// checkpoint status. It is intended for startup validation before the database
// is made available to the application.
func (d *Database) Validate(ctx context.Context) error {
	if d == nil {
		return errors.New("database is required")
	}
	if ctx == nil {
		return errors.New("database validation context cannot be nil")
	}

	d.lifecycleMu.RLock()
	defer d.lifecycleMu.RUnlock()

	if d.writer == nil || d.reader == nil {
		return errors.New("database is not open")
	}

	return validateConnections(ctx, d.writer, d.reader)
}

// VerifyBackup opens an encrypted database snapshot with the live database key
// and verifies its integrity before it can be used as a recovery point.
func (d *Database) VerifyBackup(
	ctx context.Context,
	backupPath string,
) error {
	if d == nil {
		return errors.New("database is required")
	}
	if ctx == nil {
		return errors.New("backup verification context cannot be nil")
	}

	d.lifecycleMu.RLock()
	if len(d.key) != databaseKeySize {
		d.lifecycleMu.RUnlock()
		return errors.New("database is not open for backup verification")
	}
	key := append([]byte(nil), d.key...)
	d.lifecycleMu.RUnlock()
	defer clear(key)

	return validateDatabaseFile(ctx, backupPath, key)
}

// RestoreSnapshotFile restores a verified SQLCipher snapshot when no live
// Database handles are open. It is used during startup to recover an
// interrupted migration before sqlite.Open is called.
func RestoreSnapshotFile(
	ctx context.Context,
	databasePath string,
	backupPath string,
	key []byte,
) error {
	if ctx == nil {
		return errors.New("database restore context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(key) != databaseKeySize {
		return fmt.Errorf("database key must contain exactly %d bytes", databaseKeySize)
	}

	databaseAbsolute, err := filepath.Abs(databasePath)
	if err != nil {
		return fmt.Errorf("resolve live database path: %w", err)
	}
	backupAbsolute, err := filepath.Abs(backupPath)
	if err != nil {
		return fmt.Errorf("resolve recovery snapshot path: %w", err)
	}
	if sameDatabasePath(databaseAbsolute, backupAbsolute) {
		return errors.New("recovery snapshot cannot be the live database")
	}

	if err := os.MkdirAll(filepath.Dir(databaseAbsolute), 0700); err != nil {
		return fmt.Errorf("create live database directory: %w", err)
	}

	if err := validateDatabaseFile(ctx, backupAbsolute, key); err != nil {
		return fmt.Errorf("verify recovery snapshot before restore: %w", err)
	}

	stagedPath, err := stageSnapshot(
		ctx,
		backupAbsolute,
		filepath.Dir(databaseAbsolute),
	)
	if err != nil {
		return fmt.Errorf("stage recovery snapshot: %w", err)
	}
	defer func() {
		_ = os.Remove(stagedPath)
		_ = removeSQLiteSidecars(stagedPath)
	}()

	if err := validateDatabaseFile(ctx, stagedPath, key); err != nil {
		return fmt.Errorf("verify staged recovery snapshot: %w", err)
	}

	recoveryDirectory := filepath.Join(
		filepath.Dir(databaseAbsolute),
		".recovery",
	)
	if err := installRestoredSnapshot(
		ctx,
		databaseAbsolute,
		stagedPath,
		recoveryDirectory,
		key,
	); err != nil {
		return fmt.Errorf("install recovery snapshot %q: %w", backupAbsolute, err)
	}

	return nil
}

// RestoreFromBackup closes this Database and replaces its on-disk database
// with a previously verified SQLCipher snapshot. The Database remains closed
// after this method returns, whether restoration succeeds or fails.
//
// Call this only during startup recovery, before the Database is exposed to
// application services.
func (d *Database) RestoreFromBackup(
	ctx context.Context,
	backupPath string,
) error {
	if d == nil {
		return errors.New("database is required")
	}
	if ctx == nil {
		return errors.New("database restore context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	d.lifecycleMu.Lock()
	defer d.lifecycleMu.Unlock()

	d.backupMu.Lock()
	defer d.backupMu.Unlock()

	if len(d.key) != databaseKeySize || d.writer == nil || d.reader == nil {
		return errors.New("database is not open for restoration")
	}

	backupAbsolute, err := filepath.Abs(backupPath)
	if err != nil {
		return fmt.Errorf("resolve recovery snapshot path: %w", err)
	}
	if sameDatabasePath(d.path, backupAbsolute) {
		return errors.New("recovery snapshot cannot be the live database")
	}

	key := append([]byte(nil), d.key...)
	defer clear(key)

	// Validate the source snapshot before touching the live database.
	if err := validateDatabaseFile(ctx, backupAbsolute, key); err != nil {
		return fmt.Errorf("verify recovery snapshot before restore: %w", err)
	}

	stagedPath, err := stageSnapshot(
		ctx,
		backupAbsolute,
		filepath.Dir(d.path),
	)
	if err != nil {
		return fmt.Errorf("stage recovery snapshot: %w", err)
	}
	defer func() {
		_ = os.Remove(stagedPath)
		_ = removeSQLiteSidecars(stagedPath)
	}()

	// Verify the exact staged bytes that will be installed.
	if err := validateDatabaseFile(ctx, stagedPath, key); err != nil {
		return fmt.Errorf("verify staged recovery snapshot: %w", err)
	}

	if err := d.closeForRestoreLocked(); err != nil {
		return fmt.Errorf(
			"close live database before restore; recovery snapshot preserved at %q: %w",
			backupAbsolute,
			err,
		)
	}

	recoveryDir := filepath.Join(filepath.Dir(d.path), ".recovery")
	if err := installRestoredSnapshot(
		ctx,
		d.path,
		stagedPath,
		recoveryDir,
		key,
	); err != nil {
		return fmt.Errorf(
			"install recovery snapshot %q: %w",
			backupAbsolute,
			err,
		)
	}

	return nil
}

func (d *Database) closeForRestoreLocked() error {
	d.closeOnce.Do(func() {
		var closeErrors []error

		if d.reader != nil {
			if err := d.reader.Close(); err != nil {
				closeErrors = append(
					closeErrors,
					fmt.Errorf("close reader pool: %w", err),
				)
			}
		}

		if d.writer != nil {
			if err := d.writer.Close(); err != nil {
				closeErrors = append(
					closeErrors,
					fmt.Errorf("close writer pool: %w", err),
				)
			}
		}

		clear(d.key)
		d.key = nil
		d.closeErr = errors.Join(closeErrors...)
	})

	return d.closeErr
}

func validateDatabaseFile(
	ctx context.Context,
	databasePath string,
	key []byte,
) error {
	if ctx == nil {
		return errors.New("database file validation context cannot be nil")
	}
	if len(key) != databaseKeySize {
		return fmt.Errorf("database key must contain exactly %d bytes", databaseKeySize)
	}

	absolute, err := filepath.Abs(databasePath)
	if err != nil {
		return fmt.Errorf("resolve database file path: %w", err)
	}

	info, err := os.Lstat(absolute)
	if err != nil {
		return fmt.Errorf("inspect database file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("database file is not a regular file")
	}

	file, err := os.Open(absolute)
	if err != nil {
		return fmt.Errorf("open database file header: %w", err)
	}

	header := make([]byte, 16)
	_, headerErr := io.ReadFull(file, header)
	closeHeaderErr := file.Close()
	if headerErr != nil || closeHeaderErr != nil {
		var headerErrors []error
		if headerErr != nil {
			headerErrors = append(
				headerErrors,
				fmt.Errorf("read database file header: %w", headerErr),
			)
		}
		if closeHeaderErr != nil {
			headerErrors = append(
				headerErrors,
				fmt.Errorf("close database file header: %w", closeHeaderErr),
			)
		}
		return errors.Join(headerErrors...)
	}
	if bytes.Equal(header, []byte("SQLite format 3\x00")) {
		return errors.New("recovery snapshot is not SQLCipher-encrypted")
	}

	database, err := Open(
		ctx,
		Config{
			Path:           absolute,
			Key:            key,
			ReaderPoolSize: restoreReaderPoolSize,
		},
	)
	if err != nil {
		return errors.Join(
			fmt.Errorf("open SQLCipher database file: %w", err),
			removeSQLiteSidecars(absolute),
		)
	}

	validationErr := validateConnections(
		ctx,
		database.writer,
		database.reader,
	)
	closeErr := database.Close()
	sidecarErr := removeSQLiteSidecars(absolute)

	if validationErr != nil || closeErr != nil || sidecarErr != nil {
		return errors.Join(
			validationErr,
			closeErr,
			sidecarErr,
		)
	}

	return nil
}

func validateConnections(
	ctx context.Context,
	writer *sql.DB,
	reader *sql.DB,
) error {
	if writer == nil || reader == nil {
		return errors.New("database connections are not initialized")
	}

	integrityRows, err := reader.QueryContext(
		ctx,
		"PRAGMA integrity_check",
	)
	if err != nil {
		return fmt.Errorf("run SQLite integrity_check: %w", err)
	}

	integrityCount := 0
	var integrityErrors []error

	for integrityRows.Next() {
		var result string
		if err := integrityRows.Scan(&result); err != nil {
			integrityErrors = append(
				integrityErrors,
				fmt.Errorf("read SQLite integrity_check result: %w", err),
			)
			break
		}

		integrityCount++
		if !strings.EqualFold(result, "ok") {
			integrityErrors = append(
				integrityErrors,
				fmt.Errorf("SQLite integrity_check reported: %s", result),
			)
		}
	}

	if err := integrityRows.Err(); err != nil {
		integrityErrors = append(
			integrityErrors,
			fmt.Errorf("iterate SQLite integrity_check results: %w", err),
		)
	}
	if err := integrityRows.Close(); err != nil {
		integrityErrors = append(
			integrityErrors,
			fmt.Errorf("close SQLite integrity_check results: %w", err),
		)
	}
	if integrityCount == 0 {
		integrityErrors = append(
			integrityErrors,
			errors.New("SQLite integrity_check returned no results"),
		)
	}
	if err := errors.Join(integrityErrors...); err != nil {
		return err
	}

	foreignKeyRows, err := reader.QueryContext(
		ctx,
		"PRAGMA foreign_key_check",
	)
	if err != nil {
		return fmt.Errorf("run SQLite foreign_key_check: %w", err)
	}

	var foreignKeyErr error
	if foreignKeyRows.Next() {
		var table string
		var rowID sql.NullInt64
		var parent string
		var constraintID int64

		if err := foreignKeyRows.Scan(
			&table,
			&rowID,
			&parent,
			&constraintID,
		); err != nil {
			foreignKeyErr = fmt.Errorf(
				"read SQLite foreign_key_check result: %w",
				err,
			)
		} else {
			foreignKeyErr = fmt.Errorf(
				"SQLite foreign-key violation: table=%q rowid=%v parent=%q constraint=%d",
				table,
				rowID,
				parent,
				constraintID,
			)
		}
	}
	if foreignKeyErr == nil {
		if err := foreignKeyRows.Err(); err != nil {
			foreignKeyErr = fmt.Errorf(
				"iterate SQLite foreign_key_check results: %w",
				err,
			)
		}
	}
	if err := foreignKeyRows.Close(); err != nil {
		foreignKeyErr = errors.Join(
			foreignKeyErr,
			fmt.Errorf("close SQLite foreign_key_check results: %w", err),
		)
	}
	if foreignKeyErr != nil {
		return foreignKeyErr
	}

	var busy, logFrames, checkpointedFrames int
	if err := writer.QueryRowContext(
		ctx,
		"PRAGMA wal_checkpoint(TRUNCATE)",
	).Scan(
		&busy,
		&logFrames,
		&checkpointedFrames,
	); err != nil {
		return fmt.Errorf("checkpoint SQLite WAL: %w", err)
	}
	if busy != 0 {
		return fmt.Errorf(
			"SQLite WAL checkpoint remained busy (log=%d checkpointed=%d)",
			logFrames,
			checkpointedFrames,
		)
	}

	return nil
}

func stageSnapshot(
	ctx context.Context,
	sourcePath string,
	destinationDirectory string,
) (string, error) {
	sourceInfo, err := os.Lstat(sourcePath)
	if err != nil {
		return "", fmt.Errorf("inspect source snapshot: %w", err)
	}
	if !sourceInfo.Mode().IsRegular() {
		return "", errors.New("source snapshot is not a regular file")
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return "", fmt.Errorf("open source snapshot: %w", err)
	}
	defer source.Close()

	staged, err := os.CreateTemp(
		destinationDirectory,
		".finishline-restore-*.db",
	)
	if err != nil {
		return "", fmt.Errorf("create staged database file: %w", err)
	}

	stagedPath := staged.Name()
	removeStaged := true
	defer func() {
		if removeStaged {
			_ = staged.Close()
			_ = os.Remove(stagedPath)
		}
	}()

	if err := staged.Chmod(0600); err != nil {
		return "", fmt.Errorf("secure staged database file: %w", err)
	}

	if err := copyWithContext(ctx, staged, source); err != nil {
		return "", fmt.Errorf("copy recovery snapshot: %w", err)
	}

	if err := staged.Sync(); err != nil {
		return "", fmt.Errorf("synchronize staged database file: %w", err)
	}
	if err := staged.Close(); err != nil {
		return "", fmt.Errorf("close staged database file: %w", err)
	}

	removeStaged = false
	return stagedPath, nil
}

func copyWithContext(
	ctx context.Context,
	destination io.Writer,
	source io.Reader,
) error {
	buffer := make([]byte, 128*1024)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		readCount, readErr := source.Read(buffer)
		if readCount > 0 {
			remaining := buffer[:readCount]
			for len(remaining) > 0 {
				written, writeErr := destination.Write(remaining)
				if writeErr != nil {
					return writeErr
				}
				if written == 0 {
					return io.ErrShortWrite
				}
				remaining = remaining[written:]
			}
		}

		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

type restoreFileMove struct {
	originalPath  string
	preservedPath string
}

func installRestoredSnapshot(
	ctx context.Context,
	databasePath string,
	stagedPath string,
	recoveryDirectory string,
	key []byte,
) error {
	if err := os.MkdirAll(recoveryDirectory, 0700); err != nil {
		return fmt.Errorf("create failed-migration recovery directory: %w", err)
	}

	recoveryInfo, err := os.Lstat(recoveryDirectory)
	if err != nil {
		return fmt.Errorf("inspect failed-migration recovery directory: %w", err)
	}
	if !recoveryInfo.IsDir() || recoveryInfo.Mode()&os.ModeSymlink != 0 {
		return errors.New("failed-migration recovery path is not a real directory")
	}

	failedDirectory, err := os.MkdirTemp(
		recoveryDirectory,
		"failed-migration-*",
	)
	if err != nil {
		return fmt.Errorf("create failed-migration preservation directory: %w", err)
	}

	failedDatabasePath := filepath.Join(
		failedDirectory,
		"finishline.db",
	)

	moves := make([]restoreFileMove, 0, 4)

	moveOriginal := func(sourcePath, destinationPath string) error {
		moved, err := moveRegularFile(sourcePath, destinationPath)
		if err != nil {
			return err
		}
		if moved {
			moves = append(moves, restoreFileMove{
				originalPath:  sourcePath,
				preservedPath: destinationPath,
			})
		}
		return nil
	}

	movedDatabase, err := moveRegularFile(databasePath, failedDatabasePath)
	if err != nil {
		_ = os.Remove(failedDirectory)
		return fmt.Errorf("preserve pre-restore database file: %w", err)
	}
	if movedDatabase {
		moves = append(moves, restoreFileMove{
			originalPath:  databasePath,
			preservedPath: failedDatabasePath,
		})
	}

	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if err := moveOriginal(
			databasePath+suffix,
			failedDatabasePath+suffix,
		); err != nil {
			restoreErr := restoreMovedFiles(moves)
			if restoreErr == nil {
				_ = os.Remove(failedDirectory)
			}
			return errors.Join(
				fmt.Errorf("preserve database sidecar %s: %w", suffix, err),
				describeRestoreRollback(failedDirectory, restoreErr),
			)
		}
	}

	if err := ctx.Err(); err != nil {
		restoreErr := restoreMovedFiles(moves)
		if restoreErr == nil {
			_ = os.Remove(failedDirectory)
		}
		return errors.Join(
			err,
			describeRestoreRollback(failedDirectory, restoreErr),
		)
	}

	if err := os.Rename(stagedPath, databasePath); err != nil {
		restoreErr := restoreMovedFiles(moves)
		if restoreErr == nil {
			_ = os.Remove(failedDirectory)
		}
		return errors.Join(
			fmt.Errorf("install staged database snapshot: %w", err),
			describeRestoreRollback(failedDirectory, restoreErr),
		)
	}

	if err := validateDatabaseFile(ctx, databasePath, key); err != nil {
		invalidDatabasePath := filepath.Join(
			failedDirectory,
			"restored-invalid.db",
		)

		var preservationErrors []error
		for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
			if _, moveErr := moveRegularFile(
				databasePath+suffix,
				invalidDatabasePath+suffix,
			); moveErr != nil {
				preservationErrors = append(
					preservationErrors,
					fmt.Errorf(
						"preserve invalid restored database component %s: %w",
						suffix,
						moveErr,
					),
				)
			}
		}

		restoreErr := restoreMovedFiles(moves)
		return errors.Join(
			fmt.Errorf("validate installed recovery snapshot: %w", err),
			errors.Join(preservationErrors...),
			restoreErr,
			fmt.Errorf("recovery artifacts retained at %q", failedDirectory),
		)
	}

	// Keep the failed post-migration database in this directory for diagnosis.
	// A missing database is valid during crash recovery; do not leave an empty
	// preservation directory when there was no pre-restore file to retain.
	if len(moves) == 0 {
		if err := os.Remove(failedDirectory); err != nil &&
			!errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove empty recovery preservation directory: %w", err)
		}
	}

	return nil
}

func describeRestoreRollback(
	failedDirectory string,
	restoreErr error,
) error {
	if restoreErr == nil {
		return nil
	}

	return fmt.Errorf(
		"restoring original database files failed; recovery artifacts retained at %q: %w",
		failedDirectory,
		restoreErr,
	)
}

func moveRegularFile(sourcePath, destinationPath string) (bool, error) {
	info, err := os.Lstat(sourcePath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect %q: %w", sourcePath, err)
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%q is not a regular file", sourcePath)
	}

	if err := os.Rename(sourcePath, destinationPath); err != nil {
		return false, fmt.Errorf(
			"move %q to %q: %w",
			sourcePath,
			destinationPath,
			err,
		)
	}

	return true, nil
}

func restoreMovedFiles(moves []restoreFileMove) error {
	var restoreErrors []error

	for i := len(moves) - 1; i >= 0; i-- {
		move := moves[i]

		if _, err := os.Lstat(move.originalPath); err == nil {
			restoreErrors = append(
				restoreErrors,
				fmt.Errorf(
					"cannot restore %q because the destination already exists",
					move.originalPath,
				),
			)
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			restoreErrors = append(
				restoreErrors,
				fmt.Errorf("inspect restore destination %q: %w", move.originalPath, err),
			)
			continue
		}

		if err := os.Rename(move.preservedPath, move.originalPath); err != nil {
			restoreErrors = append(
				restoreErrors,
				fmt.Errorf(
					"restore preserved file %q to %q: %w",
					move.preservedPath,
					move.originalPath,
					err,
				),
			)
		}
	}

	return errors.Join(restoreErrors...)
}

func removeSQLiteSidecars(databasePath string) error {
	var removeErrors []error

	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		sidecarPath := databasePath + suffix

		info, err := os.Lstat(sidecarPath)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			removeErrors = append(
				removeErrors,
				fmt.Errorf("inspect SQLite sidecar %q: %w", sidecarPath, err),
			)
			continue
		}
		if !info.Mode().IsRegular() {
			removeErrors = append(
				removeErrors,
				fmt.Errorf("SQLite sidecar %q is not a regular file", sidecarPath),
			)
			continue
		}

		if err := os.Remove(sidecarPath); err != nil {
			removeErrors = append(
				removeErrors,
				fmt.Errorf("remove SQLite sidecar %q: %w", sidecarPath, err),
			)
		}
	}

	return errors.Join(removeErrors...)
}
