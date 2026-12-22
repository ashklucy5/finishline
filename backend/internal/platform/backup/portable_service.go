package backup

import (
	"archive/tar"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/buildinfo"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// CreatePortable creates an FLBKUP02 archive.
//
// Unlike FLBKUP01, its encryption and key-wrapping keys are derived
// exclusively from the portable recovery credential. The original
// vault master key is not required to decrypt the archive.
func (s *Service) CreatePortable(
	ctx context.Context,
	destinationPath string,
	keys Keys,
	credential RecoveryCredential,
) (Manifest, error) {
	if s == nil || s.database == nil {
		return Manifest{}, errors.New("backup service is not initialized")
	}
	if ctx == nil {
		return Manifest{}, errors.New("backup context cannot be nil")
	}
	if len(keys.MasterKey) != security.VaultMasterKeySize {
		return Manifest{}, errors.New("vault master key must be exactly 32 bytes")
	}
	if len(keys.DatabaseKey) != security.PurposeKeySize {
		return Manifest{}, errors.New("database key must be exactly 32 bytes")
	}
	if err := validatePortableCredential(credential); err != nil {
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
		return Manifest{}, fmt.Errorf("resolve portable backup destination: %w", err)
	}

	if _, err := os.Lstat(destination); err == nil {
		return Manifest{}, ErrBackupDestinationExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return Manifest{}, fmt.Errorf("inspect portable backup destination: %w", err)
	}

	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return Manifest{}, fmt.Errorf("create portable backup directory: %w", err)
	}

	// Generate one credential-derived context for both archive
	// encryption and wrapping the vault/database keys.
	archiveContext, err := newPortableArchiveContext(credential)
	if err != nil {
		return Manifest{}, err
	}
	defer archiveContext.Close()

	workDir, err := os.MkdirTemp(parent, ".finishline-portable-work-*")
	if err != nil {
		return Manifest{}, fmt.Errorf("create portable backup workspace: %w", err)
	}
	defer os.RemoveAll(workDir)

	databaseDir := filepath.Join(workDir, "database")
	vaultDir := filepath.Join(workDir, "vault")
	keysDir := filepath.Join(workDir, "keys")
	attachmentsDir := filepath.Join(workDir, "attachments")

	for _, directory := range []string{
		databaseDir,
		vaultDir,
		keysDir,
		attachmentsDir,
	} {
		if err := os.MkdirAll(directory, 0700); err != nil {
			return Manifest{}, fmt.Errorf("create portable backup staging directory: %w", err)
		}
	}

	// 1. Create and verify the SQLCipher snapshot.
	databaseSnapshot := filepath.Join(databaseDir, "finishline.db")

	if err := s.database.BackupTo(ctx, databaseSnapshot); err != nil {
		return Manifest{}, fmt.Errorf("create SQLCipher snapshot: %w", err)
	}

	schemaVersion, err := inspectDatabaseSnapshot(
		ctx,
		databaseSnapshot,
		keys.DatabaseKey,
	)
	if err != nil {
		return Manifest{}, fmt.Errorf("verify SQLCipher snapshot: %w", err)
	}

	// 2. Copy and authenticate vault metadata.
	metadataSource := filepath.Join(
		s.dataDir,
		"vault",
		"vault.metadata.json",
	)

	metadataDestination := filepath.Join(
		vaultDir,
		"vault.metadata.json",
	)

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

	metadata, err := security.ParseVaultMetadata(
		metadataBytes,
		keys.MasterKey,
	)
	clear(metadataBytes)

	if err != nil {
		return Manifest{}, fmt.Errorf("authenticate source vault metadata: %w", err)
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(metadata.Salt)
	if err != nil {
		return Manifest{}, fmt.Errorf("decode vault KDF salt: %w", err)
	}

	// The attachment encryption key remains tied to the original vault.
	// This preserves existing attachment encryption across devices.
	attachmentKey, err := security.DerivePurposeKey(
		keys.MasterKey,
		salt,
		security.KeyPurposeAttachment,
	)
	clear(salt)

	if err != nil {
		return Manifest{}, fmt.Errorf("derive attachment key: %w", err)
	}
	defer clear(attachmentKey)

	// 3. Wrap the original vault keys using independent
	// portable credential-derived encryption keys.
	wrappedDatabaseKey, err := archiveContext.wrapKey(
		keys.DatabaseKey,
		databaseKeyWrapTag,
	)
	if err != nil {
		return Manifest{}, fmt.Errorf("wrap database key: %w", err)
	}

	wrappedKeyPath := filepath.Join(keysDir, "database.key.wrap")

	if err := writePrivateFile(wrappedKeyPath, wrappedDatabaseKey); err != nil {
		clear(wrappedDatabaseKey)
		return Manifest{}, fmt.Errorf("stage wrapped database key: %w", err)
	}
	clear(wrappedDatabaseKey)

	wrappedMasterKey, err := archiveContext.wrapKey(
		keys.MasterKey,
		vaultMasterKeyWrapTag,
	)
	if err != nil {
		return Manifest{}, fmt.Errorf("wrap vault master key: %w", err)
	}

	wrappedMasterKeyPath := filepath.Join(
		keysDir,
		"vault.master.key.wrap",
	)

	if err := writePrivateFile(
		wrappedMasterKeyPath,
		wrappedMasterKey,
	); err != nil {
		clear(wrappedMasterKey)
		return Manifest{}, fmt.Errorf("stage wrapped master key: %w", err)
	}
	clear(wrappedMasterKey)

	// 4. Snapshot all encrypted attachments.
	// Snapshot the encrypted attachments referenced by
	// the captured database state.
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

	if err := ctx.Err(); err != nil {
		return Manifest{}, err
	}

	// 5. Build the manifest.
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

	wrappedMasterSize, wrappedMasterHash, err := hashRegularFile(wrappedMasterKeyPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("hash wrapped master key: %w", err)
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
			Size:   wrappedMasterSize,
			SHA256: wrappedMasterHash,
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
		return Manifest{}, fmt.Errorf("validate portable backup manifest: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return Manifest{}, err
	}

	// 6. Create the portable encrypted archive.
	temporary, err := os.CreateTemp(
		parent,
		".finishline-portable-*.tmp",
	)
	if err != nil {
		return Manifest{}, fmt.Errorf("create portable archive temporary file: %w", err)
	}

	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if err := temporary.Chmod(0600); err != nil {
		_ = temporary.Close()
		return Manifest{}, fmt.Errorf("secure portable archive: %w", err)
	}

	archiveWriter, err := newPortableArchiveEncryptWriterWithContext(
		temporary,
		archiveContext,
	)
	if err != nil {
		_ = temporary.Close()
		return Manifest{}, err
	}
	defer clear(archiveWriter.buffer)

	tarWriter := tar.NewWriter(archiveWriter)

	manifestBytes, err := json.Marshal(manifest)

	if err == nil {
		err = writeTarEntry(
			tarWriter,
			"manifest.json",
			manifestBytes,
			createdAt,
		)
	}

	if err == nil {
		for _, record := range manifest.Files {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
				break
			}
			stagedPath := filepath.Join(
				workDir,
				filepath.FromSlash(record.Path),
			)

			if addErr := addFileToTar(
				ctx,
				tarWriter,
				stagedPath,
				record,
				createdAt,
			); addErr != nil {
				err = addErr
				break
			}
		}
	}

	tarCloseErr := tarWriter.Close()
	encryptCloseErr := archiveWriter.Close()

	if err != nil {
		_ = temporary.Close()
		return Manifest{}, errors.Join(
			fmt.Errorf("write portable archive: %w", err),
			tarCloseErr,
			encryptCloseErr,
		)
	}

	if tarCloseErr != nil || encryptCloseErr != nil {
		_ = temporary.Close()
		return Manifest{}, errors.Join(
			tarCloseErr,
			encryptCloseErr,
		)
	}

	if err := ctx.Err(); err != nil {
		_ = temporary.Close()
		return Manifest{}, err
	}

	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return Manifest{}, fmt.Errorf("synchronize portable archive: %w", err)
	}

	if err := temporary.Close(); err != nil {
		return Manifest{}, fmt.Errorf("close portable archive: %w", err)
	}

	if err := publishNoReplace(temporaryPath, destination); err != nil {
		return Manifest{}, fmt.Errorf("publish portable backup: %w", err)
	}

	return manifest, nil
}

// RestorePortable restores an FLBKUP02 archive using a password or
// recovery key. It does not require the original device or its DPAPI/
// Android Keystore entries.
//
// The returned keys must be imported into the destination platform's
// protected key store before opening the restored application.
func (s *Service) RestorePortable(
	ctx context.Context,
	archivePath string,
	targetDataDir string,
	credential RecoveryCredential,
) (*RestoreResult, error) {
	if s == nil {
		return nil, errors.New("restore service is not initialized")
	}
	if ctx == nil {
		return nil, errors.New("restore context cannot be nil")
	}
	if err := validatePortableCredential(credential); err != nil {
		return nil, err
	}
	if strings.TrimSpace(archivePath) == "" ||
		strings.TrimSpace(targetDataDir) == "" {
		return nil, errors.New("archive and restore destination are required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	archiveAbsolute, err := filepath.Abs(archivePath)
	if err != nil {
		return nil, fmt.Errorf("resolve portable archive: %w", err)
	}

	archiveInfo, err := os.Lstat(archiveAbsolute)
	if err != nil {
		return nil, fmt.Errorf("inspect portable archive: %w", err)
	}
	if !archiveInfo.Mode().IsRegular() {
		return nil, ErrInvalidArchive
	}

	targetAbsolute, err := filepath.Abs(targetDataDir)
	if err != nil {
		return nil, fmt.Errorf("resolve restore destination: %w", err)
	}

	if _, err := os.Lstat(targetAbsolute); err == nil {
		return nil, ErrRestoreTargetExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect restore destination: %w", err)
	}

	parent := filepath.Dir(targetAbsolute)

	if err := os.MkdirAll(parent, 0700); err != nil {
		return nil, fmt.Errorf("create restore parent: %w", err)
	}

	stagingRoot, err := os.MkdirTemp(
		parent,
		".finishline-portable-restore-*",
	)
	if err != nil {
		return nil, fmt.Errorf("create portable restore workspace: %w", err)
	}
	defer os.RemoveAll(stagingRoot)

	// 1. Decrypt the archive into a private staging file.
	tarPath := filepath.Join(stagingRoot, "backup.payload.tar")

	tarFile, err := os.OpenFile(
		tarPath,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0600,
	)
	if err != nil {
		return nil, fmt.Errorf("create decrypted backup staging file: %w", err)
	}

	archiveFile, err := os.Open(archiveAbsolute)
	if err != nil {
		_ = tarFile.Close()
		return nil, fmt.Errorf("open portable archive: %w", err)
	}

	archiveContext, decryptErr := decryptPortableArchive(
		ctx,
		archiveFile,
		tarFile,
		credential,
	)

	archiveCloseErr := archiveFile.Close()
	tarSyncErr := tarFile.Sync()
	tarCloseErr := tarFile.Close()

	if decryptErr != nil {
		if archiveContext != nil {
			archiveContext.Close()
		}
		return nil, fmt.Errorf(
			"decrypt portable backup archive: %w",
			decryptErr,
		)
	}

	if archiveContext == nil {
		return nil, ErrInvalidArchive
	}
	defer archiveContext.Close()

	if archiveCloseErr != nil ||
		tarSyncErr != nil ||
		tarCloseErr != nil {
		return nil, errors.Join(
			archiveCloseErr,
			tarSyncErr,
			tarCloseErr,
		)
	}

	// 2. Extract and verify every manifest entry and checksum.
	dataDir := filepath.Join(stagingRoot, "data")

	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, fmt.Errorf("create restored profile staging directory: %w", err)
	}

	manifest, err := extractAndVerifyTar(ctx, tarPath, dataDir)
	if err != nil {
		return nil, fmt.Errorf("extract portable backup: %w", err)
	}

	// 3. Put the SQLCipher snapshot at the normal profile root.
	if err := moveRestoredDatabase(dataDir); err != nil {
		return nil, err
	}

	// 4. Unwrap the original database key.
	wrappedDatabasePath := filepath.Join(
		dataDir,
		"keys",
		"database.key.wrap",
	)

	wrappedDatabase, err := os.ReadFile(wrappedDatabasePath)
	if err != nil {
		return nil, fmt.Errorf("read wrapped database key: %w", err)
	}

	databaseKey, err := archiveContext.unwrapKey(
		wrappedDatabase,
		databaseKeyWrapTag,
	)
	clear(wrappedDatabase)

	if err != nil {
		return nil, fmt.Errorf("unwrap database key: %w", err)
	}

	// 5. Unwrap the original vault master key.
	wrappedMasterPath := filepath.Join(
		dataDir,
		"keys",
		"vault.master.key.wrap",
	)

	wrappedMaster, err := os.ReadFile(wrappedMasterPath)
	if err != nil {
		clear(databaseKey)
		return nil, fmt.Errorf("read wrapped vault master key: %w", err)
	}

	masterKey, err := archiveContext.unwrapKey(
		wrappedMaster,
		vaultMasterKeyWrapTag,
	)
	clear(wrappedMaster)

	if err != nil {
		clear(databaseKey)
		return nil, fmt.Errorf("unwrap vault master key: %w", err)
	}

	keyReturned := false

	defer func() {
		if !keyReturned {
			clear(masterKey)
			clear(databaseKey)
		}
	}()

	// The wrapped keys are no longer needed after successful unwrapping.
	if err := os.RemoveAll(filepath.Join(dataDir, "keys")); err != nil {
		return nil, fmt.Errorf("remove temporary wrapped-key material: %w", err)
	}

	// 6. Authenticate the original vault metadata.
	metadataPath := filepath.Join(
		dataDir,
		"vault",
		"vault.metadata.json",
	)

	metadataBytes, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, fmt.Errorf("read restored vault metadata: %w", err)
	}

	metadata, err := security.ParseVaultMetadata(
		metadataBytes,
		masterKey,
	)
	clear(metadataBytes)

	if err != nil {
		return nil, fmt.Errorf("authenticate restored vault metadata: %w", err)
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(metadata.Salt)
	if err != nil {
		return nil, fmt.Errorf("decode restored vault KDF salt: %w", err)
	}

	// 7. Reconstruct the attachment key from the original vault master key.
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

	// 8. Authenticate every restored encrypted attachment.
	if err := verifyPortableAttachments(
		ctx,
		dataDir,
		attachmentKey,
		manifest,
	); err != nil {
		return nil, err
	}

	// 9. Validate SQLCipher, foreign keys and Atlas schema version.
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

	// 10. Publish only after all archive, key, attachment and database
	// verification has completed successfully.
	if _, err := os.Lstat(targetAbsolute); err == nil {
		return nil, ErrRestoreTargetExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("recheck restore destination: %w", err)
	}

	if err := os.Rename(dataDir, targetAbsolute); err != nil {
		return nil, fmt.Errorf("publish restored portable profile: %w", err)
	}

	keyReturned = true

	return &RestoreResult{
		Manifest:    manifest,
		DataDir:     targetAbsolute,
		MasterKey:   masterKey,
		DatabaseKey: databaseKey,
	}, nil
}

func newPortableArchiveEncryptWriterWithContext(
	writer io.Writer,
	archiveContext *portableArchiveContext,
) (*archiveEncryptWriter, error) {
	if writer == nil ||
		archiveContext == nil ||
		archiveContext.aead == nil ||
		len(archiveContext.header) != portableHeaderSize {
		return nil, errors.New("invalid portable archive writer configuration")
	}

	if err := writeAll(writer, archiveContext.header); err != nil {
		return nil, fmt.Errorf("write portable archive header: %w", err)
	}

	return &archiveEncryptWriter{
		writer: writer,
		aead:   archiveContext.aead,
		header: archiveContext.header,
		buffer: make([]byte, archiveChunkSize),
	}, nil
}

func moveRestoredDatabase(dataDir string) error {
	snapshotPath := filepath.Join(
		dataDir,
		"database",
		"finishline.db",
	)

	destinationPath := filepath.Join(
		dataDir,
		"finishline.db",
	)

	if _, err := os.Lstat(destinationPath); err == nil {
		return ErrInvalidArchive
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect restored database destination: %w", err)
	}

	info, err := os.Lstat(snapshotPath)
	if err != nil {
		return fmt.Errorf("restored database snapshot is missing: %w", err)
	}
	if !info.Mode().IsRegular() {
		return ErrInvalidArchive
	}

	if err := os.Rename(snapshotPath, destinationPath); err != nil {
		return fmt.Errorf("install restored database snapshot: %w", err)
	}

	if err := os.Remove(filepath.Join(dataDir, "database")); err != nil {
		return fmt.Errorf("remove temporary database directory: %w", err)
	}

	return nil
}

func verifyPortableAttachments(
	ctx context.Context,
	dataDir string,
	attachmentKey []byte,
	manifest Manifest,
) error {
	store, err := security.NewAttachmentStore(
		filepath.Join(dataDir, "attachments"),
		attachmentKey,
	)
	if err != nil {
		return fmt.Errorf("open restored attachment store: %w", err)
	}

	var verifyErr error

	for _, record := range manifest.Files {
		if record.AttachmentID == "" {
			continue
		}

		if err := ctx.Err(); err != nil {
			verifyErr = err
			break
		}

		attachmentID, err := id.Parse(record.AttachmentID)
		if err != nil {
			verifyErr = fmt.Errorf("parse restored attachment ID: %w", err)
			break
		}

		plaintextSize, err := store.Verify(ctx, attachmentID)
		if err != nil {
			verifyErr = fmt.Errorf(
				"authenticate restored attachment %s: %w",
				attachmentID,
				err,
			)
			break
		}

		if plaintextSize != record.PlaintextSize {
			verifyErr = fmt.Errorf(
				"restored attachment %s plaintext size mismatch",
				attachmentID,
			)
			break
		}
	}

	closeErr := store.Close()

	if verifyErr != nil || closeErr != nil {
		return errors.Join(verifyErr, closeErr)
	}

	return nil
}
