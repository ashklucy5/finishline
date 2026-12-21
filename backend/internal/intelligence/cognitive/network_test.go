package cognitive

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var now = time.Date(
	2026,
	12,
	9,
	12,
	0,
	0,
	0,
	time.UTC,
)

func uid(n byte) id.UUID {
	return id.UUID{n}
}

func change(
	t *testing.T,
	s objective.JournalState,
	c objective.Change,
) objective.JournalState {
	t.Helper()

	next, _, err := s.Prepare(
		s.Sequence(),
		c,
	)
	if err != nil {
		t.Fatal(err)
	}

	return next
}

func objectiveState(
	t *testing.T,
	taskID id.UUID,
) objective.JournalState {
	t.Helper()

	s, err := objective.NewJournal(taskID)
	if err != nil {
		t.Fatal(err)
	}

	s = change(
		t,
		s,
		objective.Change{
			Kind: objective.BeginObjective,
			At:   now,
		},
	)

	for _, a := range []objective.AnswerChange{
		{
			Question: objective.What,
			Text:     "Find a job",
		},
		{
			Question: objective.Why,
			Text:     "Earn an income",
		},
		{
			Question: objective.How,
			Text:     "Prepare my resume and apply",
		},
	} {
		s = change(
			t,
			s,
			objective.Change{
				Kind:   objective.SubmitObjectiveAnswer,
				At:     now,
				Answer: &a,
			},
		)
	}

	return s
}

func fixture(
	t *testing.T,
) (
	objective.JournalState,
	[]Node,
	[]Link,
) {
	t.Helper()

	s := objectiveState(
		t,
		uid(1),
	)

	nodes := []Node{
		{
			ID:    uid(10),
			Kind:  Objective,
			Title: "Find a job",

			Reference: Reference{
				TaskReference,
				uid(1),
			},
		},
		{
			ID:    uid(11),
			Kind:  Preparation,
			Title: "Prepare resume",

			Reference: Reference{
				TaskReference,
				uid(2),
			},
		},
		{
			ID:    uid(12),
			Kind:  Resource,
			Title: "Existing portfolio",

			Reference: Reference{
				NoteReference,
				uid(3),
			},
		},
		{
			ID:    uid(13),
			Kind:  Execution,
			Title: "Submit applications",
		},
		{
			ID:    uid(14),
			Kind:  Alternative,
			Title: "Recruitment agency",
		},
	}

	links := []Link{
		{uid(10), uid(11), Requires},
		{uid(11), uid(10), PartOf},
		{uid(11), uid(12), Requires},
		{uid(12), uid(13), Supports},

		// Semantic cycle.
		{uid(13), uid(11), Supports},

		{uid(13), uid(10), PartOf},
		{uid(14), uid(13), AlternativeTo},
	}

	return s, nodes, links
}

func TestNetworkExplorationAndSemanticCycles(
	t *testing.T,
) {
	s, nodes, links := fixture(t)

	n, err := NewNetwork(
		s,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	v, err := n.Explore(
		uid(10),
		0,
	)

	if err != nil ||
		len(v.Nodes) != 1 ||
		len(v.Links) != 0 ||
		!v.HasMore {

		t.Fatal(v, err)
	}

	v, err = n.Explore(
		uid(10),
		1,
	)

	if err != nil ||
		len(v.Nodes) != 3 ||
		len(v.Links) != 4 ||
		!v.HasMore {

		t.Fatal(v, err)
	}

	v, err = n.Explore(
		uid(10),
		2,
	)

	if err != nil ||
		len(v.Nodes) != 5 ||
		len(v.Links) != 7 ||
		v.HasMore {

		t.Fatal(v, err)
	}

	v, err = n.Explore(
		uid(12),
		1,
	)

	if err != nil ||
		len(v.Nodes) != 3 {

		t.Fatal(v, err)
	}

	if _, err := n.Explore(
		uid(99),
		1,
	); !errors.Is(
		err,
		ErrUnknownNode,
	) {
		t.Fatal(err)
	}

	for _, depth := range []int{
		-1,
		MaxExploreDepth + 1,
	} {
		if _, err := n.Explore(
			uid(10),
			depth,
		); !errors.Is(
			err,
			ErrInvalidDepth,
		) {
			t.Fatal(err)
		}
	}
}

func TestNetworkCanonicalSnapshotsAndIsolation(
	t *testing.T,
) {
	s, nodes, links := fixture(t)

	n, err := NewNetwork(
		s,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	want := n.Snapshot()

	for i, j := 0, len(nodes)-1; i < j; i, j = i+1, j-1 {
		nodes[i], nodes[j] = nodes[j], nodes[i]
	}

	for i, j := 0, len(links)-1; i < j; i, j = i+1, j-1 {
		links[i], links[j] = links[j], links[i]
	}

	// Reverse the symmetric alternative relationship.
	links[0].From, links[0].To =
		links[0].To, links[0].From

	other, err := NewNetwork(
		s,
		uid(10),
		nodes,
		links,
	)

	if err != nil ||
		!reflect.DeepEqual(
			want,
			other.Snapshot(),
		) {

		t.Fatal(err)
	}

	copyNetwork, err := RestoreNetwork(
		s,
		want,
	)

	if err != nil ||
		!reflect.DeepEqual(
			want,
			copyNetwork.Snapshot(),
		) {

		t.Fatal(err)
	}

	nodes[0].Title = "changed input"
	links[0].Relation = Blocks

	copyView := n.Snapshot()

	copyView.Nodes[0].Title = "changed output"
	copyView.Links[0].Relation = Blocks

	view, err := n.Explore(
		uid(10),
		2,
	)
	if err != nil {
		t.Fatal(err)
	}

	view.Nodes[0].Title = "changed view"
	view.Links[0].Relation = Blocks

	if !reflect.DeepEqual(
		want,
		n.Snapshot(),
	) {
		t.Fatal(
			"network mutated through external slices",
		)
	}
}

func TestNetworkRejectsInvalidNodes(
	t *testing.T,
) {
	s, nodes, links := fixture(t)

	for _, mutate := range []func([]Node){
		func(n []Node) {
			n[0].Reference.ID = uid(99)
		},

		func(n []Node) {
			n[0].Kind = Execution
		},

		func(n []Node) {
			n[1].Kind = Objective
		},

		func(n []Node) {
			n[1].ID = n[2].ID
		},

		func(n []Node) {
			n[1].Reference = n[0].Reference
		},

		func(n []Node) {
			n[2].Reference = Reference{
				TaskReference,
				uid(9),
			}
		},

		func(n []Node) {
			n[2].Reference.ID = id.UUID{}
		},

		func(n []Node) {
			n[1].Title = "  "
		},

		func(n []Node) {
			n[1].Detail = "bad\x00text"
		},

		func(n []Node) {
			n[1].Title = strings.Repeat(
				"x",
				513,
			)
		},
	} {
		bad := append(
			[]Node(nil),
			nodes...,
		)

		mutate(bad)

		if _, err := NewNetwork(
			s,
			uid(10),
			bad,
			links,
		); !errors.Is(
			err,
			ErrInvalidNode,
		) {
			t.Fatal(err)
		}
	}

	if _, err := NewNetwork(
		s,
		uid(10),
		nodes[:1],
		nil,
	); err != nil {

		t.Fatal(
			"simple objective must allow a single node",
			err,
		)
	}
}

func TestNetworkRejectsInvalidLinksAndContainment(
	t *testing.T,
) {
	s, nodes, links := fixture(t)

	for _, extra := range []Link{
		{uid(10), uid(10), RelatedTo},
		{uid(10), uid(99), Supports},

		{
			uid(10),
			uid(11),
			Relation("precedes"),
		},

		{uid(10), uid(11), Requires},
		{uid(13), uid(14), AlternativeTo},
		{uid(10), uid(11), PartOf},
	} {
		bad := append(
			append(
				[]Link(nil),
				links...,
			),
			extra,
		)

		if _, err := NewNetwork(
			s,
			uid(10),
			nodes,
			bad,
		); !errors.Is(
			err,
			ErrInvalidLink,
		) {
			t.Fatal(extra, err)
		}
	}

	cycle := append(
		append(
			[]Link(nil),
			links...,
		),

		Link{
			uid(11),
			uid(13),
			PartOf,
		},

		Link{
			uid(13),
			uid(11),
			PartOf,
		},
	)

	if _, err := NewNetwork(
		s,
		uid(10),
		nodes,
		cycle,
	); !errors.Is(
		err,
		ErrContainmentCycle,
	) {
		t.Fatal(err)
	}

	if _, err := NewNetwork(
		s,
		uid(10),
		nodes,
		links[:len(links)-1],
	); !errors.Is(
		err,
		ErrDisconnected,
	) {
		t.Fatal(err)
	}
}

func TestNetworkSourceBinding(
	t *testing.T,
) {
	empty, err := objective.NewJournal(
		uid(1),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewNetwork(
		empty,
		uid(10),
		nil,
		nil,
	); !errors.Is(
		err,
		objective.ErrIncompleteObjective,
	) {
		t.Fatal(err)
	}

	s, nodes, links := fixture(t)

	n, err := NewNetwork(
		s,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	d, _ := s.Draft()

	source, err := d.Source()
	if err != nil {
		t.Fatal(err)
	}

	// Divergent assessments of the same original draft at the same journal
	// sequence must not be treated as identical planning states.
	review := func(
		reason string,
	) objective.JournalState {
		return change(
			t,
			s,
			objective.Change{
				Kind: objective.RecordObjectiveReview,
				At:   now,

				Review: &objective.ReviewChange{
					Policy: objective.RubricV1,

					Review: objective.Review{
						Source: source,

						Findings: []objective.Finding{
							{
								Criterion: objective.Outcome,
								Coverage:  objective.Unassessed,
								Reason:    reason,
							},
						},
					},
				},
			},
		)
	}

	a := review("First assessment")
	b := review("Second assessment")

	if _, err := RestoreNetwork(
		a,
		n.Snapshot(),
	); !errors.Is(
		err,
		ErrStaleNetwork,
	) {
		t.Fatal(err)
	}

	n, err = NewNetwork(
		a,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := RestoreNetwork(
		b,
		n.Snapshot(),
	); !errors.Is(
		err,
		ErrStaleNetwork,
	) {
		t.Fatal(err)
	}

	if _, err := RestoreNetwork(
		a,
		n.Snapshot(),
	); err != nil {

		t.Fatal(err)
	}

	changed := change(
		t,
		a,
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   now,

			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Use a recruitment agency",
			},
		},
	)

	if _, err := RestoreNetwork(
		changed,
		n.Snapshot(),
	); !errors.Is(
		err,
		ErrStaleNetwork,
	) {
		t.Fatal(err)
	}
}

func TestNetworkSharedReferenceAcrossObjectives(
	t *testing.T,
) {
	s, nodes, links := fixture(t)

	first, err := NewNetwork(
		s,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	other := objectiveState(
		t,
		uid(8),
	)

	second, err := NewNetwork(
		other,
		uid(20),

		[]Node{
			{
				ID:    uid(20),
				Kind:  Objective,
				Title: "Apply for internship",

				Reference: Reference{
					TaskReference,
					uid(8),
				},
			},
			{
				ID:    uid(21),
				Kind:  Resource,
				Title: "Portfolio",

				Reference: Reference{
					NoteReference,
					uid(3),
				},
			},
		},

		[]Link{
			{
				uid(20),
				uid(21),
				Requires,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	a, _ := first.Node(uid(12))
	b, _ := second.Node(uid(21))

	if a.Reference != b.Reference ||
		a.ID == b.ID {

		t.Fatal(
			"resource identity not reused",
		)
	}
}
