package objective

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	WhatFactKey      = "objective.what"
	WhyFactKey       = "objective.why"
	HowFactKey       = "objective.how"
	AnswerFactPrefix = "objective.answer."
)

// buildEvidence exports human statements, not verified external facts. A
// confirmed string means that the user supplied that text, not that every
// assertion in it is true or that the corresponding clarity criterion passed.
func buildEvidence(d Draft, responses []Response) (rules.RuleInput, error) {
	source, err := d.Source()
	if err != nil {
		return rules.RuleInput{}, err
	}
	snapshot := d.Snapshot()
	items := make([]*facts.Fact, 0, 3+len(responses))

	appendText := func(key, text string, at time.Time) error {
		if !validAnswer(text) {
			return ErrInvalidResponse
		}

		textDigest := sha256.Sum256([]byte(text))

		reference := fmt.Sprintf(
			"%s:%d:%x:%s:%x",
			source.TaskID,
			source.Revision,
			source.Digest,
			key,
			textDigest,
		)

		evidence, err := facts.NewEvidence(facts.EvidenceParams{
			Source:         facts.EvidenceSourceUserInput,
			Reference:      reference,
			Field:          key,
			SourceRevision: source.Revision,
			ObservedAt:     at,
		})
		if err != nil {
			return err
		}

		value, err := facts.NewStringValue(text)
		if err != nil {
			return err
		}

		// These are deterministic, session-local evidence identifiers, not new
		// canonical entity IDs. UUID version 8 denotes custom derivation.
		sum := sha256.Sum256([]byte(reference))

		var factID id.UUID
		copy(factID[:], sum[:16])

		factID[6] = (factID[6] & 0x0f) | 0x80
		factID[8] = (factID[8] & 0x3f) | 0x80

		fact, err := facts.NewFact(
			factID,
			facts.FactParams{
				Key:       key,
				ValueType: facts.ValueTypeString,
				Status:    facts.FactStatusConfirmed,
				Value:     value,
				Evidence:  []facts.Evidence{evidence},
			},
			at,
		)
		if err != nil {
			return err
		}

		items = append(items, fact)

		return nil
	}

	for _, entry := range []struct {
		key  string
		text string
	}{
		{WhatFactKey, snapshot.What},
		{WhyFactKey, snapshot.Why},
		{HowFactKey, snapshot.How},
	} {
		if err := appendText(
			entry.key,
			entry.text,
			snapshot.UpdatedAt,
		); err != nil {
			return rules.RuleInput{}, err
		}
	}

	for _, r := range responses {
		if r.Kind == Answered {
			if err := appendText(
				r.FactKey,
				r.Text,
				r.At,
			); err != nil {
				return rules.RuleInput{}, err
			}
		}
	}

	return rules.NewRuleInput(items...)
}
