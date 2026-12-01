//go:build windows

package security

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	databaseKeySize    = 32
	protectedKeyHeader = "FLDPAPI1"
	dpapiEntropy       = "com.finishline.database-key.v1"
)

type dpapiKeyProvider struct {
	path string
	mu   sync.Mutex
}

func NewKeyProvider(dataDir string) (KeyProvider, error) {
	dataDir = strings.TrimSpace(dataDir)

	if dataDir == "" {
		return nil, errors.New(
			"application data directory is required",
		)
	}

	return &dpapiKeyProvider{
		path: filepath.Join(
			dataDir,
			"keys",
			"database.key.dpapi",
		),
	}, nil
}

func (p *dpapiKeyProvider) LoadOrCreate(
	ctx context.Context,
	databasePath string,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	key, err := p.load()
	if err == nil {
		return key, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf(
			"load protected database key: %w",
			err,
		)
	}

	// Never generate a replacement key for an existing database.
	if _, err := os.Stat(databasePath); err == nil {
		return nil, fmt.Errorf(
			"%w: database exists but its protected key does not",
			ErrDatabaseKeyMissing,
		)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf(
			"inspect database file: %w",
			err,
		)
	}

	key = make([]byte, databaseKeySize)

	if _, err := rand.Read(key); err != nil {
		clear(key)

		return nil, fmt.Errorf(
			"generate database encryption key: %w",
			err,
		)
	}

	protected, err := protectWithDPAPI(key)
	if err != nil {
		clear(key)

		return nil, err
	}

	if err := ctx.Err(); err != nil {
		clear(key)
		return nil, err
	}

	if err := p.persist(protected); err != nil {
		// Another application instance may have created the key.
		existing, loadErr := p.load()

		if loadErr == nil {
			clear(key)
			return existing, nil
		}

		clear(key)

		return nil, fmt.Errorf(
			"persist protected database key: %w",
			err,
		)
	}

	return key, nil
}

func (p *dpapiKeyProvider) load() ([]byte, error) {
	contents, err := os.ReadFile(p.path)
	if err != nil {
		return nil, err
	}

	if len(contents) <= len(protectedKeyHeader) ||
		string(contents[:len(protectedKeyHeader)]) != protectedKeyHeader {
		return nil, errors.New(
			"invalid protected database key file",
		)
	}

	key, err := unprotectWithDPAPI(
		contents[len(protectedKeyHeader):],
	)
	if err != nil {
		return nil, fmt.Errorf(
			"unprotect database key: %w",
			err,
		)
	}

	if len(key) != databaseKeySize {
		clear(key)

		return nil, errors.New(
			"invalid database encryption key length",
		)
	}

	return key, nil
}

func (p *dpapiKeyProvider) persist(
	protected []byte,
) error {
	directory := filepath.Dir(p.path)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf(
			"create protected key directory: %w",
			err,
		)
	}

	file, err := os.CreateTemp(
		directory,
		".database-key-*",
	)
	if err != nil {
		return fmt.Errorf(
			"create temporary key file: %w",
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
		return err
	}

	contents := append(
		[]byte(protectedKeyHeader),
		protected...,
	)

	if _, err := file.Write(contents); err != nil {
		return fmt.Errorf(
			"write protected key: %w",
			err,
		)
	}

	if err := file.Sync(); err != nil {
		return fmt.Errorf(
			"sync protected key: %w",
			err,
		)
	}

	if err := file.Close(); err != nil {
		return err
	}

	closed = true

	if err := os.Rename(temporaryPath, p.path); err != nil {
		return fmt.Errorf(
			"install protected key: %w",
			err,
		)
	}

	return nil
}

func protectWithDPAPI(plaintext []byte) ([]byte, error) {
	entropyBytes := []byte(dpapiEntropy)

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
			"Windows DPAPI protection failed: %w",
			err,
		)
	}

	defer releaseDataBlob(&output)

	if output.Data == nil || output.Size == 0 {
		return nil, errors.New(
			"Windows DPAPI returned empty protected data",
		)
	}

	return append(
		[]byte(nil),
		unsafe.Slice(output.Data, int(output.Size))...,
	), nil
}

func unprotectWithDPAPI(
	ciphertext []byte,
) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, errors.New(
			"protected database key is empty",
		)
	}

	entropyBytes := []byte(dpapiEntropy)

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
			"Windows DPAPI unprotection failed: %w",
			err,
		)
	}

	defer releaseDataBlob(&output)

	if output.Data == nil || output.Size == 0 {
		return nil, errors.New(
			"Windows DPAPI returned empty plaintext",
		)
	}

	return append(
		[]byte(nil),
		unsafe.Slice(output.Data, int(output.Size))...,
	), nil
}

func releaseDataBlob(blob *windows.DataBlob) {
	if blob == nil || blob.Data == nil {
		return
	}

	clear(
		unsafe.Slice(blob.Data, int(blob.Size)),
	)

	_, _ = windows.LocalFree(
		windows.Handle(
			uintptr(unsafe.Pointer(blob.Data)),
		),
	)

	blob.Data = nil
	blob.Size = 0
}
