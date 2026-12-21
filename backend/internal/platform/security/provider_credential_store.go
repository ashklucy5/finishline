package security

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	providerCredentialFormat      = "FLPROV01"
	providerCredentialVersion     = 1
	providerCredentialKeySize     = 32
	maxProviderCredentialFileSize = 128 * 1024
	maxProviderCredentialKeySize  = 4096
	maxProviderFallbackProviders  = 4
)

var (
	ErrProviderCredentialNotFound = errors.New(
		"provider credential was not found",
	)

	ErrInvalidProviderCredential = errors.New(
		"invalid provider credential",
	)

	ErrInvalidProviderFallbackOrder = errors.New(
		"invalid provider fallback order",
	)

	ErrProviderCredentialStoreClosed = errors.New(
		"provider credential store is closed",
	)

	ErrCorruptProviderCredentialStore = errors.New(
		"provider credential store is corrupt or cannot be authenticated",
	)

	// Backward-compatible name used by existing tests.
	ErrProviderCredentialCorrupt = ErrCorruptProviderCredentialStore
)

type providerCredentialDocument struct {
	Version       int               `json:"version"`
	Credentials   map[string][]byte `json:"credentials"`
	FallbackOrder []string          `json:"fallback_order,omitempty"`
}

type ProviderCredentialStore struct {
	path string
	key  []byte

	mu     sync.Mutex
	closed bool
}

func NewProviderCredentialStore(
	path string,
	encryptionKey []byte,
) (*ProviderCredentialStore, error) {
	path = strings.TrimSpace(path)

	if path == "" || len(encryptionKey) != providerCredentialKeySize {
		return nil, ErrInvalidProviderCredential
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf(
			"resolve provider credential store path: %w",
			err,
		)
	}

	return &ProviderCredentialStore{
		path: absolutePath,
		key:  append([]byte(nil), encryptionKey...),
	}, nil
}

func (s *ProviderCredentialStore) Save(
	ctx context.Context,
	provider string,
	apiKey []byte,
) error {
	if ctx == nil {
		return ErrInvalidProviderCredential
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if !validCredentialProvider(provider) {
		return ErrInvalidProviderCredential
	}

	key := bytes.TrimSpace(apiKey)

	if len(key) == 0 ||
		len(key) > maxProviderCredentialKeySize ||
		!utf8.Valid(key) {
		return ErrInvalidProviderCredential
	}

	for _, value := range key {
		if value < 0x20 || value == 0x7f {
			return ErrInvalidProviderCredential
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.checkOpen(); err != nil {
		return err
	}

	document, err := s.readLocked()
	if err != nil {
		return err
	}
	defer clearProviderCredentialDocument(&document)

	if document.Credentials == nil {
		document.Credentials = make(map[string][]byte)
	}

	if previous := document.Credentials[provider]; previous != nil {
		clear(previous)
	}

	document.Credentials[provider] = append([]byte(nil), key...)

	if err := ctx.Err(); err != nil {
		return err
	}

	return s.writeLocked(document)
}

func (s *ProviderCredentialStore) Load(
	ctx context.Context,
	provider string,
) ([]byte, error) {
	if ctx == nil || !validCredentialProvider(provider) {
		return nil, ErrInvalidProviderCredential
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.checkOpen(); err != nil {
		return nil, err
	}

	document, err := s.readLocked()
	if err != nil {
		return nil, err
	}
	defer clearProviderCredentialDocument(&document)

	key, exists := document.Credentials[provider]
	if !exists || len(key) == 0 {
		return nil, ErrProviderCredentialNotFound
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return append([]byte(nil), key...), nil
}

func (s *ProviderCredentialStore) Has(
	ctx context.Context,
	provider string,
) (bool, error) {
	if ctx == nil || !validCredentialProvider(provider) {
		return false, ErrInvalidProviderCredential
	}

	if err := ctx.Err(); err != nil {
		return false, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.checkOpen(); err != nil {
		return false, err
	}

	document, err := s.readLocked()
	if err != nil {
		return false, err
	}
	defer clearProviderCredentialDocument(&document)

	return len(document.Credentials[provider]) > 0, nil
}

func (s *ProviderCredentialStore) Delete(
	ctx context.Context,
	provider string,
) error {
	if ctx == nil || !validCredentialProvider(provider) {
		return ErrInvalidProviderCredential
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.checkOpen(); err != nil {
		return err
	}

	document, err := s.readLocked()
	if err != nil {
		return err
	}
	defer clearProviderCredentialDocument(&document)

	key, exists := document.Credentials[provider]
	if !exists {
		return nil
	}

	clear(key)
	delete(document.Credentials, provider)

	if err := ctx.Err(); err != nil {
		return err
	}

	// Remove the encrypted file when the last credential is deleted
	// and no fallback preferences need to be preserved.
	//
	// If a fallback order exists, retain the encrypted document so
	// the user's provider priority survives credential deletion.
	if len(document.Credentials) == 0 &&
		len(document.FallbackOrder) == 0 {

		err := os.Remove(s.path)

		if errors.Is(err, os.ErrNotExist) {
			return nil
		}

		if err != nil {
			return fmt.Errorf(
				"remove empty provider credential store: %w",
				err,
			)
		}

		return nil
	}

	return s.writeLocked(document)
}

func (s *ProviderCredentialStore) SetFallbackOrder(
	ctx context.Context,
	order []string,
) error {
	if ctx == nil {
		return ErrInvalidProviderFallbackOrder
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if len(order) > maxProviderFallbackProviders {
		return ErrInvalidProviderFallbackOrder
	}

	seen := make(map[string]struct{}, len(order))
	clean := make([]string, 0, len(order))

	for _, provider := range order {
		if !validCredentialProvider(provider) {
			return ErrInvalidProviderFallbackOrder
		}

		if _, exists := seen[provider]; exists {
			return ErrInvalidProviderFallbackOrder
		}

		seen[provider] = struct{}{}
		clean = append(clean, provider)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.checkOpen(); err != nil {
		return err
	}

	document, err := s.readLocked()
	if err != nil {
		return err
	}
	defer clearProviderCredentialDocument(&document)

	document.FallbackOrder = clean

	if err := ctx.Err(); err != nil {
		return err
	}

	return s.writeLocked(document)
}

func (s *ProviderCredentialStore) FallbackOrder(
	ctx context.Context,
) ([]string, error) {
	if ctx == nil {
		return nil, ErrInvalidProviderFallbackOrder
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.checkOpen(); err != nil {
		return nil, err
	}

	document, err := s.readLocked()
	if err != nil {
		return nil, err
	}
	defer clearProviderCredentialDocument(&document)

	return append([]string(nil), document.FallbackOrder...), nil
}

func (s *ProviderCredentialStore) Close() error {
	if s == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	clear(s.key)
	s.key = nil
	s.closed = true

	return nil
}

func (s *ProviderCredentialStore) checkOpen() error {
	if s == nil || s.closed ||
		len(s.key) != providerCredentialKeySize {
		return ErrProviderCredentialStoreClosed
	}

	return nil
}

func (s *ProviderCredentialStore) readLocked() (
	providerCredentialDocument,
	error,
) {
	document := providerCredentialDocument{
		Version:     providerCredentialVersion,
		Credentials: make(map[string][]byte),
	}

	file, err := os.Open(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return document, nil
		}

		return providerCredentialDocument{}, fmt.Errorf(
			"open encrypted provider credential store: %w",
			err,
		)
	}
	defer file.Close()

	encoded, err := io.ReadAll(
		io.LimitReader(file, maxProviderCredentialFileSize+1),
	)
	if err != nil {
		return providerCredentialDocument{}, fmt.Errorf(
			"read encrypted provider credential store: %w",
			err,
		)
	}
	defer clear(encoded)

	if len(encoded) > maxProviderCredentialFileSize {
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}

	magic := []byte(providerCredentialFormat)

	if len(encoded) < len(magic) ||
		!bytes.Equal(encoded[:len(magic)], magic) {
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}

	block, err := aes.NewCipher(s.key)
	if err != nil {
		return providerCredentialDocument{}, fmt.Errorf(
			"initialize provider credential cipher: %w",
			err,
		)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return providerCredentialDocument{}, fmt.Errorf(
			"initialize provider credential authentication: %w",
			err,
		)
	}

	nonceStart := len(magic)
	nonceEnd := nonceStart + aead.NonceSize()

	if len(encoded) < nonceEnd+aead.Overhead() {
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}

	plaintext, err := aead.Open(
		nil,
		encoded[nonceStart:nonceEnd],
		encoded[nonceEnd:],
		magic,
	)
	if err != nil {
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}
	defer clear(plaintext)

	var decoded providerCredentialDocument

	if err := json.Unmarshal(plaintext, &decoded); err != nil {
		clearProviderCredentialDocument(&decoded)
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}

	if decoded.Version != providerCredentialVersion ||
		decoded.Credentials == nil {
		clearProviderCredentialDocument(&decoded)
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}

	if len(decoded.Credentials) > maxProviderFallbackProviders {
		clearProviderCredentialDocument(&decoded)
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}

	for provider, key := range decoded.Credentials {
		if !validCredentialProvider(provider) ||
			len(key) == 0 ||
			len(key) > maxProviderCredentialKeySize ||
			!utf8.Valid(key) {
			clearProviderCredentialDocument(&decoded)
			return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
		}
	}

	if len(decoded.FallbackOrder) > maxProviderFallbackProviders {
		clearProviderCredentialDocument(&decoded)
		return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
	}

	seen := make(map[string]struct{}, len(decoded.FallbackOrder))

	for _, provider := range decoded.FallbackOrder {
		if !validCredentialProvider(provider) {
			clearProviderCredentialDocument(&decoded)
			return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
		}

		if _, exists := seen[provider]; exists {
			clearProviderCredentialDocument(&decoded)
			return providerCredentialDocument{}, ErrCorruptProviderCredentialStore
		}

		seen[provider] = struct{}{}
	}

	return decoded, nil
}

func (s *ProviderCredentialStore) writeLocked(
	document providerCredentialDocument,
) error {
	if document.Version != providerCredentialVersion ||
		document.Credentials == nil {
		return ErrInvalidProviderCredential
	}

	plaintext, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf(
			"encode provider credential document: %w",
			err,
		)
	}
	defer clear(plaintext)

	if len(plaintext) > maxProviderCredentialFileSize {
		return ErrInvalidProviderCredential
	}

	block, err := aes.NewCipher(s.key)
	if err != nil {
		return fmt.Errorf(
			"initialize provider credential cipher: %w",
			err,
		)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf(
			"initialize provider credential authentication: %w",
			err,
		)
	}

	magic := []byte(providerCredentialFormat)
	nonce := make([]byte, aead.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return fmt.Errorf(
			"generate provider credential nonce: %w",
			err,
		)
	}
	defer clear(nonce)

	ciphertext := aead.Seal(nil, nonce, plaintext, magic)
	defer clear(ciphertext)

	encoded := make(
		[]byte,
		0,
		len(magic)+len(nonce)+len(ciphertext),
	)
	encoded = append(encoded, magic...)
	encoded = append(encoded, nonce...)
	encoded = append(encoded, ciphertext...)
	defer clear(encoded)

	directory := filepath.Dir(s.path)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf(
			"create provider credential directory: %w",
			err,
		)
	}

	temporary, err := os.CreateTemp(
		directory,
		".provider-credentials-*",
	)
	if err != nil {
		return fmt.Errorf(
			"create temporary provider credential file: %w",
			err,
		)
	}

	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	closed := false
	defer func() {
		if !closed {
			_ = temporary.Close()
		}
	}()

	if err := temporary.Chmod(0600); err != nil {
		return fmt.Errorf(
			"restrict provider credential file permissions: %w",
			err,
		)
	}

	if _, err := temporary.Write(encoded); err != nil {
		return fmt.Errorf(
			"write encrypted provider credentials: %w",
			err,
		)
	}

	if err := temporary.Sync(); err != nil {
		return fmt.Errorf(
			"synchronize encrypted provider credentials: %w",
			err,
		)
	}

	if err := temporary.Close(); err != nil {
		return fmt.Errorf(
			"close temporary provider credential file: %w",
			err,
		)
	}
	closed = true

	if err := os.Rename(temporaryPath, s.path); err != nil {
		return fmt.Errorf(
			"atomically replace provider credential store: %w",
			err,
		)
	}

	if runtime.GOOS != "windows" {
		directoryFile, err := os.Open(directory)
		if err != nil {
			return fmt.Errorf(
				"open provider credential directory for synchronization: %w",
				err,
			)
		}

		syncErr := directoryFile.Sync()
		closeErr := directoryFile.Close()

		if syncErr != nil {
			return fmt.Errorf(
				"synchronize provider credential directory: %w",
				syncErr,
			)
		}

		if closeErr != nil {
			return fmt.Errorf(
				"close provider credential directory: %w",
				closeErr,
			)
		}
	}

	return nil
}

func clearProviderCredentialDocument(
	document *providerCredentialDocument,
) {
	if document == nil {
		return
	}

	for _, key := range document.Credentials {
		clear(key)
	}

	document.Credentials = nil
	document.FallbackOrder = nil
}

func validCredentialProvider(provider string) bool {
	switch provider {
	case "groq", "openrouter", "deepseek", "huggingface":
		return true
	default:
		return false
	}
}
