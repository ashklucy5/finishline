package proposals

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func proposalTestTime() time.Time {
	return time.Date(2026, time.December, 8, 12, 30, 0, 0, time.UTC)
}

func proposalTestID(t *testing.T) id.UUID {
	t.Helper()
	value, err := id.NewUUIDv7At(proposalTestTime())
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func proposalTestFact(
	t *testing.T,
	key string,
	value string,
	reference string,
	revision int64,
	field string,
) *facts.Fact {
	t.Helper()

	factID := proposalTestID(t)
	factValue, err := facts.NewStringValue(value)
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := facts.NewEvidence(facts.EvidenceParams{
		Source:         facts.EvidenceSourceCanonicalRecord,
		Reference:      reference,
		EntityType:     "project",
		Field:          field,
		SourceRevision: revision,
	})
	if err != nil {
		t.Fatal(err)
	}
	fact, err := facts.NewFact(factID, facts.FactParams{
		Key:       key,
		ValueType: facts.ValueTypeString,
		Status:    facts.FactStatusConfirmed,
		Value:     factValue,
		Evidence:  []facts.Evidence{evidence},
	}, proposalTestTime())
	if err != nil {
		t.Fatal(err)
	}
	return fact
}

func proposalTestTemplate(t *testing.T) *templates.ProjectTemplate {
	t.Helper()
	template, err := templates.NewProjectTemplate(templates.ProjectTemplateDocument{
		SchemaVersion: templates.CurrentSchemaVersion,
		ID:            "general-project",
		Version:       templates.Version{Major: 2, Minor: 1},
		Domain:        templates.ProjectDomainGeneral,
		Name:          "General Project",
		FactRequirements: []templates.FactRequirement{
			{
				Key:                      "project.title",
				ValueType:                facts.ValueTypeString,
				RequiredForInstantiation: true,
				Prompt:                   "What is the project title?",
			},
			{
				Key:       "project.deadline",
				ValueType: facts.ValueTypeDate,
			},
		},
		WorkItems: []templates.WorkItemTemplate{
			{ID: "planning", Kind: templates.WorkItemKindMilestone, Title: "Planning", Position: 0},
			{
				ID:            "define-scope",
				Kind:          templates.WorkItemKindTask,
				Title:         "Define the scope",
				ParentID:      "planning",
				Position:      0,
				ActivityLevel: templates.ActivityLevelRecommended,
				FactKeys:      []string{"project.title"},
			},
		},
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	return template
}

func templateDraft(
	t *testing.T,
	inputFacts ...*facts.Fact,
) decomposition.Draft {
	t.Helper()
	draft, err := decomposition.NewDecomposer().DecomposeFromTemplate(
		decomposition.Objective{
			Title:       "Launch a community project",
			Description: "Prepare and launch a local community initiative.",
		},
		proposalTestTemplate(t),
		inputFacts,
	)
	if err != nil {
		t.Fatalf("decompose template: %v", err)
	}
	return draft
}

func newTestProposal(
	t *testing.T,
	draft decomposition.Draft,
	params ProposalParams,
) *Proposal {
	t.Helper()
	params.ID = proposalTestID(t)
	params.CreatedAt = proposalTestTime()
	params.Draft = draft
	proposal, err := NewProposal(params)
	if err != nil {
		t.Fatalf("NewProposal() error: %v", err)
	}
	return proposal
}

func TestNewProposalFromTemplatePreservesSourceAndLocalWorkIDs(t *testing.T) {
	fact := proposalTestFact(
		t,
		"project.title",
		"Launch a community project",
		"project-123",
		7,
		"title",
	)
	draft := templateDraft(t, fact)
	proposal := newTestProposal(t, draft, ProposalParams{})
	document := proposal.Document()

	if document.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("schema version = %d, want %d", document.SchemaVersion, CurrentSchemaVersion)
	}
	if document.Revision != 1 {
		t.Fatalf("revision = %d, want 1", document.Revision)
	}
	if document.Source.Kind != decomposition.SourceKindTemplate ||
		document.Source.TemplateID != "general-project" ||
		document.Source.TemplateVersion == nil ||
		document.Source.TemplateVersion.Compare(templates.Version{Major: 2, Minor: 1}) != 0 {
		t.Fatal("template provenance was not preserved")
	}
	if len(document.Milestones) != 1 || document.Milestones[0].LocalID != "planning" {
		t.Fatal("milestone local ID was not preserved")
	}
	if len(document.Tasks) != 1 || document.Tasks[0].LocalID != "define-scope" ||
		document.Tasks[0].MilestoneLocalID != "planning" {
		t.Fatal("task local identity or milestone reference was not preserved")
	}
	if _, err := id.Parse(document.Tasks[0].LocalID); err == nil {
		t.Fatal("task local ID must not be a canonical database UUID")
	}
	if len(document.SourceRevisions) != 1 || document.SourceRevisions[0].Revision != 7 ||
		document.SourceRevisions[0].EntityID != "project-123" {
		t.Fatalf("source revisions = %#v, want project-123 revision 7", document.SourceRevisions)
	}
	if len(document.FactReferences) != 1 || document.FactReferences[0].Key != "project.title" {
		t.Fatal("fact identity was not preserved")
	}
}

func TestNewProposalFromCustomOutlineDoesNotRequireTemplate(t *testing.T) {
	draft, err := decomposition.NewDecomposer().DecomposeFromOutline(
		decomposition.Objective{Title: "Organize a family event"},
		decomposition.Outline{
			WorkItems: []templates.WorkItemTemplate{
				{
					ID:            "prepare-venue",
					Kind:          templates.WorkItemKindTask,
					Title:         "Prepare the venue",
					Position:      0,
					ActivityLevel: templates.ActivityLevelOptional,
				},
			},
		},
		nil,
	)
	if err != nil {
		t.Fatalf("DecomposeFromOutline() error: %v", err)
	}

	proposal := newTestProposal(t, draft, ProposalParams{})
	document := proposal.Document()
	if document.Source.Kind != decomposition.SourceKindCustomOutline {
		t.Fatalf("source kind = %q, want custom outline", document.Source.Kind)
	}
	if document.Source.TemplateID != "" || document.Source.TemplateVersion != nil {
		t.Fatal("custom outline unexpectedly acquired template provenance")
	}
	if len(document.Tasks) != 1 || document.Tasks[0].LocalID != "prepare-venue" {
		t.Fatal("custom outline task was not preserved")
	}
}

func TestNewProposalPreservesMissingFactsAsUncertainty(t *testing.T) {
	draft := templateDraft(t)
	proposal := newTestProposal(t, draft, ProposalParams{})
	document := proposal.Document()

	if len(document.FactGaps) != 2 {
		t.Fatalf("fact gaps = %d, want 2", len(document.FactGaps))
	}
	if len(document.Uncertainties) != 2 {
		t.Fatalf("uncertainties = %d, want 2", len(document.Uncertainties))
	}
	if document.FactGaps[0].Key != "project.deadline" ||
		document.FactGaps[0].ReasonCode != "fact_missing" {
		t.Fatalf("unexpected first gap: %#v", document.FactGaps[0])
	}
	if !document.FactGaps[1].RequiredForInstantiation {
		t.Fatal("required-for-instantiation classification was lost")
	}
	if document.Uncertainties[0].Kind != "missing_fact" {
		t.Fatalf("uncertainty kind = %q, want missing_fact", document.Uncertainties[0].Kind)
	}
	if len(document.ReasonCodes) != 1 || document.ReasonCodes[0] != "fact_missing" {
		t.Fatalf("reason codes = %#v, want [fact_missing]", document.ReasonCodes)
	}
}

func TestNewProposalPreservesRulesClarificationAndAssumptions(t *testing.T) {
	fact := proposalTestFact(
		t,
		"project.title",
		"Launch a community project",
		"project-123",
		7,
		"title",
	)
	draft := templateDraft(t, fact)
	clarificationResult := clarification.Result{
		Questions: []clarification.Question{
			{
				ID:               "project.deadline",
				FactKey:          "project.deadline",
				ValueType:        facts.ValueTypeDate,
				Kind:             clarification.QuestionKindDate,
				Importance:       clarification.ImportanceRequired,
				Prompt:           "When should the project be completed?",
				Reason:           "A target date is needed to scope the proposal.",
				ReasonCode:       "fact_missing",
				ScopeID:          "project_submission",
				ScopeDescription: "Set the project target date",
				BlocksScope:      true,
			},
		},
		Scopes: []clarification.ScopeAssessment{
			{
				ScopeID:         "project_submission",
				Description:     "Set the project target date",
				CanProceed:      false,
				MissingFactKeys: []string{"project.deadline"},
			},
		},
	}

	outputValue, err := facts.NewStringValue("Launch a community project")
	if err != nil {
		t.Fatal(err)
	}
	ruleResult := rules.Result{
		RuleID:      "project.title_validation",
		RuleVersion: rules.Version{Major: 1, Minor: 2},
		Status:      rules.EvaluationApplied,
		Outputs: []rules.Output{
			{
				FactKey: "project.title.normalized",
				Value:   outputValue,
				Status:  facts.FactStatusConfirmed,
			},
		},
		Reasons: []rules.Reason{
			{
				Code:     "title_validated",
				Message:  "The supplied title satisfies the project title rules.",
				FactKeys: []string{"project.title"},
			},
		},
		InputSources: []rules.InputReference{
			{
				FactKey:  "project.title",
				FactID:   fact.ID(),
				Status:   fact.Status(),
				Evidence: fact.Evidence(),
			},
		},
	}

	proposal := newTestProposal(t, draft, ProposalParams{
		Assumptions: []Assumption{
			{
				ID:        "initial-target-date",
				Statement: "The first proposed target date is provisional.",
				Rationale: "The user has not yet confirmed the final deadline.",
				FactKeys:  []string{"project.deadline"},
			},
		},
		RuleEvaluations: []rules.Result{ruleResult},
		Clarification:   clarificationResult,
	})
	document := proposal.Document()

	if len(document.RuleEvaluations) != 1 ||
		document.RuleEvaluations[0].RuleVersion.Compare(rules.Version{Major: 1, Minor: 2}) != 0 {
		t.Fatal("rule identity/version was not preserved")
	}
	if document.RuleEvaluations[0].Outputs[0].ValueType != facts.ValueTypeString {
		t.Fatal("rule output type was not preserved")
	}
	if len(document.Clarification.Questions) != 1 ||
		document.Clarification.Questions[0].FactKey != "project.deadline" {
		t.Fatal("clarification question was not preserved")
	}
	if len(document.Assumptions) != 1 || document.Assumptions[0].ID != "initial-target-date" {
		t.Fatal("explicit assumption was not preserved")
	}
	if len(document.SourceRevisions) != 1 || len(document.SourceRevisions[0].Fields) != 1 ||
		document.SourceRevisions[0].Fields[0] != "title" {
		t.Fatalf("rule input source revision was not merged: %#v", document.SourceRevisions)
	}
	if len(document.ReasonCodes) != 2 || document.ReasonCodes[0] != "fact_missing" ||
		document.ReasonCodes[1] != "title_validated" {
		t.Fatalf("reason codes = %#v", document.ReasonCodes)
	}
}

func TestNewProposalRejectsConflictingSourceRevisions(t *testing.T) {
	first := proposalTestFact(t, "project.title", "Title", "project-123", 7, "title")
	second := proposalTestFact(t, "project.owner", "Owner", "project-123", 8, "owner")

	draft := templateDraft(t, first)
	draft.FactReferences = append(draft.FactReferences, decomposition.FactReference{
		Key:       "project.owner",
		ID:        second.ID(),
		ValueType: second.ValueType(),
		Status:    second.Status(),
		Evidence:  second.Evidence(),
	})

	_, err := NewProposal(ProposalParams{
		ID:        proposalTestID(t),
		CreatedAt: proposalTestTime(),
		Draft:     draft,
	})
	if !errors.Is(err, ErrConflictingSourceRevision) {
		t.Fatalf("NewProposal() error = %v, want ErrConflictingSourceRevision", err)
	}
}

func TestProposalDocumentReturnsDeepCopy(t *testing.T) {
	fact := proposalTestFact(t, "project.title", "Sensitive title", "project-123", 7, "title")
	draft := templateDraft(t, fact)
	proposal := newTestProposal(t, draft, ProposalParams{
		Clarification: clarification.Result{
			Questions: []clarification.Question{
				{
					ID:         "project.deadline",
					FactKey:    "project.deadline",
					ValueType:  facts.ValueTypeDate,
					Kind:       clarification.QuestionKindDate,
					Importance: clarification.ImportanceHelpful,
					Prompt:     "What is the target date?",
					Reason:     "A target date improves the plan.",
					ReasonCode: "fact_missing",
				},
			},
		},
	})

	first := proposal.Document()
	first.Tasks[0].FactKeys[0] = "changed.key"
	first.FactReferences[0].Evidence[0].Reference = "changed-reference"
	first.SourceRevisions[0].Fields[0] = "changed-field"
	first.Clarification.Questions[0].Prompt = "changed prompt"

	second := proposal.Document()
	if second.Tasks[0].FactKeys[0] != "project.title" {
		t.Fatal("task fact keys were not defensively copied")
	}
	if second.FactReferences[0].Evidence[0].Reference != "project-123" {
		t.Fatal("fact evidence was not defensively copied")
	}
	if second.SourceRevisions[0].Fields[0] != "title" {
		t.Fatal("source revision fields were not defensively copied")
	}
	if second.Clarification.Questions[0].Prompt != "What is the target date?" {
		t.Fatal("clarification questions were not defensively copied")
	}
}

func TestProposalJSONIsVersionedAndOmitsFactValues(t *testing.T) {
	fact := proposalTestFact(t, "project.title", "Sensitive project title", "project-123", 7, "title")
	proposal := newTestProposal(t, templateDraft(t, fact), ProposalParams{})

	encoded, err := json.Marshal(proposal)
	if err != nil {
		t.Fatalf("json.Marshal() error: %v", err)
	}
	text := string(encoded)
	if !strings.Contains(text, `"schema_version":1`) {
		t.Fatalf("JSON does not contain schema version: %s", text)
	}
	if !strings.Contains(text, `"template_id":"general-project"`) {
		t.Fatalf("JSON does not contain template provenance: %s", text)
	}
	if strings.Contains(text, "Sensitive project title") {
		t.Fatal("proposal JSON unexpectedly contains a fact value")
	}
}

func TestNewProposalRejectsInvalidMetadata(t *testing.T) {
	draft := templateDraft(t)
	base := ProposalParams{
		ID:        proposalTestID(t),
		CreatedAt: proposalTestTime(),
		Draft:     draft,
	}

	invalidAssumption := base
	invalidAssumption.Assumptions = []Assumption{{
		ID:        "missing-rationale",
		Statement: "An assumption without a rationale.",
	}}
	if _, err := NewProposal(invalidAssumption); !errors.Is(err, ErrInvalidProposalAssumption) {
		t.Fatalf("invalid assumption error = %v", err)
	}

	invalidRule := base
	invalidRule.RuleEvaluations = []rules.Result{{
		RuleID:      "project.rule",
		RuleVersion: rules.Version{Major: 1},
		Status:      rules.EvaluationStatus("unknown"),
	}}
	if _, err := NewProposal(invalidRule); !errors.Is(err, ErrInvalidRuleEvaluation) {
		t.Fatalf("invalid rule error = %v", err)
	}

	invalidReason := base
	invalidReason.ReasonCodes = []string{"Not Valid"}
	if _, err := NewProposal(invalidReason); !errors.Is(err, ErrInvalidReasonCode) {
		t.Fatalf("invalid reason code error = %v", err)
	}
}

func TestNewProposalRejectsDuplicateRuleEvaluation(t *testing.T) {
	draft := templateDraft(t)
	evaluation := rules.Result{
		RuleID:      "project.rule",
		RuleVersion: rules.Version{Major: 1},
		Status:      rules.EvaluationNotApplicable,
		Reasons: []rules.Reason{{
			Code:    "rule_not_applicable",
			Message: "The rule does not apply to this proposal.",
		}},
	}
	_, err := NewProposal(ProposalParams{
		ID:        proposalTestID(t),
		CreatedAt: proposalTestTime(),
		Draft:     draft,
		RuleEvaluations: []rules.Result{
			evaluation,
			evaluation,
		},
	})
	if !errors.Is(err, ErrDuplicateRuleEvaluation) {
		t.Fatalf("NewProposal() error = %v, want ErrDuplicateRuleEvaluation", err)
	}
}

func TestNewProposalIsDeterministicForSameInputs(t *testing.T) {
	fact := proposalTestFact(
		t,
		"project.title",
		"Launch a community project",
		"project-123",
		7,
		"title",
	)
	params := ProposalParams{
		ID:        proposalTestID(t),
		CreatedAt: proposalTestTime(),
		Draft:     templateDraft(t, fact),
	}

	first, err := NewProposal(params)
	if err != nil {
		t.Fatalf("first NewProposal() error: %v", err)
	}
	second, err := NewProposal(params)
	if err != nil {
		t.Fatalf("second NewProposal() error: %v", err)
	}

	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("identical proposal inputs produced different documents:\n%s\n%s", firstJSON, secondJSON)
	}
}
