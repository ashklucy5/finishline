//go:build android && cgo && (arm64 || amd64)

package main

/*
#include <stdint.h>
#include <stddef.h>
*/
import "C"

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

var androidRuntime struct {
	mu sync.Mutex

	application         *app.Application
	databaseKeyProvider *security.InMemoryKeyProvider
	vaultSession        *security.VaultSession
}

func androidDatabaseStateExists(directory string) bool {
	for _, name := range []string{
		"finishline.db",
		"finishline.db-wal",
		"finishline.db-shm",
	} {
		_, err := os.Stat(filepath.Join(directory, name))

		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return true
		}
	}

	return false
}

// FLInitialize receives keys already protected by Android Keystore.
//
//export FLInitialize
func FLInitialize(
	dataDir *C.char,
	masterKey *C.uint8_t,
	masterKeyLen C.size_t,
	databaseKey *C.uint8_t,
	databaseKeyLen C.size_t,
) C.int32_t {
	if dataDir == nil || masterKey == nil || databaseKey == nil {
		return -1
	}

	if uint64(masterKeyLen) != security.VaultMasterKeySize ||
		uint64(databaseKeyLen) != security.VaultMasterKeySize {
		return -1
	}

	directory := strings.TrimSpace(C.GoString(dataDir))
	if directory == "" {
		return -1
	}

	masterKeyBytes := C.GoBytes(
		unsafe.Pointer(masterKey),
		C.int(masterKeyLen),
	)
	defer clear(masterKeyBytes)

	databaseKeyBytes := C.GoBytes(
		unsafe.Pointer(databaseKey),
		C.int(databaseKeyLen),
	)
	defer clear(databaseKeyBytes)

	androidRuntime.mu.Lock()
	defer androidRuntime.mu.Unlock()

	if androidRuntime.application != nil {
		return 0
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	databaseProvider, err := security.NewInMemoryKeyProvider(
		databaseKeyBytes,
	)
	if err != nil {
		return -2
	}

	metadataStore, err := security.NewFileVaultMetadataStore(directory)
	if err != nil {
		_ = databaseProvider.Close()
		return -3
	}

	// First attempt to open an existing vault.
	vaultSession, err := security.OpenVaultWithMasterKey(
		ctx,
		masterKeyBytes,
		metadataStore,
	)

	// Missing metadata is only acceptable when no database state
	// exists. Never silently initialize a replacement vault for
	// an existing database.
	if errors.Is(err, security.ErrVaultStoreNotFound) {
		if androidDatabaseStateExists(directory) {
			_ = databaseProvider.Close()
			return -4
		}

		vaultSession, err = security.InitializeVaultWithMasterKey(
			ctx,
			masterKeyBytes,
			metadataStore,
		)
	}

	if err != nil {
		_ = databaseProvider.Close()
		return -5
	}

	application, err := bootstrap.NewWithOptionsAndKeyProvider(
		ctx,
		config.Options{
			DataDir: directory,
		},
		databaseProvider,
	)
	if err != nil {
		_ = vaultSession.Close()
		_ = databaseProvider.Close()
		return -6
	}

	androidRuntime.application = application
	androidRuntime.databaseKeyProvider = databaseProvider
	androidRuntime.vaultSession = vaultSession

	return 0
}

// FLShutdown closes the application and clears in-memory keys.
//
//export FLShutdown
func FLShutdown() C.int32_t {
	androidRuntime.mu.Lock()
	defer androidRuntime.mu.Unlock()

	var closeErr error

	if androidRuntime.application != nil {
		closeErr = errors.Join(
			closeErr,
			androidRuntime.application.Close(),
		)
		androidRuntime.application = nil
	}

	if androidRuntime.databaseKeyProvider != nil {
		closeErr = errors.Join(
			closeErr,
			androidRuntime.databaseKeyProvider.Close(),
		)
		androidRuntime.databaseKeyProvider = nil
	}

	if androidRuntime.vaultSession != nil {
		closeErr = errors.Join(
			closeErr,
			androidRuntime.vaultSession.Close(),
		)
		androidRuntime.vaultSession = nil
	}

	if closeErr != nil {
		return -1
	}

	return 0
}
