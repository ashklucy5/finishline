package architecture

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/ashklucy5/finishline/backend"

func TestFeatureLayerBoundaries(t *testing.T) {
	root := repositoryRoot(t)

	featuresRoot := filepath.Join(
		root,
		"internal",
		"features",
	)

	features, err := os.ReadDir(featuresRoot)
	if err != nil {
		t.Fatalf("read feature directory: %v", err)
	}

	for _, featureEntry := range features {
		if !featureEntry.IsDir() {
			continue
		}

		featureName := featureEntry.Name()

		featureRoot := filepath.Join(
			featuresRoot,
			featureName,
		)

		err := filepath.WalkDir(
			featureRoot,
			func(
				path string,
				entry os.DirEntry,
				walkErr error,
			) error {
				if walkErr != nil {
					return walkErr
				}

				if entry.IsDir() ||
					!strings.HasSuffix(path, ".go") ||
					strings.HasSuffix(path, "_test.go") {
					return nil
				}

				relative, err := filepath.Rel(
					featureRoot,
					path,
				)
				if err != nil {
					return err
				}

				parts := strings.Split(
					filepath.ToSlash(relative),
					"/",
				)

				if len(parts) < 2 {
					return nil
				}

				layer := parts[0]

				if !isFeatureLayer(layer) {
					return nil
				}

				imports, err := readImports(path)
				if err != nil {
					return err
				}

				for _, imported := range imports {
					if !strings.HasPrefix(
						imported,
						modulePath+"/internal/",
					) {
						continue
					}

					if !allowedFeatureImport(
						featureName,
						layer,
						imported,
					) {
						t.Errorf(
							"%s (%s layer) imports forbidden package %s",
							filepath.ToSlash(relative),
							layer,
							imported,
						)
					}
				}

				return nil
			},
		)

		if err != nil {
			t.Fatalf(
				"walk feature %s: %v",
				featureName,
				err,
			)
		}
	}
}

func TestApplicationDoesNotImportInfrastructure(
	t *testing.T,
) {
	root := repositoryRoot(t)

	appRoot := filepath.Join(
		root,
		"internal",
		"app",
	)

	err := filepath.WalkDir(
		appRoot,
		func(
			path string,
			entry os.DirEntry,
			walkErr error,
		) error {
			if walkErr != nil {
				return walkErr
			}

			if entry.IsDir() ||
				!strings.HasSuffix(path, ".go") ||
				strings.HasSuffix(path, "_test.go") {
				return nil
			}

			imports, err := readImports(path)
			if err != nil {
				return err
			}

			for _, imported := range imports {
				if strings.Contains(imported, "/internal/features/") &&
					strings.Contains(imported, "/infrastructure/") {
					t.Errorf(
						"application imports infrastructure adapter %s",
						imported,
					)
				}

				if strings.HasPrefix(
					imported,
					modulePath+"/internal/platform/database/",
				) {
					t.Errorf(
						"application imports database implementation %s",
						imported,
					)
				}
			}

			return nil
		},
	)

	if err != nil {
		t.Fatalf("walk application package: %v", err)
	}
}

func TestFeaturesDoNotDependOnTransportAdapters(
	t *testing.T,
) {
	root := repositoryRoot(t)

	featuresRoot := filepath.Join(
		root,
		"internal",
		"features",
	)

	err := filepath.WalkDir(
		featuresRoot,
		func(
			path string,
			entry os.DirEntry,
			walkErr error,
		) error {
			if walkErr != nil {
				return walkErr
			}

			if entry.IsDir() ||
				!strings.HasSuffix(path, ".go") ||
				strings.HasSuffix(path, "_test.go") {
				return nil
			}

			imports, err := readImports(path)
			if err != nil {
				return err
			}

			for _, imported := range imports {
				if strings.HasPrefix(
					imported,
					modulePath+"/internal/transport/",
				) {
					t.Errorf(
						"feature imports transport adapter %s",
						imported,
					)
				}
			}

			return nil
		},
	)

	if err != nil {
		t.Fatalf("walk feature packages: %v", err)
	}
}

func allowedFeatureImport(
	currentFeature string,
	layer string,
	imported string,
) bool {
	internalPath := strings.TrimPrefix(
		imported,
		modulePath+"/internal/",
	)

	parts := strings.Split(internalPath, "/")

	if len(parts) == 0 {
		return false
	}

	if parts[0] == "shared" {
		return true
	}

	if parts[0] == "platform" {
		return layer == "infrastructure"
	}

	if parts[0] != "features" || len(parts) < 3 {
		return false
	}

	importedFeature := parts[1]
	importedLayer := parts[2]

	if importedFeature == currentFeature {
		switch layer {
		case "domain":
			return false

		case "application":
			return importedLayer == "domain" ||
				importedLayer == "ports"

		case "ports":
			return importedLayer == "domain"

		case "infrastructure":
			return importedLayer == "domain" ||
				importedLayer == "ports"

		default:
			return false
		}
	}

	// Cross-feature calls must use application contracts or ports.
	switch layer {
	case "application":
		return importedLayer == "application" ||
			importedLayer == "ports"

	case "ports":
		return importedLayer == "ports"

	default:
		return false
	}
}

func isFeatureLayer(layer string) bool {
	switch layer {
	case "domain",
		"application",
		"ports",
		"infrastructure":
		return true

	default:
		return false
	}
}

func readImports(filename string) ([]string, error) {
	file, err := parser.ParseFile(
		token.NewFileSet(),
		filename,
		nil,
		parser.ImportsOnly,
	)
	if err != nil {
		return nil, err
	}

	imports := make([]string, 0, len(file.Imports))

	for _, spec := range file.Imports {
		value, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}

		imports = append(imports, value)
	}

	return imports, nil
}

func repositoryRoot(t *testing.T) string {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve architecture test source path")
	}

	root := filepath.Clean(
		filepath.Join(
			filepath.Dir(filename),
			"..",
			"..",
		),
	)

	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf(
			"repository root %s does not contain go.mod: %v",
			root,
			err,
		)
	}

	return root
}
