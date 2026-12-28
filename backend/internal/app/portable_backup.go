package app

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/platform/backup"
)

type portableBackupService interface {
	ExportPortable(
		context.Context,
		[]byte,
	) (backup.PortableExport, error)

	DiscardPortableExport(
		context.Context,
		string,
	) error
}

var ErrPortableBackupUnavailable = errors.New(
	"portable backup service is unavailable",
)

func (a *Application) portableBackups() (
	portableBackupService,
	error,
) {
	if a == nil {
		return nil, ErrPortableBackupUnavailable
	}

	a.backgroundMu.Lock()
	defer a.backgroundMu.Unlock()

	if a.backgroundClosed {
		return nil, ErrPortableBackupUnavailable
	}

	service, ok := a.automaticBackup.(portableBackupService)

	if !ok || service == nil {
		return nil, ErrPortableBackupUnavailable
	}

	return service, nil
}

func (a *Application) ExportPortableBackup(
	ctx context.Context,
	password []byte,
) (backup.PortableExport, error) {
	service, err := a.portableBackups()
	if err != nil {
		return backup.PortableExport{}, err
	}

	return service.ExportPortable(ctx, password)
}

func (a *Application) DiscardPortableBackup(
	ctx context.Context,
	exportID string,
) error {
	service, err := a.portableBackups()
	if err != nil {
		return err
	}

	return service.DiscardPortableExport(ctx, exportID)
}
