package objective

import (
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const ParentHowFactKey = "objective.parent_how"

var ErrInvalidInheritedContext = errors.New(
	"invalid inherited objective context",
)

// InheritedContext is a read-only view of one root journal revision. Its
// confirmed facts describe human statements, not verified external truths.
type InheritedContext struct {
	source    JournalStamp
	input     rules.RuleInput
	answered  []Response
	updatedAt time.Time
}

func NewInheritedContext(
	root JournalState,
) (InheritedContext, error) {
	stamp, err := root.Stamp()
	if err != nil {
		return InheritedContext{}, err
	}

	session, ok := root.Session()

	if !ok {
		return InheritedContext{},
			ErrIncompleteObjective
	}

	input, err := session.Evidence()
	if err != nil {
		return InheritedContext{}, err
	}

	var answered []Response

	for _, r := range session.Responses() {
		if r.Kind == Answered {
			answered = append(
				answered,
				r,
			)
		}
	}

	return InheritedContext{
		source:    stamp,
		input:     input,
		answered:  answered,
		updatedAt: root.updatedAt,
	}, nil
}

func (c InheritedContext) UpdatedAt() time.Time {
	return c.updatedAt
}

func (c InheritedContext) Answers() []Response {
	return append(
		[]Response(nil),
		c.answered...,
	)
}

// ContextEvidence preserves the provenance of root WHAT, WHY and answers.
// Root HOW receives its own key; the local HOW is the Node's human method.
// The caller must bind this context to the exact network/Node and revision.
func (s Session) ContextEvidence(
	c InheritedContext,
) (rules.RuleInput, error) {
	if c.source.Sequence < 1 ||
		c.source.Source.TaskID != s.source.TaskID ||
		s.updatedAt.Before(c.updatedAt) {

		return rules.RuleInput{},
			ErrInvalidInheritedContext
	}

	local, err := s.Evidence()
	if err != nil {
		return rules.RuleInput{}, err
	}

	items := make(
		[]*facts.Fact,
		0,
		local.Len()+c.input.Len(),
	)

	for _, f := range local.Facts() {
		switch f.Key() {
		case WhatFactKey, WhyFactKey:
			parent, ok := c.input.Fact(
				f.Key(),
			)

			if !ok {
				return rules.RuleInput{},
					ErrInvalidInheritedContext
			}

			a, aOK := f.Value().StringValue()
			b, bOK := parent.Value().StringValue()

			if !aOK || !bOK || a != b {
				return rules.RuleInput{},
					ErrInvalidInheritedContext
			}

			// The original root fact is appended below,
			// preserving its original evidence.

		default:
			items = append(
				items,
				f,
			)
		}
	}

	for _, f := range c.input.Facts() {
		if f.Key() == HowFactKey {
			parent, err := facts.NewFact(
				f.ID(),
				facts.FactParams{
					Key:       ParentHowFactKey,
					ValueType: f.ValueType(),
					Status:    f.Status(),
					Value:     f.Value(),
					Evidence:  f.Evidence(),
				},
				f.RecordedAt(),
			)

			if err != nil {
				return rules.RuleInput{}, err
			}

			items = append(
				items,
				parent,
			)
		} else {
			items = append(
				items,
				f,
			)
		}
	}

	return rules.NewRuleInput(items...)
}

// ApplyContextReview uses the same rubric and question generator as ApplyReview.
// Inherited answers suppress matching fact keys and normalized prompts without
// becoming local responses or consuming the local response budget.
func (s Session) ApplyContextReview(
	current Draft,
	expected int64,
	c InheritedContext,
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
		&c,
	)
}
