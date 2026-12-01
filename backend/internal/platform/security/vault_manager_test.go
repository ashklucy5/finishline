package security

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"
)

type memoryVaultStores struct {
	mu sync.Mutex

	masterKey []byte
	metadata  []byte

	hasMasterKey bool
	hasMetadata  bool

	loadMasterErr     error
	loadMetadataErr   error
	createMasterErr   error
	createMetadataErr error
}

func (s *memoryVaultStores) LoadMasterKey(
	ctx context.Context,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.loadMasterErr != nil {
		return nil, s.loadMasterErr
	}

	if !s.hasMasterKey {
		return nil, ErrVaultStoreNotFound
	}

	return append([]byte(nil), s.masterKey...), nil
}

func (s *memoryVaultStores) CreateMasterKey(
	ctx context.Context,
	key []byte,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.createMasterErr != nil {
		return s.createMasterErr
	}

	if s.hasMasterKey {
		return ErrVaultStoreAlreadyExists
	}

	s.masterKey = append([]byte(nil), key...)
	s.hasMasterKey = true

	return nil
}

func (s *memoryVaultStores) LoadMetadata(
	ctx context.Context,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.loadMetadataErr != nil {
		return nil, s.loadMetadataErr
	}

	if !s.hasMetadata {
		return nil, ErrVaultStoreNotFound
	}

	return append([]byte(nil), s.metadata...), nil
}

func (s *memoryVaultStores) CreateMetadata(
	ctx context.Context,
	metadata []byte,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.createMetadataErr != nil {
		return s.createMetadataErr
	}

	if s.hasMetadata {
		return ErrVaultStoreAlreadyExists
	}

	s.metadata = append([]byte(nil), metadata...)
	s.hasMetadata = true

	return nil
}

func newTestVaultManager(
	t *testing.T,
	stores *memoryVaultStores,
) *VaultManager {
	t.Helper()

	manager, err := NewVaultManager(stores, stores)
	if err != nil {
		t.Fatalf("create vault manager: %v", err)
	}

	return manager
}

func TestVaultManagerInitializeAndReopen(t *testing.T) {
	stores := &memoryVaultStores{}
	manager := newTestVaultManager(t, stores)

	ctx := context.Background()

	firstSession, err := manager.Open(ctx)
	if err != nil {
		t.Fatalf("initialize vault: %v", err)
	}

	firstDatabaseKey, err := firstSession.DeriveKey(
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive first database key: %v", err)
	}
	defer clear(firstDatabaseKey)

	firstMetadata, err := firstSession.Metadata()
	if err != nil {
		t.Fatalf("read first vault metadata: %v", err)
	}

	if err := firstSession.Close(); err != nil {
		t.Fatalf("close first vault session: %v", err)
	}

	secondSession, err := manager.Open(ctx)
	if err != nil {
		t.Fatalf("reopen existing vault: %v", err)
	}
	defer secondSession.Close()

	secondDatabaseKey, err := secondSession.DeriveKey(
		KeyPurposeDatabase,
	)
	if err != nil {
		t.Fatalf("derive reopened database key: %v", err)
	}
	defer clear(secondDatabaseKey)

	if string(firstDatabaseKey) != string(secondDatabaseKey) {
		t.Fatal("reopening vault produced a different database key")
	}

	secondMetadata, err := secondSession.Metadata()
	if err != nil {
		t.Fatalf("read reopened metadata: %v", err)
	}

	if firstMetadata != secondMetadata {
		t.Fatal("reopened vault metadata changed")
	}

	stores.mu.Lock()
	hasMasterKey := stores.hasMasterKey
	hasMetadata := stores.hasMetadata
	masterKeyLength := len(stores.masterKey)
	stores.mu.Unlock()

	if !hasMasterKey || !hasMetadata {
		t.Fatal("vault initialization did not persist both records")
	}

	if masterKeyLength != VaultMasterKeySize {
		t.Fatalf(
			"master key length = %d, want %d",
			masterKeyLength,
			VaultMasterKeySize,
		)
	}

	t.Log("VAULT_INITIALIZATION=PASS")
	t.Log("VAULT_REOPEN=PASS")
	t.Log("MASTER_KEY_PERSISTENCE=PASS")
	t.Log("DERIVED_DATABASE_KEY_STABILITY=PASS")
}

func TestVaultManagerRejectsIncompleteState(t *testing.T) {
	t.Run("master key without metadata", func(t *testing.T) {
		stores := &memoryVaultStores{
			masterKey:    make([]byte, VaultMasterKeySize),
			hasMasterKey: true,
		}

		manager := newTestVaultManager(t, stores)

		_, err := manager.Open(context.Background())

		if !errors.Is(
			err,
			ErrVaultInitializationIncomplete,
		) {
			t.Fatalf(
				"error = %v, want incomplete initialization",
				err,
			)
		}

		if stores.hasMetadata {
			t.Fatal("manager unexpectedly created replacement metadata")
		}
	})

	t.Run("metadata without master key", func(t *testing.T) {
		masterKey := metadataTestMasterKey()

		metadata, err := NewVaultMetadata(
			masterKey,
			time.Now().UTC(),
		)
		if err != nil {
			t.Fatalf("create metadata: %v", err)
		}

		encoded, err := MarshalVaultMetadata(
			metadata,
			masterKey,
		)
		if err != nil {
			t.Fatalf("marshal metadata: %v", err)
		}

		stores := &memoryVaultStores{
			metadata:    encoded,
			hasMetadata: true,
		}

		manager := newTestVaultManager(t, stores)

		_, err = manager.Open(context.Background())

		if !errors.Is(
			err,
			ErrVaultInitializationIncomplete,
		) {
			t.Fatalf(
				"error = %v, want incomplete initialization",
				err,
			)
		}

		if stores.hasMasterKey {
			t.Fatal("manager unexpectedly generated a replacement master key")
		}
	})
}

func TestVaultManagerFailsClosedOnMetadataWriteFailure(t *testing.T) {
	stores := &memoryVaultStores{
		createMetadataErr: errors.New("simulated metadata storage failure"),
	}

	manager := newTestVaultManager(t, stores)

	_, err := manager.Open(context.Background())

	if !errors.Is(
		err,
		ErrVaultInitializationIncomplete,
	) {
		t.Fatalf(
			"error = %v, want incomplete initialization",
			err,
		)
	}

	stores.mu.Lock()
	persistedKey := append([]byte(nil), stores.masterKey...)
	hasMasterKey := stores.hasMasterKey
	stores.mu.Unlock()

	if !hasMasterKey {
		t.Fatal("master key was not persisted before metadata failure")
	}
	defer clear(persistedKey)

	// A second attempt must not silently generate a replacement.
	_, err = manager.Open(context.Background())

	if !errors.Is(
		err,
		ErrVaultInitializationIncomplete,
	) {
		t.Fatalf(
			"retry error = %v, want incomplete initialization",
			err,
		)
	}

	stores.mu.Lock()
	defer stores.mu.Unlock()

	if string(persistedKey) != string(stores.masterKey) {
		t.Fatal("existing master key was unexpectedly replaced")
	}

	if stores.hasMetadata {
		t.Fatal("metadata should remain absent after simulated failure")
	}

	t.Log("FAILED_INITIALIZATION_FAILS_CLOSED=PASS")
	t.Log("EXISTING_MASTER_KEY_PRESERVED=PASS")
}

func TestVaultManagerRejectsTamperedMetadata(t *testing.T) {
	masterKey := metadataTestMasterKey()

	metadata, err := NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	metadata.CreatedAtUnixMS++

	encoded, err := json.Marshal(metadata)
	if err != nil {
		t.Fatalf("marshal tampered metadata: %v", err)
	}

	stores := &memoryVaultStores{
		masterKey:    append([]byte(nil), masterKey...),
		metadata:     encoded,
		hasMasterKey: true,
		hasMetadata:  true,
	}

	manager := newTestVaultManager(t, stores)

	_, err = manager.Open(context.Background())

	if !errors.Is(err, ErrVaultMetadataAuthentication) {
		t.Fatalf(
			"error = %v, want metadata authentication failure",
			err,
		)
	}

	t.Log("TAMPERED_VAULT_REJECTED=PASS")
}

func TestVaultManagerRejectsWrongMasterKey(t *testing.T) {
	originalKey := metadataTestMasterKey()

	metadata, err := NewVaultMetadata(
		originalKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("create metadata: %v", err)
	}

	encoded, err := MarshalVaultMetadata(
		metadata,
		originalKey,
	)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}

	wrongKey := []byte(
		"abcdef0123456789abcdef0123456789",
	)

	stores := &memoryVaultStores{
		masterKey:    wrongKey,
		metadata:     encoded,
		hasMasterKey: true,
		hasMetadata:  true,
	}

	manager := newTestVaultManager(t, stores)

	_, err = manager.Open(context.Background())

	if !errors.Is(err, ErrVaultMetadataAuthentication) {
		t.Fatalf(
			"error = %v, want metadata authentication failure",
			err,
		)
	}
}

func TestVaultManagerRejectsCanceledContext(t *testing.T) {
	stores := &memoryVaultStores{}
	manager := newTestVaultManager(t, stores)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := manager.Open(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	if stores.hasMasterKey || stores.hasMetadata {
		t.Fatal("canceled initialization created vault state")
	}
}

func TestVaultSessionClose(t *testing.T) {
	stores := &memoryVaultStores{}
	manager := newTestVaultManager(t, stores)

	session, err := manager.Open(context.Background())
	if err != nil {
		t.Fatalf("initialize vault: %v", err)
	}

	if err := session.Close(); err != nil {
		t.Fatalf("close vault session: %v", err)
	}

	if err := session.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}

	_, err = session.DeriveKey(KeyPurposeDatabase)

	if !errors.Is(err, ErrVaultSessionClosed) {
		t.Fatalf(
			"error = %v, want closed session error",
			err,
		)
	}

	t.Log("VAULT_SESSION_KEY_CLEARED=PASS")
}

func TestVaultManagerConcurrentOpen(t *testing.T) {
	stores := &memoryVaultStores{}
	manager := newTestVaultManager(t, stores)

	const callers = 8

	var wg sync.WaitGroup
	errorsFound := make(chan error, callers)

	for i := 0; i < callers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			session, err := manager.Open(context.Background())
			if err != nil {
				errorsFound <- err
				return
			}

			key, err := session.DeriveKey(KeyPurposeDatabase)
			if err != nil {
				errorsFound <- err
				_ = session.Close()
				return
			}

			clear(key)
			_ = session.Close()
		}()
	}

	wg.Wait()
	close(errorsFound)

	for err := range errorsFound {
		t.Errorf("concurrent vault open failed: %v", err)
	}

	stores.mu.Lock()
	defer stores.mu.Unlock()

	if !stores.hasMasterKey || !stores.hasMetadata {
		t.Fatal("concurrent initialization did not persist vault state")
	}

	t.Log("CONCURRENT_VAULT_OPEN=PASS")
}
