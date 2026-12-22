//go:build windows && amd64 && cgo

package main

/*
#include <stdint.h>
#include <stddef.h>
*/
import "C"

import (
	"context"
	"sync"
	"time"
	"unsafe"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
)

var windowsRuntime struct {
	mu          sync.Mutex
	application *app.Application
	directory   string
}

// FLInitializeWindows initializes the DPAPI-backed Windows runtime.
//
// Return status:
//
//	 0: initialized or already initialized for the same directory.
//	-1: invalid directory.
//	-2: a different runtime directory is already active.
//	-3: application bootstrap failed.
//	-4: dispatcher or background service initialization failed.
//
//export FLInitializeWindows
func FLInitializeWindows(
	dataDir *C.uint8_t,
	dataDirLength C.size_t,
) C.int32_t {
	if dataDir == nil ||
		dataDirLength == 0 ||
		uint64(dataDirLength) > maxNativeDirectoryBytes {
		return -1
	}

	raw := C.GoBytes(
		unsafe.Pointer(dataDir),
		C.int(dataDirLength),
	)

	defer clear(raw)

	directory, err := normalizeNativeDirectory(string(raw))
	if err != nil {
		return -1
	}

	windowsRuntime.mu.Lock()
	defer windowsRuntime.mu.Unlock()

	if windowsRuntime.application != nil {
		if windowsRuntime.directory != directory {
			return -2
		}

		return 0
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)

	defer cancel()

	application, err := bootstrap.NewWithOptions(
		ctx,
		config.Options{
			DataDir: directory,
		},
	)

	if err != nil {
		return -3
	}

	if err := application.StartBackgroundServices(
		context.Background(),
	); err != nil {
		_ = application.Close()

		return -4
	}

	if err := installForegroundDispatcher(application); err != nil {
		_ = application.Close()

		return -4
	}

	windowsRuntime.application = application
	windowsRuntime.directory = directory

	return 0
}

// FLShutdown drains the dispatcher and stops the Windows runtime.
//
//export FLShutdown
func FLShutdown() C.int32_t {
	windowsRuntime.mu.Lock()
	defer windowsRuntime.mu.Unlock()

	closeForegroundDispatcher()

	if windowsRuntime.application == nil {
		return 0
	}

	err := windowsRuntime.application.Close()

	windowsRuntime.application = nil
	windowsRuntime.directory = ""

	if err != nil {
		return -1
	}

	return 0
}
