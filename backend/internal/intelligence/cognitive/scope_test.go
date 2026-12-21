package cognitive

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

func scopeReview(
	source objective.SourceStamp,
	unclear bool,
) objective.Review {
	r := objective.Review{
		Source: source,
	}

	for _, rule := range objective.Rubric() {
		f := objective.Finding{
			Criterion:   rule.Criterion,
			Coverage:    objective.Resolved,
			Reason:      "Reviewed fixture",
			EvidenceRef: objective.HowFactKey,
		}

		if unclear &&
			rule.Criterion == objective.Method {

			f.Coverage = objective.Partial
			f.CriticalGap = true
		}

		r.Findings = append(
			r.Findings,
			f,
		)
	}

	return r
}

func rootWithAnswers(
	t *testing.T,
) (
	objective.JournalState,
	*Network,
) {
	t.Helper()

	root, nodes, links := fixture(t)

	d, _ := root.Draft()

	source, err := d.Source()
	if err != nil {
		t.Fatal(err)
	}

	r := scopeReview(
		source,
		true,
	)

	spec := objective.QuestionSpec{
		Key:       "storage",
		Criterion: objective.Method,
		Prompt:    "Where is your portfolio stored?",
		Reason:    "Resource location",
	}

	root = change(
		t,
		root,
		objective.Change{
			Kind: objective.RecordObjectiveReview,
			At:   now,

			Review: &objective.ReviewChange{
				Policy: objective.RubricV1,
				Review: r,

				Questions: []objective.QuestionSpec{
					spec,
				},
			},
		},
	)

	session, _ := root.Session()

	q, ok := session.NextQuestion()

	if !ok {
		t.Fatal("missing root question")
	}

	root = change(
		t,
		root,
		objective.Change{
			Kind: objective.RecordObjectiveResponse,
			At:   now,

			Response: &objective.ResponseChange{
				QuestionID: q.Question.ID,
				Kind:       objective.Answered,
				Text:       "  My local encrypted folder  ",
			},
		},
	)

	spec.Key = "format"

	spec.Prompt = "Which resume format?"

	root = change(
		t,
		root,
		objective.Change{
			Kind: objective.RecordObjectiveReview,
			At:   now,

			Review: &objective.ReviewChange{
				Policy: objective.RubricV1,
				Review: r,

				Questions: []objective.QuestionSpec{
					spec,
				},
			},
		},
	)

	session, _ = root.Session()

	q, ok = session.NextQuestion()

	if !ok {
		t.Fatal("missing second root question")
	}

	root = change(
		t,
		root,
		objective.Change{
			Kind: objective.RecordObjectiveResponse,
			At:   now,

			Response: &objective.ResponseChange{
				QuestionID: q.Question.ID,
				Kind:       objective.Deferred,
			},
		},
	)

	n, err := NewNetwork(
		root,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	return root, n
}

func openScope(
	t *testing.T,
	root objective.JournalState,
	n *Network,
	method string,
) Scope {
	t.Helper()

	s, err := NewScope(
		root,
		n,
		uid(11),
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	s, err = s.SubmitMethod(
		root,
		n,
		s.Stamp(),
		method,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func reviewedScope(
	t *testing.T,
	root objective.JournalState,
	n *Network,
	s Scope,
	unclear bool,
) Scope {
	t.Helper()

	source, err := s.ReviewSource()
	if err != nil {
		t.Fatal(err)
	}

	s, err = s.ApplyReview(
		root,
		n,
		ScopedReview{
			Source: s.Stamp(),

			Review: scopeReview(
				source,
				unclear,
			),
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestScopeInheritanceAndQuestionGate(
	t *testing.T,
) {
	root, n := rootWithAnswers(t)

	s, err := NewScope(
		root,
		n,
		uid(11),
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	ctx := s.Context()

	if ctx.RootWhat != "Find a job" ||
		ctx.RootWhy != "Earn an income" ||
		ctx.RootHow != "Prepare my resume and apply" ||
		len(ctx.InheritedAnswers) != 1 ||
		ctx.Node.ID != uid(11) {

		t.Fatal(ctx)
	}

	ctx.InheritedAnswers[0].Text =
		"changed"

	ctx.Neighborhood.Nodes[0].Title =
		"changed"

	if reflect.DeepEqual(
		ctx,
		s.Context(),
	) {
		t.Fatal("mutable context")
	}

	if _, err := s.Evidence(); !errors.Is(
		err,
		ErrMethodRequired,
	) {
		t.Fatal(err)
	}

	if _, ok := s.NextQuestion(); ok {
		t.Fatal("question before method")
	}

	if _, err := s.ApplyReview(
		root,
		n,

		ScopedReview{
			Source: s.Stamp(),
		},

		now,
	); !errors.Is(
		err,
		ErrMethodRequired,
	) {
		t.Fatal(err)
	}

	s, err = s.SubmitMethod(
		root,
		n,
		s.Stamp(),
		"  Reuse my own resume layout  ",
		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if status, ok := s.Status(); !ok ||
		status != objective.NeedsAssessment {

		t.Fatal(status)
	}

	input, err := s.Evidence()
	if err != nil {
		t.Fatal(err)
	}

	parent, _ := root.Session()

	parentInput, err := parent.Evidence()
	if err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{
		objective.WhatFactKey,
		objective.WhyFactKey,
		objective.AnswerFactPrefix + "storage",
	} {
		f, ok := input.Fact(key)

		p, pok := parentInput.Fact(key)

		if !ok ||
			!pok ||
			f.ID() != p.ID() ||
			!reflect.DeepEqual(
				f.Evidence(),
				p.Evidence(),
			) {

			t.Fatal(key)
		}
	}

	for key, want := range map[string]string{
		objective.HowFactKey: "  Reuse my own resume layout  ",

		objective.ParentHowFactKey: "Prepare my resume and apply",
	} {
		f, ok := input.Fact(key)

		if !ok {
			t.Fatal(key)
		}

		got, ok := f.Value().StringValue()

		if !ok || got != want {
			t.Fatal(key, got)
		}
	}

	if _, ok := input.Fact(
		objective.AnswerFactPrefix + "format",
	); ok {
		t.Fatal(
			"deferred answer became evidence",
		)
	}

	source, err := s.ReviewSource()
	if err != nil {
		t.Fatal(err)
	}

	r := scopeReview(
		source,
		true,
	)

	r.Findings[3].EvidenceRef =
		objective.AnswerFactPrefix + "storage"

	specs := []objective.QuestionSpec{
		{
			Key:       "storage",
			Criterion: objective.Method,
			Prompt:    "Where is it saved?",
			Reason:    "Already answered",
		},
		{
			Key:       "storage_again",
			Criterion: objective.Method,
			Prompt:    "  WHERE is your portfolio stored?  ",
			Reason:    "Repeated prompt",
		},
		{
			Key:       "format",
			Criterion: objective.Method,
			Prompt:    "Which resume format?",
			Reason:    "Previously deferred",

			Suggestions: []string{
				"PDF",
				"DOCX",
			},
		},
	}

	s, err = s.ApplyReview(
		root,
		n,

		ScopedReview{
			Source:    s.Stamp(),
			Review:    r,
			Questions: specs,
		},

		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	q, ok := s.NextQuestion()

	if !ok ||
		q.Question.FactKey !=
			objective.AnswerFactPrefix+"format" {

		t.Fatal(q)
	}

	old := s

	s, err = s.Respond(
		root,
		n,
		s.Stamp(),

		objective.ResponseChange{
			QuestionID: q.Question.ID,
			Kind:       objective.Answered,
			Text:       "  My custom text format  ",
		},

		now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := s.Assessment(); ok {
		t.Fatal("stale assessment retained")
	}

	if len(s.Responses()) != 1 ||
		len(old.Responses()) != 0 ||
		s.Responses()[0].Text !=
			"  My custom text format  " {

		t.Fatal(s.Responses())
	}

	if len(parent.Responses()) != 2 {
		t.Fatal("root responses changed")
	}

	input, err = s.Evidence()
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := input.Fact(
		q.Question.FactKey,
	); !ok {
		t.Fatal("local answer missing")
	}

	s = reviewedScope(
		t,
		root,
		n,
		s,
		false,
	)

	if status, ok := s.Status(); !ok ||
		status != objective.AssistanceDormant {

		t.Fatal(status)
	}

	if _, ok := s.NextQuestion(); ok {
		t.Fatal("dormant question")
	}
}

func TestScopeStaleAndDivergentStates(
	t *testing.T,
) {
	root, nodes, links := fixture(t)

	n, err := NewNetwork(
		root,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewScope(
		root,
		n,
		uid(10),
		now,
	); !errors.Is(
		err,
		ErrInvalidScope,
	) {
		t.Fatal(err)
	}

	a := openScope(
		t,
		root,
		n,
		"first method",
	)

	b := openScope(
		t,
		root,
		n,
		"second method",
	)

	if a.Stamp().Revision !=
		b.Stamp().Revision ||
		a.Stamp() == b.Stamp() {

		t.Fatal("divergent stamp")
	}

	source, err := a.ReviewSource()
	if err != nil {
		t.Fatal(err)
	}

	review := ScopedReview{
		Source: a.Stamp(),

		Review: scopeReview(
			source,
			true,
		),
	}

	if _, err := b.ApplyReview(
		root,
		n,
		review,
		now,
	); !errors.Is(
		err,
		ErrStaleScope,
	) {
		t.Fatal(err)
	}

	nodes[1].Title = "Changed node"

	changed, err := NewNetwork(
		root,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := a.ApplyReview(
		root,
		changed,
		review,
		now,
	); !errors.Is(
		err,
		ErrStaleScope,
	) {
		t.Fatal(err)
	}

	a = reviewedScope(
		t,
		root,
		n,
		a,
		true,
	)

	before := a

	a, err = a.SubmitMethod(
		root,
		n,
		a.Stamp(),
		"another method",
		now.Add(time.Second),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := a.Assessment(); ok {
		t.Fatal(
			"method edit retained assessment",
		)
	}

	if _, ok := before.Assessment(); !ok {
		t.Fatal("old assessment lost")
	}

	if _, err := a.SubmitMethod(
		root,
		n,
		a.Stamp(),
		"another method",
		now,
	); !errors.Is(
		err,
		ErrInvalidScope,
	) {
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
				Text:     "Different root method",
			},
		},
	)

	if _, err := a.SubmitMethod(
		root,
		n,
		a.Stamp(),
		"another",
		now.Add(time.Second),
	); !errors.Is(
		err,
		ErrStaleScope,
	) {
		t.Fatal(err)
	}
}

func TestScopeExpansionIsAnchoredAndProposalOnly(
	t *testing.T,
) {
	root, nodes, links := fixture(t)

	n, err := NewNetwork(
		root,
		uid(10),
		nodes,
		links,
	)
	if err != nil {
		t.Fatal(err)
	}

	original := n.Snapshot()

	s := openScope(
		t,
		root,
		n,
		"prepare my resume",
	)

	additions := []Node{
		{
			ID:    uid(21),
			Kind:  Decision,
			Title: "Choose layout",
		},
		{
			ID:    uid(22),
			Kind:  Preparation,
			Title: "Collect achievements",
		},
	}

	connections := []Link{
		{
			uid(11),
			uid(21),
			Requires,
		},
		{
			uid(22),
			uid(21),
			Supports,
		},
		{
			uid(22),
			uid(12),
			RelatedTo,
		},
	}

	if _, err := s.ProposeExpansion(
		root,
		n,
		s.Stamp(),
		objective.Method,
		"Missing detail",
		additions,
		connections,
	); !errors.Is(
		err,
		ErrInvalidExpansion,
	) {
		t.Fatal(err)
	}

	s = reviewedScope(
		t,
		root,
		n,
		s,
		true,
	)

	p, err := s.ProposeExpansion(
		root,
		n,
		s.Stamp(),
		objective.Method,
		"Missing detail",
		additions,
		connections,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(p.Candidate.Nodes) !=
		len(original.Nodes)+2 ||
		p.Source != s.Stamp() ||
		!reflect.DeepEqual(
			original,
			n.Snapshot(),
		) {

		t.Fatal(
			"proposal mutated network",
		)
	}

	candidate, err := RestoreNetwork(
		root,
		p.Candidate,
	)
	if err != nil {
		t.Fatal(err)
	}

	// A child Node may itself be explored and clarified
	// inside this candidate network.
	if _, err := NewScope(
		root,
		candidate,
		uid(22),
		now,
	); err != nil {
		t.Fatal(err)
	}

	p.Candidate.Nodes[0].Title =
		"changed proposal"

	if !reflect.DeepEqual(
		original,
		n.Snapshot(),
	) {
		t.Fatal("aliased proposal")
	}

	for _, bad := range [][]Link{
		{
			{
				uid(12),
				uid(21),
				RelatedTo,
			},
			{
				uid(21),
				uid(22),
				Supports,
			},
		},

		append(
			append(
				[]Link(nil),
				connections...,
			),

			Link{
				uid(11),
				uid(12),
				Supports,
			},
		),
	} {
		if _, err := s.ProposeExpansion(
			root,
			n,
			s.Stamp(),
			objective.Method,
			"Missing detail",
			additions,
			bad,
		); !errors.Is(
			err,
			ErrInvalidExpansion,
		) {
			t.Fatal(err)
		}
	}

	bound := append(
		[]Node(nil),
		additions...,
	)

	bound[1].Reference = Reference{
		TaskReference,
		uid(99),
	}

	if _, err := s.ProposeExpansion(
		root,
		n,
		s.Stamp(),
		objective.Method,
		"Missing detail",
		bound,
		connections,
	); !errors.Is(
		err,
		ErrInvalidExpansion,
	) {
		t.Fatal(err)
	}

	if _, err := s.ProposeExpansion(
		root,
		n,
		s.Stamp(),
		objective.Outcome,
		"Already resolved",
		additions,
		connections,
	); !errors.Is(
		err,
		ErrInvalidExpansion,
	) {
		t.Fatal(err)
	}

	s = reviewedScope(
		t,
		root,
		n,
		s,
		false,
	)

	if _, err := s.ProposeExpansion(
		root,
		n,
		s.Stamp(),
		objective.Method,
		"Unnecessary",
		additions,
		connections,
	); !errors.Is(
		err,
		ErrInvalidExpansion,
	) {
		t.Fatal(err)
	}
}
