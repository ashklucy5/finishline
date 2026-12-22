//go:build cgo && ((windows && amd64) || (android && (arm64 || amd64)))

package main

/*
#include <stdint.h>
#include <stddef.h>

void *fl_buffer_allocate(size_t length);
void fl_buffer_release(void *data);
*/
import "C"

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/dispatcher"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
)

const maxNativeDirectoryBytes = 32768

var foregroundBridge struct {
	mu         sync.RWMutex
	dispatcher *dispatcher.Dispatcher
}

func normalizeNativeDirectory(value string) (string, error) {
	if value == "" ||
		len(value) > maxNativeDirectoryBytes ||
		!utf8.ValidString(value) ||
		strings.ContainsRune(value, 0) ||
		strings.TrimSpace(value) != value ||
		!filepath.IsAbs(value) {
		return "", errors.New(
			"invalid native data directory",
		)
	}

	directory, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}

	return filepath.Clean(directory), nil
}

func installForegroundDispatcher(
	application *app.Application,
) error {
	d, err := dispatcher.NewApplication(application)
	if err != nil {
		return err
	}

	foregroundBridge.mu.Lock()
	defer foregroundBridge.mu.Unlock()

	if foregroundBridge.dispatcher != nil {
		d.Close()

		return errors.New(
			"foreground dispatcher is already installed",
		)
	}

	foregroundBridge.dispatcher = d

	return nil
}

func currentForegroundDispatcher() *dispatcher.Dispatcher {
	foregroundBridge.mu.RLock()
	defer foregroundBridge.mu.RUnlock()

	return foregroundBridge.dispatcher
}

func closeForegroundDispatcher() {
	foregroundBridge.mu.Lock()

	d := foregroundBridge.dispatcher
	foregroundBridge.dispatcher = nil

	foregroundBridge.mu.Unlock()

	if d != nil {
		d.Close()
	}
}

func dispatchNativeRequest(raw []byte) []byte {
	d := currentForegroundDispatcher()

	if d != nil {
		return d.Dispatch(
			context.Background(),
			raw,
		)
	}

	request, failure := protocol.DecodeRequest(raw)

	if failure != "" {
		return protocol.Failure(
			request.RequestID,
			failure,
		)
	}

	return protocol.Failure(
		request.RequestID,
		protocol.CodeUnavailable,
	)
}

// FLCall executes one synchronous JSON request.
//
// Return status:
//
//	 0: response buffer available; inspect JSON "ok".
//	-1: invalid native arguments.
//	-2: native response allocation failed.
//	-3: unexpected native bridge failure.
//
//export FLCall
func FLCall(
	input *C.uint8_t,
	inputLength C.size_t,
	output **C.uint8_t,
	outputLength *C.size_t,
) (status C.int32_t) {
	if output != nil {
		*output = nil
	}

	if outputLength != nil {
		*outputLength = 0
	}

	if output == nil || outputLength == nil {
		return -1
	}

	if input == nil && inputLength != 0 {
		return -1
	}

	var allocation unsafe.Pointer

	defer func() {
		if recover() != nil {
			if allocation != nil {
				C.fl_buffer_release(allocation)
			}

			*output = nil
			*outputLength = 0
			status = -3
		}
	}()

	var response []byte

	if uint64(inputLength) > protocol.MaxRequestBytes {
		response = protocol.Failure(
			"",
			protocol.CodeRequestTooLarge,
		)
	} else {
		var raw []byte

		if inputLength != 0 {
			raw = C.GoBytes(
				unsafe.Pointer(input),
				C.int(inputLength),
			)
		}

		defer clear(raw)

		response = dispatchNativeRequest(raw)
	}

	defer clear(response)

	if len(response) == 0 ||
		len(response) > protocol.MaxResponseBytes {
		return -3
	}

	allocation = C.fl_buffer_allocate(
		C.size_t(len(response)),
	)

	if allocation == nil {
		return -2
	}

	nativeBytes := unsafe.Slice(
		(*byte)(allocation),
		len(response),
	)

	copy(nativeBytes, response)

	*output = (*C.uint8_t)(allocation)
	*outputLength = C.size_t(len(response))

	// Ownership has transferred to the native caller.
	allocation = nil

	return 0
}

// FLFree releases one response buffer returned by FLCall.
//
// The caller must never pass a Go-managed pointer, a foreign
// allocation or an already-freed pointer.
//
//export FLFree
func FLFree(buffer *C.uint8_t) {
	C.fl_buffer_release(
		unsafe.Pointer(buffer),
	)
}

// FLCancel requests cancellation of an active synchronous request.
//
// Return status:
//
//	 1: active request found and cancellation requested.
//	 0: request not active or runtime unavailable.
//	-1: invalid request identifier.
//
//export FLCancel
func FLCancel(
	requestID *C.uint8_t,
	requestIDLength C.size_t,
) C.int32_t {
	if requestID == nil ||
		requestIDLength == 0 ||
		uint64(requestIDLength) > protocol.MaxRequestIDLength {
		return -1
	}

	raw := C.GoBytes(
		unsafe.Pointer(requestID),
		C.int(requestIDLength),
	)

	defer clear(raw)

	key := string(raw)

	if !protocol.ValidRequestID(key) {
		return -1
	}

	d := currentForegroundDispatcher()

	if d != nil && d.Cancel(key) {
		return 1
	}

	return 0
}
