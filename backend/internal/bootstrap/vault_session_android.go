//go:build android

package bootstrap

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

func openPlatformVaultSession(
	ctx context.Context,
	dataDir string,
	databasePath string,
	databaseExisted bool,
) (*security.VaultSession, error) {
	return nil, errors.New(
		"Android host must provide its Android Keystore-backed vault session",
	)
}
