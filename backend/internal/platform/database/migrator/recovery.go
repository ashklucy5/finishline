package migrator

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
)

type recoveryState uint8

const pendingRecoveryMarkerName = "migration.pending.json"

type pendingRecoveryMarker struct {
	Version  int    `json:"version"`
	Snapshot string `json:"snapshot"`
}

const (
	recoveryActive recoveryState = iota
	recoveryRollingBack
	recoveryRolledBack
	recoveryCommitted
	recoveryFailed
)

type RecoveryPoint struct {
	mu sync.Mutex

	database          *sqlite.Database
	backupPath        string
	markerPath        string
	beforeFingerprint string
	state             recoveryState
}

type RecoveryCommit struct {
	SnapshotPath    string
	DatabaseChanged bool
	CleanupWarning  error
}

func Begin(
	ctx context.Context,
	database *sqlite.Database,
	recoveryDirectory string,
) (*RecoveryPoint, error) {
	if ctx == nil {
		return nil, errors.New("recovery context cannot be nil")
	}
	if database == nil {
		return nil, errors.New("recovery database cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(recoveryDirectory) == "" {
		return nil, errors.New("recovery directory is required")
	}

	beforeFingerprint, err := databaseFingerprint(ctx, database.Writer())
	if err != nil {
		return nil, fmt.Errorf("fingerprint database before recovery snapshot: %w", err)
	}

	absoluteDirectory, err := filepath.Abs(recoveryDirectory)
	if err != nil {
		return nil, fmt.Errorf("resolve recovery directory: %w", err)
	}
	if err := os.MkdirAll(absoluteDirectory, 0700); err != nil {
		return nil, fmt.Errorf("create recovery directory: %w", err)
	}

	directoryInfo, err := os.Lstat(absoluteDirectory)
	if err != nil {
		return nil, fmt.Errorf("inspect recovery directory: %w", err)
	}
	if !directoryInfo.IsDir() || directoryInfo.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("recovery path is not a real directory")
	}

	markerPath := filepath.Join(absoluteDirectory, pendingRecoveryMarkerName)
	if _, err := os.Lstat(markerPath); err == nil {
		return nil, fmt.Errorf(
			"an interrupted migration recovery is pending; recover %q before beginning another migration",
			markerPath,
		)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect pending recovery marker: %w", err)
	}

	backupPath := filepath.Join(
		absoluteDirectory,
		"migration-before-"+time.Now().UTC().Format("20060102T150405.000000000Z")+".db",
	)

	if _, err := os.Lstat(backupPath); err == nil {
		return nil, fmt.Errorf("recovery snapshot already exists: %s", backupPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect recovery snapshot destination: %w", err)
	}

	if err := database.BackupTo(ctx, backupPath); err != nil {
		return nil, fmt.Errorf("create encrypted recovery snapshot: %w", err)
	}

	if err := database.VerifyBackup(ctx, backupPath); err != nil {
		removeErr := os.Remove(backupPath)
		return nil, errors.Join(
			fmt.Errorf("verify encrypted recovery snapshot: %w", err),
			removeErr,
		)
	}

	if err := writePendingRecoveryMarker(
		absoluteDirectory,
		filepath.Base(backupPath),
	); err != nil {
		removeErr := os.Remove(backupPath)
		return nil, errors.Join(
			fmt.Errorf("write pending migration recovery marker: %w", err),
			removeErr,
		)
	}

	return &RecoveryPoint{
		database:          database,
		backupPath:        backupPath,
		markerPath:        markerPath,
		beforeFingerprint: beforeFingerprint,
		state:             recoveryActive,
	}, nil
}

func (p *RecoveryPoint) BackupPath() string {
	if p == nil {
		return ""
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	return p.backupPath
}

func (p *RecoveryPoint) Rollback(ctx context.Context) error {
	if p == nil {
		return errors.New("recovery point is nil")
	}
	if ctx == nil {
		return errors.New("rollback context cannot be nil")
	}

	p.mu.Lock()
	if p.state != recoveryActive {
		state := p.state
		p.mu.Unlock()
		return fmt.Errorf("recovery point cannot roll back from state %d", state)
	}
	p.state = recoveryRollingBack
	database := p.database
	backupPath := p.backupPath
	p.mu.Unlock()

	err := database.RestoreFromBackup(ctx, backupPath)

	p.mu.Lock()
	defer p.mu.Unlock()

	if err != nil {
		p.state = recoveryFailed
		return fmt.Errorf(
			"restore verified recovery snapshot %q: %w",
			backupPath,
			err,
		)
	}

	p.state = recoveryRolledBack
	if err := os.Remove(p.markerPath); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf(
			"database was restored but pending recovery marker %q could not be removed: %w",
			p.markerPath,
			err,
		)
	}

	return nil
}

func (p *RecoveryPoint) Commit(ctx context.Context) (RecoveryCommit, error) {
	if p == nil {
		return RecoveryCommit{}, errors.New("recovery point is nil")
	}
	if ctx == nil {
		return RecoveryCommit{}, errors.New("recovery commit context cannot be nil")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.state != recoveryActive {
		return RecoveryCommit{}, fmt.Errorf(
			"recovery point cannot commit from state %d",
			p.state,
		)
	}

	afterFingerprint, err := databaseFingerprint(ctx, p.database.Writer())
	if err != nil {
		return RecoveryCommit{}, fmt.Errorf(
			"fingerprint database after startup schema changes: %w",
			err,
		)
	}

	result := RecoveryCommit{
		DatabaseChanged: afterFingerprint != p.beforeFingerprint,
	}

	if err := os.Remove(p.markerPath); err != nil {
		return RecoveryCommit{}, fmt.Errorf(
			"remove pending migration recovery marker %q: %w",
			p.markerPath,
			err,
		)
	}

	p.state = recoveryCommitted

	if result.DatabaseChanged {
		result.SnapshotPath = p.backupPath
		return result, nil
	}

	if err := os.Remove(p.backupPath); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		result.SnapshotPath = p.backupPath
		result.CleanupWarning = fmt.Errorf(
			"remove unused startup recovery snapshot %q: %w",
			p.backupPath,
			err,
		)
	}

	return result, nil
}

// RecoverPending must run before sqlite.Open. It recovers a process that
// terminated during a migration or during the database-file replacement.
func RecoverPending(
	ctx context.Context,
	databasePath string,
	databaseKey []byte,
	recoveryDirectory string,
) (bool, error) {
	if ctx == nil {
		return false, errors.New("pending recovery context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if len(databaseKey) != 32 {
		return false, errors.New("pending recovery database key must contain exactly 32 bytes")
	}
	if strings.TrimSpace(databasePath) == "" {
		return false, errors.New("pending recovery database path is required")
	}
	if strings.TrimSpace(recoveryDirectory) == "" {
		return false, errors.New("pending recovery directory is required")
	}

	absoluteDirectory, err := filepath.Abs(recoveryDirectory)
	if err != nil {
		return false, fmt.Errorf("resolve pending recovery directory: %w", err)
	}

	directoryInfo, err := os.Lstat(absoluteDirectory)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect pending recovery directory: %w", err)
	}
	if !directoryInfo.IsDir() || directoryInfo.Mode()&os.ModeSymlink != 0 {
		return false, errors.New("pending recovery path is not a real directory")
	}

	markerPath := filepath.Join(absoluteDirectory, pendingRecoveryMarkerName)

	markerInfo, err := os.Lstat(markerPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect pending recovery marker: %w", err)
	}
	if !markerInfo.Mode().IsRegular() {
		return false, errors.New("pending recovery marker is not a regular file")
	}
	if markerInfo.Size() > 4096 {
		return false, errors.New("pending recovery marker exceeds the allowed size")
	}

	markerBytes, err := os.ReadFile(markerPath)
	if err != nil {
		return false, fmt.Errorf("read pending recovery marker: %w", err)
	}

	var marker pendingRecoveryMarker
	decoder := json.NewDecoder(strings.NewReader(string(markerBytes)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&marker); err != nil {
		return false, fmt.Errorf("decode pending recovery marker: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return false, errors.New("pending recovery marker contains trailing data")
	}
	if marker.Version != 1 {
		return false, fmt.Errorf(
			"unsupported pending recovery marker version %d",
			marker.Version,
		)
	}
	if marker.Snapshot == "" ||
		filepath.Base(marker.Snapshot) != marker.Snapshot ||
		strings.ContainsAny(marker.Snapshot, `/\:`) ||
		!strings.HasPrefix(marker.Snapshot, "migration-before-") ||
		!strings.HasSuffix(marker.Snapshot, ".db") {
		return false, errors.New("pending recovery marker contains an invalid snapshot name")
	}

	snapshotPath := filepath.Join(absoluteDirectory, marker.Snapshot)
	snapshotInfo, err := os.Lstat(snapshotPath)
	if err != nil {
		return false, fmt.Errorf("inspect pending recovery snapshot: %w", err)
	}
	if !snapshotInfo.Mode().IsRegular() {
		return false, errors.New("pending recovery snapshot is not a regular file")
	}

	if err := sqlite.RestoreSnapshotFile(
		ctx,
		databasePath,
		snapshotPath,
		databaseKey,
	); err != nil {
		return false, fmt.Errorf(
			"restore interrupted migration snapshot %q: %w",
			snapshotPath,
			err,
		)
	}

	if err := os.Remove(markerPath); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return true, fmt.Errorf(
			"database was restored but pending recovery marker %q could not be removed: %w",
			markerPath,
			err,
		)
	}

	return true, nil
}

func writePendingRecoveryMarker(
	recoveryDirectory string,
	snapshotName string,
) error {
	markerPath := filepath.Join(recoveryDirectory, pendingRecoveryMarkerName)

	markerBytes, err := json.Marshal(pendingRecoveryMarker{
		Version:  1,
		Snapshot: snapshotName,
	})
	if err != nil {
		return fmt.Errorf("encode pending recovery marker: %w", err)
	}
	markerBytes = append(markerBytes, '\n')

	temporary, err := os.CreateTemp(
		recoveryDirectory,
		".migration-pending-*.tmp",
	)
	if err != nil {
		return fmt.Errorf("create pending recovery marker: %w", err)
	}

	temporaryPath := temporary.Name()
	published := false
	defer func() {
		if !published {
			_ = temporary.Close()
			_ = os.Remove(temporaryPath)
		}
	}()

	if err := temporary.Chmod(0600); err != nil {
		return fmt.Errorf("secure pending recovery marker: %w", err)
	}
	written, err := temporary.Write(markerBytes)
	if err != nil {
		return fmt.Errorf("write pending recovery marker: %w", err)
	}
	if written != len(markerBytes) {
		return io.ErrShortWrite
	}
	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("synchronize pending recovery marker: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close pending recovery marker: %w", err)
	}

	if _, err := os.Lstat(markerPath); err == nil {
		return fmt.Errorf("pending recovery marker already exists: %s", markerPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect pending recovery marker destination: %w", err)
	}

	if err := os.Rename(temporaryPath, markerPath); err != nil {
		return fmt.Errorf("publish pending recovery marker: %w", err)
	}

	published = true
	return nil
}

func databaseFingerprint(
	ctx context.Context,
	database *sql.DB,
) (string, error) {
	if ctx == nil {
		return "", errors.New("database fingerprint context cannot be nil")
	}
	if database == nil {
		return "", errors.New("database fingerprint connection cannot be nil")
	}

	digest := sha256.New()

	schemaRows, err := database.QueryContext(
		ctx,
		`
		SELECT
			type,
			name,
			tbl_name,
			COALESCE(sql, '')
		FROM sqlite_master
		WHERE name NOT LIKE 'sqlite_%'
		ORDER BY type, name;
		`,
	)
	if err != nil {
		return "", fmt.Errorf("read SQLite schema fingerprint: %w", err)
	}

	for schemaRows.Next() {
		var objectType string
		var name string
		var tableName string
		var definition string

		if err := schemaRows.Scan(
			&objectType,
			&name,
			&tableName,
			&definition,
		); err != nil {
			_ = schemaRows.Close()
			return "", fmt.Errorf("scan SQLite schema fingerprint: %w", err)
		}

		writeFingerprintParts(
			digest,
			objectType,
			name,
			tableName,
			definition,
		)
	}

	if err := schemaRows.Err(); err != nil {
		_ = schemaRows.Close()
		return "", fmt.Errorf("iterate SQLite schema fingerprint: %w", err)
	}
	if err := schemaRows.Close(); err != nil {
		return "", fmt.Errorf("close SQLite schema fingerprint: %w", err)
	}

	var revisionTableExists int
	if err := database.QueryRowContext(
		ctx,
		`
		SELECT EXISTS (
			SELECT 1
			FROM sqlite_master
			WHERE type = 'table'
			  AND name = 'atlas_schema_revisions'
		);
		`,
	).Scan(&revisionTableExists); err != nil {
		return "", fmt.Errorf("inspect Atlas revision table: %w", err)
	}

	if revisionTableExists == 1 {
		revisionRows, err := database.QueryContext(
			ctx,
			`
			SELECT
				version,
				description,
				type,
				applied,
				total,
				executed_at,
				execution_time,
				COALESCE(error, ''),
				COALESCE(error_stmt, ''),
				hash,
				COALESCE(partial_hashes, ''),
				operator_version
			FROM atlas_schema_revisions
			ORDER BY version;
			`,
		)
		if err != nil {
			return "", fmt.Errorf("read Atlas revision fingerprint: %w", err)
		}

		for revisionRows.Next() {
			var version string
			var description string
			var revisionType int64
			var applied int64
			var total int64
			var executedAt any
			var executionTime int64
			var revisionError string
			var errorStatement string
			var revisionHash string
			var partialHashes string
			var operatorVersion string

			if err := revisionRows.Scan(
				&version,
				&description,
				&revisionType,
				&applied,
				&total,
				&executedAt,
				&executionTime,
				&revisionError,
				&errorStatement,
				&revisionHash,
				&partialHashes,
				&operatorVersion,
			); err != nil {
				_ = revisionRows.Close()
				return "", fmt.Errorf("scan Atlas revision fingerprint: %w", err)
			}

			writeFingerprintParts(
				digest,
				version,
				description,
				strconv.FormatInt(revisionType, 10),
				strconv.FormatInt(applied, 10),
				strconv.FormatInt(total, 10),
				fmt.Sprint(executedAt),
				strconv.FormatInt(executionTime, 10),
				revisionError,
				errorStatement,
				revisionHash,
				partialHashes,
				operatorVersion,
			)
		}

		if err := revisionRows.Err(); err != nil {
			_ = revisionRows.Close()
			return "", fmt.Errorf("iterate Atlas revision fingerprint: %w", err)
		}
		if err := revisionRows.Close(); err != nil {
			return "", fmt.Errorf("close Atlas revision fingerprint: %w", err)
		}
	}

	return hex.EncodeToString(digest.Sum(nil)), nil
}

func writeFingerprintParts(digest hash.Hash, values ...string) {
	for _, value := range values {
		_, _ = digest.Write([]byte(strconv.Itoa(len(value))))
		_, _ = digest.Write([]byte{':'})
		_, _ = digest.Write([]byte(value))
		_, _ = digest.Write([]byte{0})
	}
}
