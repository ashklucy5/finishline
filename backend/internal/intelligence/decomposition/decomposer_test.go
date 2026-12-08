package decomposition

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func decompositionTime() time.Time {
	return time.Date(
		2026, time.December, 8,
		12, 0, 0, 0,
		time.UTC,
	)
}

func testDecompositionTemplate(t *testing.T) *templates.ProjectTemplate {
	t.Helper()

	document := templates.ProjectTemplateDocument{
		SchemaVersion: templates.CurrentSchemaVersion,
		ID:            "personal-development",
		Version:       templates.Version{Major: 1},
		Domain:        "personal_development",
		Name:          "Personal Development",
		FactRequirements: []templates.FactRequirement{
			{
				Key:                      "objective.description",
				ValueType:                facts.ValueTypeString,
				RequiredForInstantiation: true,
				Prompt:                   "What do you want to accomplish?",
			},
			{
				Key:       "objective.target_date",
				ValueType: facts.ValueTypeDate,
			},
		},
		WorkItems: []templates.WorkItemTemplate{
			{
				ID:            "review-progress",
				Kind:          templates.WorkItemKindTask,
				Title:         "Review current progress",
				ParentID:      "planning",
				Position:      1,
				ActivityLevel: templates.ActivityLevelRecommended,
			},
			{
				ID:       "execution",
				Kind:     templates.WorkItemKindMilestone,
				Title:    "Execution",
				Position: 1,
			},
			{
				ID:       "planning",
				Kind:     templates.WorkItemKindMilestone,
				Title:    "Planning",
				Position: 0,
			},
			{
				ID:            "define-objective",
				Kind:          templates.WorkItemKindTask,
				Title:         "Define the objective",
				ParentID:      "planning",
				Position:      0,
				ActivityLevel: templates.ActivityLevelRecommended,
				FactKeys:      []string{"objective.description"},
			},
			{
				ID:            "optional-review",
				Kind:          templates.WorkItemKindTask,
				Title:         "Review additional opportunities",
				ParentID:      "execution",
				Position:      0,
				ActivityLevel: templates.ActivityLevelOptional,
				FactKeys:      []string{"objective.target_date"},
			},
		},
	}

	result, err := templates.NewProjectTemplate(document)
	if err != nil {
		t.Fatalf("create test template: %v", err)
	}

	return result
}

func makeDecompositionFact(
	t *testing.T,
	key string,
	valueType facts.ValueType,
	status facts.FactStatus,
	value facts.Value,
) *facts.Fact {
	t.Helper()

	factID, err := id.NewUUIDv7At(decompositionTime())
	if err != nil {
		t.Fatal(err)
	}

	var evidence []facts.Evidence
	unknownReason := ""

	if status == facts.FactStatusUnknown {
		unknownReason = "The value has not been established."
	} else {
		item, err := facts.NewEvidence(facts.EvidenceParams{
			Source: facts.EvidenceSourceUserInput,
		})
		if err != nil {
			t.Fatal(err)
		}

		evidence = []facts.Evidence{item}
	}

	result, err := facts.NewFact(factID, facts.FactParams{
		Key:           key,
		ValueType:     valueType,
		Status:        status,
		Value:         value,
		Evidence:      evidence,
		UnknownReason: unknownReason,
	}, decompositionTime())

	if err != nil {
		t.Fatalf("create fact %s: %v", key, err)
	}

	return result
}

func confirmedDecompositionFact(
	t *testing.T,
	key string,
	value string,
) *facts.Fact {
	t.Helper()

	typed, err := facts.NewStringValue(value)
	if err != nil {
		t.Fatal(err)
	}

	return makeDecompositionFact(
		t,
		key,
		facts.ValueTypeString,
		facts.FactStatusConfirmed,
		typed,
	)
}

func TestDecomposeFromTemplate(t *testing.T) {
	decomposer := NewDecomposer()
	template := testDecompositionTemplate(t)

	draft, err := decomposer.DecomposeFromTemplate(
		Objective{
			Title:       "Improve personal productivity",
			Description: "Organize a sustainable weekly routine.",
		},
		template,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if draft.Source.Kind != SourceKindTemplate ||
		draft.Source.TemplateID != template.ID() ||
		draft.Source.TemplateVersion.Compare(template.Version()) != 0 {
		t.Fatal("template provenance was not preserved")
	}

	if len(draft.Milestones) != 2 {
		t.Fatalf("milestones = %d, want 2", len(draft.Milestones))
	}

	if draft.Milestones[0].ID != "planning" ||
		draft.Milestones[1].ID != "execution" {
		t.Fatal("milestones are not ordered by template position")
	}

	if len(draft.Tasks) != 3 {
		t.Fatalf("tasks = %d, want 3", len(draft.Tasks))
	}

	if draft.Tasks[0].ID != "define-objective" ||
		draft.Tasks[1].ID != "review-progress" {
		t.Fatal("tasks are not ordered deterministically")
	}

	if draft.Tasks[0].MilestoneID != "planning" {
		t.Fatal("task milestone association was not preserved")
	}

	if draft.Tasks[2].ActivityLevel != templates.ActivityLevelOptional {
		t.Fatal("optional activity classification was not preserved")
	}

	if !draft.HasRequiredGaps() {
		t.Fatal("missing required objective description was not reported")
	}

	if len(draft.RequiredGaps()) != 1 ||
		draft.RequiredGaps()[0].Key != "objective.description" {
		t.Fatal("required fact gap was not correctly identified")
	}

	if len(draft.FactGaps) != 2 {
		t.Fatalf("fact gaps = %d, want 2", len(draft.FactGaps))
	}

	if draft.FactGaps[0].ReasonCode != "fact_missing" {
		t.Fatalf("unexpected gap reason: %s", draft.FactGaps[0].ReasonCode)
	}
}

func TestDecomposeWithConfirmedRequiredFact(t *testing.T) {
	decomposer := NewDecomposer()
	template := testDecompositionTemplate(t)

	description := confirmedDecompositionFact(
		t,
		"objective.description",
		"Build a sustainable learning routine.",
	)

	draft, err := decomposer.DecomposeFromTemplate(
		Objective{Title: "Learning objective"},
		template,
		[]*facts.Fact{description},
	)
	if err != nil {
		t.Fatal(err)
	}

	if draft.HasRequiredGaps() {
		t.Fatalf("unexpected required gaps: %+v", draft.RequiredGaps())
	}

	if len(draft.FactReferences) != 1 {
		t.Fatalf(
			"fact references = %d, want 1",
			len(draft.FactReferences),
		)
	}

	reference := draft.FactReferences[0]

	if reference.Key != "objective.description" ||
		reference.ID != description.ID() ||
		reference.Status != facts.FactStatusConfirmed {
		t.Fatal("fact identity or status was not preserved")
	}

	if len(reference.Evidence) != 1 {
		t.Fatal("fact evidence was not preserved")
	}

	if len(draft.FactGaps) != 1 ||
		draft.FactGaps[0].Key != "objective.target_date" ||
		draft.FactGaps[0].Required {
		t.Fatal("optional missing fact should not block the objective")
	}
}

func TestEstimatedRequiredFactRemainsARequiredGap(t *testing.T) {
	template := testDecompositionTemplate(t)

	value, err := facts.NewStringValue("Build a learning routine.")
	if err != nil {
		t.Fatal(err)
	}

	estimated := makeDecompositionFact(
		t,
		"objective.description",
		facts.ValueTypeString,
		facts.FactStatusEstimated,
		value,
	)

	draft, err := NewDecomposer().DecomposeFromTemplate(
		Objective{Title: "Learning objective"},
		template,
		[]*facts.Fact{estimated},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !draft.HasRequiredGaps() {
		t.Fatal("estimated required information was treated as confirmed")
	}

	found := false

	for _, gap := range draft.FactGaps {
		if gap.Key == "objective.description" {
			found = true

			if gap.ReasonCode != "fact_not_confirmed" ||
				gap.Status != facts.FactStatusEstimated {
				t.Fatalf("unexpected estimated fact gap: %+v", gap)
			}
		}
	}

	if !found {
		t.Fatal("estimated fact gap was not returned")
	}
}

func TestUnknownRequiredFactRemainsUnknown(t *testing.T) {
	template := testDecompositionTemplate(t)

	unknown := makeDecompositionFact(
		t,
		"objective.description",
		facts.ValueTypeString,
		facts.FactStatusUnknown,
		facts.Value{},
	)

	draft, err := NewDecomposer().DecomposeFromTemplate(
		Objective{Title: "Learning objective"},
		template,
		[]*facts.Fact{unknown},
	)
	if err != nil {
		t.Fatal(err)
	}

	found := false

	for _, gap := range draft.RequiredGaps() {
		if gap.Key == "objective.description" {
			found = true

			if gap.ReasonCode != "fact_unknown" ||
				gap.Status != facts.FactStatusUnknown {
				t.Fatalf("unexpected unknown fact gap: %+v", gap)
			}
		}
	}

	if !found {
		t.Fatal("unknown required fact was not reported")
	}
}

func TestDecomposeFromCustomOutlineWithoutPlaybook(t *testing.T) {
	outline := Outline{
		FactRequirements: []templates.FactRequirement{
			{
				Key:                      "home.project.goal",
				ValueType:                facts.ValueTypeString,
				RequiredForInstantiation: true,
				Prompt:                   "What is the intended home project outcome?",
			},
		},
		WorkItems: []templates.WorkItemTemplate{
			{
				ID:       "prepare",
				Kind:     templates.WorkItemKindMilestone,
				Title:    "Preparation",
				Position: 0,
			},
			{
				ID:            "define-scope",
				Kind:          templates.WorkItemKindTask,
				Title:         "Define the scope",
				ParentID:      "prepare",
				Position:      0,
				ActivityLevel: templates.ActivityLevelRecommended,
				FactKeys:      []string{"home.project.goal"},
			},
			{
				ID:            "review-alternatives",
				Kind:          templates.WorkItemKindTask,
				Title:         "Review alternatives",
				ParentID:      "prepare",
				Position:      1,
				ActivityLevel: templates.ActivityLevelOptional,
			},
		},
	}

	draft, err := NewDecomposer().DecomposeFromOutline(
		Objective{
			Title:       "Renovate a home",
			Description: "Plan improvements for an existing property.",
		},
		outline,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if draft.Source.Kind != SourceKindCustomOutline {
		t.Fatalf("source kind = %s", draft.Source.Kind)
	}

	if draft.Source.TemplateID != "" ||
		draft.Source.TemplateVersion.IsValid() {
		t.Fatal("custom outline incorrectly claims a playbook source")
	}

	if len(draft.Milestones) != 1 ||
		len(draft.Tasks) != 2 {
		t.Fatal("custom outline was not decomposed correctly")
	}

	if !draft.HasRequiredGaps() {
		t.Fatal("missing custom outline fact was not reported")
	}
}

func TestCustomOutlineRejectsUnknownFactReference(t *testing.T) {
	outline := Outline{
		WorkItems: []templates.WorkItemTemplate{
			{
				ID:            "define-scope",
				Kind:          templates.WorkItemKindTask,
				Title:         "Define scope",
				Position:      0,
				ActivityLevel: templates.ActivityLevelRecommended,
				FactKeys:      []string{"unknown.fact"},
			},
		},
	}

	_, err := NewDecomposer().DecomposeFromOutline(
		Objective{Title: "Custom objective"},
		outline,
		nil,
	)

	if !errors.Is(err, ErrInvalidOutline) {
		t.Fatalf("error = %v, want ErrInvalidOutline", err)
	}
}

func TestDecompositionRejectsFactTypeMismatch(t *testing.T) {
	template := testDecompositionTemplate(t)

	wrongValue := facts.NewIntegerValue(42)

	wrongFact := makeDecompositionFact(
		t,
		"objective.description",
		facts.ValueTypeInteger,
		facts.FactStatusConfirmed,
		wrongValue,
	)

	_, err := NewDecomposer().DecomposeFromTemplate(
		Objective{Title: "Test objective"},
		template,
		[]*facts.Fact{wrongFact},
	)

	if !errors.Is(err, ErrFactTypeMismatch) {
		t.Fatalf("error = %v, want ErrFactTypeMismatch", err)
	}
}
func TestDecompositionRejectsDuplicateInputFacts(t *testing.T) {
	template := testDecompositionTemplate(t)

	fact := confirmedDecompositionFact(
		t,
		"objective.description",
		"Build a learning routine.",
	)

	_, err := NewDecomposer().DecomposeFromTemplate(
		Objective{Title: "Test objective"},
		template,
		[]*facts.Fact{fact, fact},
	)

	if !errors.Is(err, ErrInvalidFactReference) {
		t.Fatalf("error = %v, want ErrInvalidFactReference", err)
	}
}

func TestDecompositionRejectsInvalidObjectiveAndTemplate(t *testing.T) {
	decomposer := NewDecomposer()

	if _, err := decomposer.DecomposeFromTemplate(
		Objective{},
		testDecompositionTemplate(t),
		nil,
	); !errors.Is(err, ErrInvalidObjective) {
		t.Fatalf("objective error = %v", err)
	}

	if _, err := decomposer.DecomposeFromTemplate(
		Objective{Title: "Valid objective"},
		nil,
		nil,
	); !errors.Is(err, ErrInvalidTemplateSource) {
		t.Fatalf("template error = %v", err)
	}

	var nilDecomposer *Decomposer

	if _, err := nilDecomposer.DecomposeFromTemplate(
		Objective{Title: "Valid objective"},
		testDecompositionTemplate(t),
		nil,
	); !errors.Is(err, ErrInvalidDecomposer) {
		t.Fatalf("decomposer error = %v", err)
	}
}

func TestDraftCloneIsIndependent(t *testing.T) {
	draft, err := NewDecomposer().DecomposeFromTemplate(
		Objective{Title: "Test objective"},
		testDecompositionTemplate(t),
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	cloned := draft.Clone()

	cloned.Milestones[0].Title = "Changed milestone"
	cloned.Tasks[0].FactKeys = []string{"changed.fact"}
	cloned.FactGaps[0].Key = "changed.fact"

	if draft.Milestones[0].Title == "Changed milestone" {
		t.Fatal("milestone mutation changed original draft")
	}

	if len(draft.Tasks[0].FactKeys) > 0 &&
		draft.Tasks[0].FactKeys[0] == "changed.fact" {
		t.Fatal("task fact mutation changed original draft")
	}

	if draft.FactGaps[0].Key == "changed.fact" {
		t.Fatal("fact gap mutation changed original draft")
	}
}
