package graph

import (
	"errors"
	"reflect"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/requirements"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func taskReference(taskID id.UUID) requirements.NodeRef {
	return requirements.NodeRef{
		Kind: requirements.NodeKindTask,
		ID:   taskID.String(),
	}
}

func TestGraphIntegratesORRequirementsAndAlternativeRoutes(t *testing.T) {
	unavailable := graphTestID(t, 1)
	target := graphTestID(t, 2)
	alternative := graphTestID(t, 3)

	graph, err := NewGraph(
		[]Node{
			{ID: unavailable, State: NodeUnavailable},
			{ID: target, State: NodePending},
			{ID: alternative, State: NodePending},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	set, err := requirements.NewSet(requirements.RequirementSetDocument{
		SchemaVersion: requirements.CurrentSchemaVersion,
		ID:            "target-prerequisites",
		Target:        taskReference(target),
		Groups: []requirements.RequirementGroup{
			{
				ID:       "acceptable-route",
				Mode:     requirements.GroupModeAny,
				Strength: requirements.RequirementRequired,
				Members: []requirements.NodeRef{
					taskReference(unavailable),
					taskReference(alternative),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := graph.Analyze(AnalysisInput{
		RequirementSets: map[id.UUID]*requirements.RequirementSet{
			target: set,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	evaluation := findNodeEvaluation(t, result, target)

	if evaluation.StartPermitted {
		t.Fatal("target can start before a required alternative is satisfied")
	}

	if evaluation.Requirements == nil ||
		evaluation.Requirements.Readiness != requirements.ReadinessNeedsAction {
		t.Fatal("target requirement readiness was not preserved")
	}

	if len(evaluation.Requirements.AlternativeRoutes) != 1 {
		t.Fatalf("alternative routes = %#v", evaluation.Requirements.AlternativeRoutes)
	}

	want := []requirements.NodeRef{
		taskReference(alternative),
	}

	if !reflect.DeepEqual(evaluation.Requirements.AlternativeRoutes[0].Options, want) {
		t.Fatalf("alternative options = %#v, want %#v",
			evaluation.Requirements.AlternativeRoutes[0].Options, want)
	}

	if !reflect.DeepEqual(evaluation.Requirements.NextActions, want) {
		t.Fatalf("requirement next actions = %#v, want %#v",
			evaluation.Requirements.NextActions, want)
	}

	if evaluation.ReadyToStart {
		t.Fatal("target was incorrectly included as ready to start")
	}
}

func TestGraphAllowsTargetWhenAnyRequiredRouteIsSatisfied(t *testing.T) {
	existing := graphTestID(t, 1)
	target := graphTestID(t, 2)
	alternative := graphTestID(t, 3)

	graph, err := NewGraph(
		[]Node{
			{ID: existing, State: NodeCompleted},
			{ID: target, State: NodePending},
			{ID: alternative, State: NodePending},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	set, err := requirements.NewSet(requirements.RequirementSetDocument{
		SchemaVersion: requirements.CurrentSchemaVersion,
		ID:            "acceptable-cv",
		Target:        taskReference(target),
		Groups: []requirements.RequirementGroup{
			{
				ID:       "cv-route",
				Mode:     requirements.GroupModeAny,
				Strength: requirements.RequirementRequired,
				Members: []requirements.NodeRef{
					taskReference(existing),
					taskReference(alternative),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := graph.Analyze(AnalysisInput{
		RequirementSets: map[id.UUID]*requirements.RequirementSet{
			target: set,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	evaluation := findNodeEvaluation(t, result, target)

	if !evaluation.RequirementsReady ||
		!evaluation.StartPermitted ||
		!evaluation.ReadyToStart {
		t.Fatal("satisfied alternative did not permit target readiness")
	}

	if len(evaluation.Requirements.AlternativeRoutes) != 0 {
		t.Fatal("satisfied OR requirement still advertises alternatives")
	}
}

func TestGraphANDRequirementCombinesTaskAndExternalFactStates(t *testing.T) {
	preparation := graphTestID(t, 1)
	target := graphTestID(t, 2)

	fact := requirements.NodeRef{
		Kind: requirements.NodeKindFact,
		ID:   "application.eligibility_confirmed",
	}

	graph, err := NewGraph(
		[]Node{
			{ID: preparation, State: NodeCompleted},
			{ID: target, State: NodePending},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	set, err := requirements.NewSet(requirements.RequirementSetDocument{
		SchemaVersion: requirements.CurrentSchemaVersion,
		ID:            "application-readiness",
		Target:        taskReference(target),
		Groups: []requirements.RequirementGroup{
			{
				ID:       "application-prerequisites",
				Mode:     requirements.GroupModeAll,
				Strength: requirements.RequirementRequired,
				Members: []requirements.NodeRef{
					taskReference(preparation),
					fact,
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := graph.Analyze(AnalysisInput{
		RequirementSets: map[id.UUID]*requirements.RequirementSet{
			target: set,
		},
		RequirementStates: map[id.UUID]map[requirements.NodeRef]requirements.MemberState{
			target: {
				fact: requirements.MemberPending,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	evaluation := findNodeEvaluation(t, result, target)

	if evaluation.RequirementsReady {
		t.Fatal("missing external eligibility fact was treated as satisfied")
	}

	if evaluation.StartPermitted {
		t.Fatal("target started without all required AND members")
	}

	if !reflect.DeepEqual(
		evaluation.Requirements.NextActions,
		[]requirements.NodeRef{fact},
	) {
		t.Fatalf("next actions = %#v, want eligibility fact",
			evaluation.Requirements.NextActions)
	}
}

func TestGraphRecommendedAndOptionalRequirementsDoNotBlockStart(t *testing.T) {
	recommended := graphTestID(t, 1)
	optional := graphTestID(t, 2)
	target := graphTestID(t, 3)

	graph, err := NewGraph(
		[]Node{
			{ID: recommended, State: NodeSkipped},
			{ID: optional, State: NodeSkipped},
			{ID: target, State: NodePending},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	set, err := requirements.NewSet(requirements.RequirementSetDocument{
		SchemaVersion: requirements.CurrentSchemaVersion,
		ID:            "advisory-preparation",
		Target:        taskReference(target),
		Groups: []requirements.RequirementGroup{
			{
				ID:       "recommended-support",
				Mode:     requirements.GroupModeAll,
				Strength: requirements.RequirementRecommended,
				Members: []requirements.NodeRef{
					taskReference(recommended),
				},
			},
			{
				ID:       "optional-practice",
				Mode:     requirements.GroupModeAll,
				Strength: requirements.RequirementOptional,
				Members: []requirements.NodeRef{
					taskReference(optional),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := graph.Analyze(AnalysisInput{
		RequirementSets: map[id.UUID]*requirements.RequirementSet{
			target: set,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	evaluation := findNodeEvaluation(t, result, target)

	if !evaluation.RequirementsReady ||
		!evaluation.StartPermitted ||
		!evaluation.ReadyToStart {
		t.Fatal("skipped advisory work incorrectly blocked the target")
	}
}

func TestGraphRejectsConflictingCanonicalAndRequirementTaskStates(t *testing.T) {
	preparation := graphTestID(t, 1)
	target := graphTestID(t, 2)

	graph, err := NewGraph(
		[]Node{
			{ID: preparation, State: NodeCompleted},
			{ID: target, State: NodePending},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	set, err := requirements.NewSet(requirements.RequirementSetDocument{
		SchemaVersion: requirements.CurrentSchemaVersion,
		ID:            "state-consistency",
		Target:        taskReference(target),
		Groups: []requirements.RequirementGroup{
			{
				ID:       "prerequisite",
				Mode:     requirements.GroupModeAll,
				Strength: requirements.RequirementRequired,
				Members: []requirements.NodeRef{
					taskReference(preparation),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = graph.Analyze(AnalysisInput{
		RequirementSets: map[id.UUID]*requirements.RequirementSet{
			target: set,
		},
		RequirementStates: map[id.UUID]map[requirements.NodeRef]requirements.MemberState{
			target: {
				taskReference(preparation): requirements.MemberPending,
			},
		},
	})

	if !errors.Is(err, ErrConflictingRequirementState) {
		t.Fatalf("error = %v, want ErrConflictingRequirementState", err)
	}
}

func TestGraphRejectsRequirementSetForDifferentTarget(t *testing.T) {
	target := graphTestID(t, 1)
	other := graphTestID(t, 2)

	graph, err := NewGraph(
		[]Node{
			{ID: target},
			{ID: other},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	set, err := requirements.NewSet(requirements.RequirementSetDocument{
		SchemaVersion: requirements.CurrentSchemaVersion,
		ID:            "wrong-target",
		Target:        taskReference(other),
		Groups: []requirements.RequirementGroup{
			{
				ID:       "required",
				Mode:     requirements.GroupModeAll,
				Strength: requirements.RequirementRequired,
				Members: []requirements.NodeRef{
					{
						Kind: requirements.NodeKindFact,
						ID:   "project.title",
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = graph.Analyze(AnalysisInput{
		RequirementSets: map[id.UUID]*requirements.RequirementSet{
			target: set,
		},
	})

	if !errors.Is(err, ErrInvalidRequirementTarget) {
		t.Fatalf("error = %v, want ErrInvalidRequirementTarget", err)
	}
}
