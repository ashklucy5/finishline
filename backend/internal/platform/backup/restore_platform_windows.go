//go:build windows

package backup

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

// RestoreAndInstallDPAPI restores a backup and installs its recovered
// keys into the current Windows user's DPAPI-protected stores.
//
// The target profile is removed if platform key installation fails.
// On success, the returned manifest and directory contain no raw keys.
func (s *Service) RestoreAndInstallDPAPI(
	ctx context.Context,
	archivePath string,
	targetDataDir string,
	backupKey []byte,
) (Manifest, string, error) {
	result, err := s.Restore(
		ctx,
		archivePath,
		targetDataDir,
		backupKey,
	)
	if err != nil {
		return Manifest{}, "", err
	}

	if err := security.InstallRestoredKeysDPAPI(
		ctx,
		result.DataDir,
		result.MasterKey,
		result.DatabaseKey,
	); err != nil {
		closeErr := result.Close()
		removeErr := os.RemoveAll(result.DataDir)

		return Manifest{}, "", errors.Join(
			fmt.Errorf("install restored Windows DPAPI keys: %w", err),
			closeErr,
			removeErr,
		)
	}

	manifest := result.Manifest
	dataDir := result.DataDir

	if err := result.Close(); err != nil {
		return Manifest{}, "", fmt.Errorf(
			"clear restored in-memory keys: %w",
			err,
		)
	}

	return manifest, dataDir, nil
}
