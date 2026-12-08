package proposals

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// CurrentSchemaVersion identifies the proposal document shape. It is
// independent of the selected playbook version and proposal revision.
const CurrentSchemaVersion = 1

const (
	maxAssumptions         = 256
	maxRuleEvaluations     = 256
	maxSourceRevisions     = 1024
	maxReasonCodes         = 1024
	maxClarificationQs     = 256
	maxClarificationScopes = 256
)

// ProposalParams supplies the immutable inputs used to construct a proposal.
// ID and CreatedAt are explicit so callers control identity and time and tests
// can construct repeatable snapshots. Revision defaults to 1 when omitted.
type ProposalParams struct {
	ID              id.UUID
	Revision        int64
	CreatedAt       time.Time
	Draft           decomposition.Draft
	Assumptions     []Assumption
	RuleEvaluations []rules.Result
	Clarification   clarification.Result
	SourceRevisions []SourceRevision
	ReasonCodes     []string
}

// Proposal is an immutable proposal snapshot. Its document is private;
// Document returns a defensive copy for inspection or JSON serialization.
type Proposal struct {
	document ProposalDocument
}

// ProposalDocument is the versioned, JSON-compatible representation of a
// proposal. It contains only references and structured metadata; fact values
// are deliberately not copied into the proposal.
type ProposalDocument struct {
	SchemaVersion   int                   `json:"schema_version"`
	ID              string                `json:"id"`
	Revision        int64                 `json:"revision"`
	CreatedAt       time.Time             `json:"created_at"`
	Objective       Objective             `json:"objective"`
	Source          SourceSnapshot        `json:"source"`
	Milestones      []Milestone           `json:"milestones"`
	Tasks           []Task                `json:"tasks"`
	FactReferences  []FactReference       `json:"fact_references"`
	FactGaps        []FactGap             `json:"fact_gaps"`
	Assumptions     []Assumption          `json:"assumptions,omitempty"`
	Uncertainties   []Uncertainty         `json:"uncertainties,omitempty"`
	RuleEvaluations []RuleEvaluation      `json:"rule_evaluations,omitempty"`
	Clarification   ClarificationSnapshot `json:"clarification"`
	SourceRevisions []SourceRevision      `json:"source_revisions,omitempty"`
	ReasonCodes     []string              `json:"reason_codes,omitempty"`
}

// Objective is the desired outcome represented by the proposal.
type Objective struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

// SourceSnapshot records which optional playbook or custom outline produced
// the proposal. TemplateVersion is absent for a custom outline.
type SourceSnapshot struct {
	Kind            decomposition.SourceKind `json:"kind"`
	TemplateID      string                   `json:"template_id,omitempty"`
	TemplateVersion *templates.Version       `json:"template_version,omitempty"`
}

// Milestone is a proposed milestone. LocalID is not a canonical database ID.
type Milestone struct {
	LocalID     string `json:"local_id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Sequence    int    `json:"sequence"`
}

// Task is a proposed task. LocalID and MilestoneLocalID are proposal-local
// references and must be mapped to canonical IDs only during approved commit.
type Task struct {
	LocalID          string                  `json:"local_id"`
	Title            string                  `json:"title"`
	Description      string                  `json:"description,omitempty"`
	MilestoneLocalID string                  `json:"milestone_local_id,omitempty"`
	Position         int                     `json:"position"`
	ActivityLevel    templates.ActivityLevel `json:"activity_level"`
	FactKeys         []string                `json:"fact_keys,omitempty"`
}

// FactReference records typed fact identity and provenance without storing the
// fact's potentially sensitive value.
type FactReference struct {
	Key       string              `json:"key"`
	FactID    string              `json:"fact_id"`
	ValueType facts.ValueType     `json:"value_type"`
	Status    facts.FactStatus    `json:"status"`
	Evidence  []EvidenceReference `json:"evidence,omitempty"`
}

// EvidenceReference is a JSON-safe copy of facts.Evidence's public metadata.
type EvidenceReference struct {
	Source         facts.EvidenceSource `json:"source"`
	Reference      string               `json:"reference,omitempty"`
	EntityType     string               `json:"entity_type,omitempty"`
	Field          string               `json:"field,omitempty"`
	SourceRevision int64                `json:"source_revision,omitempty"`
	RuleID         string               `json:"rule_id,omitempty"`
	RuleVersion    int64                `json:"rule_version,omitempty"`
	ObservedAt     *time.Time           `json:"observed_at,omitempty"`
}

// FactGap preserves missing or insufficiently established information.
// RequiredForInstantiation is a playbook input classification, not a claim
// that the broader objective is impossible without the fact.
type FactGap struct {
	Key                      string           `json:"key"`
	RequiredForInstantiation bool             `json:"required_for_instantiation"`
	Status                   facts.FactStatus `json:"status,omitempty"`
	ReasonCode               string           `json:"reason_code"`
}

// Assumption is an explicit, caller-supplied assumption. The proposal builder
// never invents assumptions from missing information.
type Assumption struct {
	ID        string   `json:"id"`
	Statement string   `json:"statement"`
	Rationale string   `json:"rationale"`
	FactKeys  []string `json:"fact_keys,omitempty"`
}

// Uncertainty classifies a fact gap without assigning an unsupported
// probability or numerical confidence score.
type UncertaintyKind string

const (
	UncertaintyMissingFact     UncertaintyKind = "missing_fact"
	UncertaintyUnknownFact     UncertaintyKind = "unknown_fact"
	UncertaintyEstimatedFact   UncertaintyKind = "estimated_fact"
	UncertaintyUnconfirmedFact UncertaintyKind = "unconfirmed_fact"
	UncertaintyUnclassified    UncertaintyKind = "unclassified_uncertainty"
)

type Uncertainty struct {
	FactKey                  string           `json:"fact_key"`
	Kind                     UncertaintyKind  `json:"kind"`
	Status                   facts.FactStatus `json:"status,omitempty"`
	RequiredForInstantiation bool             `json:"required_for_instantiation"`
	ReasonCode               string           `json:"reason_code"`
}

// RuleEvaluation is a safe snapshot of one deterministic rule execution.
// Output values are omitted; only output identity, type and status are kept.
type RuleEvaluation struct {
	RuleID       string                 `json:"rule_id"`
	RuleVersion  rules.Version          `json:"rule_version"`
	Status       rules.EvaluationStatus `json:"status"`
	Outputs      []RuleOutput           `json:"outputs,omitempty"`
	Reasons      []RuleReason           `json:"reasons"`
	InputSources []RuleInputReference   `json:"input_sources"`
}

// RuleOutput describes an output fact without copying its value.
type RuleOutput struct {
	FactKey   string           `json:"fact_key"`
	ValueType facts.ValueType  `json:"value_type,omitempty"`
	Status    facts.FactStatus `json:"status"`
}

// RuleReason is the explanatory result emitted by a deterministic rule.
type RuleReason struct {
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	FactKeys []string `json:"fact_keys,omitempty"`
}

// RuleInputReference identifies the facts used by a rule without copying
// their potentially sensitive values.
type RuleInputReference struct {
	FactKey  string              `json:"fact_key"`
	FactID   string              `json:"fact_id"`
	Status   facts.FactStatus    `json:"status"`
	Evidence []EvidenceReference `json:"evidence,omitempty"`
}

// ClarificationSnapshot preserves focused questions and scoped readiness.
type ClarificationSnapshot struct {
	Questions []clarification.Question        `json:"questions"`
	Scopes    []clarification.ScopeAssessment `json:"scopes"`
}

// SourceRevision identifies the exact canonical entity revision used by the
// proposal. Fields lists the entity fields represented by its evidence.
type SourceRevision struct {
	EntityType string   `json:"entity_type"`
	EntityID   string   `json:"entity_id"`
	Revision   int64    `json:"revision"`
	Fields     []string `json:"fields,omitempty"`
}
