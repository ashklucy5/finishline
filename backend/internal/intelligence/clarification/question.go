package clarification

import "github.com/ashklucy5/finishline/backend/internal/intelligence/facts"

// QuestionKind is a presentation-neutral input hint for future clients.
type QuestionKind string

const (
	QuestionKindText      QuestionKind = "text"
	QuestionKindBoolean   QuestionKind = "boolean"
	QuestionKindInteger   QuestionKind = "integer"
	QuestionKindDecimal   QuestionKind = "decimal"
	QuestionKindDate      QuestionKind = "date"
	QuestionKindTimestamp QuestionKind = "timestamp"
	QuestionKindDuration  QuestionKind = "duration"
)

// Question is a focused clarification request for one missing or
// insufficiently established fact.
type Question struct {
	ID               string           `json:"id"`
	FactKey          string           `json:"fact_key"`
	ValueType        facts.ValueType  `json:"value_type"`
	Kind             QuestionKind     `json:"kind"`
	Importance       Importance       `json:"importance"`
	Prompt           string           `json:"prompt"`
	Reason           string           `json:"reason"`
	ReasonCode       string           `json:"reason_code"`
	CurrentStatus    facts.FactStatus `json:"current_status,omitempty"`
	ScopeID          string           `json:"scope_id,omitempty"`
	ScopeDescription string           `json:"scope_description,omitempty"`
	BlocksScope      bool             `json:"blocks_scope"`
}

// ScopeAssessment describes readiness for one specific action scope.
// It does not represent whether the broader objective is possible.
type ScopeAssessment struct {
	ScopeID         string   `json:"scope_id"`
	Description     string   `json:"description"`
	CanProceed      bool     `json:"can_proceed"`
	MissingFactKeys []string `json:"missing_fact_keys,omitempty"`
}

// Result contains deterministic questions and scoped readiness.
type Result struct {
	Questions []Question        `json:"questions"`
	Scopes    []ScopeAssessment `json:"scopes"`
}

// CanProceed reports readiness for a specific scope.
// The second return value indicates whether the scope was assessed.
func (result Result) CanProceed(scopeID string) (canProceed bool, assessed bool) {
	for _, scope := range result.Scopes {
		if scope.ScopeID == scopeID {
			return scope.CanProceed, true
		}
	}

	return false, false
}
