package templates

import "testing"

func TestLoadBuiltInExamples(t *testing.T) {
	loaded, err := LoadBuiltInExamples()
	if err != nil {
		t.Fatalf("load built-in examples: %v", err)
	}

	expected := map[string]string{
		"thesis-project":   "academic_research",
		"software-project": "software_development",
		"job-search":       "career_development",
	}

	if len(loaded) != len(expected) {
		t.Fatalf(
			"loaded %d examples, want %d",
			len(loaded),
			len(expected),
		)
	}

	seen := make(map[string]struct{}, len(loaded))

	for _, template := range loaded {
		if template == nil {
			t.Fatal("loader returned a nil template")
		}

		if _, exists := expected[template.ID()]; !exists {
			t.Errorf("unexpected built-in template: %s", template.ID())
			continue
		}

		if _, exists := seen[template.ID()]; exists {
			t.Errorf("duplicate template returned: %s", template.ID())
		}

		seen[template.ID()] = struct{}{}

		if string(template.Domain()) != expected[template.ID()] {
			t.Errorf(
				"template %s domain = %s, want %s",
				template.ID(),
				template.Domain(),
				expected[template.ID()],
			)
		}

		if template.Version().Compare(Version{Major: 1}) != 0 {
			t.Errorf(
				"template %s has unexpected initial version %s",
				template.ID(),
				template.Version(),
			)
		}

		document := template.Document()

		for _, requirement := range document.FactRequirements {
			if requirement.RequiredForInstantiation {
				t.Errorf(
					"optional playbook %s has mandatory input %s",
					template.ID(),
					requirement.Key,
				)
			}
		}

		for _, item := range document.WorkItems {
			if item.Kind == WorkItemKindTask &&
				!item.ActivityLevel.IsValid() {
				t.Errorf(
					"playbook %s has invalid activity level for %s",
					template.ID(),
					item.ID,
				)
			}
		}
	}
}

func TestBuiltInExamplesAreIndependent(t *testing.T) {
	first, err := LoadBuiltInExamples()
	if err != nil {
		t.Fatal(err)
	}

	if len(first) == 0 {
		t.Fatal("no built-in examples loaded")
	}

	originalName := first[0].Name()

	document := first[0].Document()
	document.Name = "Modified by caller"

	second, err := LoadBuiltInExamples()
	if err != nil {
		t.Fatal(err)
	}

	if second[0].Name() != originalName {
		t.Fatal("modifying a returned document changed embedded playbook data")
	}
}

func TestBuiltInExamplesAreSortedByID(t *testing.T) {
	loaded, err := LoadBuiltInExamples()
	if err != nil {
		t.Fatal(err)
	}

	for i := 1; i < len(loaded); i++ {
		if loaded[i-1].ID() > loaded[i].ID() {
			t.Fatalf(
				"examples are not sorted: %s appears before %s",
				loaded[i-1].ID(),
				loaded[i].ID(),
			)
		}
	}
}

func TestBuiltInPlaybooksRemainAdvisory(t *testing.T) {
	loaded, err := LoadBuiltInExamples()
	if err != nil {
		t.Fatal(err)
	}

	for _, template := range loaded {
		for _, item := range template.Document().WorkItems {
			if item.Kind != WorkItemKindTask {
				continue
			}

			if item.ActivityLevel != ActivityLevelRecommended &&
				item.ActivityLevel != ActivityLevelOptional {
				t.Errorf(
					"playbook %s task %s is not advisory",
					template.ID(),
					item.ID,
				)
			}
		}
	}
}
