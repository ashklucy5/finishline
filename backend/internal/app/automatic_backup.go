package app

import (
	"context"
	"errors"
	"time"
)

type AutomaticBackupService interface {
	RunIfDue(context.Context) (bool, error)
	Close() error
}

func (a *Application) SetAutomaticBackup(
	service AutomaticBackupService,
) error {
	if a == nil || service == nil {
		return errors.New(
			"automatic backup service is required",
		)
	}

	a.backgroundMu.Lock()
	defer a.backgroundMu.Unlock()

	if a.backgroundClosed ||
		a.backgroundStarted ||
		a.automaticBackup != nil {

		return errors.New(
			"automatic backup service cannot be installed",
		)
	}

	a.automaticBackup = service

	return nil
}

// RunAutomaticBackupOnce is a bounded application-level
// entry point for native platform background workers.
func (a *Application) RunAutomaticBackupOnce(
	ctx context.Context,
) (bool, error) {
	if a == nil || ctx == nil {
		return false, errors.New(
			"application and backup context are required",
		)
	}

	a.backgroundMu.Lock()

	service := a.automaticBackup
	closed := a.backgroundClosed

	a.backgroundMu.Unlock()

	if closed {
		return false, errors.New(
			"application is closing",
		)
	}

	if service == nil {
		return false, errors.New(
			"automatic backup service is unavailable",
		)
	}

	return service.RunIfDue(ctx)
}

func (a *Application) runAutomaticBackups(
	ctx context.Context,
) {
	a.backgroundMu.Lock()

	configured := a.automaticBackup != nil

	a.backgroundMu.Unlock()

	if !configured {
		return
	}

	ticker := time.NewTicker(
		time.Hour,
	)
	defer ticker.Stop()

	for {
		if ctx.Err() != nil {
			return
		}

		work, cancel := context.WithTimeout(
			ctx,
			10*time.Minute,
		)

		created, err := a.RunAutomaticBackupOnce(
			work,
		)

		cancel()

		if err != nil {
			if ctx.Err() == nil {
				// Do not expose backup paths, decrypted
				// content, key material or archive details.
				a.logger.Warn(
					"Automatic local backup attempt failed",
				)
			}
		} else if created {
			a.logger.Info(
				"Verified automatic local backup created",
			)
		}

		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
		}
	}
}
