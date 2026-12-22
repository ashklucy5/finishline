package backup

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/buildinfo"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"golang.org/x/crypto/hkdf"
)

const (
	ManifestFormatVersion uint32 = 1

	archiveVersion       uint16 = 1
	archiveChunkSize     uint32 = 1 << 20
	archiveHeaderSize           = 8 + 2 + 4 + 32
	maxManifestSize             = 4 << 20
	maxManifestFiles            = 100_000
	maxArchivePlaintext         = uint64(1) << 40
	maxVaultMetadataSize        = 64 << 10
)

const (
	archiveMagic          = "FLBKUP01"
	databaseKeyWrapTag    = "FLDBKEY1"
	vaultMasterKeyWrapTag = "FLVMKEY1"
)

var (
	ErrBackupDestinationExists = errors.New("backup destination already exists")
	ErrRestoreTargetExists     = errors.New("restore target already exists")
	ErrInvalidArchive          = errors.New("invalid FINISHLINE backup archive")
	ErrArchiveAuthentication   = errors.New("backup archive authentication failed")
	ErrManifestMismatch        = errors.New("backup manifest does not match archive contents")
)

type Keys struct {
	BackupKey   []byte
	MasterKey   []byte
	DatabaseKey []byte
}

type FileRecord struct {
	Path          string `json:"path"`
	Size          int64  `json:"size"`
	SHA256        string `json:"sha256"`
	AttachmentID  string `json:"attachment_id,omitempty"`
	PlaintextSize int64  `json:"plaintext_size,omitempty"`
}

type Manifest struct {
	FormatVersion uint32       `json:"format_version"`
	CreatedAt     time.Time    `json:"created_at"`
	Application   string       `json:"application"`
	AppVersion    string       `json:"app_version"`
	SchemaVersion string       `json:"schema_version"`
	Files         []FileRecord `json:"files"`
}

type Service struct {
	database *sqlite.Database
	dataDir  string
}

type RestoreResult struct {
	Manifest    Manifest
	DataDir     string
	MasterKey   []byte
	DatabaseKey []byte
}

func (r *RestoreResult) Close() error {
	if r == nil {
		return nil
	}
	clear(r.MasterKey)
	r.MasterKey = nil
	clear(r.DatabaseKey)
	r.DatabaseKey = nil
	return nil
}

func NewRestoreService() *Service {
	return &Service{}
}

func NewService(
	database *sqlite.Database,
	dataDir string,
) (*Service, error) {
	if strings.TrimSpace(dataDir) == "" {
		return nil, errors.New("backup data directory is required")
	}

	absolute, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve backup data directory: %w", err)
	}

	return &Service{
		database: database,
		dataDir:  absolute,
	}, nil
}

func (s *Service) Create(
	ctx context.Context,
	destinationPath string,
	keys Keys,
) (Manifest, error) {
	if s == nil || s.database == nil {
		return Manifest{}, errors.New("backup service is not initialized")
	}
	if ctx == nil {
		return Manifest{}, errors.New("backup context cannot be nil")
	}
	if err := validateKeys(keys); err != nil {
		return Manifest{}, err
	}
	if strings.TrimSpace(destinationPath) == "" {
		return Manifest{}, errors.New("backup destination is required")
	}
	if err := ctx.Err(); err != nil {
		return Manifest{}, err
	}

	destination, err := filepath.Abs(destinationPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("resolve backup destination: %w", err)
	}
	if _, err := os.Lstat(destination); err == nil {
		return Manifest{}, ErrBackupDestinationExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return Manifest{}, fmt.Errorf("inspect backup destination: %w", err)
	}

	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return Manifest{}, fmt.Errorf("create backup destination directory: %w", err)
	}

	workDir, err := os.MkdirTemp(parent, ".finishline-backup-work-*")
	if err != nil {
		return Manifest{}, fmt.Errorf("create backup workspace: %w", err)
	}
	defer os.RemoveAll(workDir)

	databaseDir := filepath.Join(workDir, "database")
	vaultDir := filepath.Join(workDir, "vault")
	keysDir := filepath.Join(workDir, "keys")
	attachmentsDir := filepath.Join(workDir, "attachments")

	for _, directory := range []string{databaseDir, vaultDir, keysDir, attachmentsDir} {
		if err := os.MkdirAll(directory, 0700); err != nil {
			return Manifest{}, fmt.Errorf("create backup staging directory: %w", err)
		}
	}

	databaseSnapshot := filepath.Join(databaseDir, "finishline.db")
	if err := s.database.BackupTo(ctx, databaseSnapshot); err != nil {
		return Manifest{}, fmt.Errorf("create SQLCipher snapshot: %w", err)
	}
	schemaVersion, err := inspectDatabaseSnapshot(ctx, databaseSnapshot, keys.DatabaseKey)
	if err != nil {
		return Manifest{}, fmt.Errorf("verify SQLCipher snapshot: %w", err)
	}

	metadataSource := filepath.Join(s.dataDir, "vault", "vault.metadata.json")
	metadataDestination := filepath.Join(vaultDir, "vault.metadata.json")
	metadataSize, metadataHash, err := copyRegularFile(
		ctx,
		metadataSource,
		metadataDestination,
		maxVaultMetadataSize,
	)
	if err != nil {
		return Manifest{}, fmt.Errorf("stage vault metadata: %w", err)
	}

	metadataBytes, err := os.ReadFile(metadataDestination)
	if err != nil {
		return Manifest{}, fmt.Errorf("read staged vault metadata: %w", err)
	}
	metadata, err := security.ParseVaultMetadata(metadataBytes, keys.MasterKey)
	clear(metadataBytes)
	if err != nil {
		return Manifest{}, fmt.Errorf("authenticate source vault metadata: %w", err)
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(metadata.Salt)
	if err != nil {
		return Manifest{}, fmt.Errorf("decode source vault KDF salt: %w", err)
	}

	derivedBackupKey, err := security.DerivePurposeKey(
		keys.MasterKey,
		salt,
		security.KeyPurposeBackup,
	)
	if err != nil {
		clear(salt)
		return Manifest{}, fmt.Errorf("derive backup-purpose key: %w", err)
	}

	backupKeyMatches := bytes.Equal(derivedBackupKey, keys.BackupKey)
	clear(derivedBackupKey)

	if !backupKeyMatches {
		clear(salt)
		return Manifest{}, errors.New("backup key does not belong to the supplied vault master key")
	}

	attachmentKey, err := security.DerivePurposeKey(
		keys.MasterKey,
		salt,
		security.KeyPurposeAttachment,
	)
	clear(salt)
	if err != nil {
		return Manifest{}, fmt.Errorf("derive attachment-purpose key: %w", err)
	}
	defer clear(attachmentKey)

	wrappedDatabaseKey, err := wrapKey(
		keys.BackupKey,
		keys.DatabaseKey,
		databaseKeyWrapTag,
	)
	if err != nil {
		return Manifest{}, err
	}

	wrappedKeyPath := filepath.Join(keysDir, "database.key.wrap")
	if err := writePrivateFile(wrappedKeyPath, wrappedDatabaseKey); err != nil {
		clear(wrappedDatabaseKey)
		return Manifest{}, fmt.Errorf("stage wrapped database key: %w", err)
	}
	clear(wrappedDatabaseKey)

	wrappedMasterKey, err := wrapKey(
		keys.BackupKey,
		keys.MasterKey,
		vaultMasterKeyWrapTag,
	)
	if err != nil {
		return Manifest{}, err
	}

	wrappedMasterKeyPath := filepath.Join(keysDir, "vault.master.key.wrap")
	if err := writePrivateFile(wrappedMasterKeyPath, wrappedMasterKey); err != nil {
		clear(wrappedMasterKey)
		return Manifest{}, fmt.Errorf("stage wrapped vault master key: %w", err)
	}
	clear(wrappedMasterKey)

	attachmentSnapshots, err := snapshotAttachmentSet(
		ctx,
		databaseSnapshot,
		keys.DatabaseKey,
		schemaVersion,
		filepath.Join(s.dataDir, "attachments"),
		attachmentsDir,
		attachmentKey,
	)
	if err != nil {
		return Manifest{}, fmt.Errorf(
			"snapshot consistent encrypted attachments: %w",
			err,
		)
	}

	createdAt := time.Now().UTC()
	manifest := Manifest{
		FormatVersion: ManifestFormatVersion,
		CreatedAt:     createdAt,
		Application:   buildinfo.Name,
		AppVersion:    buildinfo.Version,
		SchemaVersion: schemaVersion,
		Files:         make([]FileRecord, 0, 4+len(attachmentSnapshots)),
	}

	databaseSize, databaseHash, err := hashRegularFile(databaseSnapshot)
	if err != nil {
		return Manifest{}, fmt.Errorf("hash SQLCipher snapshot: %w", err)
	}

	wrappedKeySize, wrappedKeyHash, err := hashRegularFile(wrappedKeyPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("hash wrapped database key: %w", err)
	}

	wrappedMasterKeySize, wrappedMasterKeyHash, err := hashRegularFile(wrappedMasterKeyPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("hash wrapped vault master key: %w", err)
	}

	manifest.Files = append(manifest.Files,
		FileRecord{
			Path:   "database/finishline.db",
			Size:   databaseSize,
			SHA256: databaseHash,
		},
		FileRecord{
			Path:   "keys/database.key.wrap",
			Size:   wrappedKeySize,
			SHA256: wrappedKeyHash,
		},
		FileRecord{
			Path:   "keys/vault.master.key.wrap",
			Size:   wrappedMasterKeySize,
			SHA256: wrappedMasterKeyHash,
		},
		FileRecord{
			Path:   "vault/vault.metadata.json",
			Size:   metadataSize,
			SHA256: metadataHash,
		},
	)

	for _, snapshot := range attachmentSnapshots {
		manifest.Files = append(manifest.Files, FileRecord{
			Path:          "attachments/" + snapshot.ID.String() + ".flatt",
			Size:          snapshot.EncryptedSize,
			SHA256:        snapshot.SHA256,
			AttachmentID:  snapshot.ID.String(),
			PlaintextSize: snapshot.PlaintextSize,
		})
	}

	sort.Slice(manifest.Files, func(i, j int) bool {
		return manifest.Files[i].Path < manifest.Files[j].Path
	})

	if err := validateManifest(manifest); err != nil {
		return Manifest{}, fmt.Errorf("validate generated backup manifest: %w", err)
	}

	temporary, err := os.CreateTemp(parent, ".finishline-backup-*.tmp")
	if err != nil {
		return Manifest{}, fmt.Errorf("create encrypted backup temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if err := temporary.Chmod(0600); err != nil {
		_ = temporary.Close()
		return Manifest{}, fmt.Errorf("secure backup temporary file: %w", err)
	}

	archiveWriter, err := newArchiveEncryptWriter(temporary, keys.BackupKey)
	if err != nil {
		_ = temporary.Close()
		return Manifest{}, err
	}

	tarWriter := tar.NewWriter(archiveWriter)
	manifestBytes, err := json.Marshal(manifest)
	if err == nil {
		err = writeTarEntry(tarWriter, "manifest.json", manifestBytes, createdAt)
	}
	if err == nil {
		for _, record := range manifest.Files {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
				break
			}
			stagedPath := filepath.Join(workDir, filepath.FromSlash(record.Path))
			if addErr := addFileToTar(ctx, tarWriter, stagedPath, record, createdAt); addErr != nil {
				err = addErr
				break
			}
		}
	}

	tarCloseErr := tarWriter.Close()
	encryptCloseErr := archiveWriter.Close()
	if err == nil {
		err = errors.Join(tarCloseErr, encryptCloseErr)
	}
	if err != nil {
		_ = temporary.Close()
		return Manifest{}, fmt.Errorf("write encrypted backup archive: %w", err)
	}

	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return Manifest{}, fmt.Errorf("synchronize encrypted backup archive: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return Manifest{}, fmt.Errorf("close encrypted backup archive: %w", err)
	}

	if err := publishNoReplace(temporaryPath, destination); err != nil {
		return Manifest{}, fmt.Errorf("publish encrypted backup archive: %w", err)
	}

	return manifest, nil
}

// Restore decrypts and validates an archive into a new, previously nonexistent
// profile directory. The returned keys must be imported into platform-
// protected stores before the restored profile is opened.
func (s *Service) Restore(
	ctx context.Context,
	archivePath string,
	targetDataDir string,
	backupKey []byte,
) (*RestoreResult, error) {
	if s == nil {
		return nil, errors.New("restore service is not initialized")
	}
	if ctx == nil {
		return nil, errors.New("restore context cannot be nil")
	}
	if len(backupKey) != security.PurposeKeySize {
		return nil, errors.New("backup key must be exactly 32 bytes")
	}
	if strings.TrimSpace(archivePath) == "" || strings.TrimSpace(targetDataDir) == "" {
		return nil, errors.New("backup archive and restore target are required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	archiveAbsolute, err := filepath.Abs(archivePath)
	if err != nil {
		return nil, fmt.Errorf("resolve backup archive: %w", err)
	}
	archiveInfo, err := os.Lstat(archiveAbsolute)
	if err != nil {
		return nil, fmt.Errorf("inspect backup archive: %w", err)
	}
	if !archiveInfo.Mode().IsRegular() {
		return nil, ErrInvalidArchive
	}

	targetAbsolute, err := filepath.Abs(targetDataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve restore target: %w", err)
	}
	if _, err := os.Lstat(targetAbsolute); err == nil {
		return nil, ErrRestoreTargetExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect restore target: %w", err)
	}

	parent := filepath.Dir(targetAbsolute)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return nil, fmt.Errorf("create restore parent directory: %w", err)
	}

	stagingRoot, err := os.MkdirTemp(parent, ".finishline-restore-*")
	if err != nil {
		return nil, fmt.Errorf("create restore staging directory: %w", err)
	}
	defer os.RemoveAll(stagingRoot)

	tarPath := filepath.Join(stagingRoot, "backup.payload.tar")
	tarFile, err := os.OpenFile(tarPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("create decrypted backup staging file: %w", err)
	}

	archiveFile, err := os.Open(archiveAbsolute)
	if err != nil {
		_ = tarFile.Close()
		return nil, fmt.Errorf("open backup archive: %w", err)
	}

	decryptErr := decryptArchive(ctx, archiveFile, tarFile, backupKey)
	archiveCloseErr := archiveFile.Close()
	tarSyncErr := tarFile.Sync()
	tarCloseErr := tarFile.Close()

	if decryptErr != nil {
		return nil, fmt.Errorf("decrypt backup archive: %w", decryptErr)
	}

	if archiveCloseErr != nil || tarSyncErr != nil || tarCloseErr != nil {
		var closeErrors []error

		if archiveCloseErr != nil {
			closeErrors = append(closeErrors, fmt.Errorf("close encrypted backup archive: %w", archiveCloseErr))
		}
		if tarSyncErr != nil {
			closeErrors = append(closeErrors, fmt.Errorf("synchronize decrypted backup staging: %w", tarSyncErr))
		}
		if tarCloseErr != nil {
			closeErrors = append(closeErrors, fmt.Errorf("close decrypted backup staging: %w", tarCloseErr))
		}

		return nil, errors.Join(closeErrors...)
	}

	dataDir := filepath.Join(stagingRoot, "data")
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, fmt.Errorf("create restored profile staging directory: %w", err)
	}

	manifest, err := extractAndVerifyTar(ctx, tarPath, dataDir)
	if err != nil {
		return nil, err
	}

	// The archive stores the database under database/finishline.db,
	// while the application expects it at the profile root.
	snapshotDatabasePath := filepath.Join(
		dataDir,
		"database",
		"finishline.db",
	)

	profileDatabasePath := filepath.Join(
		dataDir,
		"finishline.db",
	)

	if _, err := os.Lstat(profileDatabasePath); err == nil {
		return nil, ErrInvalidArchive
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf(
			"inspect restored database destination: %w",
			err,
		)
	}

	snapshotInfo, err := os.Lstat(snapshotDatabasePath)
	if err != nil {
		return nil, fmt.Errorf(
			"restored database snapshot is missing: %w",
			err,
		)
	}

	if !snapshotInfo.Mode().IsRegular() {
		return nil, ErrInvalidArchive
	}

	if err := os.Rename(
		snapshotDatabasePath,
		profileDatabasePath,
	); err != nil {
		return nil, fmt.Errorf(
			"install restored database snapshot: %w",
			err,
		)
	}

	if err := os.Remove(
		filepath.Join(dataDir, "database"),
	); err != nil {
		return nil, fmt.Errorf(
			"remove temporary database directory: %w",
			err,
		)
	}

	wrappedKeyPath := filepath.Join(dataDir, "keys", "database.key.wrap")
	wrappedKey, err := os.ReadFile(wrappedKeyPath)
	if err != nil {
		return nil, fmt.Errorf("read wrapped database key: %w", err)
	}

	databaseKey, err := unwrapKey(backupKey, wrappedKey, databaseKeyWrapTag)
	clear(wrappedKey)
	if err != nil {
		return nil, err
	}

	wrappedMasterKeyPath := filepath.Join(dataDir, "keys", "vault.master.key.wrap")
	wrappedMasterKey, err := os.ReadFile(wrappedMasterKeyPath)
	if err != nil {
		clear(databaseKey)
		return nil, fmt.Errorf("read wrapped vault master key: %w", err)
	}

	masterKey, err := unwrapKey(backupKey, wrappedMasterKey, vaultMasterKeyWrapTag)
	clear(wrappedMasterKey)
	if err != nil {
		clear(databaseKey)
		return nil, err
	}

	keyReturned := false
	defer func() {
		if !keyReturned {
			clear(masterKey)
			clear(databaseKey)
		}
	}()

	if err := os.RemoveAll(filepath.Join(dataDir, "keys")); err != nil {
		return nil, fmt.Errorf("remove temporary wrapped-key material: %w", err)
	}

	metadataBytes, err := os.ReadFile(filepath.Join(dataDir, "vault", "vault.metadata.json"))
	if err != nil {
		return nil, fmt.Errorf("read restored vault metadata: %w", err)
	}

	metadata, err := security.ParseVaultMetadata(metadataBytes, masterKey)
	clear(metadataBytes)
	if err != nil {
		return nil, fmt.Errorf("authenticate restored vault metadata: %w", err)
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(metadata.Salt)
	if err != nil {
		return nil, fmt.Errorf("decode restored vault KDF salt: %w", err)
	}

	derivedBackupKey, err := security.DerivePurposeKey(
		masterKey,
		salt,
		security.KeyPurposeBackup,
	)
	if err != nil {
		clear(salt)
		return nil, fmt.Errorf("derive restored backup-purpose key: %w", err)
	}

	backupKeyMatches := bytes.Equal(derivedBackupKey, backupKey)
	clear(derivedBackupKey)

	if !backupKeyMatches {
		clear(salt)
		return nil, errors.New("backup archive key does not match restored vault master key")
	}

	attachmentKey, err := security.DerivePurposeKey(
		masterKey,
		salt,
		security.KeyPurposeAttachment,
	)
	clear(salt)
	if err != nil {
		return nil, fmt.Errorf("derive restored attachment key: %w", err)
	}
	defer clear(attachmentKey)

	attachmentStore, err := security.NewAttachmentStore(
		filepath.Join(dataDir, "attachments"),
		attachmentKey,
	)
	if err != nil {
		return nil, fmt.Errorf("open restored attachment store: %w", err)
	}

	for _, record := range manifest.Files {
		if record.AttachmentID == "" {
			continue
		}

		attachmentID, parseErr := id.Parse(record.AttachmentID)
		if parseErr != nil {
			_ = attachmentStore.Close()
			return nil, fmt.Errorf("parse restored attachment ID: %w", parseErr)
		}

		plaintextSize, verifyErr := attachmentStore.Verify(ctx, attachmentID)
		if verifyErr != nil {
			_ = attachmentStore.Close()
			return nil, fmt.Errorf("authenticate restored attachment %s: %w", attachmentID, verifyErr)
		}

		if plaintextSize != record.PlaintextSize {
			_ = attachmentStore.Close()
			return nil, fmt.Errorf("restored attachment %s plaintext size mismatch", attachmentID)
		}
	}

	if err := attachmentStore.Close(); err != nil {
		return nil, fmt.Errorf("close restored attachment store: %w", err)
	}

	databasePath := filepath.Join(dataDir, "finishline.db")
	if err := validateBackupAttachmentReferences(
		ctx,
		databasePath,
		databaseKey,
		manifest.SchemaVersion,
		filepath.Join(dataDir, "attachments"),
		attachmentKey,
	); err != nil {
		return nil, fmt.Errorf(
			"validate restored attachment references: %w",
			err,
		)
	}
	if err := validateRestoredDatabase(
		ctx,
		databasePath,
		databaseKey,
		manifest.SchemaVersion,
	); err != nil {
		return nil, fmt.Errorf("validate restored SQLCipher database: %w", err)
	}

	if err := os.Remove(tarPath); err != nil {
		return nil, fmt.Errorf("remove decrypted backup staging file: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if _, err := os.Lstat(targetAbsolute); err == nil {
		return nil, ErrRestoreTargetExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("recheck restore target: %w", err)
	}

	if err := os.Rename(dataDir, targetAbsolute); err != nil {
		return nil, fmt.Errorf("publish restored profile: %w", err)
	}

	keyReturned = true

	return &RestoreResult{
		Manifest:    manifest,
		DataDir:     targetAbsolute,
		MasterKey:   masterKey,
		DatabaseKey: databaseKey,
	}, nil
}

func validateKeys(keys Keys) error {
	if len(keys.BackupKey) != security.PurposeKeySize {
		return errors.New("backup key must be exactly 32 bytes")
	}
	if len(keys.MasterKey) != security.VaultMasterKeySize {
		return errors.New("vault master key must be exactly 32 bytes")
	}
	if len(keys.DatabaseKey) != security.PurposeKeySize {
		return errors.New("database key must be exactly 32 bytes")
	}
	return nil
}

func inspectDatabaseSnapshot(
	ctx context.Context,
	databasePath string,
	databaseKey []byte,
) (string, error) {
	database, err := sqlite.Open(ctx, sqlite.Config{
		Path:           databasePath,
		Key:            databaseKey,
		ReaderPoolSize: 1,
	})
	if err != nil {
		return "", err
	}

	var validationErr error
	var schemaVersion string
	var integrity string

	if err := database.Reader().QueryRowContext(
		ctx,
		"PRAGMA integrity_check",
	).Scan(&integrity); err != nil {
		validationErr = fmt.Errorf("run SQLCipher snapshot integrity check: %w", err)
	} else if !strings.EqualFold(integrity, "ok") {
		validationErr = fmt.Errorf("SQLCipher snapshot integrity check returned %q", integrity)
	}

	if validationErr == nil {
		validationErr = verifyForeignKeys(ctx, database)
	}
	if validationErr == nil {
		schemaVersion, validationErr = readSchemaVersion(ctx, database)
	}

	if validationErr == nil {
		var busy, logFrames, checkpointed int

		if err := database.Writer().QueryRowContext(
			ctx,
			"PRAGMA wal_checkpoint(TRUNCATE)",
		).Scan(&busy, &logFrames, &checkpointed); err != nil {
			validationErr = fmt.Errorf("checkpoint SQLCipher snapshot: %w", err)
		} else if busy != 0 {
			validationErr = errors.New("SQLCipher snapshot WAL checkpoint remained busy")
		}
	}

	closeErr := database.Close()
	if validationErr != nil || closeErr != nil {
		return "", errors.Join(validationErr, closeErr)
	}

	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.Remove(databasePath + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("remove SQLCipher snapshot sidecar %s: %w", suffix, err)
		}
	}

	return schemaVersion, nil
}

func readSchemaVersion(
	ctx context.Context,
	database *sqlite.Database,
) (string, error) {
	var version string

	err := database.Reader().QueryRowContext(
		ctx,
		`SELECT version FROM atlas_schema_revisions ORDER BY version DESC LIMIT 1`,
	).Scan(&version)

	if err != nil {
		return "", fmt.Errorf("read Atlas schema version: %w", err)
	}
	if strings.TrimSpace(version) == "" {
		return "", errors.New("Atlas schema version is empty")
	}

	return version, nil
}

func verifyForeignKeys(
	ctx context.Context,
	database *sqlite.Database,
) error {
	rows, err := database.Reader().QueryContext(
		ctx,
		"PRAGMA foreign_key_check",
	)
	if err != nil {
		return fmt.Errorf("run SQLite foreign-key check: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		return errors.New("database contains foreign-key violations")
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read SQLite foreign-key check results: %w", err)
	}

	return nil
}

func copyRegularFile(
	ctx context.Context,
	sourcePath string,
	destinationPath string,
	maxSize int64,
) (int64, string, error) {
	if err := ctx.Err(); err != nil {
		return 0, "", err
	}

	info, err := os.Lstat(sourcePath)
	if err != nil {
		return 0, "", err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxSize {
		return 0, "", errors.New("source file is not regular or has an invalid size")
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return 0, "", err
	}
	defer source.Close()

	destination, err := os.OpenFile(
		destinationPath,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0600,
	)
	if err != nil {
		return 0, "", err
	}

	closed := false
	defer func() {
		if !closed {
			_ = destination.Close()
		}
	}()

	hash := sha256.New()
	written, err := io.Copy(
		io.MultiWriter(destination, hash),
		io.LimitReader(source, maxSize+1),
	)
	if err != nil {
		return 0, "", err
	}
	if written != info.Size() {
		return 0, "", errors.New("source file changed while being copied")
	}
	if err := ctx.Err(); err != nil {
		return 0, "", err
	}
	if err := destination.Sync(); err != nil {
		return 0, "", err
	}
	if err := destination.Close(); err != nil {
		return 0, "", err
	}

	closed = true

	return written, hex.EncodeToString(hash.Sum(nil)), nil
}

func writePrivateFile(path string, contents []byte) error {
	file, err := os.OpenFile(
		path,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0600,
	)
	if err != nil {
		return err
	}

	if err := writeAll(file, contents); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}

	return file.Close()
}

func hashRegularFile(path string) (int64, string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, "", err
	}
	if !info.Mode().IsRegular() {
		return 0, "", errors.New("backup input is not a regular file")
	}

	file, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer file.Close()

	hash := sha256.New()
	size, err := io.Copy(hash, file)
	if err != nil {
		return 0, "", err
	}
	if size != info.Size() {
		return 0, "", errors.New("backup input changed while hashing")
	}

	return size, hex.EncodeToString(hash.Sum(nil)), nil
}

func wrapKey(
	backupKey,
	key []byte,
	tag string,
) ([]byte, error) {
	if len(backupKey) != security.PurposeKeySize ||
		len(key) != security.PurposeKeySize {
		return nil, errors.New("backup and wrapped keys must each be 32 bytes")
	}
	if len(tag) != 8 {
		return nil, errors.New("wrapped-key tag must be exactly 8 bytes")
	}

	wrapKeyMaterial, err := deriveWrappedKeyCipherKey(backupKey, tag)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(wrapKeyMaterial)
	clear(wrapKeyMaterial)
	if err != nil {
		return nil, fmt.Errorf("initialize key-wrapping cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("initialize key-wrapping authentication: %w", err)
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generate key-wrapping nonce: %w", err)
	}

	magic := []byte(tag)
	sealed := aead.Seal(nil, nonce, key, magic)

	wrapped := make(
		[]byte,
		0,
		len(magic)+len(nonce)+len(sealed),
	)
	wrapped = append(wrapped, magic...)
	wrapped = append(wrapped, nonce...)
	wrapped = append(wrapped, sealed...)

	clear(sealed)

	return wrapped, nil
}

func unwrapKey(
	backupKey,
	wrapped []byte,
	tag string,
) ([]byte, error) {
	if len(backupKey) != security.PurposeKeySize || len(tag) != 8 {
		return nil, errors.New("invalid backup key or wrapped-key tag")
	}

	wrapKeyMaterial, err := deriveWrappedKeyCipherKey(backupKey, tag)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(wrapKeyMaterial)
	clear(wrapKeyMaterial)
	if err != nil {
		return nil, fmt.Errorf("initialize key-unwrapping cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("initialize key-unwrapping authentication: %w", err)
	}

	headerSize := len(tag) + aead.NonceSize()
	if len(wrapped) != headerSize+security.PurposeKeySize+aead.Overhead() {
		return nil, ErrInvalidArchive
	}
	if !bytes.Equal(wrapped[:len(tag)], []byte(tag)) {
		return nil, ErrInvalidArchive
	}

	nonce := wrapped[len(tag):headerSize]
	sealed := wrapped[headerSize:]

	key, err := aead.Open(nil, nonce, sealed, []byte(tag))
	if err != nil {
		return nil, ErrArchiveAuthentication
	}
	if len(key) != security.PurposeKeySize {
		clear(key)
		return nil, ErrInvalidArchive
	}

	return key, nil
}

func deriveWrappedKeyCipherKey(
	backupKey []byte,
	tag string,
) ([]byte, error) {
	if len(backupKey) != security.PurposeKeySize || len(tag) != 8 {
		return nil, errors.New("invalid backup key or wrapped-key tag")
	}

	info := []byte("com.finishline.backup.key-wrap/v1/" + tag)
	reader := hkdf.New(sha256.New, backupKey, nil, info)

	key := make([]byte, security.PurposeKeySize)
	if _, err := io.ReadFull(reader, key); err != nil {
		clear(key)
		return nil, fmt.Errorf("derive wrapped-key cipher key: %w", err)
	}

	return key, nil
}

func validateManifest(manifest Manifest) error {
	if manifest.FormatVersion != ManifestFormatVersion ||
		manifest.CreatedAt.IsZero() {
		return ErrInvalidArchive
	}

	if manifest.Application != buildinfo.Name ||
		strings.TrimSpace(manifest.AppVersion) == "" ||
		strings.TrimSpace(manifest.SchemaVersion) == "" {
		return ErrInvalidArchive
	}

	if len(manifest.Files) < 4 || len(manifest.Files) > maxManifestFiles {
		return ErrInvalidArchive
	}

	seen := make(map[string]struct{}, len(manifest.Files))

	required := map[string]bool{
		"database/finishline.db":     false,
		"keys/database.key.wrap":     false,
		"keys/vault.master.key.wrap": false,
		"vault/vault.metadata.json":  false,
	}

	for _, record := range manifest.Files {
		if !safeArchivePath(record.Path) ||
			record.Size <= 0 ||
			len(record.SHA256) != sha256.Size*2 {
			return ErrInvalidArchive
		}

		if _, err := hex.DecodeString(record.SHA256); err != nil {
			return ErrInvalidArchive
		}
		if _, exists := seen[record.Path]; exists {
			return ErrInvalidArchive
		}
		seen[record.Path] = struct{}{}

		if _, ok := required[record.Path]; ok {
			required[record.Path] = true

			if record.AttachmentID != "" || record.PlaintextSize != 0 {
				return ErrInvalidArchive
			}

			switch record.Path {
			case "database/finishline.db":
				if record.Size < 1 {
					return ErrInvalidArchive
				}
			case "keys/database.key.wrap", "keys/vault.master.key.wrap":
				if record.Size != 8+12+security.PurposeKeySize+16 {
					return ErrInvalidArchive
				}
			case "vault/vault.metadata.json":
				if record.Size > maxVaultMetadataSize {
					return ErrInvalidArchive
				}
			}

			continue
		}

		if !strings.HasPrefix(record.Path, "attachments/") ||
			!strings.HasSuffix(record.Path, ".flatt") {
			return ErrInvalidArchive
		}

		attachmentID, err := id.Parse(record.AttachmentID)
		if err != nil || attachmentID.IsZero() {
			return ErrInvalidArchive
		}

		if record.Path != "attachments/"+attachmentID.String()+".flatt" ||
			record.PlaintextSize < 0 ||
			record.Size < 86 {
			return ErrInvalidArchive
		}
	}

	for _, present := range required {
		if !present {
			return ErrInvalidArchive
		}
	}

	return nil
}

func safeArchivePath(value string) bool {
	if value == "" ||
		strings.Contains(value, "\\") ||
		strings.Contains(value, ":") ||
		strings.HasPrefix(value, "/") {
		return false
	}

	clean := path.Clean(value)

	return clean == value &&
		clean != "." &&
		clean != ".." &&
		!strings.HasPrefix(clean, "../")
}

func writeTarEntry(
	writer *tar.Writer,
	name string,
	contents []byte,
	modified time.Time,
) error {
	header := &tar.Header{
		Name:     name,
		Mode:     0600,
		Size:     int64(len(contents)),
		ModTime:  modified,
		Typeflag: tar.TypeReg,
		Format:   tar.FormatUSTAR,
	}

	if err := writer.WriteHeader(header); err != nil {
		return err
	}

	return writeAll(writer, contents)
}

func addFileToTar(
	ctx context.Context,
	writer *tar.Writer,
	filePath string,
	record FileRecord,
	modified time.Time,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open staged backup file %s: %w", record.Path, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != record.Size {
		return fmt.Errorf("staged backup file %s changed before archiving", record.Path)
	}

	header := &tar.Header{
		Name:     record.Path,
		Mode:     0600,
		Size:     record.Size,
		ModTime:  modified,
		Typeflag: tar.TypeReg,
		Format:   tar.FormatUSTAR,
	}

	if err := writer.WriteHeader(header); err != nil {
		return err
	}

	written, err := io.CopyN(writer, file, record.Size)
	if err != nil {
		return err
	}
	if written != record.Size {
		return io.ErrUnexpectedEOF
	}

	return ctx.Err()
}

func extractAndVerifyTar(
	ctx context.Context,
	tarPath string,
	dataDir string,
) (Manifest, error) {
	file, err := os.Open(tarPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("open decrypted backup payload: %w", err)
	}
	defer file.Close()

	reader := tar.NewReader(file)

	header, err := reader.Next()
	if err != nil {
		return Manifest{}, fmt.Errorf("read backup manifest entry: %w", ErrInvalidArchive)
	}

	if header.Name != "manifest.json" ||
		header.Typeflag != tar.TypeReg ||
		header.Size <= 0 ||
		header.Size > maxManifestSize {
		return Manifest{}, ErrInvalidArchive
	}

	manifestBytes := make([]byte, header.Size)
	if _, err := io.ReadFull(reader, manifestBytes); err != nil {
		clear(manifestBytes)
		return Manifest{}, ErrInvalidArchive
	}

	manifest, err := decodeManifest(manifestBytes)
	clear(manifestBytes)
	if err != nil {
		return Manifest{}, err
	}

	expected := make(map[string]FileRecord, len(manifest.Files))
	for _, record := range manifest.Files {
		expected[record.Path] = record
	}

	seen := make(map[string]struct{}, len(expected))

	for {
		if err := ctx.Err(); err != nil {
			return Manifest{}, err
		}

		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, fmt.Errorf("read backup archive entry: %w", ErrInvalidArchive)
		}

		if header.Typeflag != tar.TypeReg || !safeArchivePath(header.Name) {
			return Manifest{}, ErrInvalidArchive
		}

		record, ok := expected[header.Name]
		if !ok || header.Size != record.Size {
			return Manifest{}, ErrManifestMismatch
		}

		if _, duplicate := seen[header.Name]; duplicate {
			return Manifest{}, ErrInvalidArchive
		}
		seen[header.Name] = struct{}{}

		destinationPath := filepath.Join(
			dataDir,
			filepath.FromSlash(record.Path),
		)

		if err := os.MkdirAll(filepath.Dir(destinationPath), 0700); err != nil {
			return Manifest{}, fmt.Errorf("create restored file directory: %w", err)
		}

		destination, err := os.OpenFile(
			destinationPath,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			0600,
		)
		if err != nil {
			return Manifest{}, fmt.Errorf("create restored file %s: %w", record.Path, err)
		}

		hash := sha256.New()

		written, copyErr := io.CopyN(
			io.MultiWriter(destination, hash),
			reader,
			record.Size,
		)

		syncErr := destination.Sync()
		closeErr := destination.Close()

		if copyErr != nil || syncErr != nil || closeErr != nil {
			return Manifest{}, errors.Join(copyErr, syncErr, closeErr)
		}

		if written != record.Size ||
			!strings.EqualFold(
				hex.EncodeToString(hash.Sum(nil)),
				record.SHA256,
			) {
			return Manifest{}, fmt.Errorf(
				"checksum or size mismatch for %s: %w",
				record.Path,
				ErrManifestMismatch,
			)
		}
	}

	if len(seen) != len(expected) {
		return Manifest{}, ErrManifestMismatch
	}

	return manifest, nil
}

func decodeManifest(contents []byte) (Manifest, error) {
	var manifest Manifest

	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode backup manifest: %w", ErrInvalidArchive)
	}

	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return Manifest{}, ErrInvalidArchive
	}

	if err := validateManifest(manifest); err != nil {
		return Manifest{}, err
	}

	return manifest, nil
}

func validateRestoredDatabase(
	ctx context.Context,
	databasePath string,
	databaseKey []byte,
	expectedSchemaVersion string,
) error {
	info, err := os.Lstat(databasePath)
	if err != nil {
		return fmt.Errorf(
			"restored database file is missing: %w",
			err,
		)
	}

	if !info.Mode().IsRegular() {
		return errors.New(
			"restored database is not a regular file",
		)
	}
	database, err := sqlite.Open(ctx, sqlite.Config{
		Path:           databasePath,
		Key:            databaseKey,
		ReaderPoolSize: 1,
	})
	if err != nil {
		return err
	}

	var validationErr error
	var integrity string

	if err := database.Reader().QueryRowContext(
		ctx,
		"PRAGMA integrity_check",
	).Scan(&integrity); err != nil {
		validationErr = fmt.Errorf("run SQLite integrity check: %w", err)
	} else if !strings.EqualFold(integrity, "ok") {
		validationErr = fmt.Errorf("SQLite integrity check returned %q", integrity)
	}

	if validationErr == nil {
		validationErr = verifyForeignKeys(ctx, database)
	}

	if validationErr == nil {
		actualSchemaVersion, err := readSchemaVersion(ctx, database)
		if err != nil {
			validationErr = err
		} else if actualSchemaVersion != expectedSchemaVersion {
			validationErr = fmt.Errorf(
				"restored schema version %q does not match manifest version %q",
				actualSchemaVersion,
				expectedSchemaVersion,
			)
		}
	}

	if validationErr == nil {
		var busy, logFrames, checkpointed int

		if err := database.Writer().QueryRowContext(
			ctx,
			"PRAGMA wal_checkpoint(TRUNCATE)",
		).Scan(&busy, &logFrames, &checkpointed); err != nil {
			validationErr = fmt.Errorf("checkpoint restored database: %w", err)
		} else if busy != 0 {
			validationErr = errors.New("restored database WAL checkpoint remained busy")
		}
	}

	closeErr := database.Close()
	if validationErr != nil || closeErr != nil {
		return errors.Join(validationErr, closeErr)
	}

	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.Remove(databasePath + suffix); err != nil &&
			!errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove restored database sidecar %s: %w", suffix, err)
		}
	}

	return nil
}

func archiveHeader(salt []byte) []byte {
	header := make([]byte, archiveHeaderSize)

	copy(header[:8], archiveMagic)
	binary.BigEndian.PutUint16(header[8:10], archiveVersion)
	binary.BigEndian.PutUint32(header[10:14], archiveChunkSize)
	copy(header[14:], salt)

	return header
}

func deriveArchiveAEAD(
	backupKey,
	salt []byte,
) (cipher.AEAD, error) {
	if len(backupKey) != security.PurposeKeySize || len(salt) != 32 {
		return nil, errors.New("invalid backup key or archive salt")
	}

	reader := hkdf.New(
		sha256.New,
		backupKey,
		salt,
		[]byte("com.finishline.backup.archive/v1"),
	)

	key := make([]byte, security.PurposeKeySize)

	if _, err := io.ReadFull(reader, key); err != nil {
		clear(key)
		return nil, fmt.Errorf("derive backup archive key: %w", err)
	}

	block, err := aes.NewCipher(key)
	clear(key)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}

type archiveEncryptWriter struct {
	writer io.Writer
	aead   cipher.AEAD
	header []byte
	buffer []byte
	used   int
	index  uint64
	closed bool
	err    error
}

func newArchiveEncryptWriter(
	writer io.Writer,
	backupKey []byte,
) (*archiveEncryptWriter, error) {
	var salt [32]byte

	if _, err := rand.Read(salt[:]); err != nil {
		return nil, fmt.Errorf("generate backup archive salt: %w", err)
	}

	header := archiveHeader(salt[:])

	aead, err := deriveArchiveAEAD(backupKey, salt[:])
	if err != nil {
		return nil, err
	}

	if err := writeAll(writer, header); err != nil {
		return nil, fmt.Errorf("write backup archive header: %w", err)
	}

	return &archiveEncryptWriter{
		writer: writer,
		aead:   aead,
		header: header,
		buffer: make([]byte, archiveChunkSize),
	}, nil
}

func (w *archiveEncryptWriter) Write(contents []byte) (int, error) {
	if w.closed {
		return 0, errors.New("backup archive writer is closed")
	}
	if w.err != nil {
		return 0, w.err
	}

	written := 0

	for len(contents) > 0 {
		count := copy(w.buffer[w.used:], contents)

		w.used += count
		written += count
		contents = contents[count:]

		if w.used == len(w.buffer) {
			if err := w.flushChunk(); err != nil {
				w.err = err
				return written, err
			}
		}
	}

	return written, nil
}

func (w *archiveEncryptWriter) flushChunk() error {
	if w.used == 0 {
		return nil
	}

	length := uint32(w.used)
	nonce := archiveNonce(w.index)
	aad := archiveAAD(w.header, 1, w.index, length)

	sealed := w.aead.Seal(nil, nonce[:], w.buffer[:w.used], aad)
	clear(aad)

	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], length)

	if err := writeAll(w.writer, prefix[:]); err != nil {
		clear(sealed)
		return err
	}
	if err := writeAll(w.writer, sealed); err != nil {
		clear(sealed)
		return err
	}

	clear(sealed)
	clear(w.buffer[:w.used])
	w.used = 0

	if w.index == math.MaxUint64 {
		return errors.New("backup archive contains too many chunks")
	}

	w.index++

	return nil
}

func (w *archiveEncryptWriter) Close() error {
	if w.closed {
		return w.err
	}

	w.closed = true

	if w.err != nil {
		return w.err
	}

	if err := w.flushChunk(); err != nil {
		w.err = err
		return err
	}

	var prefix [4]byte

	if err := writeAll(w.writer, prefix[:]); err != nil {
		w.err = err
		return err
	}

	nonce := archiveNonce(w.index)
	aad := archiveAAD(w.header, 2, w.index, 0)

	finalTag := w.aead.Seal(nil, nonce[:], nil, aad)
	clear(aad)
	defer clear(finalTag)

	if err := writeAll(w.writer, finalTag); err != nil {
		w.err = err
		return err
	}

	return nil
}

func decryptArchive(
	ctx context.Context,
	reader io.Reader,
	writer io.Writer,
	backupKey []byte,
) error {
	header := make([]byte, archiveHeaderSize)

	if _, err := io.ReadFull(reader, header); err != nil {
		return ErrInvalidArchive
	}

	if string(header[:8]) != archiveMagic ||
		binary.BigEndian.Uint16(header[8:10]) != archiveVersion {
		return ErrInvalidArchive
	}

	if binary.BigEndian.Uint32(header[10:14]) != archiveChunkSize {
		return ErrInvalidArchive
	}

	aead, err := deriveArchiveAEAD(backupKey, header[14:])
	if err != nil {
		return err
	}

	var index uint64
	var total uint64

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		var prefix [4]byte

		if _, err := io.ReadFull(reader, prefix[:]); err != nil {
			return ErrInvalidArchive
		}

		length := binary.BigEndian.Uint32(prefix[:])

		if length == 0 {
			finalTag := make([]byte, aead.Overhead())

			if _, err := io.ReadFull(reader, finalTag); err != nil {
				clear(finalTag)
				return ErrInvalidArchive
			}

			nonce := archiveNonce(index)
			aad := archiveAAD(header, 2, index, 0)

			plain, openErr := aead.Open(nil, nonce[:], finalTag, aad)

			clear(finalTag)
			clear(aad)
			clear(plain)

			if openErr != nil {
				return ErrArchiveAuthentication
			}

			var extra [1]byte
			n, readErr := io.ReadFull(reader, extra[:])

			if n != 0 || !errors.Is(readErr, io.EOF) {
				return ErrInvalidArchive
			}

			return nil
		}

		if length > archiveChunkSize ||
			total > maxArchivePlaintext-uint64(length) {
			return ErrInvalidArchive
		}

		sealed := make([]byte, int(length)+aead.Overhead())

		if _, err := io.ReadFull(reader, sealed); err != nil {
			clear(sealed)
			return ErrInvalidArchive
		}

		nonce := archiveNonce(index)
		aad := archiveAAD(header, 1, index, length)

		plain, openErr := aead.Open(nil, nonce[:], sealed, aad)

		clear(sealed)
		clear(aad)

		if openErr != nil {
			clear(plain)
			return ErrArchiveAuthentication
		}

		if err := writeAll(writer, plain); err != nil {
			clear(plain)
			return err
		}

		clear(plain)
		total += uint64(length)

		if index == math.MaxUint64 {
			return ErrInvalidArchive
		}

		index++
	}
}

func archiveNonce(index uint64) [12]byte {
	var nonce [12]byte

	copy(nonce[:4], "FLBK")
	binary.BigEndian.PutUint64(nonce[4:], index)

	return nonce
}

func archiveAAD(
	header []byte,
	kind byte,
	index uint64,
	length uint32,
) []byte {
	aad := make([]byte, len(header)+13)

	copy(aad, header)
	aad[len(header)] = kind

	binary.BigEndian.PutUint64(
		aad[len(header)+1:len(header)+9],
		index,
	)
	binary.BigEndian.PutUint32(
		aad[len(header)+9:],
		length,
	)

	return aad
}

func publishNoReplace(
	temporaryPath string,
	destination string,
) error {
	if _, err := os.Lstat(destination); err == nil {
		return ErrBackupDestinationExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if runtime.GOOS == "android" {
		placeholder, err := os.OpenFile(
			destination,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			0600,
		)
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				return ErrBackupDestinationExists
			}
			return err
		}

		if err := placeholder.Close(); err != nil {
			_ = os.Remove(destination)
			return err
		}

		if err := os.Rename(temporaryPath, destination); err != nil {
			_ = os.Remove(destination)
			return err
		}

		return nil
	}

	if err := os.Link(temporaryPath, destination); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrBackupDestinationExists
		}
		return err
	}

	if err := os.Remove(temporaryPath); err != nil {
		return fmt.Errorf("remove published backup temporary link: %w", err)
	}

	return nil
}

func writeAll(writer io.Writer, contents []byte) error {
	for len(contents) > 0 {
		written, err := writer.Write(contents)
		if err != nil {
			return err
		}
		if written <= 0 {
			return io.ErrShortWrite
		}
		contents = contents[written:]
	}

	return nil
}
