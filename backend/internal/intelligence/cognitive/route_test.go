package cognitive

import (
	"errors"
	"reflect"
	"testing"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/requirements"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestRouteCanonicalSelection(t *testing.T) {
	root, _, h, _ := historyWithScope(t)

	ids := []id.UUID{
		uid(13),
		uid(11),
		uid(12),
	}

	r, err := SelectRoute(root, h, ids, false)
	if err != nil {
		t.Fatal(err)
	}

	ids[0] = uid(99)

	same, err := SelectRoute(
		root,
		h,
		[]id.UUID{
			uid(11),
			uid(12),
			uid(13),
		},
		false,
	)
	if err != nil || same.Digest() != r.Digest() {
		t.Fatal(err)
	}

	d, err := r.Document()
	if err != nil {
		t.Fatal(err)
	}

	d.Selected[0] = uid(99)

	restored, err := RestoreRoute(
		root,
		h,
		r.JSON(),
	)
	if err != nil || restored.Digest() != r.Digest() {
		t.Fatal(err)
	}

	if _, err = RestoreRoute(
		root,
		h,
		r.JSON()+" ",
	); !errors.Is(err, ErrInvalidRoute) {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		ids  []id.UUID
		want error
	}{
		{
			nil,
			ErrInvalidRoute,
		},
		{
			[]id.UUID{uid(10)},
			ErrInvalidRoute,
		},
		{
			[]id.UUID{uid(11), uid(11)},
			ErrInvalidRoute,
		},
		{
			[]id.UUID{uid(99)},
			ErrUnknownNode,
		},
		{
			[]id.UUID{uid(13), uid(14)},
			ErrAlternativeConflict,
		},
	} {
		if _, err = SelectRoute(
			root,
			h,
			tc.ids,
			false,
		); !errors.Is(err, tc.want) {
			t.Fatalf("%v: %v", tc.ids, err)
		}
	}

	alt, err := SelectRoute(
		root,
		h,
		[]id.UUID{uid(14)},
		false,
	)

	if err != nil || alt.Digest() == r.Digest() {
		t.Fatal(err)
	}
}

func TestRouteStaleAfterJournalChange(t *testing.T) {
	root, _, h, entries := historyWithScope(t)

	r, err := SelectRoute(
		root,
		h,
		[]id.UUID{uid(11)},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: OpenNodeScope,
			At:   now,
			Scope: &ScopeChange{
				NodeID: uid(13),
			},
		},
	)

	if _, err = RestoreRoute(
		root,
		h,
		r.JSON(),
	); !errors.Is(err, ErrStaleRoute) {
		t.Fatal(err)
	}

	r, err = SelectRoute(
		root,
		h,
		[]id.UUID{uid(11)},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	root = change(
		t,
		root,
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   now,
			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Apply through agency",
			},
		},
	)

	if _, err = RestoreRoute(
		root,
		h,
		r.JSON(),
	); !errors.Is(err, ErrStaleRoute) {
		t.Fatal(err)
	}
}

func TestRouteProjectionPreservesExternalConstraints(t *testing.T) {
	root, _, h, _ := historyWithScope(t)

	r, err := SelectRoute(
		root,
		h,
		[]id.UUID{
			uid(11),
			uid(12),
			uid(13),
		},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	dep, err := task.NewTaskDependency(
		uid(90),
		uid(2),
		task.DependencyFinishToStart,
		15,
	)
	if err != nil {
		t.Fatal(err)
	}

	g, err := graph.NewGraph(
		[]graph.Node{
			{
				ID:    uid(1),
				State: graph.NodePending,
			},
			{
				ID:    uid(2),
				State: graph.NodePending,
			},
			{
				ID:    uid(90),
				State: graph.NodePending,
			},
		},
		[]task.TaskDependency{
			*dep,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	ref := requirements.NodeRef{
		Kind: requirements.NodeKindTask,
		ID:   uid(2).String(),
	}

	member := requirements.NodeRef{
		Kind: requirements.NodeKindCondition,
		ID:   "resume-reviewed",
	}

	set, err := requirements.NewSet(
		requirements.RequirementSetDocument{
			SchemaVersion: requirements.CurrentSchemaVersion,
			ID:            "resume",
			Target:        ref,
			Groups: []requirements.RequirementGroup{
				{
					ID:       "review",
					Mode:     requirements.GroupModeAll,
					Strength: requirements.RequirementRequired,
					Members: []requirements.NodeRef{
						member,
					},
				},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	p, err := ProjectRoute(
		root,
		h,
		r,
		g,
		graph.AnalysisInput{
			RequirementSets: map[id.UUID]*requirements.RequirementSet{
				uid(2): set,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(p.Work) != 2 ||
		len(p.Context) != 1 ||
		p.Context[0].ID != uid(12) ||
		p.Objective.ID != uid(10) {
		t.Fatal(p)
	}

	a, b := p.Work[0], p.Work[1]

	if a.Node.ID != uid(11) ||
		a.Observation != WorkObserved ||
		a.Evaluation == nil ||
		a.Evaluation.ReadyToStart ||
		a.Evaluation.RequirementsReady ||
		len(a.Evaluation.BlockingStartDependencies) != 1 {
		t.Fatal(a)
	}

	if b.Node.ID != uid(13) ||
		b.Observation != WorkUnbound ||
		b.Evaluation != nil {
		t.Fatal(b)
	}

	if len(p.InternalDependencies) != 0 ||
		len(p.ExternalDependencies) != 1 ||
		p.ExternalDependencies[0] != dep.Snapshot() ||
		!reflect.DeepEqual(
			p.ObservedOrder,
			[]id.UUID{uid(2)},
		) {
		t.Fatal(p)
	}

	found := false

	for _, l := range p.BoundaryLinks {
		if l.Relation == AlternativeTo {
			found = true
		}
	}

	if !found {
		t.Fatal("missing unselected alternative")
	}

	if p.RouteDigest != r.Digest() {
		t.Fatal("wrong source")
	}
}

func TestRouteProjectionExplicitRootAndMissingResource(t *testing.T) {
	root, _, h, _ := historyWithScope(t)

	r, err := SelectRoute(
		root,
		h,
		nil,
		true,
	)
	if err != nil {
		t.Fatal(err)
	}

	g, err := graph.NewGraph(
		[]graph.Node{
			{
				ID:    uid(1),
				State: graph.NodeCompleted,
			},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	p, err := ProjectRoute(
		root,
		h,
		r,
		g,
		graph.AnalysisInput{},
	)

	if err != nil ||
		len(p.Work) != 1 ||
		p.Work[0].Evaluation == nil ||
		p.Work[0].Evaluation.State != graph.NodeCompleted {
		t.Fatal(p, err)
	}

	r, err = SelectRoute(
		root,
		h,
		[]id.UUID{uid(11)},
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	p, err = ProjectRoute(
		root,
		h,
		r,
		g,
		graph.AnalysisInput{},
	)

	if err != nil ||
		len(p.Work) != 1 ||
		p.Work[0].Observation != WorkNotObserved ||
		p.Work[0].Evaluation != nil ||
		len(p.ObservedOrder) != 0 {
		t.Fatal(p, err)
	}

	if _, err = ProjectRoute(
		root,
		h,
		r,
		nil,
		graph.AnalysisInput{},
	); !errors.Is(err, ErrInvalidRouteProjection) {
		t.Fatal(err)
	}
}
