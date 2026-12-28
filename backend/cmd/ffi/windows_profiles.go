//go:build windows && amd64 && cgo

package main

/*
#include <stdint.h>
#include <stddef.h>
*/
import "C"

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/config"
	"github.com/ashklucy5/finishline/backend/internal/platform/backup"
)

const windowsProfilesDirectory = "finishline-profiles"

var windowsProfilePattern = regexp.MustCompile(
	`^[0-9a-f]{32}$`,
)

type windowsProfileCommand struct {
	Operation      string `json:"operation"`
	Root           string `json:"root"`
	ProfileID      string `json:"profile_id"`
	Archive        string `json:"archive"`
	CredentialKind int    `json:"credential_kind"`
	Credential     []byte `json:"credential"`
	Confirmed      bool   `json:"confirmed"`
}

func windowsProfileDirectory(
	root, profileID string,
) (string, error) {
	if profileID == "default" {
		return root, nil
	}

	if !windowsProfilePattern.MatchString(profileID) {
		return "", errors.New("invalid profile identifier")
	}

	return filepath.Join(
		root,
		windowsProfilesDirectory,
		profileID,
	), nil
}

func windowsActiveMarker(root string) string {
	return filepath.Join(
		root,
		windowsProfilesDirectory,
		"active-profile",
	)
}

func requireWindowsExistingProfile(
	directory string,
) error {
	for _, name := range []string{
		"finishline.db",
		filepath.Join("vault", "vault.metadata.json"),
	} {
		info, err := os.Lstat(
			filepath.Join(directory, name),
		)

		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return errors.New("profile file is invalid")
		}
	}

	return nil
}

func resolveActiveWindowsProfile(
	root string,
) (string, error) {
	path := windowsActiveMarker(root)

	info, err := os.Lstat(path)

	if errors.Is(err, os.ErrNotExist) {
		return root, nil
	}

	if err != nil {
		return "", err
	}

	if !info.Mode().IsRegular() ||
		info.Size() < 1 ||
		info.Size() > 64 {

		return "", errors.New("active profile marker is invalid")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	directory, err := windowsProfileDirectory(
		root,
		string(raw),
	)

	if err != nil {
		return "", err
	}

	if err := requireWindowsExistingProfile(directory); err != nil {
		return "", err
	}

	return directory, nil
}

func acquireWindowsProfileLock(
	root string,
) (windows.Handle, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return windows.InvalidHandle, err
	}

	path, err := windows.UTF16PtrFromString(
		filepath.Join(root, "profile-session.lock"),
	)

	if err != nil {
		return windows.InvalidHandle, err
	}

	return windows.CreateFile(
		path,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		0,
		nil,
		windows.OPEN_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
}

func setActiveWindowsProfile(
	root, profileID string,
) error {
	target, err := windowsProfileDirectory(root, profileID)
	if err != nil {
		return err
	}

	if err := requireWindowsExistingProfile(target); err != nil {
		return err
	}

	parent := filepath.Dir(windowsActiveMarker(root))

	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}

	file, err := os.CreateTemp(parent, ".active-profile-*")
	if err != nil {
		return err
	}

	temporary := file.Name()
	defer os.Remove(temporary)

	if _, err := file.WriteString(profileID); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	source, err := windows.UTF16PtrFromString(temporary)
	if err != nil {
		return err
	}

	destination, err := windows.UTF16PtrFromString(
		windowsActiveMarker(root),
	)
	if err != nil {
		return err
	}

	return windows.MoveFileEx(
		source,
		destination,
		windows.MOVEFILE_REPLACE_EXISTING|
			windows.MOVEFILE_WRITE_THROUGH,
	)
}

func verifyWindowsProfile(
	ctx context.Context,
	directory string,
) error {
	if err := requireWindowsExistingProfile(directory); err != nil {
		return err
	}

	application, err := bootstrap.NewWithOptions(
		ctx,
		config.Options{
			DataDir: directory,
		},
	)

	if err != nil {
		return err
	}

	return application.Close()
}

func restoreWindowsProfile(
	ctx context.Context,
	root string,
	input windowsProfileCommand,
) (string, error) {
	archive, err := normalizeNativeDirectory(input.Archive)
	if err != nil {
		return "", err
	}

	var credential backup.RecoveryCredential

	switch input.CredentialKind {
	case 1:
		credential, err = backup.NewPasswordCredential(
			input.Credential,
		)

	case 2:
		credential, err = backup.NewRecoveryKeyCredential(
			string(input.Credential),
		)

	default:
		return "", backup.ErrInvalidRecoveryCredential
	}

	if err != nil {
		return "", err
	}
	defer credential.Close()

	var randomID [16]byte

	if _, err := rand.Read(randomID[:]); err != nil {
		return "", err
	}

	profileID := hex.EncodeToString(randomID[:])

	target, err := windowsProfileDirectory(
		root,
		profileID,
	)
	if err != nil {
		return "", err
	}

	_, _, err = backup.NewRestoreService().
		RestorePortableAndInstallDPAPI(
			ctx,
			archive,
			target,
			credential,
		)

	if err != nil {
		return "", err
	}

	if err := verifyWindowsProfile(ctx, target); err != nil {
		// Preserve the isolated recovery directory as evidence.
		// Never modify or remove the current profile.
		return "", err
	}

	return profileID, nil
}

// FLManageWindowsProfile is a disconnected-runtime operation.
//
//	0: success
//
// -1: invalid input
// -2: runtime or profile directory is busy
// -3: restore or verification failed
// -4: activation failed
//
//export FLManageWindowsProfile
func FLManageWindowsProfile(
	data *C.uint8_t,
	length C.size_t,
) (status C.int32_t) {
	defer func() {
		if recover() != nil {
			status = -3
		}
	}()

	if data == nil || length == 0 || length > 65536 {
		return -1
	}

	raw := C.GoBytes(
		unsafe.Pointer(data),
		C.int(length),
	)
	defer clear(raw)

	var input windowsProfileCommand

	if err := protocol.DecodeObject(raw, &input); err != nil {
		return -1
	}
	defer clear(input.Credential)

	if !input.Confirmed {
		return -1
	}

	root, err := normalizeNativeDirectory(input.Root)
	if err != nil {
		return -1
	}

	windowsRuntime.mu.Lock()
	defer windowsRuntime.mu.Unlock()

	if windowsRuntime.application != nil {
		return -2
	}

	lock, err := acquireWindowsProfileLock(root)
	if err != nil {
		return -2
	}
	defer windows.CloseHandle(lock)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	profileID := input.ProfileID

	switch input.Operation {
	case "restore":
		profileID, err = restoreWindowsProfile(
			ctx,
			root,
			input,
		)

	case "activate":
		var target string

		target, err = windowsProfileDirectory(
			root,
			profileID,
		)

		if err == nil {
			err = verifyWindowsProfile(ctx, target)
		}

	default:
		return -1
	}

	if err != nil {
		return -3
	}

	if err := ctx.Err(); err != nil {
		return -3
	}

	if err := setActiveWindowsProfile(root, profileID); err != nil {
		return -4
	}

	return 0
}
