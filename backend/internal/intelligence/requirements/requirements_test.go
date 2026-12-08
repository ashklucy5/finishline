package requirements

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func testRef(kind NodeKind, id string) NodeRef {
	return NodeRef{
		Kind: kind,
		ID:   id,
	}
}

func testApplicationRequirementSet(t *testing.T) *RequirementSet {
	t.Helper()

	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "university-application",
		Target: testRef(
			NodeKindProject,
			"university-application",
		),
		Groups: []RequirementGroup{
			{
				ID:          "application-form",
				Description: "The application form must be completed.",
				Mode:        GroupModeAll,
				Strength:    RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "complete-form"),
				},
			},
			{
				ID:          "acceptable-cv",
				Description: "An existing or newly prepared CV is acceptable.",
				Mode:        GroupModeAny,
				Strength:    RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindFact, "application.existing_cv"),
					testRef(NodeKindTask, "prepare-new-cv"),
				},
			},
			{
				ID:          "portfolio",
				Description: "Portfolio improvement is recommended.",
				Mode:        GroupModeAll,
				Strength:    RequirementRecommended,
				Members: []NodeRef{
					testRef(NodeKindTask, "improve-portfolio"),
				},
			},
			{
				ID:          "interview-practice",
				Description: "Additional interview practice is optional.",
				Mode:        GroupModeAll,
				Strength:    RequirementOptional,
				Members: []NodeRef{
					testRef(NodeKindTask, "practice-interview"),
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("NewSet(): %v", err)
	}

	return set
}

func TestApplicationRequiresFormAndOneAcceptableCVRoute(t *testing.T) {
	set := testApplicationRequirementSet(t)

	input := EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "complete-form"):           MemberSatisfied,
			testRef(NodeKindFact, "application.existing_cv"): MemberUnavailable,
			testRef(NodeKindTask, "prepare-new-cv"):          MemberPending,
		},
	}

	result, err := set.Evaluate(input)
	if err != nil {
		t.Fatalf("Evaluate(): %v", err)
	}

	if result.Readiness != ReadinessNeedsAction {
		t.Fatalf("readiness = %s, want needs_action", result.Readiness)
	}

	if !reflect.DeepEqual(
		result.NextActions,
		[]NodeRef{testRef(NodeKindTask, "prepare-new-cv")},
	) {
		t.Fatalf("next actions = %#v", result.NextActions)
	}

	if len(result.AlternativeRoutes) != 1 {
		t.Fatalf("alternative routes = %#v", result.AlternativeRoutes)
	}

	if result.AlternativeRoutes[0].GroupID != "acceptable-cv" ||
		!reflect.DeepEqual(
			result.AlternativeRoutes[0].Options,
			[]NodeRef{testRef(NodeKindTask, "prepare-new-cv")},
		) {
		t.Fatalf("unexpected alternative route: %#v", result.AlternativeRoutes[0])
	}
}

func TestApplicationReadyWhenExistingCVSatisfiesAlternative(t *testing.T) {
	set := testApplicationRequirementSet(t)

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "complete-form"):           MemberSatisfied,
			testRef(NodeKindFact, "application.existing_cv"): MemberSatisfied,
			testRef(NodeKindTask, "prepare-new-cv"):          MemberPending,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessReady {
		t.Fatalf("readiness = %s, want ready", result.Readiness)
	}

	if len(result.NextActions) != 0 {
		t.Fatalf("next actions = %#v, want none", result.NextActions)
	}

	if len(result.AlternativeRoutes) != 0 {
		t.Fatalf("satisfied OR group should not expose an alternative route: %#v", result.AlternativeRoutes)
	}
}

func TestSkippedOptionalPreparationDoesNotBlockObjective(t *testing.T) {
	set := testApplicationRequirementSet(t)

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "complete-form"):           MemberSatisfied,
			testRef(NodeKindFact, "application.existing_cv"): MemberSatisfied,
			testRef(NodeKindTask, "improve-portfolio"):       MemberSkipped,
			testRef(NodeKindTask, "practice-interview"):      MemberSkipped,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessReady {
		t.Fatalf("readiness = %s, want ready", result.Readiness)
	}

	if len(result.BlockingGroups) != 0 {
		t.Fatalf("optional activities incorrectly blocked objective: %#v", result.BlockingGroups)
	}

	if len(result.RecommendedActions) != 0 ||
		len(result.OptionalActions) != 0 {
		t.Fatal("skipped activities should not appear as pending actions")
	}

	if len(result.NextActions) != 0 {
		t.Fatal("optional preparation should not become a mandatory next action")
	}
}

func TestRecommendedSupportDoesNotBlockObjective(t *testing.T) {
	set := testApplicationRequirementSet(t)

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "complete-form"):           MemberSatisfied,
			testRef(NodeKindFact, "application.existing_cv"): MemberSatisfied,
			testRef(NodeKindTask, "improve-portfolio"):       MemberPending,
			testRef(NodeKindTask, "practice-interview"):      MemberPending,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessReady {
		t.Fatalf("readiness = %s, want ready", result.Readiness)
	}

	if len(result.NextActions) != 0 {
		t.Fatal("recommended preparation became mandatory")
	}

	if !reflect.DeepEqual(
		result.RecommendedActions,
		[]NodeRef{testRef(NodeKindTask, "improve-portfolio")},
	) {
		t.Fatalf("recommended actions = %#v", result.RecommendedActions)
	}

	if !reflect.DeepEqual(
		result.OptionalActions,
		[]NodeRef{testRef(NodeKindTask, "practice-interview")},
	) {
		t.Fatalf("optional actions = %#v", result.OptionalActions)
	}
}

func TestRequiredANDGroupBlocksWhenPrerequisiteIsUnavailable(t *testing.T) {
	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "required-documents",
		Target:        testRef(NodeKindProject, "application"),
		Groups: []RequirementGroup{
			{
				ID:       "all-documents",
				Mode:     GroupModeAll,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "application-form"),
					testRef(NodeKindFact, "eligibility.confirmed"),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "application-form"):      MemberSatisfied,
			testRef(NodeKindFact, "eligibility.confirmed"): MemberUnavailable,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessBlocked {
		t.Fatalf("readiness = %s, want blocked", result.Readiness)
	}

	if !reflect.DeepEqual(
		result.BlockingGroups,
		[]string{"all-documents"},
	) {
		t.Fatalf("blocking groups = %#v", result.BlockingGroups)
	}
}

func TestORGroupBlocksOnlyWhenEveryAlternativeIsUnviable(t *testing.T) {
	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "document-alternatives",
		Target:        testRef(NodeKindProject, "application"),
		Groups: []RequirementGroup{
			{
				ID:       "document-route",
				Mode:     GroupModeAny,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "use-existing-document"),
					testRef(NodeKindTask, "request-new-document"),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "use-existing-document"): MemberSkipped,
			testRef(NodeKindTask, "request-new-document"):  MemberUnavailable,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessBlocked {
		t.Fatalf("readiness = %s, want blocked", result.Readiness)
	}

	if len(result.AlternativeRoutes) != 0 {
		t.Fatal("unviable alternatives must not be presented as available routes")
	}
}

func TestANDGroupRequiresEveryMember(t *testing.T) {
	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "and-requirements",
		Target:        testRef(NodeKindProject, "project"),
		Groups: []RequirementGroup{
			{
				ID:       "all-prerequisites",
				Mode:     GroupModeAll,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "first"),
					testRef(NodeKindTask, "second"),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "first"):  MemberSatisfied,
			testRef(NodeKindTask, "second"): MemberPending,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessNeedsAction {
		t.Fatalf("readiness = %s, want needs_action", result.Readiness)
	}

	if !reflect.DeepEqual(
		result.NextActions,
		[]NodeRef{testRef(NodeKindTask, "second")},
	) {
		t.Fatalf("next actions = %#v", result.NextActions)
	}
}

func TestORGroupOffersMultipleViableAlternativeRoutes(t *testing.T) {
	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "alternative-routes",
		Target:        testRef(NodeKindProject, "project"),
		Groups: []RequirementGroup{
			{
				ID:       "choose-route",
				Mode:     GroupModeAny,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "route-a"),
					testRef(NodeKindTask, "route-b"),
					testRef(NodeKindTask, "route-c"),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "route-a"): MemberUnavailable,
			testRef(NodeKindTask, "route-b"): MemberPending,
			testRef(NodeKindTask, "route-c"): MemberInProgress,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessNeedsAction {
		t.Fatalf("readiness = %s, want needs_action", result.Readiness)
	}

	want := []NodeRef{
		testRef(NodeKindTask, "route-b"),
		testRef(NodeKindTask, "route-c"),
	}

	if !reflect.DeepEqual(result.NextActions, want) {
		t.Fatalf("next actions = %#v, want %#v", result.NextActions, want)
	}

	if len(result.AlternativeRoutes) != 1 ||
		!reflect.DeepEqual(result.AlternativeRoutes[0].Options, want) {
		t.Fatalf("alternative routes = %#v", result.AlternativeRoutes)
	}
}

func TestMissingMemberStateDefaultsToPending(t *testing.T) {
	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "missing-state",
		Target:        testRef(NodeKindProject, "project"),
		Groups: []RequirementGroup{
			{
				ID:       "required-task",
				Mode:     GroupModeAll,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "task-a"),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := set.Evaluate(EvaluationInput{})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessNeedsAction {
		t.Fatalf("readiness = %s, want needs_action", result.Readiness)
	}

	if result.Groups[0].Members[0].State != MemberPending {
		t.Fatalf("missing state = %s, want pending", result.Groups[0].Members[0].State)
	}
}

func TestEvaluationRejectsInvalidMemberState(t *testing.T) {
	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "invalid-state",
		Target:        testRef(NodeKindProject, "project"),
		Groups: []RequirementGroup{
			{
				ID:       "required-task",
				Mode:     GroupModeAll,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "task-a"),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "task-a"): "completed_maybe",
		},
	})

	if !errors.Is(err, ErrInvalidMemberState) {
		t.Fatalf("error = %v, want ErrInvalidMemberState", err)
	}
}

func TestNewSetRejectsInvalidRequirementDefinitions(t *testing.T) {
	base := RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "valid-set",
		Target:        testRef(NodeKindProject, "project"),
		Groups: []RequirementGroup{
			{
				ID:       "required",
				Mode:     GroupModeAll,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "task-a"),
				},
			},
		},
	}

	tests := []struct {
		name   string
		edit   func(*RequirementSetDocument)
		target error
	}{
		{
			name: "invalid schema",
			edit: func(d *RequirementSetDocument) {
				d.SchemaVersion = 99
			},
			target: ErrInvalidSchemaVersion,
		},
		{
			name: "duplicate group ID",
			edit: func(d *RequirementSetDocument) {
				d.Groups = append(d.Groups, d.Groups[0])
			},
			target: ErrDuplicateGroupID,
		},
		{
			name: "invalid mode",
			edit: func(d *RequirementSetDocument) {
				d.Groups[0].Mode = "xor"
			},
			target: ErrInvalidGroupMode,
		},
		{
			name: "invalid strength",
			edit: func(d *RequirementSetDocument) {
				d.Groups[0].Strength = "mandatory_maybe"
			},
			target: ErrInvalidStrength,
		},
		{
			name: "duplicate member",
			edit: func(d *RequirementSetDocument) {
				d.Groups[0].Members = append(
					d.Groups[0].Members,
					d.Groups[0].Members[0],
				)
			},
			target: ErrDuplicateMember,
		},
		{
			name: "self requirement",
			edit: func(d *RequirementSetDocument) {
				d.Groups[0].Members = []NodeRef{
					d.Target,
				}
			},
			target: ErrSelfRequirement,
		},
		{
			name: "invalid target",
			edit: func(d *RequirementSetDocument) {
				d.Target = testRef(NodeKindFact, "project.title")
			},
			target: ErrInvalidTarget,
		},
		{
			name: "invalid fact identifier",
			edit: func(d *RequirementSetDocument) {
				d.Groups[0].Members = []NodeRef{
					testRef(NodeKindFact, "Invalid Fact"),
				}
			},
			target: ErrInvalidMember,
		},
		{
			name: "empty group",
			edit: func(d *RequirementSetDocument) {
				d.Groups[0].Members = nil
			},
			target: ErrInvalidGroup,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			document := cloneDocument(base)
			test.edit(&document)

			_, err := NewSet(document)

			if !errors.Is(err, test.target) {
				t.Fatalf("error = %v, want %v", err, test.target)
			}
		})
	}
}

func TestRequirementSetDocumentIsDefensivelyCopied(t *testing.T) {
	set := testApplicationRequirementSet(t)

	first := set.Document()
	first.Groups[0].Members[0].ID = "tampered"
	first.Groups[0].Description = "tampered"

	second := set.Document()

	if second.Groups[0].Members[0].ID == "tampered" ||
		second.Groups[0].Description == "tampered" {
		t.Fatal("requirement document was not defensively copied")
	}
}

func TestRequirementSetJSONRoundTrip(t *testing.T) {
	set := testApplicationRequirementSet(t)

	encoded, err := json.Marshal(set.Document())
	if err != nil {
		t.Fatal(err)
	}

	var decoded RequirementSetDocument

	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}

	restored, err := NewSet(decoded)
	if err != nil {
		t.Fatal(err)
	}

	first, err := json.Marshal(set.Document())
	if err != nil {
		t.Fatal(err)
	}

	second, err := json.Marshal(restored.Document())
	if err != nil {
		t.Fatal(err)
	}

	if string(first) != string(second) {
		t.Fatalf("JSON round trip changed requirement definition:\n%s\n%s", first, second)
	}
}

func TestRequirementEvaluationIsDeterministic(t *testing.T) {
	set := testApplicationRequirementSet(t)

	input := EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "complete-form"):           MemberSatisfied,
			testRef(NodeKindFact, "application.existing_cv"): MemberUnavailable,
			testRef(NodeKindTask, "prepare-new-cv"):          MemberPending,
			testRef(NodeKindTask, "improve-portfolio"):       MemberPending,
		},
	}

	first, err := set.Evaluate(input)
	if err != nil {
		t.Fatal(err)
	}

	second, err := set.Evaluate(input)
	if err != nil {
		t.Fatal(err)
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
		t.Fatalf("evaluation is not deterministic:\n%s\n%s", firstJSON, secondJSON)
	}
}

func TestRequirementSetAllowsMultipleIndependentRequiredGroups(t *testing.T) {
	set, err := NewSet(RequirementSetDocument{
		SchemaVersion: CurrentSchemaVersion,
		ID:            "independent-requirements",
		Target:        testRef(NodeKindProject, "project"),
		Groups: []RequirementGroup{
			{
				ID:       "form",
				Mode:     GroupModeAll,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindTask, "form"),
				},
			},
			{
				ID:       "eligibility",
				Mode:     GroupModeAll,
				Strength: RequirementRequired,
				Members: []NodeRef{
					testRef(NodeKindFact, "eligibility.confirmed"),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := set.Evaluate(EvaluationInput{
		States: map[NodeRef]MemberState{
			testRef(NodeKindTask, "form"):                  MemberSatisfied,
			testRef(NodeKindFact, "eligibility.confirmed"): MemberPending,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.Readiness != ReadinessNeedsAction {
		t.Fatalf("readiness = %s, want needs_action", result.Readiness)
	}

	if !reflect.DeepEqual(
		result.PendingGroups,
		[]string{"eligibility"},
	) {
		t.Fatalf("pending groups = %#v", result.PendingGroups)
	}
}
