package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
)

const startupDatabaseRollbackTimeout = 2 * time.Minute

func rollbackStartupDatabase(
	recoveryPoint *migrator.RecoveryPoint,
	cause error,
) error {
	if cause == nil {
		cause = errors.New("startup database initialization failed")
	}
	if recoveryPoint == nil {
		return cause
	}

	rollbackContext, cancel := context.WithTimeout(
		context.Background(),
		startupDatabaseRollbackTimeout,
	)
	defer cancel()

	if err := recoveryPoint.Rollback(rollbackContext); err != nil {
		return errors.Join(
			cause,
			fmt.Errorf(
				"automatic database rollback failed; verified recovery snapshot remains at %q: %w",
				recoveryPoint.BackupPath(),
				err,
			),
		)
	}

	return fmt.Errorf(
		"%w; database restored to its pre-startup state from %q",
		cause,
		recoveryPoint.BackupPath(),
	)
}
