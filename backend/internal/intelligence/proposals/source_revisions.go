package proposals

import (
	"fmt"
	"sort"
	"strings"
)

type sourceRevisionBuilder struct {
	values map[string]SourceRevision
}

func newSourceRevisionBuilder() *sourceRevisionBuilder {
	return &sourceRevisionBuilder{values: make(map[string]SourceRevision)}
}

func (builder *sourceRevisionBuilder) add(value SourceRevision) error {
	value.EntityType = strings.TrimSpace(value.EntityType)
	value.EntityID = strings.TrimSpace(value.EntityID)
	if value.EntityType == "" || len(value.EntityType) > 80 ||
		value.EntityID == "" || len(value.EntityID) > 256 || value.Revision < 1 {
		return ErrInvalidSourceRevision
	}
	value.Fields = append([]string(nil), value.Fields...)
	for i := range value.Fields {
		value.Fields[i] = strings.TrimSpace(value.Fields[i])
		if value.Fields[i] == "" || len(value.Fields[i]) > 128 {
			return ErrInvalidSourceRevision
		}
	}
	sort.Strings(value.Fields)
	value.Fields = uniqueStrings(value.Fields)

	key := value.EntityType + "\x00" + value.EntityID
	if existing, exists := builder.values[key]; exists {
		if existing.Revision != value.Revision {
			return fmt.Errorf("%w: %s %s has revisions %d and %d", ErrConflictingSourceRevision, value.EntityType, value.EntityID, existing.Revision, value.Revision)
		}
		existing.Fields = append(existing.Fields, value.Fields...)
		sort.Strings(existing.Fields)
		existing.Fields = uniqueStrings(existing.Fields)
		builder.values[key] = existing
		return nil
	}
	if len(builder.values) >= maxSourceRevisions {
		return ErrInvalidSourceRevision
	}
	builder.values[key] = value
	return nil
}

func (builder *sourceRevisionBuilder) build() []SourceRevision {
	result := make([]SourceRevision, 0, len(builder.values))
	for _, value := range builder.values {
		value.Fields = append([]string(nil), value.Fields...)
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].EntityType != result[j].EntityType {
			return result[i].EntityType < result[j].EntityType
		}
		return result[i].EntityID < result[j].EntityID
	})
	return result
}

func validateUniqueRuleEvaluations(values []RuleEvaluation) error {
	for i := 1; i < len(values); i++ {
		if values[i-1].RuleID == values[i].RuleID &&
			values[i-1].RuleVersion.Compare(values[i].RuleVersion) == 0 {
			return fmt.Errorf("%w: %s@%s", ErrDuplicateRuleEvaluation, values[i].RuleID, values[i].RuleVersion.String())
		}
	}
	return nil
}
