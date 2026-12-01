//go:build windows

package security

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func newDPAPITestMasterKey(t *testing.T) []byte {
	t.Helper()

	key := make([]byte, VaultMasterKeySize)

	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test master key: %v", err)
	}

	t.Cleanup(func() {
		clear(key)
	})

	return key
}

func newDPAPITestStore(
	t *testing.T,
	dataDir string,
) VaultMasterKeyStore {
	t.Helper()

	store, err := NewDPAPIVaultMasterKeyStore(dataDir)
	if err != nil {
		t.Fatalf("create DPAPI vault store: %v", err)
	}

	return store
}

func TestDPAPIVaultMasterKeyStoreCreateAndLoad(t *testing.T) {
	dataDir := t.TempDir()
	store := newDPAPITestStore(t, dataDir)
	masterKey := newDPAPITestMasterKey(t)

	ctx := context.Background()

	if err := store.CreateMasterKey(ctx, masterKey); err != nil {
		t.Fatalf("create master key: %v", err)
	}

	loaded, err := store.LoadMasterKey(ctx)
	if err != nil {
		t.Fatalf("load master key: %v", err)
	}
	defer clear(loaded)

	if !bytes.Equal(loaded, masterKey) {
		t.Fatal("loaded master key differs from original")
	}

	keyPath := filepath.Join(
		dataDir,
		"keys",
		"vault.master.dpapi",
	)

	if _, err := os.Stat(keyPath); err != nil {
		t.Fatalf("protected master key file missing: %v", err)
	}

	t.Log("WINDOWS_DPAPI_MASTER_KEY_CREATE=PASS")
	t.Log("WINDOWS_DPAPI_MASTER_KEY_LOAD=PASS")
	t.Log("WINDOWS_DPAPI_MASTER_KEY_ROUND_TRIP=PASS")
}

func TestDPAPIVaultMasterKeyStoreDoesNotOverwrite(t *testing.T) {
	dataDir := t.TempDir()
	store := newDPAPITestStore(t, dataDir)

	firstKey := newDPAPITestMasterKey(t)
	secondKey := newDPAPITestMasterKey(t)

	ctx := context.Background()

	if err := store.CreateMasterKey(ctx, firstKey); err != nil {
		t.Fatalf("create original master key: %v", err)
	}

	err := store.CreateMasterKey(ctx, secondKey)

	if !errors.Is(err, ErrVaultStoreAlreadyExists) {
		t.Fatalf(
			"error = %v, want ErrVaultStoreAlreadyExists",
			err,
		)
	}

	loaded, err := store.LoadMasterKey(ctx)
	if err != nil {
		t.Fatalf("load original master key: %v", err)
	}
	defer clear(loaded)

	if !bytes.Equal(loaded, firstKey) {
		t.Fatal("existing master key was overwritten")
	}

	t.Log("WINDOWS_DPAPI_NO_OVERWRITE=PASS")
}

func TestDPAPIVaultMasterKeyStoreMissing(t *testing.T) {
	store := newDPAPITestStore(t, t.TempDir())

	_, err := store.LoadMasterKey(context.Background())

	if !errors.Is(err, ErrVaultStoreNotFound) {
		t.Fatalf(
			"error = %v, want ErrVaultStoreNotFound",
			err,
		)
	}
}

func TestDPAPIVaultMasterKeyStoreRejectsInvalidKeyLength(t *testing.T) {
	store := newDPAPITestStore(t, t.TempDir())

	err := store.CreateMasterKey(
		context.Background(),
		make([]byte, 16),
	)

	if !errors.Is(err, ErrInvalidVaultMasterKeyLength) {
		t.Fatalf(
			"error = %v, want ErrInvalidVaultMasterKeyLength",
			err,
		)
	}
}

func TestDPAPIVaultMasterKeyStoreRejectsCorruptedHeader(t *testing.T) {
	dataDir := t.TempDir()
	store := newDPAPITestStore(t, dataDir)
	masterKey := newDPAPITestMasterKey(t)

	if err := store.CreateMasterKey(
		context.Background(),
		masterKey,
	); err != nil {
		t.Fatalf("create master key: %v", err)
	}

	keyPath := filepath.Join(
		dataDir,
		"keys",
		"vault.master.dpapi",
	)

	contents, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read protected key file: %v", err)
	}

	contents[0] ^= 0xff

	if err := os.WriteFile(keyPath, contents, 0600); err != nil {
		t.Fatalf("corrupt protected key header: %v", err)
	}

	_, err = store.LoadMasterKey(context.Background())

	if err == nil {
		t.Fatal("corrupted protected key header was accepted")
	}

	t.Log("WINDOWS_DPAPI_CORRUPTED_HEADER_REJECTED=PASS")
}

func TestDPAPIVaultMasterKeyStoreRejectsTamperedCiphertext(t *testing.T) {
	dataDir := t.TempDir()
	store := newDPAPITestStore(t, dataDir)
	masterKey := newDPAPITestMasterKey(t)

	if err := store.CreateMasterKey(
		context.Background(),
		masterKey,
	); err != nil {
		t.Fatalf("create master key: %v", err)
	}

	keyPath := filepath.Join(
		dataDir,
		"keys",
		"vault.master.dpapi",
	)

	contents, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read protected key file: %v", err)
	}

	contents[len(contents)-1] ^= 0xff

	if err := os.WriteFile(keyPath, contents, 0600); err != nil {
		t.Fatalf("tamper protected key ciphertext: %v", err)
	}

	_, err = store.LoadMasterKey(context.Background())

	if err == nil {
		t.Fatal("tampered DPAPI ciphertext was accepted")
	}

	t.Log("WINDOWS_DPAPI_CIPHERTEXT_TAMPERING_REJECTED=PASS")
}

func TestDPAPIVaultMasterKeyStoreDoesNotStorePlaintext(t *testing.T) {
	dataDir := t.TempDir()
	store := newDPAPITestStore(t, dataDir)
	masterKey := newDPAPITestMasterKey(t)

	if err := store.CreateMasterKey(
		context.Background(),
		masterKey,
	); err != nil {
		t.Fatalf("create master key: %v", err)
	}

	keyPath := filepath.Join(
		dataDir,
		"keys",
		"vault.master.dpapi",
	)

	contents, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read protected master key: %v", err)
	}

	if bytes.Contains(contents, masterKey) {
		t.Fatal("plaintext master key found in protected file")
	}

	if string(contents[:len(vaultProtectedMasterKeyHeader)]) !=
		vaultProtectedMasterKeyHeader {
		t.Fatal("protected file header is invalid")
	}

	t.Log("WINDOWS_DPAPI_NO_PLAINTEXT_KEY=PASS")
}

func TestDPAPIVaultMasterKeyStoreCanceledContext(t *testing.T) {
	store := newDPAPITestStore(t, t.TempDir())
	masterKey := newDPAPITestMasterKey(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := store.CreateMasterKey(ctx, masterKey)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("create error = %v, want context.Canceled", err)
	}

	_, err = store.LoadMasterKey(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("load error = %v, want context.Canceled", err)
	}
}

func TestDPAPIVaultMasterKeyStoreConcurrentCreate(t *testing.T) {
	dataDir := t.TempDir()

	const callers = 8

	stores := make([]VaultMasterKeyStore, callers)
	keys := make([][]byte, callers)

	for i := 0; i < callers; i++ {
		stores[i] = newDPAPITestStore(t, dataDir)
		keys[i] = newDPAPITestMasterKey(t)
	}

	start := make(chan struct{})
	results := make(chan error, callers)

	var wg sync.WaitGroup

	for i := 0; i < callers; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()
			<-start

			results <- stores[index].CreateMasterKey(
				context.Background(),
				keys[index],
			)
		}(i)
	}

	close(start)
	wg.Wait()
	close(results)

	successCount := 0
	alreadyExistsCount := 0

	for err := range results {
		switch {
		case err == nil:
			successCount++

		case errors.Is(err, ErrVaultStoreAlreadyExists):
			alreadyExistsCount++

		default:
			t.Fatalf("unexpected concurrent creation error: %v", err)
		}
	}

	if successCount != 1 {
		t.Fatalf(
			"successful creations = %d, want 1",
			successCount,
		)
	}

	if alreadyExistsCount != callers-1 {
		t.Fatalf(
			"already-exists results = %d, want %d",
			alreadyExistsCount,
			callers-1,
		)
	}

	loaded, err := stores[0].LoadMasterKey(context.Background())
	if err != nil {
		t.Fatalf("load winning master key: %v", err)
	}
	defer clear(loaded)

	found := false

	for _, candidate := range keys {
		if bytes.Equal(loaded, candidate) {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("stored key does not match any successful candidate")
	}

	t.Log("WINDOWS_DPAPI_CONCURRENT_CREATE=PASS")
	t.Log("EXACTLY_ONE_MASTER_KEY_CREATED=PASS")
}

func TestVaultManagerWithWindowsDPAPI(t *testing.T) {
	dataDir := t.TempDir()

	// Preserve a sentinel legacy database-key file.
	legacyDirectory := filepath.Join(dataDir, "keys")

	if err := os.MkdirAll(legacyDirectory, 0700); err != nil {
		t.Fatalf("create legacy key directory: %v", err)
	}

	legacyPath := filepath.Join(
		legacyDirectory,
		"database.key.dpapi",
	)

	legacyContents := []byte("existing-legacy-key-file")

	if err := os.WriteFile(
		legacyPath,
		legacyContents,
		0600,
	); err != nil {
		t.Fatalf("create legacy sentinel: %v", err)
	}

	masterStore := newDPAPITestStore(t, dataDir)

	metadataStore, err := NewFileVaultMetadataStore(dataDir)
	if err != nil {
		t.Fatalf("create metadata store: %v", err)
	}

	manager, err := NewVaultManager(
		masterStore,
		metadataStore,
	)
	if err != nil {
		t.Fatalf("create vault manager: %v", err)
	}

	firstSession, err := manager.Open(context.Background())
	if err != nil {
		t.Fatalf("initialize vault using DPAPI: %v", err)
	}

	firstDatabaseKey, err := firstSession.DeriveKey(
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive first database key: %v", err)
	}
	defer clear(firstDatabaseKey)

	if err := firstSession.Close(); err != nil {
		t.Fatalf("close first session: %v", err)
	}

	// Construct fresh adapters to simulate application restart.
	reopenedMasterStore := newDPAPITestStore(t, dataDir)

	reopenedMetadataStore, err := NewFileVaultMetadataStore(dataDir)
	if err != nil {
		t.Fatalf("reopen metadata store: %v", err)
	}

	reopenedManager, err := NewVaultManager(
		reopenedMasterStore,
		reopenedMetadataStore,
	)
	if err != nil {
		t.Fatalf("create reopened manager: %v", err)
	}

	secondSession, err := reopenedManager.Open(context.Background())
	if err != nil {
		t.Fatalf("reopen vault using DPAPI: %v", err)
	}
	defer secondSession.Close()

	secondDatabaseKey, err := secondSession.DeriveKey(
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive reopened database key: %v", err)
	}
	defer clear(secondDatabaseKey)

	if !bytes.Equal(firstDatabaseKey, secondDatabaseKey) {
		t.Fatal("database key changed after vault reopening")
	}

	after, err := os.ReadFile(legacyPath)
	if err != nil {
		t.Fatalf("read legacy key file: %v", err)
	}

	if !bytes.Equal(after, legacyContents) {
		t.Fatal("legacy database key file was modified")
	}

	t.Log("WINDOWS_DPAPI_VAULT_INITIALIZATION=PASS")
	t.Log("WINDOWS_DPAPI_VAULT_REOPEN=PASS")
	t.Log("WINDOWS_DPAPI_DATABASE_KEY_STABILITY=PASS")
	t.Log("LEGACY_DATABASE_KEY_PRESERVED=PASS")
}
