//go:build windows

package security

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func createDPAPIRestoreFixture(
	t *testing.T,
) (string, string, []byte, []byte) {
	t.Helper()

	dataDir := t.TempDir()

	databasePath := filepath.Join(dataDir, "finishline.db")

	if err := os.WriteFile(
		databasePath,
		[]byte("restored encrypted database fixture"),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	masterKey := bytes.Repeat([]byte{0x41}, VaultMasterKeySize)
	databaseKey := bytes.Repeat([]byte{0x52}, databaseKeySize)

	t.Cleanup(func() {
		clear(masterKey)
		clear(databaseKey)
	})

	metadata, err := NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatal(err)
	}

	metadataBytes, err := MarshalVaultMetadata(
		metadata,
		masterKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		clear(metadataBytes)
	})

	metadataStore, err := NewFileVaultMetadataStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}

	if err := metadataStore.CreateMetadata(
		context.Background(),
		metadataBytes,
	); err != nil {
		t.Fatal(err)
	}

	return dataDir, databasePath, masterKey, databaseKey
}

func TestInstallRestoredKeysDPAPIRoundTrip(t *testing.T) {
	ctx := context.Background()

	dataDir, databasePath, masterKey, databaseKey :=
		createDPAPIRestoreFixture(t)

	if err := InstallRestoredKeysDPAPI(
		ctx,
		dataDir,
		masterKey,
		databaseKey,
	); err != nil {
		t.Fatalf("install restored DPAPI keys: %v", err)
	}

	masterStore, err := NewDPAPIVaultMasterKeyStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}

	loadedMaster, err := masterStore.LoadMasterKey(ctx)
	if err != nil {
		t.Fatalf("load restored master key: %v", err)
	}
	defer clear(loadedMaster)

	if !bytes.Equal(loadedMaster, masterKey) {
		t.Fatal("restored master key mismatch")
	}

	provider, err := NewKeyProvider(dataDir)
	if err != nil {
		t.Fatal(err)
	}

	loadedDatabase, err := provider.LoadOrCreate(
		ctx,
		databasePath,
	)
	if err != nil {
		t.Fatalf("load restored database key: %v", err)
	}
	defer clear(loadedDatabase)

	if !bytes.Equal(loadedDatabase, databaseKey) {
		t.Fatal("restored database key mismatch")
	}

	for _, name := range []string{
		"vault.master.dpapi",
		"database.key.dpapi",
	} {
		path := filepath.Join(dataDir, "keys", name)

		if _, err := os.Stat(path); err != nil {
			t.Fatalf("protected key file %s missing: %v", name, err)
		}

		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		if bytes.Contains(contents, masterKey) ||
			bytes.Contains(contents, databaseKey) {
			t.Fatalf("plaintext key found in %s", name)
		}
	}

	t.Log("WINDOWS_DPAPI_RESTORED_MASTER_KEY=PASS")
	t.Log("WINDOWS_DPAPI_RESTORED_DATABASE_KEY=PASS")
	t.Log("WINDOWS_DPAPI_NO_PLAINTEXT_RESTORED_KEYS=PASS")
}

func TestInstallRestoredKeysDPAPIDoesNotOverwrite(t *testing.T) {
	ctx := context.Background()

	dataDir, databasePath, masterKey, databaseKey :=
		createDPAPIRestoreFixture(t)

	if err := InstallRestoredKeysDPAPI(
		ctx,
		dataDir,
		masterKey,
		databaseKey,
	); err != nil {
		t.Fatal(err)
	}

	err := InstallRestoredKeysDPAPI(
		ctx,
		dataDir,
		masterKey,
		databaseKey,
	)

	if err != ErrVaultStoreAlreadyExists {
		t.Fatalf(
			"second installation error = %v, want ErrVaultStoreAlreadyExists",
			err,
		)
	}

	masterStore, _ := NewDPAPIVaultMasterKeyStore(dataDir)

	loadedMaster, err := masterStore.LoadMasterKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(loadedMaster)

	provider, _ := NewKeyProvider(dataDir)

	loadedDatabase, err := provider.LoadOrCreate(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(loadedDatabase)

	if !bytes.Equal(loadedMaster, masterKey) {
		t.Fatal("existing master key changed")
	}

	if !bytes.Equal(loadedDatabase, databaseKey) {
		t.Fatal("existing database key changed")
	}

	t.Log("WINDOWS_DPAPI_RESTORE_NO_OVERWRITE=PASS")
}
