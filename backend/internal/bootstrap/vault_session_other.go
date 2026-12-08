//go:build !windows && !android

package bootstrap

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

func openPlatformVaultSession(
	ctx context.Context,
	dataDir string,
	databasePath string,
	databaseExisted bool,
) (*security.VaultSession, error) {
	return nil, nil
}
