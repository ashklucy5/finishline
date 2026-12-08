package templates

import (
	"errors"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

func validDocument() ProjectTemplateDocument {
	return ProjectTemplateDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "thesis-project",
		Version:       Version{Major: 1},
		Domain:        ProjectDomainThesis,
		Name:          "Thesis Project",
		Description:   "Reusable thesis playbook.",
		FactRequirements: []FactRequirement{
			{
				Key:                      "thesis.topic",
				ValueType:                facts.ValueTypeString,
				RequiredForInstantiation: true,
				Prompt:                   "What is your thesis topic?",
			},
		},
		WorkItems: []WorkItemTemplate{
			{
				ID:       "planning",
				Kind:     WorkItemKindMilestone,
				Title:    "Planning",
				Position: 0,
			},
			{
				ID:            "define-question",
				Kind:          WorkItemKindTask,
				Title:         "Define research question",
				ParentID:      "planning",
				Position:      0,
				ActivityLevel: ActivityLevelRecommended,
				FactKeys:      []string{"thesis.topic"},
			},
			{
				ID:            "extra-reading",
				Kind:          WorkItemKindTask,
				Title:         "Review extra literature",
				ParentID:      "planning",
				Position:      1,
				ActivityLevel: ActivityLevelOptional,
			},
		},
	}
}

func mustTemplate(t *testing.T) *ProjectTemplate {
	t.Helper()

	value, err := NewProjectTemplate(validDocument())
	if err != nil {
		t.Fatal(err)
	}

	return value
}

func TestTemplateRoundTripAndDefensiveCopies(t *testing.T) {
	doc := validDocument()

	template, err := NewProjectTemplate(doc)
	if err != nil {
		t.Fatal(err)
	}

	doc.WorkItems[1].FactKeys[0] = "changed.key"

	snapshot := template.Document()

	if snapshot.WorkItems[1].FactKeys[0] != "thesis.topic" {
		t.Fatal("constructor retained caller-owned slice")
	}

	snapshot.WorkItems[1].FactKeys[0] = "also.changed"

	if template.Document().WorkItems[1].FactKeys[0] != "thesis.topic" {
		t.Fatal("Document did not return a defensive copy")
	}

	encoded, err := EncodeProjectTemplate(template)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := ParseProjectTemplate(encoded)
	if err != nil {
		t.Fatal(err)
	}

	if decoded.ID() != template.ID() ||
		decoded.Version().Compare(template.Version()) != 0 {
		t.Fatal("round trip changed identity or version")
	}
}

func TestProjectDomainIsExtensible(t *testing.T) {
	validDomains := []ProjectDomain{
		"home_renovation",
		"medical_research",
		"personal_development",
		"event-planning",
		"general",
		"financial_planning",
		"language_learning",
	}

	for _, domain := range validDomains {
		doc := validDocument()
		doc.Domain = domain

		if _, err := NewProjectTemplate(doc); err != nil {
			t.Errorf("domain %q rejected: %v", domain, err)
		}
	}

	invalidDomains := []ProjectDomain{
		"",
		"Home Renovation",
		"home/renovation",
		"-research",
		"research-",
		"research__lab",
	}

	for _, domain := range invalidDomains {
		doc := validDocument()
		doc.Domain = domain

		if _, err := NewProjectTemplate(doc); !errors.Is(err, ErrInvalidTemplateDomain) {
			t.Errorf("domain %q error = %v", domain, err)
		}
	}
}

func TestTemplateCanBeCustomizedAsNewVersion(t *testing.T) {
	original := mustTemplate(t)

	edited := original.Document()
	edited.Version = Version{Major: 1, Minor: 1}
	edited.Name = "Customized Thesis Project"
	edited.Domain = "academic_research"
	edited.WorkItems[1].Title = "Refine research question"

	revised, err := ReviseProjectTemplate(original, edited)
	if err != nil {
		t.Fatal(err)
	}

	if revised.Version().Compare(original.Version()) <= 0 {
		t.Fatal("revision did not advance")
	}

	if original.Name() != "Thesis Project" ||
		revised.Name() != "Customized Thesis Project" {
		t.Fatal("revision mutated original")
	}

	if _, err := ReviseProjectTemplate(
		original,
		original.Document(),
	); !errors.Is(err, ErrTemplateVersionNotAdvanced) {
		t.Fatalf("non-advancing version error = %v", err)
	}
}

func TestTemplateCanContainNoPresetWorkItems(t *testing.T) {
	doc := validDocument()
	doc.WorkItems = nil

	template, err := NewProjectTemplate(doc)
	if err != nil {
		t.Fatalf("fact-only template rejected: %v", err)
	}

	if len(template.Document().WorkItems) != 0 {
		t.Fatal("expected zero work items")
	}
}

func TestTemplateRejectsInvalidSchemaAndReferences(t *testing.T) {
	doc := validDocument()
	doc.SchemaVersion++

	if _, err := NewProjectTemplate(doc); !errors.Is(err, ErrInvalidTemplateSchemaVersion) {
		t.Fatalf("schema error = %v", err)
	}

	doc = validDocument()
	doc.WorkItems[1].ParentID = "missing"

	if _, err := NewProjectTemplate(doc); !errors.Is(err, ErrInvalidWorkItemParent) {
		t.Fatalf("parent error = %v", err)
	}

	doc = validDocument()
	doc.WorkItems[1].FactKeys = []string{"unknown.fact"}

	if _, err := NewProjectTemplate(doc); !errors.Is(err, ErrUnknownWorkItemFact) {
		t.Fatalf("fact reference error = %v", err)
	}

	doc = validDocument()
	doc.WorkItems[1].ActivityLevel = "required"

	if _, err := NewProjectTemplate(doc); !errors.Is(err, ErrInvalidWorkItem) {
		t.Fatalf("required activity error = %v", err)
	}
}

func TestTemplateRejectsDuplicateKeysPositionsAndUnknownJSON(t *testing.T) {
	doc := validDocument()

	doc.FactRequirements = append(
		doc.FactRequirements,
		doc.FactRequirements[0],
	)

	if _, err := NewProjectTemplate(doc); !errors.Is(err, ErrDuplicateFactRequirement) {
		t.Fatalf("duplicate fact error = %v", err)
	}

	doc = validDocument()
	doc.WorkItems[2].Position = 0

	if _, err := NewProjectTemplate(doc); !errors.Is(err, ErrDuplicateWorkItemPosition) {
		t.Fatalf("duplicate position error = %v", err)
	}

	encoded, err := EncodeProjectTemplate(mustTemplate(t))
	if err != nil {
		t.Fatal(err)
	}

	unknown := append(
		[]byte{},
		encoded[:len(encoded)-1]...,
	)
	unknown = append(unknown, []byte(`,"unexpected":true}`)...)

	if _, err := ParseProjectTemplate(unknown); !errors.Is(err, ErrInvalidTemplateJSON) {
		t.Fatalf("unknown JSON field error = %v", err)
	}

	trailing := append(append([]byte{}, encoded...), []byte(` {}`)...)

	if _, err := ParseProjectTemplate(trailing); !errors.Is(err, ErrInvalidTemplateJSON) {
		t.Fatal("trailing JSON accepted")
	}
}
