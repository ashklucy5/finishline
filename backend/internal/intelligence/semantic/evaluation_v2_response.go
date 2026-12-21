package semantic

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

const (
	MaxEvaluationV2Actions             = 48
	MaxEvaluationV2Routes              = 4
	MaxEvaluationV2Questions           = 1
	MaxEvaluationV2Assumptions         = 24
	MaxEvaluationV2Risks               = 24
	MaxEvaluationV2ExternalWaits       = 12
	MaxEvaluationV2QuestionSuggestions = 5
	MaxEvaluationV2GoalEvidenceRefs    = 16
	MaxEvaluationV2ActionMinutes       = 1_000_000
	MaxEvaluationV2MoneyMinorUnits     = int64(9_000_000_000_000_000)
)

var (
	ErrInvalidEvaluationV2 = errors.New("invalid semantic evaluation v2 response")
)

type EvaluationQuestionScopeV2 string

const (
	EvaluationQuestionObjectiveV2  EvaluationQuestionScopeV2 = "objective"
	EvaluationQuestionGoalV2       EvaluationQuestionScopeV2 = "goal"
	EvaluationQuestionConstraintV2 EvaluationQuestionScopeV2 = "constraint"
	EvaluationQuestionActionV2     EvaluationQuestionScopeV2 = "action"
)

type EvaluationCostStateV2 string

const (
	EvaluationCostUnknownV2   EvaluationCostStateV2 = "unknown"
	EvaluationCostNoSpendV2   EvaluationCostStateV2 = "no_spend"
	EvaluationCostEstimatedV2 EvaluationCostStateV2 = "estimated"
)

type EvaluationRiskSeverityV2 string

const (
	EvaluationRiskUnknownV2 EvaluationRiskSeverityV2 = "unknown"
	EvaluationRiskLowV2     EvaluationRiskSeverityV2 = "low"
	EvaluationRiskMediumV2  EvaluationRiskSeverityV2 = "medium"
	EvaluationRiskHighV2    EvaluationRiskSeverityV2 = "high"
)

type EvaluationRouteKindV2 string

const (
	EvaluationRoutePrimaryV2     EvaluationRouteKindV2 = "primary"
	EvaluationRouteAlternativeV2 EvaluationRouteKindV2 = "alternative"
)

type EvaluationFindingV2 struct {
	Criterion   objective.Criterion `json:"criterion"`
	Coverage    objective.Coverage  `json:"coverage"`
	CriticalGap bool                `json:"critical_gap"`
	Reason      string              `json:"reason"`
	EvidenceRef string              `json:"evidence_ref"`
}

type EvaluationGoalAssessmentV2 struct {
	GoalRef      string             `json:"goal_ref"`
	Coverage     objective.Coverage `json:"coverage"`
	Reason       string             `json:"reason"`
	EvidenceRefs []string           `json:"evidence_refs"`
}

type EvaluationQuestionV2 struct {
	Key         string                    `json:"key"`
	Scope       EvaluationQuestionScopeV2 `json:"scope"`
	TargetRef   string                    `json:"target_ref"`
	Prompt      string                    `json:"prompt"`
	Reason      string                    `json:"reason"`
	Suggestions []string                  `json:"suggestions"`
}

// An all-zero estimate means unknown effort. Otherwise all three values
// are required and must be ordered optimistic <= likely <= pessimistic.
type EvaluationEffortEstimateV2 struct {
	OptimisticMinutes  int `json:"optimistic_minutes"`
	LikelyMinutes      int `json:"likely_minutes"`
	PessimisticMinutes int `json:"pessimistic_minutes"`
}

// Estimated amounts use the currency's ISO 4217 minor unit. They are
// estimates only and never authorize spending.
type EvaluationCostEstimateV2 struct {
	State         EvaluationCostStateV2 `json:"state"`
	Currency      string                `json:"currency"`
	MinMinorUnits int64                 `json:"min_minor_units"`
	MaxMinorUnits int64                 `json:"max_minor_units"`
}

type EvaluationExternalWaitV2 struct {
	Condition    string `json:"condition"`
	BlocksAction bool   `json:"blocks_action"`
}

type EvaluationRiskV2 struct {
	Description string                   `json:"description"`
	Mitigation  string                   `json:"mitigation"`
	Severity    EvaluationRiskSeverityV2 `json:"severity"`
}

type EvaluationActionV2 struct {
	ID                 string                     `json:"id"`
	Title              string                     `json:"title"`
	GoalRefs           []string                   `json:"goal_refs"`
	After              []string                   `json:"after"`
	ExclusiveGroup     string                     `json:"exclusive_group"`
	Effort             EvaluationEffortEstimateV2 `json:"effort"`
	Cost               EvaluationCostEstimateV2   `json:"cost"`
	ExternalWaits      []EvaluationExternalWaitV2 `json:"external_waits"`
	CompletionEvidence string                     `json:"completion_evidence"`
}

type EvaluationRouteTradeoffsV2 struct {
	Time         string `json:"time"`
	Cost         string `json:"cost"`
	Risk         string `json:"risk"`
	Dependencies string `json:"dependencies"`
}

type EvaluationRouteV2 struct {
	ID        string                     `json:"id"`
	Kind      EvaluationRouteKindV2      `json:"kind"`
	Label     string                     `json:"label"`
	Rationale string                     `json:"rationale"`
	Tradeoffs EvaluationRouteTradeoffsV2 `json:"tradeoffs"`
	ActionIDs []string                   `json:"action_ids"`
}

type EvaluationPlanV2 struct {
	Outcome             string               `json:"outcome"`
	Evidence            string               `json:"evidence"`
	HowSuggestion       string               `json:"how_suggestion"`
	HowSuggestionReason string               `json:"how_suggestion_reason"`
	Assumptions         []string             `json:"assumptions"`
	Risks               []EvaluationRiskV2   `json:"risks"`
	Actions             []EvaluationActionV2 `json:"actions"`
	Routes              []EvaluationRouteV2  `json:"routes"`
}

type EvaluationResponseDocumentV2 struct {
	Version         int                          `json:"version"`
	RequestDigest   string                       `json:"request_digest"`
	Findings        []EvaluationFindingV2        `json:"findings"`
	GoalAssessments []EvaluationGoalAssessmentV2 `json:"goal_assessments"`
	Questions       []EvaluationQuestionV2       `json:"questions"`
	Plan            EvaluationPlanV2             `json:"plan"`
}

type EvaluationResponseV2 struct {
	RequestDigest   [32]byte
	Findings        []EvaluationFindingV2
	GoalAssessments []EvaluationGoalAssessmentV2
	Questions       []EvaluationQuestionV2
	Plan            EvaluationPlanV2
}

// DecodeEvaluationV2 validates the exact provider envelope and all local
// references before returning a read-only proposal. It does not create Tasks,
// Goals, dependencies, approvals or calendar commitments.
func DecodeEvaluationV2(
	request EvaluationRequestV2,
	raw []byte,
) (EvaluationResponseV2, error) {
	if err := checkJSON(raw); err != nil {
		return EvaluationResponseV2{}, ErrInvalidEvaluationV2
	}

	root, err := exactObject(
		raw,
		"version",
		"request_digest",
		"findings",
		"goal_assessments",
		"questions",
		"plan",
	)
	if err != nil {
		return EvaluationResponseV2{}, ErrInvalidEvaluationV2
	}

	var version int
	var digest string

	if json.Unmarshal(root["version"], &version) != nil ||
		json.Unmarshal(root["request_digest"], &digest) != nil ||
		version != EvaluationProtocolVersionV2 {
		return EvaluationResponseV2{}, ErrInvalidEvaluationV2
	}

	expectedDigest := request.Digest()
	expectedDigestHex := request.DigestHex()

	if digest != expectedDigestHex {
		return EvaluationResponseV2{}, ErrEvaluationDigest
	}

	requestDocument, err := request.Document()
	if err != nil {
		return EvaluationResponseV2{}, ErrInvalidEvaluationRequestV2
	}

	if err := validateEvaluationResponseV2Shape(root, requestDocument); err != nil {
		return EvaluationResponseV2{}, err
	}

	var document EvaluationResponseDocumentV2
	if json.Unmarshal(raw, &document) != nil {
		return EvaluationResponseV2{}, ErrInvalidEvaluationV2
	}

	if err := validateEvaluationResponseV2(
		request,
		requestDocument,
		document,
	); err != nil {
		return EvaluationResponseV2{}, err
	}

	return EvaluationResponseV2{
		RequestDigest:   expectedDigest,
		Findings:        cloneEvaluationFindingsV2(document.Findings),
		GoalAssessments: cloneEvaluationGoalAssessmentsV2(document.GoalAssessments),
		Questions:       cloneEvaluationQuestionsV2(document.Questions),
		Plan:            cloneEvaluationPlanV2(document.Plan),
	}, nil
}

func validateEvaluationResponseV2Shape(
	root jsonObject,
	request EvaluationRequestDocumentV2,
) error {
	findings, err := arrayItems(root["findings"], len(objective.Rubric()))
	if err != nil || len(findings) != len(objective.Rubric()) {
		return ErrInvalidEvaluationV2
	}

	for _, item := range findings {
		if _, err := exactObject(
			item,
			"criterion",
			"coverage",
			"critical_gap",
			"reason",
			"evidence_ref",
		); err != nil {
			return ErrInvalidEvaluationV2
		}
	}

	goalAssessments, err := arrayItems(
		root["goal_assessments"],
		MaxEvaluationV2Goals,
	)
	if err != nil || len(goalAssessments) != len(request.Goals) {
		return ErrInvalidEvaluationV2
	}

	for _, item := range goalAssessments {
		if _, err := exactObject(
			item,
			"goal_ref",
			"coverage",
			"reason",
			"evidence_refs",
		); err != nil {
			return ErrInvalidEvaluationV2
		}

		obj, _ := exactObject(
			item,
			"goal_ref",
			"coverage",
			"reason",
			"evidence_refs",
		)

		if _, err := arrayItems(
			obj["evidence_refs"],
			MaxEvaluationV2GoalEvidenceRefs,
		); err != nil {
			return ErrInvalidEvaluationV2
		}
	}

	questions, err := arrayItems(
		root["questions"],
		MaxEvaluationV2Questions,
	)
	if err != nil {
		return ErrInvalidEvaluationV2
	}

	for _, item := range questions {
		obj, err := exactObject(
			item,
			"key",
			"scope",
			"target_ref",
			"prompt",
			"reason",
			"suggestions",
		)
		if err != nil {
			return ErrInvalidEvaluationV2
		}

		if _, err := arrayItems(
			obj["suggestions"],
			MaxEvaluationV2QuestionSuggestions,
		); err != nil {
			return ErrInvalidEvaluationV2
		}
	}

	plan, err := exactObject(
		root["plan"],
		"outcome",
		"evidence",
		"how_suggestion",
		"how_suggestion_reason",
		"assumptions",
		"risks",
		"actions",
		"routes",
	)
	if err != nil {
		return ErrInvalidEvaluationV2
	}

	if _, err := arrayItems(
		plan["assumptions"],
		MaxEvaluationV2Assumptions,
	); err != nil {
		return ErrInvalidEvaluationV2
	}

	risks, err := arrayItems(plan["risks"], MaxEvaluationV2Risks)
	if err != nil {
		return ErrInvalidEvaluationV2
	}

	for _, item := range risks {
		if _, err := exactObject(
			item,
			"description",
			"mitigation",
			"severity",
		); err != nil {
			return ErrInvalidEvaluationV2
		}
	}

	actions, err := arrayItems(
		plan["actions"],
		MaxEvaluationV2Actions,
	)
	if err != nil {
		return ErrInvalidEvaluationV2
	}

	for _, item := range actions {
		action, err := exactObject(
			item,
			"id",
			"title",
			"goal_refs",
			"after",
			"exclusive_group",
			"effort",
			"cost",
			"external_waits",
			"completion_evidence",
		)
		if err != nil {
			return ErrInvalidEvaluationV2
		}

		if _, err := arrayItems(
			action["goal_refs"],
			MaxEvaluationV2Goals,
		); err != nil {
			return ErrInvalidEvaluationV2
		}

		if _, err := arrayItems(
			action["after"],
			MaxEvaluationV2Actions,
		); err != nil {
			return ErrInvalidEvaluationV2
		}

		if _, err := exactObject(
			action["effort"],
			"optimistic_minutes",
			"likely_minutes",
			"pessimistic_minutes",
		); err != nil {
			return ErrInvalidEvaluationV2
		}

		if _, err := exactObject(
			action["cost"],
			"state",
			"currency",
			"min_minor_units",
			"max_minor_units",
		); err != nil {
			return ErrInvalidEvaluationV2
		}

		waits, err := arrayItems(
			action["external_waits"],
			MaxEvaluationV2ExternalWaits,
		)
		if err != nil {
			return ErrInvalidEvaluationV2
		}

		for _, wait := range waits {
			if _, err := exactObject(
				wait,
				"condition",
				"blocks_action",
			); err != nil {
				return ErrInvalidEvaluationV2
			}
		}
	}

	routes, err := arrayItems(
		plan["routes"],
		MaxEvaluationV2Routes,
	)
	if err != nil {
		return ErrInvalidEvaluationV2
	}

	for _, item := range routes {
		route, err := exactObject(
			item,
			"id",
			"kind",
			"label",
			"rationale",
			"tradeoffs",
			"action_ids",
		)
		if err != nil {
			return ErrInvalidEvaluationV2
		}

		if _, err := exactObject(
			route["tradeoffs"],
			"time",
			"cost",
			"risk",
			"dependencies",
		); err != nil {
			return ErrInvalidEvaluationV2
		}

		if _, err := arrayItems(
			route["action_ids"],
			MaxEvaluationV2Actions,
		); err != nil {
			return ErrInvalidEvaluationV2
		}
	}

	return nil
}

func validateEvaluationResponseV2(
	request EvaluationRequestV2,
	requestDocument EvaluationRequestDocumentV2,
	document EvaluationResponseDocumentV2,
) error {
	if document.Version != EvaluationProtocolVersionV2 ||
		document.RequestDigest != request.DigestHex() {
		return ErrEvaluationDigest
	}

	if err := validateEvaluationFindingsV2(
		request,
		document.Findings,
	); err != nil {
		return err
	}

	if err := validateEvaluationGoalAssessmentsV2(
		request,
		requestDocument,
		document.GoalAssessments,
	); err != nil {
		return err
	}

	if err := validateEvaluationPlanV2(
		request,
		requestDocument,
		document.Questions,
		document.Plan,
	); err != nil {
		return err
	}

	return nil
}

func validateEvaluationFindingsV2(
	request EvaluationRequestV2,
	findings []EvaluationFindingV2,
) error {
	rubric := objective.Rubric()
	if len(findings) != len(rubric) {
		return ErrInvalidEvaluationV2
	}

	rules := make(
		map[objective.Criterion]objective.CriterionRule,
		len(rubric),
	)
	for _, rule := range rubric {
		rules[rule.Criterion] = rule
	}

	seen := make(
		map[objective.Criterion]struct{},
		len(findings),
	)

	for _, finding := range findings {
		rule, ok := rules[finding.Criterion]
		if !ok {
			return ErrInvalidEvaluationV2
		}

		if _, exists := seen[finding.Criterion]; exists {
			return ErrInvalidEvaluationV2
		}
		seen[finding.Criterion] = struct{}{}

		if !validEvaluationV2Text(finding.Reason, 2048, true) {
			return ErrInvalidEvaluationV2
		}

		switch finding.Coverage {
		case objective.Unassessed:
			if finding.EvidenceRef != "" || finding.CriticalGap {
				return ErrEvaluationEvidence
			}

		case objective.Unresolved, objective.Partial:
			if !request.HasEvidenceReference(finding.EvidenceRef) {
				return ErrEvaluationEvidence
			}

		case objective.Resolved:
			if finding.CriticalGap ||
				!request.HasEvidenceReference(finding.EvidenceRef) {
				return ErrEvaluationEvidence
			}

		case objective.NotApplicable:
			if finding.CriticalGap ||
				!rule.AllowNotApplicable ||
				!request.HasEvidenceReference(finding.EvidenceRef) {
				return ErrEvaluationEvidence
			}

		default:
			return ErrInvalidEvaluationV2
		}
	}

	return nil
}

func validateEvaluationGoalAssessmentsV2(
	request EvaluationRequestV2,
	requestDocument EvaluationRequestDocumentV2,
	assessments []EvaluationGoalAssessmentV2,
) error {
	if len(assessments) != len(requestDocument.Goals) {
		return ErrInvalidEvaluationV2
	}

	expected := make(
		map[string]struct{},
		len(requestDocument.Goals),
	)
	for _, goal := range requestDocument.Goals {
		expected[goal.Alias] = struct{}{}
	}

	seen := make(
		map[string]struct{},
		len(assessments),
	)

	for _, assessment := range assessments {
		if _, ok := expected[assessment.GoalRef]; !ok {
			return ErrEvaluationEvidence
		}

		if _, exists := seen[assessment.GoalRef]; exists {
			return ErrInvalidEvaluationV2
		}
		seen[assessment.GoalRef] = struct{}{}

		if !validEvaluationV2Text(assessment.Reason, 2048, true) {
			return ErrInvalidEvaluationV2
		}

		switch assessment.Coverage {
		case objective.Unassessed:
			if len(assessment.EvidenceRefs) != 0 {
				return ErrEvaluationEvidence
			}

		case objective.Unresolved, objective.Partial, objective.Resolved:
			if len(assessment.EvidenceRefs) == 0 {
				return ErrEvaluationEvidence
			}

			if err := validateEvaluationV2EvidenceList(
				request,
				assessment.EvidenceRefs,
			); err != nil {
				return err
			}

		default:
			return ErrInvalidEvaluationV2
		}
	}

	if len(seen) != len(expected) {
		return ErrInvalidEvaluationV2
	}

	return nil
}

func validateEvaluationV2EvidenceList(
	request EvaluationRequestV2,
	references []string,
) error {
	if len(references) == 0 ||
		len(references) > MaxEvaluationV2GoalEvidenceRefs {
		return ErrEvaluationEvidence
	}

	seen := make(map[string]struct{}, len(references))
	for _, reference := range references {
		if !request.HasEvidenceReference(reference) {
			return ErrEvaluationEvidence
		}
		if _, exists := seen[reference]; exists {
			return ErrEvaluationEvidence
		}
		seen[reference] = struct{}{}
	}

	return nil
}

func validateEvaluationPlanV2(
	request EvaluationRequestV2,
	requestDocument EvaluationRequestDocumentV2,
	questions []EvaluationQuestionV2,
	plan EvaluationPlanV2,
) error {
	if !validEvaluationV2Text(plan.Outcome, MaxEvaluationV2TextBytes, true) ||
		!validEvaluationV2Text(plan.Evidence, MaxEvaluationV2TextBytes, true) ||
		len(plan.Actions) > MaxEvaluationV2Actions ||
		len(plan.Routes) > MaxEvaluationV2Routes ||
		len(plan.Assumptions) > MaxEvaluationV2Assumptions ||
		len(plan.Risks) > MaxEvaluationV2Risks ||
		len(questions) > MaxEvaluationV2Questions {
		return ErrInvalidEvaluationV2
	}

	if (plan.HowSuggestion == "") != (plan.HowSuggestionReason == "") {
		return ErrInvalidEvaluationV2
	}

	if plan.HowSuggestion != "" &&
		(!validEvaluationV2Text(plan.HowSuggestion, MaxEvaluationV2TextBytes, true) ||
			!validEvaluationV2Text(plan.HowSuggestionReason, MaxEvaluationV2TextBytes, true)) {
		return ErrInvalidEvaluationV2
	}

	for _, assumption := range plan.Assumptions {
		if !validEvaluationV2Text(assumption, 2048, true) {
			return ErrInvalidEvaluationV2
		}
	}

	for _, risk := range plan.Risks {
		if !validEvaluationV2Text(risk.Description, 2048, true) ||
			(risk.Mitigation != "" &&
				!validEvaluationV2Text(risk.Mitigation, 2048, true)) {
			return ErrInvalidEvaluationV2
		}

		switch risk.Severity {
		case EvaluationRiskUnknownV2,
			EvaluationRiskLowV2,
			EvaluationRiskMediumV2,
			EvaluationRiskHighV2:
		default:
			return ErrInvalidEvaluationV2
		}
	}

	actions := make(
		map[string]EvaluationActionV2,
		len(plan.Actions),
	)
	actionTitles := make(map[string]struct{}, len(plan.Actions))

	for _, action := range plan.Actions {
		if !validEvaluationV2Identifier(action.ID, "action_") ||
			!validEvaluationV2Text(action.Title, MaxEvaluationV2TitleBytes, true) ||
			!validEvaluationV2Text(action.CompletionEvidence, 2048, true) {
			return ErrInvalidEvaluationV2
		}

		if _, exists := actions[action.ID]; exists {
			return ErrInvalidEvaluationV2
		}

		titleKey := normalizeEvaluationV2Text(action.Title)
		if _, exists := actionTitles[titleKey]; exists {
			return ErrInvalidEvaluationV2
		}
		actionTitles[titleKey] = struct{}{}

		if action.ExclusiveGroup != "" &&
			!validEvaluationV2Key(action.ExclusiveGroup) {
			return ErrInvalidEvaluationV2
		}

		if err := validateEvaluationActionEffortV2(action.Effort); err != nil {
			return err
		}

		if err := validateEvaluationActionCostV2(action.Cost); err != nil {
			return err
		}

		if len(action.ExternalWaits) > MaxEvaluationV2ExternalWaits {
			return ErrInvalidEvaluationV2
		}

		waitConditions := make(
			map[string]struct{},
			len(action.ExternalWaits),
		)
		for _, wait := range action.ExternalWaits {
			if !validEvaluationV2Text(wait.Condition, 2048, true) {
				return ErrInvalidEvaluationV2
			}

			normalized := normalizeEvaluationV2Text(wait.Condition)
			if _, exists := waitConditions[normalized]; exists {
				return ErrInvalidEvaluationV2
			}
			waitConditions[normalized] = struct{}{}
		}

		goalRefs := make(map[string]struct{}, len(action.GoalRefs))
		for _, goalRef := range action.GoalRefs {
			if _, ok := request.GoalIndex(goalRef); !ok {
				return ErrEvaluationEvidence
			}
			if _, exists := goalRefs[goalRef]; exists {
				return ErrInvalidEvaluationV2
			}
			goalRefs[goalRef] = struct{}{}
		}

		if len(requestDocument.Goals) == 0 && len(action.GoalRefs) != 0 {
			return ErrEvaluationEvidence
		}

		if len(requestDocument.Goals) > 0 && len(action.GoalRefs) == 0 {
			return ErrEvaluationEvidence
		}

		actions[action.ID] = action
	}

	if err := validateEvaluationActionGraphV2(actions); err != nil {
		return err
	}

	if err := validateEvaluationQuestionsV2(
		request,
		questions,
		actions,
	); err != nil {
		return err
	}

	if len(plan.Actions) == 0 {
		if len(plan.Routes) != 0 || len(questions) == 0 {
			return ErrInvalidEvaluationV2
		}
		return nil
	}

	if len(plan.Routes) == 0 {
		return ErrInvalidEvaluationV2
	}

	return validateEvaluationRoutesV2(
		requestDocument,
		plan.Actions,
		plan.Routes,
		actions,
	)
}

func validateEvaluationActionEffortV2(
	effort EvaluationEffortEstimateV2,
) error {
	values := []int{
		effort.OptimisticMinutes,
		effort.LikelyMinutes,
		effort.PessimisticMinutes,
	}

	allUnknown := true
	for _, value := range values {
		if value < 0 || value > MaxEvaluationV2ActionMinutes {
			return ErrInvalidEvaluationV2
		}
		if value != 0 {
			allUnknown = false
		}
	}

	if allUnknown {
		return nil
	}

	if effort.OptimisticMinutes == 0 ||
		effort.LikelyMinutes == 0 ||
		effort.PessimisticMinutes == 0 ||
		effort.OptimisticMinutes > effort.LikelyMinutes ||
		effort.LikelyMinutes > effort.PessimisticMinutes {
		return ErrInvalidEvaluationV2
	}

	return nil
}

func validateEvaluationActionCostV2(
	cost EvaluationCostEstimateV2,
) error {
	if cost.MinMinorUnits < 0 ||
		cost.MaxMinorUnits < 0 ||
		cost.MinMinorUnits > MaxEvaluationV2MoneyMinorUnits ||
		cost.MaxMinorUnits > MaxEvaluationV2MoneyMinorUnits ||
		cost.MinMinorUnits > cost.MaxMinorUnits {
		return ErrInvalidEvaluationV2
	}

	switch cost.State {
	case EvaluationCostUnknownV2, EvaluationCostNoSpendV2:
		if cost.Currency != "" ||
			cost.MinMinorUnits != 0 ||
			cost.MaxMinorUnits != 0 {
			return ErrInvalidEvaluationV2
		}

	case EvaluationCostEstimatedV2:
		if !validEvaluationV2Currency(cost.Currency) ||
			cost.MaxMinorUnits == 0 {
			return ErrInvalidEvaluationV2
		}

	default:
		return ErrInvalidEvaluationV2
	}

	return nil
}

func validateEvaluationActionGraphV2(
	actions map[string]EvaluationActionV2,
) error {
	edges := make(map[string][]string, len(actions))

	for id, action := range actions {
		seen := make(map[string]struct{}, len(action.After))

		for _, predecessor := range action.After {
			if !validEvaluationV2Identifier(predecessor, "action_") {
				return ErrInvalidEvaluationV2
			}
			if predecessor == id {
				return ErrInvalidEvaluationV2
			}
			if _, ok := actions[predecessor]; !ok {
				return ErrEvaluationEvidence
			}
			if _, exists := seen[predecessor]; exists {
				return ErrInvalidEvaluationV2
			}

			seen[predecessor] = struct{}{}
			edges[id] = append(edges[id], predecessor)
		}
	}

	const (
		graphUnvisited = 0
		graphVisiting  = 1
		graphVisited   = 2
	)

	state := make(map[string]int, len(actions))

	var visit func(string) error
	visit = func(id string) error {
		switch state[id] {
		case graphVisiting:
			return ErrInvalidEvaluationV2
		case graphVisited:
			return nil
		}

		state[id] = graphVisiting

		for _, predecessor := range edges[id] {
			if err := visit(predecessor); err != nil {
				return err
			}
		}

		state[id] = graphVisited
		return nil
	}

	for id := range actions {
		if err := visit(id); err != nil {
			return err
		}
	}

	return nil
}

func validateEvaluationQuestionsV2(
	request EvaluationRequestV2,
	questions []EvaluationQuestionV2,
	actions map[string]EvaluationActionV2,
) error {
	if len(questions) > MaxEvaluationV2Questions {
		return ErrInvalidEvaluationV2
	}

	seenKeys := make(map[string]struct{}, len(questions))

	for _, question := range questions {
		if !validEvaluationV2Key(question.Key) ||
			!validEvaluationV2Text(question.Prompt, 2048, true) ||
			!validEvaluationV2Text(question.Reason, 2048, true) ||
			len(question.Suggestions) > MaxEvaluationV2QuestionSuggestions {
			return ErrInvalidEvaluationV2
		}

		if _, exists := seenKeys[question.Key]; exists {
			return ErrInvalidEvaluationV2
		}
		seenKeys[question.Key] = struct{}{}

		switch question.Scope {
		case EvaluationQuestionObjectiveV2:
			if question.TargetRef != "" {
				return ErrInvalidEvaluationV2
			}

		case EvaluationQuestionGoalV2:
			if _, ok := request.GoalIndex(question.TargetRef); !ok {
				return ErrEvaluationEvidence
			}

		case EvaluationQuestionConstraintV2:
			if _, ok := request.ConstraintIndex(question.TargetRef); !ok {
				return ErrEvaluationEvidence
			}

		case EvaluationQuestionActionV2:
			if _, ok := actions[question.TargetRef]; !ok {
				return ErrEvaluationEvidence
			}

		default:
			return ErrInvalidEvaluationV2
		}

		seenSuggestions := make(
			map[string]struct{},
			len(question.Suggestions),
		)
		for _, suggestion := range question.Suggestions {
			if !validEvaluationV2Text(suggestion, 256, true) {
				return ErrInvalidEvaluationV2
			}

			normalized := normalizeEvaluationV2Text(suggestion)
			if _, exists := seenSuggestions[normalized]; exists {
				return ErrInvalidEvaluationV2
			}
			seenSuggestions[normalized] = struct{}{}
		}
	}

	return nil
}

func validateEvaluationRoutesV2(
	requestDocument EvaluationRequestDocumentV2,
	actionList []EvaluationActionV2,
	routes []EvaluationRouteV2,
	actions map[string]EvaluationActionV2,
) error {
	if len(routes) == 0 || len(routes) > MaxEvaluationV2Routes {
		return ErrInvalidEvaluationV2
	}

	goalWorkRequired := make(
		map[string]bool,
		len(requestDocument.Goals),
	)
	for _, goal := range requestDocument.Goals {
		goalWorkRequired[goal.Alias] = true
	}

	// Every alternative must address every supplied goal. The model cannot
	// silently declare a goal complete because the request contains no
	// separate completion evidence.

	routeIDs := make(map[string]struct{}, len(routes))
	routeLabels := make(map[string]struct{}, len(routes))
	routeRationales := make(map[string]struct{}, len(routes))
	usedActions := make(map[string]struct{}, len(actions))
	routeSets := make(map[string]struct{}, len(routes))
	primaryCount := 0

	for routeIndex, route := range routes {
		if routeIndex == 0 && route.Kind != EvaluationRoutePrimaryV2 {
			return ErrInvalidEvaluationV2
		}
		if routeIndex > 0 && route.Kind != EvaluationRouteAlternativeV2 {
			return ErrInvalidEvaluationV2
		}

		if !validEvaluationV2Identifier(route.ID, "route_") ||
			!validEvaluationV2Text(route.Label, 128, true) ||
			!validEvaluationV2Text(route.Rationale, 2048, true) ||
			!validEvaluationV2Tradeoff(route.Tradeoffs.Time) ||
			!validEvaluationV2Tradeoff(route.Tradeoffs.Cost) ||
			!validEvaluationV2Tradeoff(route.Tradeoffs.Risk) ||
			!validEvaluationV2Tradeoff(route.Tradeoffs.Dependencies) ||
			len(route.ActionIDs) == 0 ||
			len(route.ActionIDs) > MaxEvaluationV2Actions {
			return ErrInvalidEvaluationV2
		}

		if _, exists := routeIDs[route.ID]; exists {
			return ErrInvalidEvaluationV2
		}
		routeIDs[route.ID] = struct{}{}

		label := normalizeEvaluationV2Text(route.Label)
		if _, exists := routeLabels[label]; exists {
			return ErrInvalidEvaluationV2
		}
		routeLabels[label] = struct{}{}

		rationale := normalizeEvaluationV2Text(route.Rationale)
		if _, exists := routeRationales[rationale]; exists {
			return ErrInvalidEvaluationV2
		}
		routeRationales[rationale] = struct{}{}

		switch route.Kind {
		case EvaluationRoutePrimaryV2:
			primaryCount++

		case EvaluationRouteAlternativeV2:
			if route.Tradeoffs.Time == "" &&
				route.Tradeoffs.Cost == "" &&
				route.Tradeoffs.Risk == "" &&
				route.Tradeoffs.Dependencies == "" {
				return ErrInvalidEvaluationV2
			}

		default:
			return ErrInvalidEvaluationV2
		}

		selected := make(map[string]struct{}, len(route.ActionIDs))
		exclusiveGroups := make(map[string]string)

		for _, actionID := range route.ActionIDs {
			action, ok := actions[actionID]
			if !ok {
				return ErrEvaluationEvidence
			}

			if _, exists := selected[actionID]; exists {
				return ErrInvalidEvaluationV2
			}
			selected[actionID] = struct{}{}
			usedActions[actionID] = struct{}{}

			if action.ExclusiveGroup != "" {
				if _, exists := exclusiveGroups[action.ExclusiveGroup]; exists {
					return ErrInvalidEvaluationV2
				}
				exclusiveGroups[action.ExclusiveGroup] = actionID
			}
		}

		for actionID := range selected {
			action := actions[actionID]

			for _, predecessor := range action.After {
				if _, included := selected[predecessor]; !included {
					return ErrInvalidEvaluationV2
				}
			}
		}

		coveredGoals := make(map[string]struct{})
		for actionID := range selected {
			for _, goalRef := range actions[actionID].GoalRefs {
				coveredGoals[goalRef] = struct{}{}
			}
		}

		for goalRef := range goalWorkRequired {
			if _, covered := coveredGoals[goalRef]; !covered {
				return ErrInvalidEvaluationV2
			}
		}

		setKey := evaluationRouteSetKeyV2(route.ActionIDs)
		if _, exists := routeSets[setKey]; exists {
			return ErrInvalidEvaluationV2
		}
		routeSets[setKey] = struct{}{}
	}

	if primaryCount != 1 {
		return ErrInvalidEvaluationV2
	}

	if len(usedActions) != len(actionList) {
		return ErrInvalidEvaluationV2
	}

	return nil
}

func evaluationRouteSetKeyV2(actionIDs []string) string {
	sorted := append([]string(nil), actionIDs...)
	sort.Strings(sorted)
	return strings.Join(sorted, "\x00")
}

func validEvaluationV2Identifier(value, prefix string) bool {
	if !strings.HasPrefix(value, prefix) ||
		len(value) <= len(prefix) ||
		len(value) > 64 {
		return false
	}

	for _, r := range value[len(prefix):] {
		if (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') ||
			r == '_' {
			continue
		}
		return false
	}

	return true
}

func validEvaluationV2Key(value string) bool {
	if len(value) == 0 || len(value) > 64 {
		return false
	}

	for index, r := range value {
		if index == 0 {
			if r < 'a' || r > 'z' {
				return false
			}
			continue
		}

		if (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') ||
			r == '_' {
			continue
		}
		return false
	}

	return true
}

func validEvaluationV2Currency(value string) bool {
	if len(value) != 3 {
		return false
	}

	for _, r := range value {
		if r < 'A' || r > 'Z' {
			return false
		}
	}

	return true
}

func validEvaluationV2Tradeoff(value string) bool {
	return value == "" || validEvaluationV2Text(value, 512, true)
}

func normalizeEvaluationV2Text(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func cloneEvaluationFindingsV2(
	input []EvaluationFindingV2,
) []EvaluationFindingV2 {
	return append([]EvaluationFindingV2(nil), input...)
}

func cloneEvaluationGoalAssessmentsV2(
	input []EvaluationGoalAssessmentV2,
) []EvaluationGoalAssessmentV2 {
	out := append([]EvaluationGoalAssessmentV2(nil), input...)
	for index := range out {
		out[index].EvidenceRefs = append(
			[]string(nil),
			input[index].EvidenceRefs...,
		)
	}
	return out
}

func cloneEvaluationQuestionsV2(
	input []EvaluationQuestionV2,
) []EvaluationQuestionV2 {
	out := append([]EvaluationQuestionV2(nil), input...)
	for index := range out {
		out[index].Suggestions = append(
			[]string(nil),
			input[index].Suggestions...,
		)
	}
	return out
}

func cloneEvaluationPlanV2(input EvaluationPlanV2) EvaluationPlanV2 {
	out := input
	out.Assumptions = append([]string(nil), input.Assumptions...)
	out.Risks = append([]EvaluationRiskV2(nil), input.Risks...)
	out.Actions = append([]EvaluationActionV2(nil), input.Actions...)
	out.Routes = append([]EvaluationRouteV2(nil), input.Routes...)

	for index := range out.Actions {
		out.Actions[index].GoalRefs = append(
			[]string(nil),
			input.Actions[index].GoalRefs...,
		)
		out.Actions[index].After = append(
			[]string(nil),
			input.Actions[index].After...,
		)
		out.Actions[index].ExternalWaits = append(
			[]EvaluationExternalWaitV2(nil),
			input.Actions[index].ExternalWaits...,
		)
	}

	for index := range out.Routes {
		out.Routes[index].ActionIDs = append(
			[]string(nil),
			input.Routes[index].ActionIDs...,
		)
	}

	return out
}
