package clarification

import (
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

// Options controls whether non-blocking information requests are generated.
// Required facts are always considered. Helpful and optional facts are not
// asked about unless the caller explicitly opts in.
type Options struct {
	IncludeHelpful  bool
	IncludeOptional bool
}

// Generator is an immutable, reusable clarification plan.
type Generator struct {
	needs []FactNeed
}

// NewGenerator validates and creates a clarification generator.
func NewGenerator(needs []FactNeed) (*Generator, error) {
	normalized, err := normalizeNeeds(needs)
	if err != nil {
		return nil, err
	}

	return &Generator{needs: normalized}, nil
}

// Needs returns a defensive copy of the configured clarification needs.
func (generator *Generator) Needs() []FactNeed {
	if generator == nil {
		return nil
	}

	result := append([]FactNeed(nil), generator.needs...)

	for i := range result {
		result[i].AcceptedStatuses = append(
			[]facts.FactStatus(nil),
			generator.needs[i].AcceptedStatuses...,
		)
	}

	return result
}

// Generate creates focused questions for missing or insufficiently
// established facts. It does not mutate facts or canonical application data.
func (generator *Generator) Generate(
	input corerules.RuleInput,
	options Options,
) (Result, error) {
	if generator == nil {
		return Result{}, ErrInvalidClarificationInput
	}

	result := Result{
		Questions: make([]Question, 0),
		Scopes:    make([]ScopeAssessment, 0),
	}

	scopes := make(map[string]*ScopeAssessment)

	for _, need := range generator.needs {
		if need.Importance == ImportanceRequired {
			if _, exists := scopes[need.ScopeID]; !exists {
				scopes[need.ScopeID] = &ScopeAssessment{
					ScopeID:         need.ScopeID,
					Description:     need.ScopeDescription,
					CanProceed:      true,
					MissingFactKeys: make([]string, 0),
				}
			}
		}

		item, exists := input.Fact(need.FactKey)

		if exists && item.ValueType() != need.ValueType {
			return Result{}, fmt.Errorf(
				"%w: %s has type %s, expected %s",
				ErrFactTypeMismatch,
				need.FactKey,
				item.ValueType(),
				need.ValueType,
			)
		}

		satisfied := exists &&
			containsStatus(need.AcceptedStatuses, item.Status())

		if satisfied {
			continue
		}

		if need.Importance == ImportanceRequired {
			scope := scopes[need.ScopeID]
			scope.CanProceed = false
			scope.MissingFactKeys = append(
				scope.MissingFactKeys,
				need.FactKey,
			)
		}

		if !shouldAsk(need.Importance, options) {
			continue
		}

		reasonCode := "fact_missing"
		currentStatus := facts.FactStatus("")

		if exists {
			currentStatus = item.Status()

			switch item.Status() {
			case facts.FactStatusUnknown:
				reasonCode = "fact_unknown"
			default:
				reasonCode = "fact_status_not_accepted"
			}
		}

		result.Questions = append(result.Questions, Question{
			ID:               need.ID,
			FactKey:          need.FactKey,
			ValueType:        need.ValueType,
			Kind:             questionKindFor(need.ValueType),
			Importance:       need.Importance,
			Prompt:           need.Prompt,
			Reason:           need.Reason,
			ReasonCode:       reasonCode,
			CurrentStatus:    currentStatus,
			ScopeID:          need.ScopeID,
			ScopeDescription: need.ScopeDescription,
			BlocksScope:      need.Importance == ImportanceRequired,
		})
	}

	for _, scope := range scopes {
		sort.Strings(scope.MissingFactKeys)
		result.Scopes = append(result.Scopes, *scope)
	}

	sort.Slice(result.Scopes, func(i, j int) bool {
		return result.Scopes[i].ScopeID < result.Scopes[j].ScopeID
	})

	// Required questions appear first, followed by helpful and optional
	// questions. Stable identifiers make ordering deterministic.
	sort.SliceStable(result.Questions, func(i, j int) bool {
		left := importanceOrder(result.Questions[i].Importance)
		right := importanceOrder(result.Questions[j].Importance)

		if left != right {
			return left < right
		}

		if result.Questions[i].ScopeID != result.Questions[j].ScopeID {
			return result.Questions[i].ScopeID < result.Questions[j].ScopeID
		}

		return result.Questions[i].ID < result.Questions[j].ID
	})

	return result, nil
}

func shouldAsk(importance Importance, options Options) bool {
	switch importance {
	case ImportanceRequired:
		return true
	case ImportanceHelpful:
		return options.IncludeHelpful
	case ImportanceOptional:
		return options.IncludeOptional
	default:
		return false
	}
}

func importanceOrder(importance Importance) int {
	switch importance {
	case ImportanceRequired:
		return 0
	case ImportanceHelpful:
		return 1
	case ImportanceOptional:
		return 2
	default:
		return 3
	}
}

func questionKindFor(valueType facts.ValueType) QuestionKind {
	switch valueType {
	case facts.ValueTypeString:
		return QuestionKindText
	case facts.ValueTypeBoolean:
		return QuestionKindBoolean
	case facts.ValueTypeInteger:
		return QuestionKindInteger
	case facts.ValueTypeDecimal:
		return QuestionKindDecimal
	case facts.ValueTypeDate:
		return QuestionKindDate
	case facts.ValueTypeTimestamp:
		return QuestionKindTimestamp
	case facts.ValueTypeDuration:
		return QuestionKindDuration
	default:
		return ""
	}
}
