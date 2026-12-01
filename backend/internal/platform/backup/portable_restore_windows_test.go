//go:build windows

package backup

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

func TestPortableRestoreAndInstallDPAPI(t *testing.T) {
	ctx := context.Background()

	password := []byte(
		"FINISHLINE-Windows-Portable-Recovery-2026",
	)
	defer clear(password)

	credential, err := NewPasswordCredential(password)
	if err != nil {
		t.Fatal(err)
	}
	defer credential.Close()

	service, database, keys, _, _, _ :=
		newPortableServiceFixture(t)

	archivePath := filepath.Join(
		t.TempDir(),
		"windows-portable-restore.flbackup",
	)

	if _, err := service.CreatePortable(
		ctx,
		archivePath,
		keys,
		credential,
	); err != nil {
		t.Fatalf("create portable archive: %v", err)
	}

	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	targetDir := filepath.Join(
		t.TempDir(),
		"restored-windows-profile",
	)

	manifest, restoredDir, err :=
		NewRestoreService().RestorePortableAndInstallDPAPI(
			ctx,
			archivePath,
			targetDir,
			credential,
		)
	if err != nil {
		t.Fatalf("portable Windows restoration: %v", err)
	}

	if restoredDir != targetDir {
		t.Fatalf(
			"restored directory = %q, want %q",
			restoredDir,
			targetDir,
		)
	}

	if manifest.SchemaVersion != "20261201000100" {
		t.Fatalf(
			"schema version = %q",
			manifest.SchemaVersion,
		)
	}

	// Reopen the master key from Windows DPAPI.
	masterStore, err := security.NewDPAPIVaultMasterKeyStore(
		restoredDir,
	)
	if err != nil {
		t.Fatal(err)
	}

	loadedMaster, err := masterStore.LoadMasterKey(ctx)
	if err != nil {
		t.Fatalf("reopen DPAPI master key: %v", err)
	}
	defer clear(loadedMaster)

	if !bytes.Equal(loadedMaster, keys.MasterKey) {
		t.Fatal("restored DPAPI master key mismatch")
	}

	// Reopen the SQLCipher key from Windows DPAPI.
	databaseProvider, err := security.NewKeyProvider(
		restoredDir,
	)
	if err != nil {
		t.Fatal(err)
	}

	loadedDatabase, err := databaseProvider.LoadOrCreate(
		ctx,
		filepath.Join(restoredDir, "finishline.db"),
	)
	if err != nil {
		t.Fatalf("reopen DPAPI database key: %v", err)
	}
	defer clear(loadedDatabase)

	if !bytes.Equal(loadedDatabase, keys.DatabaseKey) {
		t.Fatal("restored DPAPI database key mismatch")
	}

	t.Log("WINDOWS_PORTABLE_ARCHIVE_RESTORATION=PASS")
	t.Log("WINDOWS_PORTABLE_MASTER_KEY_IMPORT=PASS")
	t.Log("WINDOWS_PORTABLE_DATABASE_KEY_IMPORT=PASS")
	t.Log("WINDOWS_DPAPI_PERSISTENT_REOPEN=PASS")
}
