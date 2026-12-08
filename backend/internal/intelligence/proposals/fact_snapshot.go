package proposals

import (
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

func snapshotEvidence(
	evidenceItems []facts.Evidence,
	revisions *sourceRevisionBuilder,
) ([]EvidenceReference, error) {
	result := make([]EvidenceReference, 0, len(evidenceItems))
	for _, evidence := range evidenceItems {
		if !evidence.IsValid() {
			return nil, ErrInvalidProposalFact
		}
		item := EvidenceReference{
			Source:         evidence.Source(),
			Reference:      evidence.Reference(),
			EntityType:     evidence.EntityType(),
			Field:          evidence.Field(),
			SourceRevision: evidence.SourceRevision(),
			RuleID:         evidence.RuleID(),
			RuleVersion:    evidence.RuleVersion(),
		}
		if observedAt := evidence.ObservedAt(); !observedAt.IsZero() {
			value := observedAt.UTC()
			item.ObservedAt = &value
		}
		result = append(result, item)
		if evidence.Source() == facts.EvidenceSourceCanonicalRecord {
			if err := revisions.add(SourceRevision{
				EntityType: evidence.EntityType(),
				EntityID:   evidence.Reference(),
				Revision:   evidence.SourceRevision(),
				Fields:     []string{evidence.Field()},
			}); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}
