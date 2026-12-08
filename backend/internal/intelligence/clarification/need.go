package clarification

import (
	"fmt"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
)

// Importance describes how missing information affects the current action.
type Importance string

const (
	ImportanceRequired Importance = "required_to_proceed"
	ImportanceHelpful  Importance = "improves_recommendation"
	ImportanceOptional Importance = "optional"
)

func (i Importance) IsValid() bool {
	switch i {
	case ImportanceRequired, ImportanceHelpful, ImportanceOptional:
		return true
	default:
		return false
	}
}

// FactNeed describes one piece of information that may be needed to
// perform a specific action or improve a recommendation.
//
// Required needs must identify a narrow ScopeID and ScopeDescription.
// A missing fact must not be interpreted as blocking the broader objective.
type FactNeed struct {
	ID               string
	FactKey          string
	ValueType        facts.ValueType
	Importance       Importance
	Prompt           string
	Reason           string
	ScopeID          string
	ScopeDescription string

	// AcceptedStatuses defaults to confirmed only.
	// Estimated information is accepted only when explicitly configured.
	AcceptedStatuses []facts.FactStatus
}

func normalizeNeeds(needs []FactNeed) ([]FactNeed, error) {
	if len(needs) > 256 {
		return nil, ErrTooManyNeeds
	}

	result := make([]FactNeed, len(needs))
	seenIDs := make(map[string]struct{}, len(needs))
	seenKeys := make(map[string]struct{}, len(needs))
	scopeDescriptions := make(map[string]string)

	for index, original := range needs {
		need := original
		need.ID = strings.TrimSpace(need.ID)
		need.FactKey = strings.TrimSpace(need.FactKey)
		need.Prompt = strings.TrimSpace(need.Prompt)
		need.Reason = strings.TrimSpace(need.Reason)
		need.ScopeID = strings.TrimSpace(need.ScopeID)
		need.ScopeDescription = strings.TrimSpace(need.ScopeDescription)

		if !validIdentifier(need.ID) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidNeedID, need.ID)
		}
		if !validFactKey(need.FactKey) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidNeedFactKey, need.FactKey)
		}
		if !need.ValueType.IsValid() {
			return nil, fmt.Errorf("%w: %s", ErrInvalidNeedType, need.FactKey)
		}
		if !need.Importance.IsValid() {
			return nil, fmt.Errorf("%w: %s", ErrInvalidNeedImportance, need.ID)
		}
		if need.Prompt == "" || len([]rune(need.Prompt)) > 500 {
			return nil, fmt.Errorf("%w: %s", ErrInvalidNeedPrompt, need.ID)
		}
		if need.Reason == "" || len([]rune(need.Reason)) > 1000 {
			return nil, fmt.Errorf("%w: %s", ErrInvalidNeedReason, need.ID)
		}

		if _, exists := seenIDs[need.ID]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateNeedID, need.ID)
		}
		seenIDs[need.ID] = struct{}{}

		if _, exists := seenKeys[need.FactKey]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateNeedFactKey, need.FactKey)
		}
		seenKeys[need.FactKey] = struct{}{}

		if need.Importance == ImportanceRequired {
			if !validIdentifier(need.ScopeID) ||
				need.ScopeDescription == "" ||
				len([]rune(need.ScopeDescription)) > 300 {
				return nil, fmt.Errorf("%w: need %s", ErrInvalidNeedScope, need.ID)
			}

			if previous, exists := scopeDescriptions[need.ScopeID]; exists &&
				previous != need.ScopeDescription {
				return nil, fmt.Errorf(
					"%w: inconsistent description for scope %s",
					ErrInvalidNeedScope,
					need.ScopeID,
				)
			}

			scopeDescriptions[need.ScopeID] = need.ScopeDescription
		} else if need.ScopeID != "" {
			if !validIdentifier(need.ScopeID) ||
				need.ScopeDescription == "" ||
				len([]rune(need.ScopeDescription)) > 300 {
				return nil, fmt.Errorf("%w: need %s", ErrInvalidNeedScope, need.ID)
			}
		} else if need.ScopeDescription != "" {
			return nil, fmt.Errorf(
				"%w: need %s has a description without a scope ID",
				ErrInvalidNeedScope,
				need.ID,
			)
		}

		if len(need.AcceptedStatuses) == 0 {
			need.AcceptedStatuses = []facts.FactStatus{
				facts.FactStatusConfirmed,
			}
		} else {
			need.AcceptedStatuses = append(
				[]facts.FactStatus(nil),
				need.AcceptedStatuses...,
			)
		}

		seenStatuses := make(
			map[facts.FactStatus]struct{},
			len(need.AcceptedStatuses),
		)

		for _, status := range need.AcceptedStatuses {
			if !status.IsValid() || status == facts.FactStatusUnknown {
				return nil, fmt.Errorf("%w: need %s", ErrInvalidAcceptedStatus, need.ID)
			}

			if _, exists := seenStatuses[status]; exists {
				return nil, fmt.Errorf(
					"%w: duplicate status for need %s",
					ErrInvalidAcceptedStatus,
					need.ID,
				)
			}

			seenStatuses[status] = struct{}{}
		}

		result[index] = need
	}

	return result, nil
}

func validIdentifier(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}

	for _, segment := range strings.Split(value, ".") {
		if segment == "" ||
			segment[0] < 'a' ||
			segment[0] > 'z' {
			return false
		}

		for i := 1; i < len(segment); i++ {
			c := segment[i]

			if !((c >= 'a' && c <= 'z') ||
				(c >= '0' && c <= '9') ||
				c == '_') {
				return false
			}
		}
	}

	return true
}

func validFactKey(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}

	for _, segment := range strings.Split(value, ".") {
		if segment == "" ||
			segment[0] < 'a' ||
			segment[0] > 'z' {
			return false
		}

		for i := 1; i < len(segment); i++ {
			c := segment[i]

			if !((c >= 'a' && c <= 'z') ||
				(c >= '0' && c <= '9') ||
				c == '_') {
				return false
			}
		}
	}

	return true
}

func containsStatus(
	statuses []facts.FactStatus,
	target facts.FactStatus,
) bool {
	for _, status := range statuses {
		if status == target {
			return true
		}
	}

	return false
}
