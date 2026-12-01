package security

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrVaultStoreNotFound = errors.New(
		"vault storage entry not found",
	)

	ErrVaultStoreAlreadyExists = errors.New(
		"vault storage entry already exists",
	)

	ErrVaultInitializationIncomplete = errors.New(
		"vault initialization is incomplete",
	)

	ErrVaultInitializationConflict = errors.New(
		"vault initialization conflicts with existing storage",
	)

	ErrVaultSessionClosed = errors.New(
		"vault session is closed",
	)
)

// VaultMasterKeyStore protects and persists the vault master key.
//
// CreateMasterKey must atomically create the key only if absent.
// It must never overwrite an existing key.
//
// LoadMasterKey must return ErrVaultStoreNotFound when absent.
type VaultMasterKeyStore interface {
	LoadMasterKey(ctx context.Context) ([]byte, error)

	CreateMasterKey(
		ctx context.Context,
		masterKey []byte,
	) error
}

// VaultMetadataStore persists non-secret vault metadata.
//
// CreateMetadata must atomically create metadata only if absent.
// It must never overwrite existing metadata.
type VaultMetadataStore interface {
	LoadMetadata(ctx context.Context) ([]byte, error)

	CreateMetadata(
		ctx context.Context,
		metadata []byte,
	) error
}

type VaultManager struct {
	masterKeyStore VaultMasterKeyStore
	metadataStore  VaultMetadataStore

	mu sync.Mutex
}

func NewVaultManager(
	masterKeyStore VaultMasterKeyStore,
	metadataStore VaultMetadataStore,
) (*VaultManager, error) {
	if masterKeyStore == nil {
		return nil, errors.New(
			"vault master key store is required",
		)
	}

	if metadataStore == nil {
		return nil, errors.New(
			"vault metadata store is required",
		)
	}

	return &VaultManager{
		masterKeyStore: masterKeyStore,
		metadataStore:  metadataStore,
	}, nil
}

// Open loads an existing vault or initializes a new one.
//
// It never replaces a missing master key when metadata or other
// vault state already exists.
//
// Initialization creates the protected master key first,
// followed by authenticated metadata. If the second operation
// fails, the manager fails closed. It does not silently generate
// a replacement key on the next attempt.
func (m *VaultManager) Open(
	ctx context.Context,
) (*VaultSession, error) {
	if ctx == nil {
		return nil, errors.New(
			"vault context cannot be nil",
		)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	masterKey, keyErr := m.masterKeyStore.LoadMasterKey(ctx)
	metadataBytes, metadataErr := m.metadataStore.LoadMetadata(ctx)

	keyMissing := errors.Is(keyErr, ErrVaultStoreNotFound)
	metadataMissing := errors.Is(
		metadataErr,
		ErrVaultStoreNotFound,
	)

	if keyErr != nil && !keyMissing {
		clear(masterKey)

		return nil, fmt.Errorf(
			"load vault master key: %w",
			keyErr,
		)
	}

	if metadataErr != nil && !metadataMissing {
		clear(masterKey)

		return nil, fmt.Errorf(
			"load vault metadata: %w",
			metadataErr,
		)
	}

	if keyMissing && metadataMissing {
		clear(masterKey)

		return m.initialize(ctx)
	}

	if keyMissing != metadataMissing {
		clear(masterKey)

		return nil, fmt.Errorf(
			"%w: master key and metadata must exist together",
			ErrVaultInitializationIncomplete,
		)
	}

	metadata, err := ParseVaultMetadata(
		metadataBytes,
		masterKey,
	)
	if err != nil {
		clear(masterKey)

		return nil, fmt.Errorf(
			"verify existing vault metadata: %w",
			err,
		)
	}

	session := newVaultSession(masterKey, metadata)
	clear(masterKey)

	return session, nil
}

func (m *VaultManager) initialize(
	ctx context.Context,
) (*VaultSession, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	masterKey := make([]byte, VaultMasterKeySize)
	defer clear(masterKey)

	if _, err := rand.Read(masterKey); err != nil {
		return nil, fmt.Errorf(
			"generate vault master key: %w",
			err,
		)
	}

	metadata, err := NewVaultMetadata(
		masterKey,
		time.Now().UTC(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create vault metadata: %w",
			err,
		)
	}

	encodedMetadata, err := MarshalVaultMetadata(
		metadata,
		masterKey,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"authenticate vault metadata: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := m.masterKeyStore.CreateMasterKey(
		ctx,
		masterKey,
	); err != nil {
		if errors.Is(err, ErrVaultStoreAlreadyExists) {
			return nil, fmt.Errorf(
				"%w: master key appeared during initialization",
				ErrVaultInitializationConflict,
			)
		}

		return nil, fmt.Errorf(
			"persist protected vault master key: %w",
			err,
		)
	}

	// The key is now persisted. Never replace it automatically
	// if metadata persistence fails.
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf(
			"%w: %v",
			ErrVaultInitializationIncomplete,
			err,
		)
	}

	if err := m.metadataStore.CreateMetadata(
		ctx,
		encodedMetadata,
	); err != nil {
		return nil, fmt.Errorf(
			"%w: persist vault metadata: %v",
			ErrVaultInitializationIncomplete,
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf(
			"%w: %v",
			ErrVaultInitializationIncomplete,
			err,
		)
	}

	return newVaultSession(masterKey, metadata), nil
}

// VaultSession holds the unlocked master key in memory.
//
// The master key is never exposed directly.
// Call Close when the session is no longer needed.
type VaultSession struct {
	mu        sync.RWMutex
	masterKey []byte
	metadata  VaultMetadata
	closed    bool
}

func newVaultSession(
	masterKey []byte,
	metadata VaultMetadata,
) *VaultSession {
	return &VaultSession{
		masterKey: append([]byte(nil), masterKey...),
		metadata:  metadata,
	}
}

// DeriveKey derives a purpose-specific key for the open vault.
func (s *VaultSession) DeriveKey(
	purpose KeyPurpose,
) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrVaultSessionClosed
	}

	salt, err := base64.RawStdEncoding.Strict().
		DecodeString(s.metadata.Salt)
	if err != nil {
		return nil, fmt.Errorf(
			"decode vault KDF salt: %w",
			err,
		)
	}
	defer clear(salt)

	return DerivePurposeKey(
		s.masterKey,
		salt,
		purpose,
	)
}

// Metadata returns the non-secret metadata of the open vault.
func (s *VaultSession) Metadata() (VaultMetadata, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return VaultMetadata{}, ErrVaultSessionClosed
	}

	return s.metadata, nil
}

// Close clears the in-memory master key.
//
// It is safe to call Close more than once.
func (s *VaultSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	clear(s.masterKey)
	s.masterKey = nil
	s.closed = true

	return nil
}

func OpenVaultWithMasterKey(
	ctx context.Context,
	masterKey []byte,
	metadataStore VaultMetadataStore,
) (*VaultSession, error) {
	if ctx == nil {
		return nil, errors.New("vault context cannot be nil")
	}

	if len(masterKey) != VaultMasterKeySize {
		return nil, ErrInvalidVaultMasterKeyLength
	}

	if metadataStore == nil {
		return nil, errors.New("vault metadata store is required")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	metadataBytes, err := metadataStore.LoadMetadata(ctx)
	if err != nil {
		return nil, fmt.Errorf("load vault metadata: %w", err)
	}
	defer clear(metadataBytes)

	metadata, err := ParseVaultMetadata(metadataBytes, masterKey)
	if err != nil {
		return nil, fmt.Errorf("verify vault metadata: %w", err)
	}

	return newVaultSession(masterKey, metadata), nil
}

// InitializeVaultWithMasterKey creates metadata for a genuinely
// new vault. It never overwrites existing metadata.
func InitializeVaultWithMasterKey(
	ctx context.Context,
	masterKey []byte,
	metadataStore VaultMetadataStore,
) (*VaultSession, error) {
	if ctx == nil {
		return nil, errors.New("vault context cannot be nil")
	}

	if len(masterKey) != VaultMasterKeySize {
		return nil, ErrInvalidVaultMasterKeyLength
	}

	if metadataStore == nil {
		return nil, errors.New("vault metadata store is required")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	existing, err := metadataStore.LoadMetadata(ctx)

	if err == nil {
		clear(existing)
		return OpenVaultWithMasterKey(ctx, masterKey, metadataStore)
	}

	if !errors.Is(err, ErrVaultStoreNotFound) {
		return nil, fmt.Errorf("inspect existing vault metadata: %w", err)
	}

	metadata, err := NewVaultMetadata(masterKey, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("create vault metadata: %w", err)
	}

	encoded, err := MarshalVaultMetadata(metadata, masterKey)
	if err != nil {
		return nil, fmt.Errorf("authenticate vault metadata: %w", err)
	}
	defer clear(encoded)

	if err := metadataStore.CreateMetadata(ctx, encoded); err != nil {
		if errors.Is(err, ErrVaultStoreAlreadyExists) {
			return OpenVaultWithMasterKey(ctx, masterKey, metadataStore)
		}

		return nil, fmt.Errorf("persist vault metadata: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return newVaultSession(masterKey, metadata), nil
}
