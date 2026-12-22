//go:build android

package sqlite

/*
#include <errno.h>
#include <fcntl.h>
#include <linux/fs.h>
#include <stdlib.h>
#include <sys/syscall.h>
#include <unistd.h>

static int finishline_rename_backup_noreplace(
	const char *source,
	const char *destination
) {
	if (syscall(
		SYS_renameat2,
		AT_FDCWD,
		source,
		AT_FDCWD,
		destination,
		RENAME_NOREPLACE
	) == 0) {
		return 0;
	}

	return errno;
}
*/
import "C"

import (
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// publishBackupNoReplace atomically publishes an encrypted backup
// without creating a hard link or replacing an existing file.
//
// Android SELinux can prohibit hard-link creation in application
// storage. The kernel's no-replace rename operation preserves the
// publication guarantee without requiring additional permissions.
//
// Unsupported kernels and filesystems fail closed.
func publishBackupNoReplace(
	temporaryPath string,
	destination string,
) error {
	if strings.IndexByte(temporaryPath, 0) >= 0 ||
		strings.IndexByte(destination, 0) >= 0 {
		return os.ErrInvalid
	}

	sourcePath := C.CString(temporaryPath)
	defer C.free(unsafe.Pointer(sourcePath))

	destinationPath := C.CString(destination)
	defer C.free(unsafe.Pointer(destinationPath))

	status := C.finishline_rename_backup_noreplace(
		sourcePath,
		destinationPath,
	)

	if status == 0 {
		return nil
	}

	return &os.LinkError{
		Op:  "renameat2",
		Old: temporaryPath,
		New: destination,
		Err: syscall.Errno(status),
	}
}
