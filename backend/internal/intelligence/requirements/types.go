package requirements

// CurrentSchemaVersion identifies the requirement document schema.
const CurrentSchemaVersion = 1

const (
	maxRequirementGroups = 256
	maxGroupMembers      = 256
	maxTotalMembers      = 2048
	maxIdentifierLength  = 128
	maxDescriptionLength = 500
)

// NodeKind identifies the type of object referenced by a requirement.
type NodeKind string

const (
	NodeKindProject   NodeKind = "project"
	NodeKindMilestone NodeKind = "milestone"
	NodeKindTask      NodeKind = "task"
	NodeKindFact      NodeKind = "fact"
	NodeKindCondition NodeKind = "condition"
)

// NodeRef identifies an existing or proposed planning object.
//
// ID can be a proposal-local identifier, canonical UUID string,
// fact key, or stable condition identifier depending on Kind.
type NodeRef struct {
	Kind NodeKind `json:"kind"`
	ID   string   `json:"id"`
}

// GroupMode determines how members inside one group are evaluated.
type GroupMode string

const (
	// GroupModeAll requires every member to be satisfied.
	GroupModeAll GroupMode = "all"
	// GroupModeAny requires at least one member to be satisfied.
	GroupModeAny GroupMode = "any"
)

// RequirementStrength describes the importance of a prerequisite.
//
// Strength is independent of dependency timing. A recommended
// prerequisite is not converted into a hard dependency.
type RequirementStrength string

const (
	RequirementRequired    RequirementStrength = "required"
	RequirementRecommended RequirementStrength = "recommended"
	RequirementOptional    RequirementStrength = "optional"
)

// MemberState is the current evidence-backed state of a prerequisite.
type MemberState string

const (
	MemberSatisfied   MemberState = "satisfied"
	MemberPending     MemberState = "pending"
	MemberInProgress  MemberState = "in_progress"
	MemberUnavailable MemberState = "unavailable"
	MemberSkipped     MemberState = "skipped"
)

// GroupOutcome describes the result of evaluating one requirement group.
type GroupOutcome string

const (
	GroupSatisfied   GroupOutcome = "satisfied"
	GroupNeedsAction GroupOutcome = "needs_action"
	GroupBlocked     GroupOutcome = "blocked"
	GroupAdvisory    GroupOutcome = "advisory"
	GroupNotPursued  GroupOutcome = "not_pursued"
)

// Readiness is the overall readiness of the target.
type Readiness string

const (
	ReadinessReady       Readiness = "ready"
	ReadinessNeedsAction Readiness = "needs_action"
	ReadinessBlocked     Readiness = "blocked"
)

// RequirementGroup describes one logical prerequisite expression.
//
// Examples:
//
//	AND: application form completed AND eligibility confirmed.
//	OR: existing CV OR prepare a new CV.
//
// Every required group participates in the target's readiness.
// Recommended and optional groups are advisory only.
type RequirementGroup struct {
	ID          string              `json:"id"`
	Description string              `json:"description"`
	Mode        GroupMode           `json:"mode"`
	Strength    RequirementStrength `json:"strength"`
	Members     []NodeRef           `json:"members"`
}

// RequirementSetDocument is the portable JSON representation of
// a target's prerequisite requirements.
type RequirementSetDocument struct {
	SchemaVersion int                `json:"schema_version"`
	ID            string             `json:"id"`
	Target        NodeRef            `json:"target"`
	Groups        []RequirementGroup `json:"groups"`
}

// RequirementSet is an immutable, validated requirement definition.
type RequirementSet struct {
	document RequirementSetDocument
}

// EvaluationInput supplies current prerequisite states.
// Missing entries are treated as pending, never as satisfied.
type EvaluationInput struct {
	States map[NodeRef]MemberState
}

// MemberResult explains the state of one prerequisite.
type MemberResult struct {
	Reference NodeRef     `json:"reference"`
	State     MemberState `json:"state"`
	Viable    bool        `json:"viable"`
}

// GroupResult explains the outcome of one requirement group.
type GroupResult struct {
	GroupID      string              `json:"group_id"`
	Description  string              `json:"description"`
	Mode         GroupMode           `json:"mode"`
	Strength     RequirementStrength `json:"strength"`
	Outcome      GroupOutcome        `json:"outcome"`
	ReasonCode   string              `json:"reason_code"`
	Members      []MemberResult      `json:"members"`
	Alternatives []NodeRef           `json:"alternatives,omitempty"`
}

// AlternativeRoute identifies viable members of an unsatisfied OR group.
type AlternativeRoute struct {
	GroupID string    `json:"group_id"`
	Options []NodeRef `json:"options"`
}

// EvaluationResult is a deterministic readiness and route explanation.
type EvaluationResult struct {
	Target NodeRef `json:"target"`

	Readiness Readiness `json:"readiness"`

	Groups []GroupResult `json:"groups"`

	BlockingGroups []string `json:"blocking_groups,omitempty"`
	PendingGroups  []string `json:"pending_groups,omitempty"`

	NextActions        []NodeRef `json:"next_actions,omitempty"`
	RecommendedActions []NodeRef `json:"recommended_actions,omitempty"`
	OptionalActions    []NodeRef `json:"optional_actions,omitempty"`

	AlternativeRoutes []AlternativeRoute `json:"alternative_routes,omitempty"`
}
