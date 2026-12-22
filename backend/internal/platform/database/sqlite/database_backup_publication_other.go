//go:build !android

package sqlite

import "os"

// publishBackupNoReplace publishes a completed backup without
// replacing an existing destination.
//
// The caller remains responsible for temporary-file cleanup.
func publishBackupNoReplace(
	temporaryPath string,
	destination string,
) error {
	return os.Link(temporaryPath, destination)
}
