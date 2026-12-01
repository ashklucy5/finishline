//go:build windows

package security

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var restoredDPAPIInstallMu sync.Mutex

// InstallRestoredKeysDPAPI installs recovered vault and database keys
// into a new Windows profile using the current Windows user's DPAPI.
//
// Existing protected keys are never overwritten.
func InstallRestoredKeysDPAPI(
	ctx context.Context,
	dataDir string,
	masterKey []byte,
	databaseKey []byte,
) error {
	if ctx == nil {
		return errors.New("restore context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if strings.TrimSpace(dataDir) == "" {
		return errors.New("restore data directory is required")
	}

	if len(masterKey) != VaultMasterKeySize {
		return ErrInvalidVaultMasterKeyLength
	}

	if len(databaseKey) != databaseKeySize {
		return errors.New("invalid restored database key length")
	}

	absoluteDir, err := filepath.Abs(dataDir)
	if err != nil {
		return fmt.Errorf("resolve restored profile directory: %w", err)
	}

	databasePath := filepath.Join(
		absoluteDir,
		"finishline.db",
	)

	databaseInfo, err := os.Lstat(databasePath)
	if err != nil {
		return fmt.Errorf("inspect restored database: %w", err)
	}

	if !databaseInfo.Mode().IsRegular() {
		return errors.New("restored database is not a regular file")
	}

	// Authenticate the restored metadata before installing either key.
	metadataStore, err := NewFileVaultMetadataStore(absoluteDir)
	if err != nil {
		return err
	}

	metadataBytes, err := metadataStore.LoadMetadata(ctx)
	if err != nil {
		return fmt.Errorf("load restored vault metadata: %w", err)
	}
	defer clear(metadataBytes)

	if _, err := ParseVaultMetadata(metadataBytes, masterKey); err != nil {
		return fmt.Errorf("authenticate restored vault metadata: %w", err)
	}

	masterStoreInterface, err := NewDPAPIVaultMasterKeyStore(absoluteDir)
	if err != nil {
		return err
	}

	masterStore, ok := masterStoreInterface.(*dpapiVaultMasterKeyStore)
	if !ok {
		return errors.New("unexpected Windows vault master key store")
	}

	providerInterface, err := NewKeyProvider(absoluteDir)
	if err != nil {
		return err
	}

	databaseProvider, ok := providerInterface.(*dpapiKeyProvider)
	if !ok {
		return errors.New("unexpected Windows database key provider")
	}

	restoredDPAPIInstallMu.Lock()
	defer restoredDPAPIInstallMu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	// Check both destinations before installing anything.
	if _, err := os.Lstat(masterStore.path); err == nil {
		return ErrVaultStoreAlreadyExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect protected master key destination: %w", err)
	}

	if _, err := os.Lstat(databaseProvider.path); err == nil {
		return ErrDatabaseKeyAlreadyExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect protected database key destination: %w", err)
	}

	// Install the master key first.
	if err := masterStore.CreateMasterKey(ctx, masterKey); err != nil {
		return fmt.Errorf("install restored DPAPI master key: %w", err)
	}

	masterInstalled := true
	databaseInstalled := false

	rollback := func() error {
		var rollbackErrors []error

		if databaseInstalled {
			if err := removeCreatedDatabaseKey(databaseProvider); err != nil {
				rollbackErrors = append(rollbackErrors, err)
			}
		}

		if masterInstalled {
			if err := removeCreatedMasterKey(masterStore); err != nil {
				rollbackErrors = append(rollbackErrors, err)
			}
		}

		return errors.Join(rollbackErrors...)
	}

	if err := ctx.Err(); err != nil {
		return errors.Join(err, rollback())
	}

	// Protect and publish the database key without overwrite.
	databaseProvider.mu.Lock()

	protectedDatabaseKey, protectErr := protectWithDPAPI(databaseKey)
	if protectErr == nil {
		protectErr = persistDatabaseKeyNoReplace(
			databaseProvider.path,
			protectedDatabaseKey,
		)
	}
	clear(protectedDatabaseKey)

	databaseProvider.mu.Unlock()

	if protectErr != nil {
		return errors.Join(
			fmt.Errorf("install restored DPAPI database key: %w", protectErr),
			rollback(),
		)
	}

	databaseInstalled = true

	if err := ctx.Err(); err != nil {
		return errors.Join(err, rollback())
	}

	// Reopen both protected keys and compare them with the recovered keys.
	loadedMasterKey, err := masterStore.LoadMasterKey(ctx)
	if err != nil {
		return errors.Join(
			fmt.Errorf("verify installed DPAPI master key: %w", err),
			rollback(),
		)
	}

	masterMatches := subtle.ConstantTimeCompare(
		loadedMasterKey,
		masterKey,
	) == 1

	clear(loadedMasterKey)

	if !masterMatches {
		return errors.Join(
			errors.New("installed DPAPI master key verification failed"),
			rollback(),
		)
	}

	databaseProvider.mu.Lock()
	loadedDatabaseKey, err := databaseProvider.load()
	databaseProvider.mu.Unlock()

	if err != nil {
		return errors.Join(
			fmt.Errorf("verify installed DPAPI database key: %w", err),
			rollback(),
		)
	}

	databaseMatches := subtle.ConstantTimeCompare(
		loadedDatabaseKey,
		databaseKey,
	) == 1

	clear(loadedDatabaseKey)

	if !databaseMatches {
		return errors.Join(
			errors.New("installed DPAPI database key verification failed"),
			rollback(),
		)
	}

	// Both protected keys have been installed and verified.
	masterInstalled = false
	databaseInstalled = false

	return nil
}

func persistDatabaseKeyNoReplace(
	destination string,
	protected []byte,
) error {
	directory := filepath.Dir(destination)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("create protected database key directory: %w", err)
	}

	contents := make(
		[]byte,
		0,
		len(protectedKeyHeader)+len(protected),
	)
	defer clear(contents)

	contents = append(contents, []byte(protectedKeyHeader)...)
	contents = append(contents, protected...)

	file, err := os.CreateTemp(directory, ".database-key-restore-*")
	if err != nil {
		return fmt.Errorf("create temporary database key: %w", err)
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

	n, err := file.Write(contents)
	if err != nil {
		return err
	}

	if n != len(contents) {
		return errors.New("short write while installing database key")
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}
	closed = true

	if err := os.Link(temporaryPath, destination); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrDatabaseKeyAlreadyExists
		}

		return fmt.Errorf("publish protected database key: %w", err)
	}

	return nil
}

func removeCreatedDatabaseKey(
	provider *dpapiKeyProvider,
) error {
	provider.mu.Lock()
	defer provider.mu.Unlock()

	if err := os.Remove(provider.path); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("rollback restored database key: %w", err)
	}

	return nil
}

func removeCreatedMasterKey(
	store *dpapiVaultMasterKeyStore,
) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	if err := os.Remove(store.path); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("rollback restored master key: %w", err)
	}

	return nil
}
