//go:build android && cgo && (arm64 || amd64)

package main

/*
#include <stdint.h>
#include <stddef.h>
*/
import "C"

import (
	"context"
	"strings"
	"time"
	"unsafe"

	"github.com/ashklucy5/finishline/backend/internal/platform/backup"
)

// FLRestorePortable decrypts and restores a portable FLBKUP02 archive.
//
// credentialKind:
// 1 = password
// 2 = recovery key
//
// On success, the recovered keys are copied into caller-owned
// native output buffers.
//
//export FLRestorePortable
func FLRestorePortable(
	archivePath *C.char,
	targetDataDir *C.char,
	credentialKind C.uint8_t,
	credential *C.uint8_t,
	credentialLen C.size_t,
	masterKeyOut *C.uint8_t,
	databaseKeyOut *C.uint8_t,
) C.int32_t {
	if masterKeyOut == nil || databaseKeyOut == nil {
		return -1
	}

	masterOutput := unsafe.Slice(
		(*byte)(unsafe.Pointer(masterKeyOut)),
		32,
	)

	databaseOutput := unsafe.Slice(
		(*byte)(unsafe.Pointer(databaseKeyOut)),
		32,
	)

	clear(masterOutput)
	clear(databaseOutput)

	if archivePath == nil ||
		targetDataDir == nil ||
		credential == nil {
		return -1
	}

	if credentialLen == 0 || credentialLen > 1024 {
		return -1
	}

	archive := strings.TrimSpace(C.GoString(archivePath))
	target := strings.TrimSpace(C.GoString(targetDataDir))

	if archive == "" || target == "" {
		return -1
	}

	secret := C.GoBytes(
		unsafe.Pointer(credential),
		C.int(credentialLen),
	)
	defer clear(secret)

	var recoveryCredential backup.RecoveryCredential
	var err error

	switch backup.CredentialKind(credentialKind) {
	case backup.CredentialPassword:
		recoveryCredential, err =
			backup.NewPasswordCredential(secret)

	case backup.CredentialRecoveryKey:
		recoveryCredential, err =
			backup.NewRecoveryKeyCredential(string(secret))

	default:
		return -2
	}

	if err != nil {
		return -2
	}

	defer recoveryCredential.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	result, err := backup.NewRestoreService().RestorePortable(
		ctx,
		archive,
		target,
		recoveryCredential,
	)
	if err != nil {
		return -3
	}
	defer result.Close()

	if len(result.MasterKey) != 32 ||
		len(result.DatabaseKey) != 32 {
		return -4
	}

	copy(masterOutput, result.MasterKey)
	copy(databaseOutput, result.DatabaseKey)

	return 0
}
