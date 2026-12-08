//go:build windows

package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ashklucy5/finishline/backend/internal/platform/security"
)

func openPlatformVaultSession(
	ctx context.Context,
	dataDir string,
	databasePath string,
	databaseExisted bool,
) (*security.VaultSession, error) {
	masterStore, err := security.NewDPAPIVaultMasterKeyStore(dataDir)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize DPAPI vault master-key store: %w",
			err,
		)
	}

	metadataStore, err := security.NewFileVaultMetadataStore(dataDir)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize vault metadata store: %w",
			err,
		)
	}

	masterKey, masterErr := masterStore.LoadMasterKey(ctx)
	clear(masterKey)

	metadata, metadataErr := metadataStore.LoadMetadata(ctx)
	clear(metadata)

	if databaseExisted && (masterErr != nil || metadataErr != nil) {
		return nil, fmt.Errorf(
			"refusing to initialize an attachment vault beside existing database %s: protected master-key error=%v; vault metadata error=%v",
			databasePath,
			masterErr,
			metadataErr,
		)
	}

	if !databaseExisted && (masterErr != nil || metadataErr != nil) {
		if err := requireEmptyAttachmentDirectory(
			filepath.Join(dataDir, "attachments"),
		); err != nil {
			return nil, fmt.Errorf("attachment vault preflight: %w", err)
		}
	}

	manager, err := security.NewVaultManager(masterStore, metadataStore)
	if err != nil {
		return nil, fmt.Errorf("construct vault manager: %w", err)
	}

	session, err := manager.Open(ctx)
	if err != nil {
		return nil, fmt.Errorf("open or initialize vault: %w", err)
	}

	return session, nil
}

func requireEmptyAttachmentDirectory(directory string) error {
	entries, err := os.ReadDir(directory)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if len(entries) != 0 {
		return errors.New(
			"encrypted attachment files exist but the vault keys are missing",
		)
	}

	return nil
}
