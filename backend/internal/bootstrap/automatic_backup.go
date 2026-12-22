package bootstrap

import (
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/platform/backup"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
)

func installAutomaticBackup(
	application *app.Application,
	database *sqlite.Database,
	dataDir string,
	vaultSession *security.VaultSession,
	databaseKey []byte,
) error {
	if vaultSession == nil {
		// Automatic backup requires an unlocked vault.
		return nil
	}

	service, err := backup.NewAutomaticService(
		database,
		dataDir,
		vaultSession,
		databaseKey,
		clock.SystemClock{},
	)
	if err != nil {
		return err
	}

	if err := application.SetAutomaticBackup(
		service,
	); err != nil {
		return errors.Join(
			err,
			service.Close(),
		)
	}

	return nil
}
