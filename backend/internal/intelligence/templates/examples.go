package templates

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// builtInExamples contains optional, versioned playbook data.
// These examples are not required by the intelligence engine.
//
//go:embed examples/*.json
var builtInExamples embed.FS

// LoadBuiltInExamples loads and validates the optional built-in playbooks.
//
// A fresh set of immutable templates is returned on every call.
// Callers may select a template, ignore all templates, or combine their
// own planning process with a selected template.
//
// This function does not create Projects, Tasks, or database records.
func LoadBuiltInExamples() ([]*ProjectTemplate, error) {
	entries, err := builtInExamples.ReadDir("examples")
	if err != nil {
		return nil, fmt.Errorf(
			"read built-in playbook directory: %w",
			err,
		)
	}

	result := make([]*ProjectTemplate, 0, len(entries))
	seenIDs := make(map[string]struct{}, len(entries))

	for _, entry := range entries {
		if entry.IsDir() ||
			!strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, err := fs.ReadFile(
			builtInExamples,
			"examples/"+entry.Name(),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"read built-in playbook %q: %w",
				entry.Name(),
				err,
			)
		}

		template, err := ParseProjectTemplate(data)
		if err != nil {
			return nil, fmt.Errorf(
				"validate built-in playbook %q: %w",
				entry.Name(),
				err,
			)
		}

		if _, exists := seenIDs[template.ID()]; exists {
			return nil, fmt.Errorf(
				"duplicate built-in playbook identifier %q",
				template.ID(),
			)
		}

		seenIDs[template.ID()] = struct{}{}
		result = append(result, template)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID() < result[j].ID()
	})

	return result, nil
}
