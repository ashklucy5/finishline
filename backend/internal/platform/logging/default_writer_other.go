//go:build !android

package logging

import (
	"io"
	"os"
)

// defaultWriter preserves the existing standard-output behavior
// on Windows and all non-Android platforms.
func defaultWriter() io.Writer {
	return os.Stdout
}
