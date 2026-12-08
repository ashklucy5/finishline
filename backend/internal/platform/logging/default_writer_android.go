//go:build android

package logging

/*
#cgo LDFLAGS: -llog
#include <android/log.h>
#include <stdlib.h>
*/
import "C"

import (
	"bytes"
	"io"
	"sync"
	"unsafe"
)

const (
	androidLogTag = "FINISHLINE"

	androidLogDebug = 3
	androidLogInfo  = 4
	androidLogWarn  = 5
	androidLogError = 6

	maxPendingAndroidLogBytes = 64 * 1024
)

type androidLogWriter struct {
	mu      sync.Mutex
	pending []byte
}

// defaultWriter sends Go structured logs directly to Android Logcat.
func defaultWriter() io.Writer {
	return &androidLogWriter{}
}

func (w *androidLogWriter) Write(p []byte) (int, error) {
	written := len(p)

	w.mu.Lock()
	defer w.mu.Unlock()

	w.pending = append(w.pending, p...)

	for {
		newline := bytes.IndexByte(w.pending, '\n')
		if newline < 0 {
			break
		}

		line := append([]byte(nil), w.pending[:newline]...)

		remaining := w.pending[newline+1:]
		w.pending = append(w.pending[:0], remaining...)

		w.writeLine(line)
	}

	// Prevent unbounded buffering if a writer supplies a
	// malformed or incomplete log record.
	if len(w.pending) > maxPendingAndroidLogBytes {
		line := append([]byte(nil), w.pending...)
		w.pending = w.pending[:0]
		w.writeLine(line)
	}

	return written, nil
}

func (w *androidLogWriter) writeLine(line []byte) {
	line = bytes.TrimSpace(line)

	if len(line) == 0 {
		return
	}

	priority := androidLogPriority(line)

	tag := C.CString(androidLogTag)
	message := C.CString(string(line))

	C.__android_log_write(
		priority,
		tag,
		message,
	)

	C.free(unsafe.Pointer(tag))
	C.free(unsafe.Pointer(message))
}

func androidLogPriority(line []byte) C.int {
	switch {
	case bytes.Contains(line, []byte(`"level":"ERROR"`)):
		return androidLogError

	case bytes.Contains(line, []byte(`"level":"WARN"`)):
		return androidLogWarn

	case bytes.Contains(line, []byte(`"level":"DEBUG"`)):
		return androidLogDebug

	default:
		return androidLogInfo
	}
}
