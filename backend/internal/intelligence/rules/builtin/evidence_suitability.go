package builtin

import (
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

const EvidenceSuitabilityOutputKey = "analysis.evidence.suitable"

// EvidencePolicy defines what evidence is acceptable for a particular
// fact. An empty AcceptedSources list permits any valid evidence source.
type EvidencePolicy struct {
	FactKey         string
	ValueType       facts.ValueType
	MinimumEvidence int
	AcceptedSources []facts.EvidenceSource
}

// NewEvidenceSuitabilityRule creates a deterministic rule that checks
// evidence quantity and source suitability for one fact.
//
// Suitability does not prove that a source is truthful. It only evaluates
// the declared evidence policy.
func NewEvidenceSuitabilityRule(
	ruleID string,
	version corerules.Version,
	policy EvidencePolicy,
) (*corerules.Rule, error) {
	policy.FactKey = strings.TrimSpace(policy.FactKey)

	if policy.FactKey == "" ||
		!policy.ValueType.IsValid() ||
		policy.MinimumEvidence < 1 ||
		policy.MinimumEvidence > 256 {
		return nil, ErrInvalidEvidencePolicy
	}

	policy.AcceptedSources = append(
		[]facts.EvidenceSource(nil),
		policy.AcceptedSources...,
	)

	seenSources := make(
		map[facts.EvidenceSource]struct{},
		len(policy.AcceptedSources),
	)

	for _, source := range policy.AcceptedSources {
		if !source.IsValid() {
			return nil, ErrInvalidEvidencePolicy
		}

		if _, exists := seenSources[source]; exists {
			return nil, ErrInvalidEvidencePolicy
		}

		seenSources[source] = struct{}{}
	}

	definition := corerules.Definition{
		ID:          ruleID,
		Version:     version,
		Name:        "Evidence suitability",
		Description: "Evaluates evidence count and permitted source types.",
		Inputs: []corerules.InputSpec{
			{
				FactKey:   policy.FactKey,
				ValueType: policy.ValueType,
				Required:  false,
				AcceptedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
					facts.FactStatusEstimated,
					facts.FactStatusUnknown,
				},
			},
		},
		Outputs: []corerules.OutputSpec{
			{
				FactKey:   EvidenceSuitabilityOutputKey,
				ValueType: facts.ValueTypeBoolean,
				Required:  true,
				AllowedStatuses: []facts.FactStatus{
					facts.FactStatusConfirmed,
				},
			},
		},
	}

	evaluator := func(input corerules.RuleInput) (corerules.Evaluation, error) {
		suitable := false
		reasonCode := "evidence_fact_missing"
		message := "The fact is not available for evidence evaluation."

		item, exists := input.Fact(policy.FactKey)

		if exists {
			switch item.Status() {
			case facts.FactStatusUnknown:
				reasonCode = "evidence_fact_unknown"
				message = "The fact is unknown and cannot currently be supported."

			case facts.FactStatusConfirmed, facts.FactStatusEstimated:
				matching := 0

				for _, evidence := range item.Evidence() {
					if !evidence.IsValid() {
						continue
					}

					if len(policy.AcceptedSources) == 0 ||
						containsEvidenceSource(policy.AcceptedSources, evidence.Source()) {
						matching++
					}
				}

				if matching >= policy.MinimumEvidence {
					suitable = true
					reasonCode = "evidence_suitable"
					message = "The fact meets the configured evidence quantity and source policy."
				} else {
					reasonCode = "evidence_insufficient"
					message = fmt.Sprintf(
						"The fact has %d acceptable evidence item(s); %d are required.",
						matching,
						policy.MinimumEvidence,
					)
				}
			}
		}

		return corerules.Evaluation{
			Outputs: []corerules.Output{
				{
					FactKey: EvidenceSuitabilityOutputKey,
					Value:   facts.NewBooleanValue(suitable),
					Status:  facts.FactStatusConfirmed,
				},
			},
			Reasons: []corerules.Reason{
				{
					Code:     reasonCode,
					Message:  message,
					FactKeys: []string{policy.FactKey, EvidenceSuitabilityOutputKey},
				},
			},
		}, nil
	}

	return corerules.NewRule(definition, evaluator)
}

func containsEvidenceSource(
	sources []facts.EvidenceSource,
	target facts.EvidenceSource,
) bool {
	for _, source := range sources {
		if source == target {
			return true
		}
	}

	return false
}
