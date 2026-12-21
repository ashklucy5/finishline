package bootstrap

import (
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/app"

	objectivesqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/infrastructure/sqlite"

	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
)

// NewSavedAIObjectivePreview connects the existing SQLite
// objective repository to the application preview service.
//
// It uses the existing encrypted database connections.
// It does not open another database or apply migrations.
//
// The caller retains ownership of the database.
func NewSavedAIObjectivePreview(
	database *platformsqlite.Database,
	tasks app.SavedAITaskReader,
	preview *app.AIObjectivePreviewService,
) (*app.SavedAIObjectivePreviewService, error) {
	if database == nil ||
		tasks == nil ||
		preview == nil {

		return nil, errors.New(
			"saved AI preview requires database, task reader and preview service",
		)
	}

	repository, err := objectivesqlite.NewRepository(
		database.Writer(),
		database.Reader(),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"initialize saved objective repository: %w",
			err,
		)
	}

	service, err :=
		app.NewSavedAIObjectivePreviewService(
			repository,
			tasks,
			preview,
		)

	if err != nil {
		return nil, fmt.Errorf(
			"initialize saved AI objective preview: %w",
			err,
		)
	}

	return service, nil
}
