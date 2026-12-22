package bootstrap

import (
	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	jobstore "github.com/ashklucy5/finishline/backend/internal/platform/localjobs"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
)

func installLocalJobs(
	application *app.Application,
	database *sqlite.Database,
	reconciler app.DocumentJobReconciler,
) error {
	store, err := jobstore.NewStore(
		database.Writer(),
		database.Reader(),
		clock.SystemClock{},
	)
	if err != nil {
		return err
	}

	return application.SetLocalJobs(
		store,
		reconciler,
	)
}
