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

const recurrenceWorkerTimeout = 7 * time.Minute

var androidRuntime struct {
	mu sync.Mutex

	application         *app.Application
	databaseKeyProvider *security.InMemoryKeyProvider
	vaultSession        *security.VaultSession

	foregroundActive bool
	workerLeases     int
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

func initializeAndroidRuntime(
	directory string,
	masterKeyBytes []byte,
	databaseKeyBytes []byte,
	worker bool,
) C.int32_t {
	androidRuntime.mu.Lock()
	defer androidRuntime.mu.Unlock()

	if androidRuntime.application != nil {
		if worker {
			androidRuntime.workerLeases++
			return 0
		}

		androidRuntime.foregroundActive = true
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

	vaultSession, err := security.OpenVaultWithMasterKey(
		ctx,
		masterKeyBytes,
		metadataStore,
	)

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

	// IMPORTANT:
	// Pass the already-unlocked Android Keystore-backed vault session.
	// Do not ask bootstrap to open a second platform vault session.
	application, err := bootstrap.NewWithOptionsAndKeyProviderAndVaultSession(
		ctx,
		config.Options{
			DataDir: directory,
		},
		databaseProvider,
		vaultSession,
	)
	if err != nil {
		_ = vaultSession.Close()
		_ = databaseProvider.Close()
		return -6
	}

	// Android background recurrence belongs exclusively to WorkManager.
	// Do not start the in-process recurrence scheduler here.

	androidRuntime.application = application
	androidRuntime.databaseKeyProvider = databaseProvider
	androidRuntime.vaultSession = vaultSession
	androidRuntime.foregroundActive = !worker
	androidRuntime.workerLeases = 0

	if worker {
		androidRuntime.workerLeases = 1
	}

	return 0
}

func initializeAndroidRuntimeFromC(
	dataDir *C.char,
	masterKey *C.uint8_t,
	masterKeyLen C.size_t,
	databaseKey *C.uint8_t,
	databaseKeyLen C.size_t,
	worker bool,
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

	return initializeAndroidRuntime(
		directory,
		masterKeyBytes,
		databaseKeyBytes,
		worker,
	)
}

// FLInitialize initializes or acquires the foreground Android runtime.
//
//export FLInitialize
func FLInitialize(
	dataDir *C.char,
	masterKey *C.uint8_t,
	masterKeyLen C.size_t,
	databaseKey *C.uint8_t,
	databaseKeyLen C.size_t,
) C.int32_t {
	return initializeAndroidRuntimeFromC(
		dataDir,
		masterKey,
		masterKeyLen,
		databaseKey,
		databaseKeyLen,
		false,
	)
}

// FLInitializeForWorker opens or leases the runtime for WorkManager.
//
//export FLInitializeForWorker
func FLInitializeForWorker(
	dataDir *C.char,
	masterKey *C.uint8_t,
	masterKeyLen C.size_t,
	databaseKey *C.uint8_t,
	databaseKeyLen C.size_t,
) C.int32_t {
	return initializeAndroidRuntimeFromC(
		dataDir,
		masterKey,
		masterKeyLen,
		databaseKey,
		databaseKeyLen,
		true,
	)
}

// FLRunRecurrenceOnce executes one bounded recurrence cycle.
//
//export FLRunRecurrenceOnce
func FLRunRecurrenceOnce() C.int32_t {
	androidRuntime.mu.Lock()
	defer androidRuntime.mu.Unlock()

	if androidRuntime.application == nil ||
		androidRuntime.workerLeases <= 0 {
		return -1
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		recurrenceWorkerTimeout,
	)
	defer cancel()

	generated, err := androidRuntime.application.RunRecurrenceOnce(ctx)
	if err != nil || generated < 0 {
		return -2
	}

	return C.int32_t(generated)
}

func closeAndroidRuntimeLocked() C.int32_t {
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

	androidRuntime.foregroundActive = false
	androidRuntime.workerLeases = 0

	if closeErr != nil {
		return -1
	}

	return 0
}

// FLShutdown releases the foreground application's runtime lease.
//
//export FLShutdown
func FLShutdown() C.int32_t {
	androidRuntime.mu.Lock()
	defer androidRuntime.mu.Unlock()

	if androidRuntime.application == nil {
		return 0
	}

	androidRuntime.foregroundActive = false

	if androidRuntime.workerLeases > 0 {
		return 0
	}

	return closeAndroidRuntimeLocked()
}

// FLShutdownForWorker releases one WorkManager worker lease.
//
//export FLShutdownForWorker
func FLShutdownForWorker() C.int32_t {
	androidRuntime.mu.Lock()
	defer androidRuntime.mu.Unlock()

	if androidRuntime.application == nil ||
		androidRuntime.workerLeases <= 0 {
		return -1
	}

	androidRuntime.workerLeases--

	if androidRuntime.foregroundActive ||
		androidRuntime.workerLeases > 0 {
		return 0
	}

	return closeAndroidRuntimeLocked()
}
