package backup

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestBackupRestoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	dataDir := filepath.Join(t.TempDir(), "source-profile")

	if err := os.MkdirAll(dataDir, 0700); err != nil {
		t.Fatal(err)
	}

	masterKey := bytes.Repeat([]byte{0x71}, security.VaultMasterKeySize)
	databaseKey := bytes.Repeat([]byte{0x42}, security.VaultMasterKeySize)

	metadata, err := security.NewVaultMetadata(masterKey, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	metadataBytes, err := security.MarshalVaultMetadata(metadata, masterKey)
	if err != nil {
		t.Fatal(err)
	}

	metadataStore, err := security.NewFileVaultMetadataStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}

	if err := metadataStore.CreateMetadata(ctx, metadataBytes); err != nil {
		t.Fatal(err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(metadata.Salt)
	if err != nil {
		t.Fatal(err)
	}

	backupKey, err := security.DerivePurposeKey(
		masterKey,
		salt,
		security.KeyPurposeBackup,
	)
	if err != nil {
		t.Fatal(err)
	}

	attachmentKey, err := security.DerivePurposeKey(
		masterKey,
		salt,
		security.KeyPurposeAttachment,
	)
	if err != nil {
		t.Fatal(err)
	}

	defer clear(backupKey)
	defer clear(attachmentKey)
	defer clear(salt)

	databasePath := filepath.Join(dataDir, "finishline.db")

	database, err := sqlite.Open(ctx, sqlite.Config{
		Path:           databasePath,
		Key:            databaseKey,
		ReaderPoolSize: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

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
		"20261129202020",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := database.Writer().ExecContext(ctx, `
		CREATE TABLE backup_probe (
			id INTEGER PRIMARY KEY,
			value TEXT NOT NULL
		)
	`); err != nil {
		t.Fatal(err)
	}

	if _, err := database.Writer().ExecContext(
		ctx,
		`INSERT INTO backup_probe(id, value) VALUES(1, 'FINISHLINE_BACKUP_RESTORE')`,
	); err != nil {
		t.Fatal(err)
	}

	attachmentStore, err := security.NewAttachmentStore(
		filepath.Join(dataDir, "attachments"),
		attachmentKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	attachmentID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	attachmentPayload := []byte("encrypted attachment backup payload")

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

	archivePath := filepath.Join(t.TempDir(), "finishline.flbackup")

	manifest, err := service.Create(ctx, archivePath, Keys{
		BackupKey:   backupKey,
		MasterKey:   masterKey,
		DatabaseKey: databaseKey,
	})
	if err != nil {
		t.Fatalf("create backup: %v", err)
	}

	if len(manifest.Files) != 5 {
		t.Fatalf("manifest contains %d files, want 5", len(manifest.Files))
	}

	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	restoredDir := filepath.Join(t.TempDir(), "restored-profile")

	restoreService := NewRestoreService()

	restored, err := restoreService.Restore(
		ctx,
		archivePath,
		restoredDir,
		backupKey,
	)
	if err != nil {
		t.Fatalf("restore backup: %v", err)
	}
	defer restored.Close()

	if !bytes.Equal(restored.MasterKey, masterKey) {
		t.Fatal("restored vault master key mismatch")
	}

	if restored.Manifest.SchemaVersion != "20261129202020" {
		t.Fatalf(
			"restored schema version = %q",
			restored.Manifest.SchemaVersion,
		)
	}

	restoredDatabase, err := sqlite.Open(ctx, sqlite.Config{
		Path:           filepath.Join(restoredDir, "finishline.db"),
		Key:            restored.DatabaseKey,
		ReaderPoolSize: 1,
	})
	if err != nil {
		t.Fatalf("open restored database: %v", err)
	}

	var value string

	if err := restoredDatabase.Reader().QueryRowContext(
		ctx,
		`SELECT value FROM backup_probe WHERE id = 1`,
	).Scan(&value); err != nil {
		t.Fatal(err)
	}

	if value != "FINISHLINE_BACKUP_RESTORE" {
		t.Fatalf("restored database value = %q", value)
	}

	if err := restoredDatabase.Close(); err != nil {
		t.Fatal(err)
	}

	restoredAttachments, err := security.NewAttachmentStore(
		filepath.Join(restoredDir, "attachments"),
		attachmentKey,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer restoredAttachments.Close()

	var attachmentOutput bytes.Buffer

	if _, err := restoredAttachments.ReadTo(
		ctx,
		attachmentID,
		&attachmentOutput,
	); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(attachmentOutput.Bytes(), attachmentPayload) {
		t.Fatal("restored attachment payload mismatch")
	}
}

func TestRestoreRejectsWrongBackupKey(t *testing.T) {
	ctx := context.Background()
	dataDir := filepath.Join(t.TempDir(), "source-profile")

	if err := os.MkdirAll(
		filepath.Join(dataDir, "vault"),
		0700,
	); err != nil {
		t.Fatal(err)
	}

	masterKey := bytes.Repeat([]byte{0x51}, security.VaultMasterKeySize)
	databaseKey := bytes.Repeat([]byte{0x52}, security.VaultMasterKeySize)
	wrongBackupKey := bytes.Repeat([]byte{0x54}, security.PurposeKeySize)

	metadata, err := security.NewVaultMetadata(masterKey, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	metadataBytes, err := security.MarshalVaultMetadata(metadata, masterKey)
	if err != nil {
		t.Fatal(err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(metadata.Salt)
	if err != nil {
		t.Fatal(err)
	}

	backupKey, err := security.DerivePurposeKey(
		masterKey,
		salt,
		security.KeyPurposeBackup,
	)
	if err != nil {
		t.Fatal(err)
	}

	defer clear(backupKey)
	defer clear(salt)

	if err := os.WriteFile(
		filepath.Join(dataDir, "vault", "vault.metadata.json"),
		metadataBytes,
		0600,
	); err != nil {
		t.Fatal(err)
	}

	database, err := sqlite.Open(ctx, sqlite.Config{
		Path:           filepath.Join(dataDir, "finishline.db"),
		Key:            databaseKey,
		ReaderPoolSize: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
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
		`INSERT INTO atlas_schema_revisions(version) VALUES('20261129202020')`,
	); err != nil {
		t.Fatal(err)
	}

	service, err := NewService(database, dataDir)
	if err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(t.TempDir(), "wrong-key.flbackup")

	if _, err := service.Create(ctx, archivePath, Keys{
		BackupKey:   backupKey,
		MasterKey:   masterKey,
		DatabaseKey: databaseKey,
	}); err != nil {
		t.Fatal(err)
	}

	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "must-not-exist")

	_, err = NewRestoreService().Restore(
		ctx,
		archivePath,
		target,
		wrongBackupKey,
	)

	if !errors.Is(err, ErrArchiveAuthentication) {
		t.Fatalf(
			"restore error = %v, want ErrArchiveAuthentication",
			err,
		)
	}

	if _, statErr := os.Lstat(target); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf(
			"restore target exists after failed authentication: %v",
			statErr,
		)
	}
}
