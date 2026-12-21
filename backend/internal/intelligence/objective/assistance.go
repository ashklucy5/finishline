package objective

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const (
	MaxClarificationResponses = 32
	MaxSuggestions            = 8
)

var (
	ErrInvalidSession = errors.New(
		"invalid objective assistance session",
	)

	ErrInvalidQuestion = errors.New(
		"invalid objective clarification question",
	)

	ErrInvalidResponse = errors.New(
		"invalid objective clarification response",
	)

	ErrUnknownEvidence = errors.New(
		"clarity evidence reference is not in the current session",
	)

	ErrNoActiveQuestion = errors.New(
		"no active objective clarification question",
	)
)

type AssistanceStatus string

const (
	NeedsAssessment   AssistanceStatus = "needs_assessment"
	QuestionAvailable AssistanceStatus = "question_available"
	AssistanceDormant AssistanceStatus = "dormant"
	NoFurtherQuestion AssistanceStatus = "no_further_question"
)

type QuestionSpec struct {
	Key         string
	Criterion   Criterion
	Prompt      string
	Reason      string
	Suggestions []string
}

type QuestionCard struct {
	Question    clarification.Question
	Criterion   Criterion
	Suggestions []string
}

type ResponseKind string

const (
	Answered ResponseKind = "answered"
	Deferred ResponseKind = "deferred"
)

type Response struct {
	QuestionID string
	FactKey    string
	Prompt     string
	Kind       ResponseKind
	Text       string
	At         time.Time
}

type Session struct {
	draft      Draft
	source     SourceStamp
	revision   int64
	updatedAt  time.Time
	assessment *Assessment
	pending    []QuestionCard
	responses  []Response
}

func NewSession(d Draft) (Session, error) {
	source, err := d.Source()
	if err != nil {
		return Session{}, err
	}

	return Session{
		draft:     d,
		source:    source,
		revision:  1,
		updatedAt: d.Snapshot().UpdatedAt,
	}, nil
}

func (s Session) Source() SourceStamp {
	return s.source
}

func (s Session) Revision() int64 {
	return s.revision
}

func (s Session) Responses() []Response {
	return append([]Response(nil), s.responses...)
}

func (s Session) Evidence() (rules.RuleInput, error) {
	if s.revision < 1 {
		return rules.RuleInput{}, ErrInvalidSession
	}

	return buildEvidence(s.draft, s.responses)
}

func (s Session) Status() AssistanceStatus {
	if s.assessment == nil {
		return NeedsAssessment
	}

	if s.assessment.Decision == Dormant {
		return AssistanceDormant
	}

	// A useful clarification can remain available even when
	// other rubric criteria are still unassessed.
	if len(s.pending) > 0 {
		return QuestionAvailable
	}

	if s.assessment.Decision == AwaitAssessment {
		return NeedsAssessment
	}

	return NoFurtherQuestion
}

func (s Session) Assessment() (Assessment, bool) {
	if s.assessment == nil {
		return Assessment{}, false
	}

	a := *s.assessment

	a.Findings = append(
		[]Finding(nil),
		a.Findings...,
	)

	return a, true
}

func (s Session) NextQuestion() (QuestionCard, bool) {
	if s.Status() != QuestionAvailable {
		return QuestionCard{}, false
	}

	q := s.pending[0]

	q.Suggestions = append(
		[]string(nil),
		q.Suggestions...,
	)

	return q, true
}

func (s Session) validateChange(
	current Draft,
	expected int64,
	now time.Time,
) error {
	if s.revision < 1 {
		return ErrInvalidSession
	}

	source, err := current.Source()
	if err != nil {
		return err
	}

	if source != s.source ||
		expected != s.revision {

		return ErrStaleRevision
	}

	if now.IsZero() || now.Before(s.updatedAt) {
		return ErrInvalidSession
	}

	if s.revision == math.MaxInt64 {
		return ErrRevisionExhausted
	}

	return nil
}

func (s Session) ApplyReview(
	current Draft,
	expected int64,
	review Review,
	specs []QuestionSpec,
	now time.Time,
) (Session, error) {
	return s.applyReview(
		current,
		expected,
		review,
		specs,
		now,
		nil,
	)
}

func (s Session) applyReview(
	current Draft,
	expected int64,
	review Review,
	specs []QuestionSpec,
	now time.Time,
	inherited *InheritedContext,
) (Session, error) {
	if err := s.validateChange(
		current,
		expected,
		now,
	); err != nil {
		return Session{}, err
	}

	a, err := Assess(current, review)
	if err != nil {
		return Session{}, err
	}

	var input rules.RuleInput
	var prior []Response

	if inherited == nil {
		input, err = s.Evidence()
	} else {
		input, err = s.ContextEvidence(
			*inherited,
		)

		prior = inherited.answered
	}

	if err != nil {
		return Session{}, err
	}

	for _, f := range a.Findings {
		if f.Coverage != Unassessed {
			if _, ok := input.Fact(
				f.EvidenceRef,
			); !ok {

				return Session{}, fmt.Errorf(
					"%w: %s",
					ErrUnknownEvidence,
					f.EvidenceRef,
				)
			}
		}
	}

	if len(specs) > MaxClarificationResponses ||
		(a.Decision != Clarify &&
			a.Decision != AwaitAssessment &&
			len(specs) > 0) {

		return Session{}, ErrInvalidQuestion
	}

	// An incomplete assessment is valid when all rubric findings
	// are present and some are explicitly marked unassessed.
	//
	// However, a review proposing clarification questions must
	// contain every rubric finding. Otherwise a truncated or
	// malformed response could be mistaken for an intentional
	// incomplete assessment.
	if len(specs) > 0 &&
		len(review.Findings) != len(Rubric()) {

		return Session{}, ErrInvalidQuestion
	}

	pending, err := s.buildQuestions(
		a,
		input,
		specs,
		prior,
	)
	if err != nil {
		return Session{}, err
	}

	s.assessment = &a
	s.pending = pending
	s.revision++
	s.updatedAt = now.UTC()

	return s, nil
}

func normalizedPrompt(text string) string {
	return strings.ToLower(
		strings.Join(
			strings.Fields(text),
			" ",
		),
	)
}

func (s Session) buildQuestions(
	a Assessment,
	input rules.RuleInput,
	specs []QuestionSpec,
	inheritedAnswers []Response,
) ([]QuestionCard, error) {
	findings := make(
		map[Criterion]Finding,
		len(a.Findings),
	)

	weights := make(map[Criterion]int)

	for _, f := range a.Findings {
		findings[f.Criterion] = f
	}

	for _, r := range Rubric() {
		weights[r.Criterion] = r.Weight
	}

	needs := make(
		[]clarification.FactNeed,
		0,
		len(specs),
	)

	byKey := make(
		map[string]QuestionSpec,
		len(specs),
	)

	seenPrompts := make(map[string]bool)

	for _, spec := range specs {
		f, ok := findings[spec.Criterion]

		if !ok ||
			(f.Coverage != Partial &&
				f.Coverage != Unresolved) ||
			spec.Key == "" ||
			strings.TrimSpace(spec.Key) != spec.Key ||
			!validReviewText(spec.Prompt, 2000) ||
			!validReviewText(spec.Reason, 4000) ||
			len(spec.Suggestions) > MaxSuggestions {

			return nil, ErrInvalidQuestion
		}

		key := AnswerFactPrefix + spec.Key
		prompt := normalizedPrompt(spec.Prompt)

		if _, exists := byKey[key]; exists ||
			seenPrompts[prompt] {

			return nil, ErrInvalidQuestion
		}

		seenPrompts[prompt] = true

		seenSuggestions := make(map[string]bool)

		for _, suggestion := range spec.Suggestions {
			normalized := normalizedPrompt(suggestion)

			if !validReviewText(suggestion, 1000) ||
				seenSuggestions[normalized] {

				return nil, ErrInvalidQuestion
			}

			seenSuggestions[normalized] = true
		}

		spec.Suggestions = append(
			[]string(nil),
			spec.Suggestions...,
		)

		byKey[key] = spec

		importance := clarification.ImportanceHelpful

		if f.CriticalGap {
			importance = clarification.ImportanceRequired
		}

		needs = append(
			needs,
			clarification.FactNeed{
				ID:               key,
				FactKey:          key,
				ValueType:        facts.ValueTypeString,
				Importance:       importance,
				Prompt:           spec.Prompt,
				Reason:           spec.Reason,
				ScopeID:          "objective.clarification",
				ScopeDescription: "Clarify the selected execution path",
			},
		)
	}

	generator, err := clarification.NewGenerator(
		needs,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: %v",
			ErrInvalidQuestion,
			err,
		)
	}

	generated, err := generator.Generate(
		input,
		clarification.Options{
			IncludeHelpful: true,
		},
	)
	if err != nil {
		return nil, err
	}

	priorKeys := make(map[string]bool)
	priorPrompts := make(map[string]bool)

	for _, r := range inheritedAnswers {
		priorKeys[r.FactKey] = true
		priorPrompts[normalizedPrompt(r.Prompt)] = true
	}

	for _, r := range s.responses {
		priorKeys[r.FactKey] = true
		priorPrompts[normalizedPrompt(r.Prompt)] = true
	}

	var cards []QuestionCard

	for _, q := range generated.Questions {
		if priorKeys[q.FactKey] ||
			priorPrompts[normalizedPrompt(q.Prompt)] {

			continue
		}

		spec := byKey[q.FactKey]

		cards = append(
			cards,
			QuestionCard{
				Question:    q,
				Criterion:   spec.Criterion,
				Suggestions: spec.Suggestions,
			},
		)
	}

	sort.SliceStable(
		cards,
		func(i, j int) bool {
			left := findings[cards[i].Criterion]
			right := findings[cards[j].Criterion]

			if left.CriticalGap != right.CriticalGap {
				return left.CriticalGap
			}

			if weights[left.Criterion] !=
				weights[right.Criterion] {

				return weights[left.Criterion] >
					weights[right.Criterion]
			}

			return cards[i].Question.ID <
				cards[j].Question.ID
		},
	)

	remaining := MaxClarificationResponses -
		len(s.responses)

	if len(cards) > remaining {
		cards = cards[:remaining]
	}

	return cards, nil
}

func (s Session) Respond(
	current Draft,
	expected int64,
	questionID string,
	kind ResponseKind,
	text string,
	now time.Time,
) (Session, error) {
	if err := s.validateChange(
		current,
		expected,
		now,
	); err != nil {
		return Session{}, err
	}

	q, ok := s.NextQuestion()

	if !ok || q.Question.ID != questionID {
		return Session{}, ErrNoActiveQuestion
	}

	switch kind {
	case Answered:
		if !validAnswer(text) {
			return Session{}, ErrInvalidResponse
		}

	case Deferred:
		if text != "" {
			return Session{}, ErrInvalidResponse
		}

	default:
		return Session{}, ErrInvalidResponse
	}

	s.responses = append(
		s.Responses(),
		Response{
			QuestionID: q.Question.ID,
			FactKey:    q.Question.FactKey,
			Prompt:     q.Question.Prompt,
			Kind:       kind,
			Text:       text,
			At:         now.UTC(),
		},
	)

	if kind == Answered {
		s.assessment = nil
		s.pending = nil
	} else {
		s.pending = s.pending[1:]
	}

	s.revision++
	s.updatedAt = now.UTC()

	return s, nil
}
