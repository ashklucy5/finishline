package migrator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"ariga.io/atlas/sql/migrate"
	atlassqlite "ariga.io/atlas/sql/sqlite"

	"github.com/ashklucy5/finishline/backend/internal/buildinfo"
)

type Result struct {
	LatestVersion string
	RevisionCount int
}

func Apply(
	ctx context.Context,
	db *sql.DB,
	logger *slog.Logger,
) (Result, error) {
	if ctx == nil {
		return Result{}, errors.New(
			"migration context cannot be nil",
		)
	}

	if db == nil {
		return Result{}, errors.New(
			"migration database cannot be nil",
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	// Load and validate embedded migration files.
	directory, err := openEmbeddedDirectory()
	if err != nil {
		return Result{}, fmt.Errorf(
			"load embedded migrations: %w",
			err,
		)
	}
	defer directory.Close()

	// Connect Atlas to the existing SQLCipher database.
	driver, err := atlassqlite.Open(db)
	if err != nil {
		return Result{}, fmt.Errorf(
			"initialize Atlas SQLite driver: %w",
			err,
		)
	}

	// Initialize Atlas revision storage.
	revisionStore, err := NewRevisionStore(db)
	if err != nil {
		return Result{}, fmt.Errorf(
			"initialize Atlas revision store: %w",
			err,
		)
	}

	if err := revisionStore.EnsureSchema(ctx); err != nil {
		return Result{}, fmt.Errorf(
			"initialize revision history: %w",
			err,
		)
	}

	// Construct the official Atlas migration executor.
	executor, err := migrate.NewExecutor(
		driver,
		directory,
		revisionStore,
		migrate.WithOperatorVersion(buildinfo.Version),
		migrate.WithExecOrder(migrate.ExecOrderLinear),
	)
	if err != nil {
		return Result{}, fmt.Errorf(
			"construct Atlas migration executor: %w",
			err,
		)
	}

	if logger != nil {
		logger.InfoContext(
			ctx,
			"Atlas migration execution started",
		)
	}

	// Execute all pending migrations.
	err = executor.ExecuteN(ctx, 0)
	if err != nil && !errors.Is(
		err,
		migrate.ErrNoPendingFiles,
	) {
		return Result{}, fmt.Errorf(
			"execute database migrations: %w",
			err,
		)
	}

	// Read the resulting migration history.
	revisions, err := revisionStore.ReadRevisions(ctx)
	if err != nil {
		return Result{}, fmt.Errorf(
			"read migration history: %w",
			err,
		)
	}

	result := Result{
		RevisionCount: len(revisions),
	}

	if len(revisions) > 0 {
		latestRevision := revisions[len(revisions)-1]
		result.LatestVersion = latestRevision.Version
	}

	if logger != nil {
		logger.InfoContext(
			ctx,
			"Atlas migrations synchronized",
			"revision_count", result.RevisionCount,
			"latest_version", result.LatestVersion,
		)
	}

	return result, nil
}
