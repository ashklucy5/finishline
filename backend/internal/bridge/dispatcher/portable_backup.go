package dispatcher

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/platform/backup"
)

type portableExportInput struct {
	Password  []byte `json:"password"`
	Confirmed bool   `json:"confirmed"`
}

type portableDiscardInput struct {
	ID string `json:"id"`
}

func portableBackupError(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded):
		return err

	case errors.Is(err, backup.ErrInvalidRecoveryCredential):
		return errInvalidArgument

	case errors.Is(err, app.ErrPortableBackupUnavailable),
		errors.Is(err, backup.ErrAutomaticBackupClosed):
		return bridgeFailure(protocol.CodeUnavailable)

	case errors.Is(err, backup.ErrAutomaticBackupBusy):
		return bridgeFailure(protocol.CodeConflict)

	default:
		return bridgeFailure(protocol.CodeFailedPrecondition)
	}
}

func registerPortableBackup(
	handlers map[string]Handler,
	application *app.Application,
) {
	handlers["settings.backup.export"] = typed(
		func(
			ctx context.Context,
			input portableExportInput,
		) (backup.PortableExport, error) {
			defer clear(input.Password)

			if !input.Confirmed {
				return backup.PortableExport{},
					errInvalidArgument
			}

			result, err := application.ExportPortableBackup(
				ctx,
				input.Password,
			)

			return result, portableBackupError(err)
		},
	)

	handlers["settings.backup.discard"] = typed(
		func(
			ctx context.Context,
			input portableDiscardInput,
		) (object, error) {
			key, err := parseID(input.ID)
			if err != nil || key.String() != input.ID {
				return nil, errInvalidArgument
			}

			err = application.DiscardPortableBackup(
				ctx,
				input.ID,
			)

			if err != nil {
				return nil, portableBackupError(err)
			}

			return object{
				"discarded": true,
			}, nil
		},
	)
}
