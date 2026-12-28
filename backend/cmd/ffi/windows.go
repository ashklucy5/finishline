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

	"golang.org/x/sys/windows"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
)

var windowsRuntime struct {
	mu          sync.Mutex
	application *app.Application
	directory   string
	profileLock windows.Handle
}

// FLInitializeWindows initializes the DPAPI-backed runtime.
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

	root, err := normalizeNativeDirectory(string(raw))
	if err != nil {
		return -1
	}

	windowsRuntime.mu.Lock()
	defer windowsRuntime.mu.Unlock()

	if windowsRuntime.application != nil {
		if windowsRuntime.directory != root {
			return -2
		}

		return 0
	}

	lock, err := acquireWindowsProfileLock(root)
	if err != nil {
		return -2
	}

	initialized := false

	defer func() {
		if !initialized {
			_ = windows.CloseHandle(lock)
		}
	}()

	directory, err := resolveActiveWindowsProfile(root)
	if err != nil {
		return -3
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
	windowsRuntime.directory = root
	windowsRuntime.profileLock = lock

	initialized = true

	return 0
}

// FLShutdown drains the dispatcher and stops the runtime.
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
	lockErr := windows.CloseHandle(
		windowsRuntime.profileLock,
	)

	windowsRuntime.application = nil
	windowsRuntime.directory = ""
	windowsRuntime.profileLock = 0

	if err != nil || lockErr != nil {
		return -1
	}

	return 0
}
