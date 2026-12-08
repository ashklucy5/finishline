package clarification

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func clarificationTime() time.Time {
	return time.Date(
		2026, time.December, 8,
		12, 0, 0, 0,
		time.UTC,
	)
}

func makeClarificationFact(
	t *testing.T,
	key string,
	valueType facts.ValueType,
	status facts.FactStatus,
	value facts.Value,
) *facts.Fact {
	t.Helper()

	factID, err := id.NewUUIDv7At(clarificationTime())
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

	fact, err := facts.NewFact(factID, facts.FactParams{
		Key:           key,
		ValueType:     valueType,
		Status:        status,
		Value:         value,
		Evidence:      evidence,
		UnknownReason: unknownReason,
	}, clarificationTime())

	if err != nil {
		t.Fatalf("create fact %s: %v", key, err)
	}

	return fact
}

func makeStringFact(
	t *testing.T,
	key string,
	value string,
	status facts.FactStatus,
) *facts.Fact {
	t.Helper()

	factValue, err := facts.NewStringValue(value)
	if err != nil {
		t.Fatal(err)
	}

	return makeClarificationFact(
		t,
		key,
		facts.ValueTypeString,
		status,
		factValue,
	)
}

func makeUnknownFact(
	t *testing.T,
	key string,
	valueType facts.ValueType,
) *facts.Fact {
	t.Helper()

	return makeClarificationFact(
		t,
		key,
		valueType,
		facts.FactStatusUnknown,
		facts.Value{},
	)
}

func makeInput(
	t *testing.T,
	items ...*facts.Fact,
) corerules.RuleInput {
	t.Helper()

	input, err := corerules.NewRuleInput(items...)
	if err != nil {
		t.Fatal(err)
	}

	return input
}

func TestGenerateRequiredQuestionsAndScopedReadiness(t *testing.T) {
	generator, err := NewGenerator([]FactNeed{
		{
			ID:               "application.deadline",
			FactKey:          "application.deadline",
			ValueType:        facts.ValueTypeDate,
			Importance:       ImportanceRequired,
			Prompt:           "What is the application deadline?",
			Reason:           "The deadline is needed to submit this application on time.",
			ScopeID:          "application.submit",
			ScopeDescription: "Submitting this application",
		},
		{
			ID:               "project.title",
			FactKey:          "project.title",
			ValueType:        facts.ValueTypeString,
			Importance:       ImportanceRequired,
			Prompt:           "What is the project title?",
			Reason:           "The title is needed to create the project record.",
			ScopeID:          "project.create",
			ScopeDescription: "Creating this project",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := generator.Generate(corerules.RuleInput{}, Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 2 {
		t.Fatalf("questions = %d, want 2", len(result.Questions))
	}

	if len(result.Scopes) != 2 {
		t.Fatalf("scopes = %d, want 2", len(result.Scopes))
	}

	for _, scope := range result.Scopes {
		if scope.CanProceed || len(scope.MissingFactKeys) != 1 {
			t.Errorf("unexpected scope assessment: %+v", scope)
		}
	}

	if result.Questions[0].Kind != QuestionKindDate ||
		!result.Questions[0].BlocksScope {
		t.Fatalf("unexpected required question: %+v", result.Questions[0])
	}

	if result.Questions[0].ReasonCode != "fact_missing" {
		t.Fatalf("reason code = %s", result.Questions[0].ReasonCode)
	}

	if canProceed, assessed := result.CanProceed("application.submit"); !assessed || canProceed {
		t.Fatalf(
			"application scope readiness = %v, assessed = %v",
			canProceed,
			assessed,
		)
	}

	if canProceed, assessed := result.CanProceed("unknown.scope"); assessed || canProceed {
		t.Fatal("unknown scope must not be assumed ready")
	}
}

func TestGenerateDoesNotAskForSatisfiedRequiredFact(t *testing.T) {
	generator, err := NewGenerator([]FactNeed{
		{
			ID:               "project.title",
			FactKey:          "project.title",
			ValueType:        facts.ValueTypeString,
			Importance:       ImportanceRequired,
			Prompt:           "What is the project title?",
			Reason:           "The title is needed to create the project.",
			ScopeID:          "project.create",
			ScopeDescription: "Creating this project",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	fact := makeStringFact(
		t,
		"project.title",
		"FINISHLINE",
		facts.FactStatusConfirmed,
	)

	result, err := generator.Generate(makeInput(t, fact), Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 0 {
		t.Fatalf("questions = %d, want 0", len(result.Questions))
	}

	if canProceed, assessed := result.CanProceed("project.create"); !assessed || !canProceed {
		t.Fatal("project creation scope should be ready")
	}
}

func TestEstimatedFactRequiresExplicitAcceptance(t *testing.T) {
	baseNeed := FactNeed{
		ID:               "deadline.date",
		FactKey:          "deadline.date",
		ValueType:        facts.ValueTypeString,
		Importance:       ImportanceRequired,
		Prompt:           "What is the confirmed deadline?",
		Reason:           "The action needs an established deadline.",
		ScopeID:          "submission.prepare",
		ScopeDescription: "Preparing this submission",
	}

	fact := makeStringFact(
		t,
		"deadline.date",
		"2026-12-20",
		facts.FactStatusEstimated,
	)

	generator, err := NewGenerator([]FactNeed{baseNeed})
	if err != nil {
		t.Fatal(err)
	}

	result, err := generator.Generate(makeInput(t, fact), Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 1 ||
		result.Questions[0].ReasonCode != "fact_status_not_accepted" {
		t.Fatal("estimated fact should require confirmation by default")
	}

	baseNeed.AcceptedStatuses = []facts.FactStatus{
		facts.FactStatusConfirmed,
		facts.FactStatusEstimated,
	}

	generator, err = NewGenerator([]FactNeed{baseNeed})
	if err != nil {
		t.Fatal(err)
	}

	result, err = generator.Generate(makeInput(t, fact), Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 0 {
		t.Fatal("explicitly accepted estimated fact should not generate a question")
	}
}

func TestUnknownFactProducesUnknownReasonCode(t *testing.T) {
	generator, err := NewGenerator([]FactNeed{
		{
			ID:               "research.topic",
			FactKey:          "research.topic",
			ValueType:        facts.ValueTypeString,
			Importance:       ImportanceRequired,
			Prompt:           "What is the research topic?",
			Reason:           "The topic is needed to scope this research action.",
			ScopeID:          "research.scope",
			ScopeDescription: "Scoping this research",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	unknown := makeUnknownFact(
		t,
		"research.topic",
		facts.ValueTypeString,
	)

	result, err := generator.Generate(makeInput(t, unknown), Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 1 ||
		result.Questions[0].ReasonCode != "fact_unknown" {
		t.Fatalf("unexpected result: %+v", result.Questions)
	}
}

func TestHelpfulAndOptionalQuestionsRequireOptIn(t *testing.T) {
	generator, err := NewGenerator([]FactNeed{
		{
			ID:         "project.name",
			FactKey:    "project.name",
			ValueType:  facts.ValueTypeString,
			Importance: ImportanceHelpful,
			Prompt:     "What should the project be called?",
			Reason:     "A name improves the proposal presentation.",
		},
		{
			ID:         "project.color",
			FactKey:    "project.color",
			ValueType:  facts.ValueTypeString,
			Importance: ImportanceOptional,
			Prompt:     "Do you have a preferred project color?",
			Reason:     "A color can help organize the project visually.",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := generator.Generate(corerules.RuleInput{}, Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 0 || len(result.Scopes) != 0 {
		t.Fatal("helpful and optional facts should not be requested by default")
	}

	result, err = generator.Generate(
		corerules.RuleInput{},
		Options{IncludeHelpful: true},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 1 ||
		result.Questions[0].Importance != ImportanceHelpful ||
		result.Questions[0].BlocksScope {
		t.Fatal("helpful question should not block a scope")
	}

	result, err = generator.Generate(
		corerules.RuleInput{},
		Options{IncludeOptional: true},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 1 ||
		result.Questions[0].Importance != ImportanceOptional ||
		result.Questions[0].BlocksScope {
		t.Fatal("optional question should only appear when requested")
	}

	result, err = generator.Generate(
		corerules.RuleInput{},
		Options{
			IncludeHelpful:  true,
			IncludeOptional: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Questions) != 2 ||
		result.Questions[0].Importance != ImportanceHelpful ||
		result.Questions[1].Importance != ImportanceOptional {
		t.Fatal("non-blocking questions are not in deterministic importance order")
	}
}

func TestRequiredFactBlocksOnlyItsDeclaredScope(t *testing.T) {
	generator, err := NewGenerator([]FactNeed{
		{
			ID:               "application.portfolio",
			FactKey:          "application.portfolio",
			ValueType:        facts.ValueTypeBoolean,
			Importance:       ImportanceRequired,
			Prompt:           "Is a portfolio required for this application?",
			Reason:           "This particular application requires a portfolio decision.",
			ScopeID:          "application.submit",
			ScopeDescription: "Submitting this application",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := generator.Generate(corerules.RuleInput{}, Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Scopes) != 1 ||
		result.Scopes[0].ScopeID != "application.submit" {
		t.Fatal("missing fact did not remain scoped to the application action")
	}

	if result.Questions[0].ScopeDescription != "Submitting this application" {
		t.Fatal("question did not preserve its specific action scope")
	}

	if result.Questions[0].BlocksScope == false {
		t.Fatal("required fact must block its declared action scope")
	}
}

func TestGeneratorRejectsInvalidNeedsAndTypeMismatch(t *testing.T) {
	valid := FactNeed{
		ID:               "project.title",
		FactKey:          "project.title",
		ValueType:        facts.ValueTypeString,
		Importance:       ImportanceRequired,
		Prompt:           "What is the project title?",
		Reason:           "A title is needed to create the project.",
		ScopeID:          "project.create",
		ScopeDescription: "Creating this project",
	}

	if _, err := NewGenerator([]FactNeed{valid, valid}); !errors.Is(err, ErrDuplicateNeedID) {
		t.Fatalf("duplicate need error = %v", err)
	}

	invalidScope := valid
	invalidScope.ScopeID = ""

	if _, err := NewGenerator([]FactNeed{invalidScope}); !errors.Is(err, ErrInvalidNeedScope) {
		t.Fatalf("missing scope error = %v", err)
	}

	unknownAccepted := valid
	unknownAccepted.AcceptedStatuses = []facts.FactStatus{
		facts.FactStatusUnknown,
	}

	if _, err := NewGenerator([]FactNeed{unknownAccepted}); !errors.Is(err, ErrInvalidAcceptedStatus) {
		t.Fatalf("unknown accepted status error = %v", err)
	}

	generator, err := NewGenerator([]FactNeed{valid})
	if err != nil {
		t.Fatal(err)
	}

	wrongValue := facts.NewIntegerValue(42)

	wrongFact := makeClarificationFact(
		t,
		"project.title",
		facts.ValueTypeInteger,
		facts.FactStatusConfirmed,
		wrongValue,
	)

	if _, err := generator.Generate(makeInput(t, wrongFact), Options{}); !errors.Is(err, ErrFactTypeMismatch) {
		t.Fatalf("fact type mismatch error = %v", err)
	}
}

func TestNeedsReturnsDefensiveCopy(t *testing.T) {
	need := FactNeed{
		ID:               "project.title",
		FactKey:          "project.title",
		ValueType:        facts.ValueTypeString,
		Importance:       ImportanceRequired,
		Prompt:           "What is the project title?",
		Reason:           "A title is needed to create the project.",
		ScopeID:          "project.create",
		ScopeDescription: "Creating this project",
	}

	generator, err := NewGenerator([]FactNeed{need})
	if err != nil {
		t.Fatal(err)
	}

	returned := generator.Needs()
	returned[0].AcceptedStatuses[0] = facts.FactStatusEstimated

	if generator.Needs()[0].AcceptedStatuses[0] != facts.FactStatusConfirmed {
		t.Fatal("mutating returned needs changed generator configuration")
	}
}
