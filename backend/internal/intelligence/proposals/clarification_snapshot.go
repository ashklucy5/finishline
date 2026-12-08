package proposals

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

func snapshotClarification(
	result clarification.Result,
) (ClarificationSnapshot, error) {
	if len(result.Questions) > maxClarificationQs || len(result.Scopes) > maxClarificationScopes {
		return ClarificationSnapshot{}, ErrInvalidClarification
	}

	snapshot := ClarificationSnapshot{
		Questions: make([]clarification.Question, 0, len(result.Questions)),
		Scopes:    make([]clarification.ScopeAssessment, 0, len(result.Scopes)),
	}

	seenQuestionIDs := make(map[string]struct{}, len(result.Questions))
	for _, question := range result.Questions {
		if !validRuleID(question.ID) || !validFactKey(question.FactKey) ||
			!question.ValueType.IsValid() || !validQuestionKindForType(question.Kind, question.ValueType) ||
			!question.Importance.IsValid() || strings.TrimSpace(question.Prompt) == "" ||
			len([]rune(question.Prompt)) > 500 || strings.TrimSpace(question.Reason) == "" ||
			len([]rune(question.Reason)) > 1000 || !validReasonCode(question.ReasonCode) ||
			(question.CurrentStatus != "" && !question.CurrentStatus.IsValid()) {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		if question.BlocksScope != (question.Importance == clarification.ImportanceRequired) {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		if question.Importance == clarification.ImportanceRequired &&
			(!validRuleID(question.ScopeID) || strings.TrimSpace(question.ScopeDescription) == "" ||
				len([]rune(question.ScopeDescription)) > 300) {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		if question.ScopeID != "" && (!validRuleID(question.ScopeID) ||
			strings.TrimSpace(question.ScopeDescription) == "" || len([]rune(question.ScopeDescription)) > 300) {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		if _, exists := seenQuestionIDs[question.ID]; exists {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		seenQuestionIDs[question.ID] = struct{}{}
		snapshot.Questions = append(snapshot.Questions, question)
	}

	seenScopeIDs := make(map[string]struct{}, len(result.Scopes))
	for _, scope := range result.Scopes {
		if !validRuleID(scope.ScopeID) || strings.TrimSpace(scope.Description) == "" ||
			len([]rune(scope.Description)) > 300 {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		if _, exists := seenScopeIDs[scope.ScopeID]; exists {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		seenScopeIDs[scope.ScopeID] = struct{}{}
		missing := append([]string(nil), scope.MissingFactKeys...)
		for _, key := range missing {
			if !validFactKey(key) {
				return ClarificationSnapshot{}, ErrInvalidClarification
			}
		}
		sort.Strings(missing)
		if len(missing) > 0 && scope.CanProceed {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		if len(uniqueStrings(append([]string(nil), missing...))) != len(missing) {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
		snapshot.Scopes = append(snapshot.Scopes, clarification.ScopeAssessment{
			ScopeID:         scope.ScopeID,
			Description:     scope.Description,
			CanProceed:      scope.CanProceed,
			MissingFactKeys: missing,
		})
	}

	scopeByID := make(map[string]clarification.ScopeAssessment, len(snapshot.Scopes))
	for _, scope := range snapshot.Scopes {
		scopeByID[scope.ScopeID] = scope
	}
	for _, question := range snapshot.Questions {
		if question.Importance != clarification.ImportanceRequired {
			continue
		}
		scope, exists := scopeByID[question.ScopeID]
		if !exists || scope.Description != question.ScopeDescription ||
			!containsString(scope.MissingFactKeys, question.FactKey) {
			return ClarificationSnapshot{}, ErrInvalidClarification
		}
	}

	sort.Slice(snapshot.Questions, func(i, j int) bool {
		if snapshot.Questions[i].Importance != snapshot.Questions[j].Importance {
			return clarificationImportanceOrder(snapshot.Questions[i].Importance) <
				clarificationImportanceOrder(snapshot.Questions[j].Importance)
		}
		if snapshot.Questions[i].ScopeID != snapshot.Questions[j].ScopeID {
			return snapshot.Questions[i].ScopeID < snapshot.Questions[j].ScopeID
		}
		return snapshot.Questions[i].ID < snapshot.Questions[j].ID
	})
	sort.Slice(snapshot.Scopes, func(i, j int) bool {
		return snapshot.Scopes[i].ScopeID < snapshot.Scopes[j].ScopeID
	})

	return snapshot, nil
}

func normalizeAssumptions(values []Assumption) ([]Assumption, error) {
	result := make([]Assumption, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, assumption := range values {
		assumption.ID = strings.TrimSpace(assumption.ID)
		assumption.Statement = strings.TrimSpace(assumption.Statement)
		assumption.Rationale = strings.TrimSpace(assumption.Rationale)
		if !validStableID(assumption.ID) || assumption.Statement == "" ||
			len([]rune(assumption.Statement)) > 1000 || assumption.Rationale == "" ||
			len([]rune(assumption.Rationale)) > 1000 {
			return nil, fmt.Errorf("%w: %s", ErrInvalidProposalAssumption, assumption.ID)
		}
		if _, exists := seen[assumption.ID]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateAssumption, assumption.ID)
		}
		seen[assumption.ID] = struct{}{}
		assumption.FactKeys = append([]string(nil), assumption.FactKeys...)
		for _, key := range assumption.FactKeys {
			if !validFactKey(key) {
				return nil, ErrInvalidProposalAssumption
			}
		}
		sort.Strings(assumption.FactKeys)
		assumption.FactKeys = uniqueStrings(assumption.FactKeys)
		result = append(result, assumption)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func uncertaintyKind(gap decomposition.FactGap) UncertaintyKind {
	switch gap.ReasonCode {
	case "fact_missing":
		return UncertaintyMissingFact
	case "fact_unknown":
		return UncertaintyUnknownFact
	case "fact_not_confirmed":
		if gap.Status == facts.FactStatusEstimated {
			return UncertaintyEstimatedFact
		}
		return UncertaintyUnconfirmedFact
	default:
		return UncertaintyUnclassified
	}
}

func validQuestionKindForType(kind clarification.QuestionKind, valueType facts.ValueType) bool {
	want := clarification.QuestionKind("")
	switch valueType {
	case facts.ValueTypeString:
		want = clarification.QuestionKindText
	case facts.ValueTypeBoolean:
		want = clarification.QuestionKindBoolean
	case facts.ValueTypeInteger:
		want = clarification.QuestionKindInteger
	case facts.ValueTypeDecimal:
		want = clarification.QuestionKindDecimal
	case facts.ValueTypeDate:
		want = clarification.QuestionKindDate
	case facts.ValueTypeTimestamp:
		want = clarification.QuestionKindTimestamp
	case facts.ValueTypeDuration:
		want = clarification.QuestionKindDuration
	default:
		return false
	}
	return kind == want
}

func clarificationImportanceOrder(importance clarification.Importance) int {
	switch importance {
	case clarification.ImportanceRequired:
		return 0
	case clarification.ImportanceHelpful:
		return 1
	case clarification.ImportanceOptional:
		return 2
	default:
		return 3
	}
}

func addReasonCode(values map[string]struct{}, code string) {
	if code == "" {
		return
	}
	values[code] = struct{}{}
}

func uniqueStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	result := values[:1]
	for _, value := range values[1:] {
		if value != result[len(result)-1] {
			result = append(result, value)
		}
	}
	return result
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
