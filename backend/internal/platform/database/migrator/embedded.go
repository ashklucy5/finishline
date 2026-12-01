package migrator

import (
	"fmt"
	"io/fs"
	"strings"

	"ariga.io/atlas/sql/migrate"

	migrationfiles "github.com/ashklucy5/finishline/backend/migrations"
)

func openEmbeddedDirectory() (*migrate.MemDir, error) {
	directory := migrate.OpenMemDir(
		"finishline-migrations",
	)

	entries, err := fs.ReadDir(
		migrationfiles.FS,
		".",
	)
	if err != nil {
		_ = directory.Close()

		return nil, fmt.Errorf(
			"read embedded migrations: %w",
			err,
		)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if name != migrate.HashFileName &&
			!strings.HasSuffix(name, ".sql") {
			continue
		}

		contents, err := fs.ReadFile(
			migrationfiles.FS,
			name,
		)
		if err != nil {
			_ = directory.Close()

			return nil, fmt.Errorf(
				"read embedded file %q: %w",
				name,
				err,
			)
		}

		if err := directory.WriteFile(
			name,
			contents,
		); err != nil {
			_ = directory.Close()

			return nil, fmt.Errorf(
				"load embedded file %q: %w",
				name,
				err,
			)
		}
	}

	if err := migrate.Validate(directory); err != nil {
		_ = directory.Close()

		return nil, fmt.Errorf(
			"validate embedded migration checksums: %w",
			err,
		)
	}

	return directory, nil
}
