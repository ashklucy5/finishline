package bootstrap

import (
	"errors"
	"fmt"

	"github.com/ashklucy5/finishline/backend/internal/app"
	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
)

// installGraphReadModel constructs the graph projection and its independent
// layout persistence using the already-migrated SQLCipher database.
func installGraphReadModel(
	database *sqlite.Database,
	application *app.Application,
) error {
	if database == nil {
		return errors.New("graph read model database is required")
	}

	if application == nil {
		return errors.New("graph read model application is required")
	}

	graphRepository, err := graphreadmodel.NewSQLiteRepository(
		database.Reader(),
	)
	if err != nil {
		return fmt.Errorf(
			"initialize Project graph repository: %w",
			err,
		)
	}

	layoutRepository, err := graphreadmodel.NewSQLiteLayoutRepository(
		database.Writer(),
	)
	if err != nil {
		return fmt.Errorf(
			"initialize Project graph layout repository: %w",
			err,
		)
	}

	cache, err := graphreadmodel.NewCache(
		graphreadmodel.DefaultCacheSize,
	)
	if err != nil {
		return fmt.Errorf(
			"initialize Project graph cache: %w",
			err,
		)
	}

	service, err := graphreadmodel.NewService(
		graphRepository,
		cache,
		layoutRepository,
	)
	if err != nil {
		return fmt.Errorf(
			"initialize Project graph read model service: %w",
			err,
		)
	}

	if err := application.SetGraphReadModel(service); err != nil {
		return fmt.Errorf(
			"install Project graph read model service: %w",
			err,
		)
	}

	return nil
}
