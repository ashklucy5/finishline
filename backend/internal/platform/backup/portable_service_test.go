package backup

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newPortableServiceFixture(
	t *testing.T,
) (
	*Service,
	*sqlite.Database,
	Keys,
	id.UUID,
	[]byte,
	[]byte,
) {
	t.Helper()

	ctx := context.Background()
	dataDir := filepath.Join(t.TempDir(), "source-profile")

	if err := os.MkdirAll(dataDir, 0700); err != nil {
		t.Fatal(err)
	}

	masterKey := bytes.Repeat(
		[]byte{0x71},
		security.VaultMasterKeySize,
	)

	databaseKey := bytes.Repeat(
		[]byte{0x42},
		security.PurposeKeySize,
	)

	metadata, err := security.NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatal(err)
	}

	metadataBytes, err := security.MarshalVaultMetadata(
		metadata,
		masterKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	metadataStore, err := security.NewFileVaultMetadataStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}

	if err := metadataStore.CreateMetadata(
		ctx,
		metadataBytes,
	); err != nil {
		t.Fatal(err)
	}

	clear(metadataBytes)

	salt, err := base64.RawStdEncoding.DecodeString(metadata.Salt)
	if err != nil {
		t.Fatal(err)
	}

	attachmentKey, err := security.DerivePurposeKey(
		masterKey,
		salt,
		security.KeyPurposeAttachment,
	)
	clear(salt)

	if err != nil {
		t.Fatal(err)
	}

	database, err := sqlite.Open(ctx, sqlite.Config{
		Path:           filepath.Join(dataDir, "finishline.db"),
		Key:            databaseKey,
		ReaderPoolSize: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = database.Close()
		clear(masterKey)
		clear(databaseKey)
		clear(attachmentKey)
	})

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE atlas_schema_revisions (
			version TEXT NOT NULL PRIMARY KEY
		)
	`); err != nil {
		t.Fatal(err)
	}

	if _, err := database.Writer().ExecContext(
		ctx,
		`INSERT INTO atlas_schema_revisions(version) VALUES(?)`,
		"20261201000100",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE portable_backup_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`); err != nil {
		t.Fatal(err)
	}

	const databaseValue = "FINISHLINE_PORTABLE_RESTORATION"

	if _, err := database.Writer().ExecContext(
		ctx,
		`INSERT INTO portable_backup_probe(id, value) VALUES(1, ?)`,
		databaseValue,
	); err != nil {
		t.Fatal(err)
	}

	attachmentPayload := []byte(
		"FINISHLINE PORTABLE ENCRYPTED ATTACHMENT",
	)

	attachmentID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	attachmentStore, err := security.NewAttachmentStore(
		filepath.Join(dataDir, "attachments"),
		attachmentKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := attachmentStore.Put(
		ctx,
		attachmentID,
		bytes.NewReader(attachmentPayload),
		int64(len(attachmentPayload)),
	); err != nil {
		t.Fatal(err)
	}

	if err := attachmentStore.Close(); err != nil {
		t.Fatal(err)
	}

	service, err := NewService(database, dataDir)
	if err != nil {
		t.Fatal(err)
	}

	return service,
		database,
		Keys{
			MasterKey:   masterKey,
			DatabaseKey: databaseKey,
		},
		attachmentID,
		attachmentPayload,
		attachmentKey
}

func runPortableServiceRoundTrip(
	t *testing.T,
	credential RecoveryCredential,
) {
	t.Helper()

	ctx := context.Background()

	service,
		database,
		keys,
		attachmentID,
		attachmentPayload,
		attachmentKey := newPortableServiceFixture(t)

	archivePath := filepath.Join(
		t.TempDir(),
		"finishline-portable.flbackup",
	)

	manifest, err := service.CreatePortable(
		ctx,
		archivePath,
		keys,
		credential,
	)
	if err != nil {
		t.Fatalf("create portable backup: %v", err)
	}

	if len(manifest.Files) != 5 {
		t.Fatalf(
			"manifest contains %d files, want 5",
			len(manifest.Files),
		)
	}

	// Verify that the archive uses the portable FLBKUP02 format.
	archive, err := os.Open(archivePath)
	if err != nil {
		t.Fatal(err)
	}

	var header [8]byte

	_, readErr := io.ReadFull(archive, header[:])
	closeErr := archive.Close()

	if readErr != nil {
		t.Fatal(readErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}

	if string(header[:]) != portableArchiveMagic {
		t.Fatalf(
			"archive magic = %q, want %q",
			string(header[:]),
			portableArchiveMagic,
		)
	}

	// The original database can now be closed.
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	// Restore with only the portable recovery credential.
	restoredDir := filepath.Join(
		t.TempDir(),
		"restored-profile",
	)

	restored, err := NewRestoreService().RestorePortable(
		ctx,
		archivePath,
		restoredDir,
		credential,
	)
	if err != nil {
		t.Fatalf("restore portable backup: %v", err)
	}
	defer restored.Close()

	if !bytes.Equal(restored.MasterKey, keys.MasterKey) {
		t.Fatal("restored vault master key mismatch")
	}

	if !bytes.Equal(restored.DatabaseKey, keys.DatabaseKey) {
		t.Fatal("restored database key mismatch")
	}

	if restored.Manifest.SchemaVersion != "20261201000100" {
		t.Fatalf(
			"restored schema version = %q",
			restored.Manifest.SchemaVersion,
		)
	}

	// Verify the restored SQLCipher database.
	restoredDatabase, err := sqlite.Open(ctx, sqlite.Config{
		Path: filepath.Join(
			restoredDir,
			"finishline.db",
		),
		Key:            restored.DatabaseKey,
		ReaderPoolSize: 1,
	})
	if err != nil {
		t.Fatalf("open restored SQLCipher database: %v", err)
	}

	var databaseValue string

	if err := restoredDatabase.Reader().QueryRowContext(
		ctx,
		`SELECT value FROM portable_backup_probe WHERE id = 1`,
	).Scan(&databaseValue); err != nil {
		_ = restoredDatabase.Close()
		t.Fatal(err)
	}

	if databaseValue != "FINISHLINE_PORTABLE_RESTORATION" {
		_ = restoredDatabase.Close()
		t.Fatalf("restored database value = %q", databaseValue)
	}

	if err := restoredDatabase.Close(); err != nil {
		t.Fatal(err)
	}

	// Verify that the original encrypted attachment can be decrypted.
	restoredAttachments, err := security.NewAttachmentStore(
		filepath.Join(restoredDir, "attachments"),
		attachmentKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer

	if _, err := restoredAttachments.ReadTo(
		ctx,
		attachmentID,
		&output,
	); err != nil {
		_ = restoredAttachments.Close()
		t.Fatalf("read restored attachment: %v", err)
	}

	if err := restoredAttachments.Close(); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(output.Bytes(), attachmentPayload) {
		t.Fatal("restored attachment content mismatch")
	}

	t.Log("PORTABLE_ARCHIVE_FORMAT_FLBKUP02=PASS")
	t.Log("PORTABLE_DATABASE_RESTORATION=PASS")
	t.Log("PORTABLE_MASTER_KEY_RECOVERY=PASS")
	t.Log("PORTABLE_DATABASE_KEY_RECOVERY=PASS")
	t.Log("PORTABLE_ATTACHMENT_RESTORATION=PASS")
}

func TestPortableBackupRestoreRoundTripPassword(t *testing.T) {
	password := []byte(
		"FINISHLINE-Portable-Recovery-Password-2026",
	)
	defer clear(password)

	credential, err := NewPasswordCredential(password)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	runPortableServiceRoundTrip(t, credential)
}

func TestPortableBackupRestoreRoundTripRecoveryKey(t *testing.T) {
	recoveryKey, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}

	credential, err := NewRecoveryKeyCredential(recoveryKey)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	runPortableServiceRoundTrip(t, credential)
}

func TestPortableServiceRejectsWrongPassword(t *testing.T) {
	ctx := context.Background()

	password := []byte(
		"FINISHLINE-Correct-Recovery-Password",
	)

	correct, err := NewPasswordCredential(password)
	if err != nil {
		t.Fatal(err)
	}
	defer correct.Close()
	defer clear(password)

	service,
		database,
		keys,
		_,
		_,
		_ := newPortableServiceFixture(t)

	archivePath := filepath.Join(
		t.TempDir(),
		"wrong-password-test.flbackup",
	)

	if _, err := service.CreatePortable(
		ctx,
		archivePath,
		keys,
		correct,
	); err != nil {
		t.Fatalf("create portable archive: %v", err)
	}

	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	wrongPassword := []byte(
		"FINISHLINE-Wrong-Recovery-Password",
	)
	defer clear(wrongPassword)

	wrong, err := NewPasswordCredential(wrongPassword)
	if err != nil {
		t.Fatal(err)
	}
	defer wrong.Close()

	target := filepath.Join(
		t.TempDir(),
		"must-not-be-created",
	)

	_, err = NewRestoreService().RestorePortable(
		ctx,
		archivePath,
		target,
		wrong,
	)

	if !errors.Is(err, ErrArchiveAuthentication) {
		t.Fatalf(
			"restore error = %v, want ErrArchiveAuthentication",
			err,
		)
	}

	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf(
			"restore target exists after wrong-password rejection: %v",
			err,
		)
	}

	t.Log("PORTABLE_WRONG_PASSWORD_REJECTION=PASS")
	t.Log("PORTABLE_FAILED_RESTORE_NOT_PUBLISHED=PASS")
}
