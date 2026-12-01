//go:build windows

package backup

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

// RestorePortableAndInstallDPAPI restores an FLBKUP02 archive,
// then installs its recovered keys into the current Windows user's
// DPAPI-protected key stores.
func (s *Service) RestorePortableAndInstallDPAPI(
	ctx context.Context,
	archivePath string,
	targetDataDir string,
	credential RecoveryCredential,
) (Manifest, string, error) {
	result, err := s.RestorePortable(
		ctx,
		archivePath,
		targetDataDir,
		credential,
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
		clearErr := result.Close()
		removeErr := os.RemoveAll(result.DataDir)

		return Manifest{}, "", errors.Join(
			fmt.Errorf(
				"install portable restored keys with Windows DPAPI: %w",
				err,
			),
			clearErr,
			removeErr,
		)
	}

	manifest := result.Manifest
	dataDir := result.DataDir

	if err := result.Close(); err != nil {
		return Manifest{}, "", fmt.Errorf(
			"clear recovered portable backup keys: %w",
			err,
		)
	}

	return manifest, dataDir, nil
}
