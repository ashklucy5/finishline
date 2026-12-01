//go:build windows

package security

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	vaultProtectedMasterKeyHeader = "FLVMKEY1"
	vaultMasterKeyDPAPIEntropy    = "com.finishline.vault-master-key.v1"

	maxProtectedMasterKeyFileSize = 1024 * 1024
)

type dpapiVaultMasterKeyStore struct {
	path string
	mu   sync.Mutex
}

// NewDPAPIVaultMasterKeyStore creates a Windows-user-scoped
// DPAPI store for the vault master key.
//
// This store is deliberately separate from the legacy
// database.key.dpapi provider.
func NewDPAPIVaultMasterKeyStore(
	dataDir string,
) (VaultMasterKeyStore, error) {
	dataDir = strings.TrimSpace(dataDir)

	if dataDir == "" {
		return nil, errors.New(
			"vault data directory is required",
		)
	}

	absoluteDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf(
			"resolve vault data directory: %w",
			err,
		)
	}

	return &dpapiVaultMasterKeyStore{
		path: filepath.Join(
			absoluteDir,
			"keys",
			"vault.master.dpapi",
		),
	}, nil
}

func (s *dpapiVaultMasterKeyStore) LoadMasterKey(
	ctx context.Context,
) ([]byte, error) {
	if ctx == nil {
		return nil, errors.New(
			"vault context cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrVaultStoreNotFound
		}

		return nil, fmt.Errorf(
			"open protected vault master key: %w",
			err,
		)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf(
			"inspect protected vault master key: %w",
			err,
		)
	}

	if info.Size() <= int64(len(vaultProtectedMasterKeyHeader)) ||
		info.Size() > maxProtectedMasterKeyFileSize {
		return nil, errors.New(
			"invalid protected vault master key file size",
		)
	}

	contents, err := io.ReadAll(
		io.LimitReader(
			file,
			maxProtectedMasterKeyFileSize+1,
		),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"read protected vault master key: %w",
			err,
		)
	}
	defer clear(contents)

	if len(contents) > maxProtectedMasterKeyFileSize {
		return nil, errors.New(
			"protected vault master key exceeds maximum file size",
		)
	}

	if len(contents) <= len(vaultProtectedMasterKeyHeader) ||
		string(contents[:len(vaultProtectedMasterKeyHeader)]) !=
			vaultProtectedMasterKeyHeader {
		return nil, errors.New(
			"invalid protected vault master key header",
		)
	}

	ciphertext := contents[len(vaultProtectedMasterKeyHeader):]

	masterKey, err := unprotectVaultMasterKeyWithDPAPI(
		ciphertext,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"unprotect vault master key: %w",
			err,
		)
	}

	if len(masterKey) != VaultMasterKeySize {
		clear(masterKey)

		return nil, errors.New(
			"invalid unprotected vault master key length",
		)
	}

	if err := ctx.Err(); err != nil {
		clear(masterKey)
		return nil, err
	}

	return masterKey, nil
}

// CreateMasterKey protects and atomically publishes a new
// master key without replacing an existing key.
//
// os.Link provides no-overwrite publication because the
// temporary file and final file are on the same volume.
func (s *dpapiVaultMasterKeyStore) CreateMasterKey(
	ctx context.Context,
	masterKey []byte,
) error {
	if ctx == nil {
		return errors.New(
			"vault context cannot be nil",
		)
	}

	if len(masterKey) != VaultMasterKeySize {
		return fmt.Errorf(
			"%w: got %d",
			ErrInvalidVaultMasterKeyLength,
			len(masterKey),
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	if _, err := os.Lstat(s.path); err == nil {
		return ErrVaultStoreAlreadyExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf(
			"inspect existing vault master key: %w",
			err,
		)
	}

	directory := filepath.Dir(s.path)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf(
			"create vault key directory: %w",
			err,
		)
	}

	protected, err := protectVaultMasterKeyWithDPAPI(
		masterKey,
	)
	if err != nil {
		return err
	}
	defer clear(protected)

	if err := ctx.Err(); err != nil {
		return err
	}

	contents := make(
		[]byte,
		len(vaultProtectedMasterKeyHeader)+len(protected),
	)
	defer clear(contents)

	copy(contents, vaultProtectedMasterKeyHeader)
	copy(contents[len(vaultProtectedMasterKeyHeader):], protected)

	file, err := os.CreateTemp(
		directory,
		".vault-master-key-*",
	)
	if err != nil {
		return fmt.Errorf(
			"create temporary vault master key: %w",
			err,
		)
	}

	temporaryPath := file.Name()
	defer os.Remove(temporaryPath)

	closed := false
	defer func() {
		if !closed {
			_ = file.Close()
		}
	}()

	if err := file.Chmod(0600); err != nil {
		return fmt.Errorf(
			"set temporary vault key permissions: %w",
			err,
		)
	}

	n, err := file.Write(contents)
	if err != nil {
		return fmt.Errorf(
			"write protected vault master key: %w",
			err,
		)
	}

	if n != len(contents) {
		return io.ErrShortWrite
	}

	if err := file.Sync(); err != nil {
		return fmt.Errorf(
			"synchronize protected vault master key: %w",
			err,
		)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf(
			"close protected vault master key: %w",
			err,
		)
	}
	closed = true

	if err := ctx.Err(); err != nil {
		return err
	}

	// Atomic no-overwrite publication.
	if err := os.Link(temporaryPath, s.path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrVaultStoreAlreadyExists
		}

		return fmt.Errorf(
			"install protected vault master key: %w",
			err,
		)
	}

	return nil
}

// protectVaultMasterKeyWithDPAPI protects the master key
// under the current Windows user's DPAPI identity.
//
// CRYPTPROTECT_LOCAL_MACHINE is deliberately not used.
func protectVaultMasterKeyWithDPAPI(
	plaintext []byte,
) ([]byte, error) {
	if len(plaintext) == 0 {
		return nil, errors.New(
			"vault master key cannot be empty",
		)
	}

	entropyBytes := []byte(vaultMasterKeyDPAPIEntropy)

	input := windows.DataBlob{
		Size: uint32(len(plaintext)),
		Data: &plaintext[0],
	}

	entropy := windows.DataBlob{
		Size: uint32(len(entropyBytes)),
		Data: &entropyBytes[0],
	}

	var output windows.DataBlob

	if err := windows.CryptProtectData(
		&input,
		nil,
		&entropy,
		0,
		nil,
		windows.CRYPTPROTECT_UI_FORBIDDEN,
		&output,
	); err != nil {
		return nil, fmt.Errorf(
			"DPAPI master-key protection failed: %w",
			err,
		)
	}

	defer releaseDataBlob(&output)

	if output.Data == nil || output.Size == 0 {
		return nil, errors.New(
			"DPAPI returned empty protected master key",
		)
	}

	return append(
		[]byte(nil),
		unsafe.Slice(output.Data, int(output.Size))...,
	), nil
}

func unprotectVaultMasterKeyWithDPAPI(
	ciphertext []byte,
) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, errors.New(
			"protected vault master key is empty",
		)
	}

	entropyBytes := []byte(vaultMasterKeyDPAPIEntropy)

	input := windows.DataBlob{
		Size: uint32(len(ciphertext)),
		Data: &ciphertext[0],
	}

	entropy := windows.DataBlob{
		Size: uint32(len(entropyBytes)),
		Data: &entropyBytes[0],
	}

	var output windows.DataBlob

	if err := windows.CryptUnprotectData(
		&input,
		nil,
		&entropy,
		0,
		nil,
		windows.CRYPTPROTECT_UI_FORBIDDEN,
		&output,
	); err != nil {
		return nil, fmt.Errorf(
			"DPAPI master-key unprotection failed: %w",
			err,
		)
	}

	defer releaseDataBlob(&output)

	if output.Data == nil || output.Size == 0 {
		return nil, errors.New(
			"DPAPI returned empty master-key plaintext",
		)
	}

	return append(
		[]byte(nil),
		unsafe.Slice(output.Data, int(output.Size))...,
	), nil
}
