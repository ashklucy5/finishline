package objective

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

func assistanceReview(
	t *testing.T,
	d Draft,
) Review {
	t.Helper()

	r := reviewed(t, d)

	for i := range r.Findings {
		r.Findings[i].EvidenceRef = HowFactKey
	}

	r.Findings[0].EvidenceRef = WhatFactKey

	return r
}

func websiteSession(
	t *testing.T,
) (Draft, Session, Review, []QuestionSpec) {
	t.Helper()

	d := complete(
		t,
		"Finish a website tomorrow at noon",
		"Earn money",
		"Build backend and frontend, connect APIs and host them",
	)

	s, err := NewSession(d)
	if err != nil {
		t.Fatal(err)
	}

	r := assistanceReview(t, d)

	r.Findings[0].Coverage = Partial
	r.Findings[0].CriticalGap = true
	r.Findings[1].Coverage = Partial

	specs := []QuestionSpec{
		{
			Key:       "storage",
			Criterion: Method,
			Prompt:    "How will you store data?",
			Reason:    "The storage method affects backend preparation.",
			Suggestions: []string{
				"Existing database",
				"Local files",
			},
		},
		{
			Key:       "deliverable",
			Criterion: Outcome,
			Prompt:    "What must be working by noon?",
			Reason:    "The completion condition is not yet defined.",
			Suggestions: []string{
				"Prototype",
				"Production release",
			},
		},
	}

	return d, s, r, specs
}

func applyAssistanceReview(
	t *testing.T,
	d Draft,
	s Session,
	r Review,
	specs []QuestionSpec,
) Session {
	t.Helper()

	next, err := s.ApplyReview(
		d,
		s.Revision(),
		r,
		specs,
		testTime,
	)
	if err != nil {
		t.Fatal(err)
	}

	return next
}

func TestAssistanceHumanFirstAndDormant(t *testing.T) {
	if _, err := NewSession(
		newTestDraft(t),
	); !errors.Is(err, ErrIncompleteObjective) {
		t.Fatal(err)
	}

	d := complete(
		t,
		"Drink two glasses of milk at 10 PM",
		"My mother asked me to",
		"Warm milk, pour into glass and drink",
	)

	s, err := NewSession(d)
	if err != nil {
		t.Fatal(err)
	}

	if s.Status() != NeedsAssessment {
		t.Fatal(s.Status())
	}

	if _, ok := s.NextQuestion(); ok {
		t.Fatal("question before assessment")
	}

	input, err := s.Evidence()
	if err != nil || input.Len() != 3 {
		t.Fatal(input, err)
	}

	for key, want := range map[string]string{
		WhatFactKey: d.Snapshot().What,
		WhyFactKey:  d.Snapshot().Why,
		HowFactKey:  d.Snapshot().How,
	} {
		f, ok := input.Fact(key)
		if !ok {
			t.Fatal(key)
		}

		got, ok := f.Value().StringValue()

		if !ok ||
			got != want ||
			f.Status() != facts.FactStatusConfirmed ||
			f.Evidence()[0].Source() != facts.EvidenceSourceUserInput {

			t.Fatal(key, got)
		}
	}

	r := assistanceReview(t, d)

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		nil,
	)

	if s.Status() != AssistanceDormant {
		t.Fatal(s.Status())
	}

	if _, ok := s.NextQuestion(); ok {
		t.Fatal("dormant question")
	}

	if _, err := s.ApplyReview(
		d,
		s.Revision(),
		r,
		[]QuestionSpec{
			{
				Key:       "extra",
				Criterion: Method,
				Prompt:    "Extra?",
				Reason:    "Unnecessary",
			},
		},
		testTime,
	); !errors.Is(err, ErrInvalidQuestion) {

		t.Fatal(err)
	}
}

func TestAssistanceAnswerAndReassessment(t *testing.T) {
	d, s, r, specs := websiteSession(t)

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		specs,
	)

	first, ok := s.NextQuestion()

	if !ok ||
		first.Question.FactKey !=
			AnswerFactPrefix+"deliverable" {

		t.Fatal(first)
	}

	first.Suggestions[0] = "changed"

	specs[1].Suggestions[0] =
		"changed externally"

	first, _ = s.NextQuestion()

	if first.Suggestions[0] != "Prototype" {
		t.Fatal("suggestions mutated")
	}

	before := s

	answer := "  A working offline prototype with one page  "

	s, err := s.Respond(
		d,
		s.Revision(),
		first.Question.ID,
		Answered,
		answer,
		testTime,
	)
	if err != nil {
		t.Fatal(err)
	}

	if s.Status() != NeedsAssessment ||
		before.Status() != QuestionAvailable ||
		len(before.Responses()) != 0 {

		t.Fatal(
			"answer did not invalidate assessment or prior session mutated",
		)
	}

	if _, ok := s.Assessment(); ok {
		t.Fatal("stale score retained")
	}

	input, err := s.Evidence()
	if err != nil {
		t.Fatal(err)
	}

	fact, ok := input.Fact(
		first.Question.FactKey,
	)
	if !ok {
		t.Fatal("answer evidence missing")
	}

	text, ok := fact.Value().StringValue()

	if !ok || text != answer {
		t.Fatal(text)
	}

	r.Findings[0].Coverage = Resolved
	r.Findings[0].CriticalGap = false

	r.Findings[0].EvidenceRef =
		first.Question.FactKey

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		specs[:1],
	)

	next, ok := s.NextQuestion()

	if !ok ||
		next.Question.FactKey !=
			AnswerFactPrefix+"storage" {

		t.Fatal(next)
	}

	a, ok := s.Assessment()

	if !ok || a.ScoreBasisPoints != 8500 {
		t.Fatal(a)
	}

	if d.Snapshot().How !=
		before.draft.Snapshot().How {

		t.Fatal("original HOW changed")
	}
}

func TestAssistanceDeferralAndRepeatedQuestions(t *testing.T) {
	d, s, r, specs := websiteSession(t)

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		specs,
	)

	first, _ := s.NextQuestion()

	before, _ := s.Assessment()

	s, err := s.Respond(
		d,
		s.Revision(),
		first.Question.ID,
		Deferred,
		"",
		testTime,
	)
	if err != nil {
		t.Fatal(err)
	}

	after, ok := s.Assessment()

	if !ok ||
		before.ScoreBasisPoints != after.ScoreBasisPoints ||
		!after.HasCriticalGap {

		t.Fatal(after)
	}

	input, err := s.Evidence()
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := input.Fact(
		first.Question.FactKey,
	); ok {
		t.Fatal("deferral invented evidence")
	}

	repeated := specs[1]
	repeated.Key = "renamed"

	repeated.Prompt =
		"  WHAT must be working by noon?  "

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		append(specs[:1:1], repeated),
	)

	second, ok := s.NextQuestion()

	if !ok ||
		second.Question.FactKey !=
			AnswerFactPrefix+"storage" {

		t.Fatal(second)
	}

	s, err = s.Respond(
		d,
		s.Revision(),
		second.Question.ID,
		Deferred,
		"",
		testTime,
	)
	if err != nil {
		t.Fatal(err)
	}

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		specs,
	)

	if s.Status() != NoFurtherQuestion {
		t.Fatal(s.Status())
	}

	after, ok = s.Assessment()

	if !ok || after.Decision != Clarify {
		t.Fatal("unresolved gap concealed")
	}
}

func TestAssistanceRejectsStaleAndInvalidCommands(t *testing.T) {
	d, s, r, specs := websiteSession(t)

	changed := submit(
		t,
		d,
		How,
		"Different path",
	)

	if _, err := s.ApplyReview(
		changed,
		s.Revision(),
		r,
		specs,
		testTime,
	); !errors.Is(err, ErrStaleRevision) {

		t.Fatal(err)
	}

	bad := assistanceReview(t, d)

	bad.Findings[0].EvidenceRef =
		"objective.answer.fabricated"

	if _, err := s.ApplyReview(
		d,
		s.Revision(),
		bad,
		nil,
		testTime,
	); !errors.Is(err, ErrUnknownEvidence) {

		t.Fatal(err)
	}

	for _, spec := range []QuestionSpec{
		{
			Key:       "x",
			Criterion: Resources,
			Prompt:    "Unnecessary?",
			Reason:    "Already resolved",
		},
		{
			Key:       "BAD",
			Criterion: Method,
			Prompt:    "Method?",
			Reason:    "Gap",
		},
		{
			Key:       "x",
			Criterion: Method,
			Prompt:    "Method?",
			Reason:    "Gap",
			Suggestions: []string{
				"A",
				" a ",
			},
		},
	} {
		if _, err := s.ApplyReview(
			d,
			s.Revision(),
			r,
			[]QuestionSpec{spec},
			testTime,
		); !errors.Is(err, ErrInvalidQuestion) {

			t.Fatal(err)
		}
	}

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		specs,
	)

	q, _ := s.NextQuestion()

	if _, err := s.Respond(
		d,
		s.Revision()-1,
		q.Question.ID,
		Answered,
		"answer",
		testTime,
	); !errors.Is(err, ErrStaleRevision) {

		t.Fatal(err)
	}

	if _, err := s.Respond(
		d,
		s.Revision(),
		"other",
		Answered,
		"answer",
		testTime,
	); !errors.Is(err, ErrNoActiveQuestion) {

		t.Fatal(err)
	}

	if _, err := s.Respond(
		d,
		s.Revision(),
		q.Question.ID,
		Deferred,
		"not empty",
		testTime,
	); !errors.Is(err, ErrInvalidResponse) {

		t.Fatal(err)
	}

	if _, err := s.Respond(
		d,
		s.Revision(),
		q.Question.ID,
		Answered,
		"answer",
		testTime.Add(-time.Second),
	); !errors.Is(err, ErrInvalidSession) {

		t.Fatal(err)
	}

	r.Findings = r.Findings[:5]

	if _, err := s.ApplyReview(
		d,
		s.Revision(),
		r,
		specs,
		testTime,
	); !errors.Is(err, ErrInvalidQuestion) {

		t.Fatal(err)
	}

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		nil,
	)

	if s.Status() != NeedsAssessment {
		t.Fatal(s.Status())
	}
}

func TestAssistanceBoundedQuestionBudget(t *testing.T) {
	d, s, r, _ := websiteSession(t)

	var specs []QuestionSpec

	for i := 0; i < MaxClarificationResponses; i++ {
		specs = append(
			specs,
			QuestionSpec{
				Key: fmt.Sprintf(
					"gap_%02d",
					i,
				),

				Criterion: Method,

				Prompt: fmt.Sprintf(
					"Method detail %d?",
					i,
				),

				Reason: "Unresolved method",
			},
		)
	}

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		specs,
	)

	for i := 0; i < MaxClarificationResponses; i++ {
		q, ok := s.NextQuestion()

		if !ok {
			t.Fatal("question missing", i)
		}

		next, err := s.Respond(
			d,
			s.Revision(),
			q.Question.ID,
			Deferred,
			"",
			testTime,
		)
		if err != nil {
			t.Fatal(err)
		}

		s = next
	}

	s = applyAssistanceReview(
		t,
		d,
		s,
		r,
		[]QuestionSpec{
			{
				Key:       "another",
				Criterion: Method,
				Prompt:    "Another detail?",
				Reason:    "Unresolved method",
			},
		},
	)

	if s.Status() != NoFurtherQuestion ||
		len(s.Responses()) != MaxClarificationResponses {

		t.Fatal(s.Status())
	}
}
