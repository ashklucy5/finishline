package semantic

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

const (
	EvaluationProtocolVersion = 1
	MaxEvaluationQuestions    = 1
	MaxPlanActions            = 6
	MaxPlanActionMinutes      = 1_000_000
	MaxPlanTextBytes          = 2_000
)

var (
	ErrInvalidEvaluation      = errors.New("invalid semantic evaluation")
	ErrIncompleteEvaluation   = errors.New("semantic evaluation did not assess every clarity criterion")
	ErrStaleEvaluationPreview = errors.New("semantic evaluation preview is stale")
)

type EvaluationPriorResponse struct {
	EvidenceRef string                 `json:"evidence_ref,omitempty"`
	Prompt      string                 `json:"prompt"`
	Kind        objective.ResponseKind `json:"kind"`
	Text        string                 `json:"text,omitempty"`
}

type EvaluationCriterionRule struct {
	Criterion          objective.Criterion `json:"criterion"`
	Weight             int                 `json:"weight"`
	AllowNotApplicable bool                `json:"allow_not_applicable"`
}

type EvaluationRequestDocument struct {
	Version        int                       `json:"version"`
	What           string                    `json:"what"`
	Why            string                    `json:"why"`
	How            string                    `json:"how"`
	Rubric         []EvaluationCriterionRule `json:"rubric"`
	EvidenceRefs   []string                  `json:"evidence_refs"`
	PriorResponses []EvaluationPriorResponse `json:"prior_responses"`
}

type EvaluationRequest struct {
	raw          string
	evidenceRefs map[string]string
}

func (r EvaluationRequest) JSON() string {
	return r.raw
}

func (r EvaluationRequest) Digest() [32]byte {
	return sha256.Sum256([]byte(r.raw))
}

func (r EvaluationRequest) resolveEvidenceRef(alias string) (string, bool) {
	value, ok := r.evidenceRefs[alias]
	return value, ok && value != ""
}

func (r EvaluationRequest) hasEvidenceReference(reference string) bool {
	if reference == "" {
		return false
	}

	for _, local := range r.evidenceRefs {
		if local == reference {
			return true
		}
	}

	return false
}

func newEvaluationRequest(
	state objective.JournalState,
) (EvaluationRequest, error) {
	draft, ok := state.Draft()
	if !ok || !draft.Complete() {
		return EvaluationRequest{}, objective.ErrIncompleteObjective
	}

	session, ok := state.Session()
	if !ok || session.Status() != objective.NeedsAssessment {
		return EvaluationRequest{}, ErrAssistanceNotNeeded
	}

	snapshot := draft.Snapshot()
	prior := session.Responses()

	responses := make([]EvaluationPriorResponse, 0, len(prior))

	evidenceRefs := map[string]string{
		objective.WhatFactKey: objective.WhatFactKey,
		objective.WhyFactKey:  objective.WhyFactKey,
		objective.HowFactKey:  objective.HowFactKey,
	}

	allowedEvidenceRefs := []string{
		objective.WhatFactKey,
		objective.WhyFactKey,
		objective.HowFactKey,
	}

	answerIndex := 0

	for _, response := range prior {
		alias := ""

		if response.Kind == objective.Answered {
			answerIndex++

			alias = fmt.Sprintf(
				"%s%d",
				objective.AnswerFactPrefix,
				answerIndex,
			)

			evidenceRefs[alias] = response.FactKey
			allowedEvidenceRefs = append(
				allowedEvidenceRefs,
				alias,
			)
		}

		responses = append(responses, EvaluationPriorResponse{
			EvidenceRef: alias,
			Prompt:      response.Prompt,
			Kind:        response.Kind,
			Text:        response.Text,
		})
	}

	rubric := objective.Rubric()
	criteria := make([]EvaluationCriterionRule, 0, len(rubric))

	for _, rule := range rubric {
		criteria = append(criteria, EvaluationCriterionRule{
			Criterion:          rule.Criterion,
			Weight:             rule.Weight,
			AllowNotApplicable: rule.AllowNotApplicable,
		})
	}

	document := EvaluationRequestDocument{
		Version:        EvaluationProtocolVersion,
		What:           snapshot.What,
		Why:            snapshot.Why,
		How:            snapshot.How,
		Rubric:         criteria,
		EvidenceRefs:   allowedEvidenceRefs,
		PriorResponses: responses,
	}

	raw, err := json.Marshal(document)
	if err != nil || len(raw) == 0 || len(raw) > MaxRequestBytes {
		return EvaluationRequest{}, ErrInvalidRequest
	}

	return EvaluationRequest{
		raw:          string(raw),
		evidenceRefs: evidenceRefs,
	}, nil
}

// PlanAction is proposed work, not a canonical Task.
// After contains one-based references to earlier actions.
// Minutes=0 means unknown effort.
// Spend and WaitFor are review flags, never execution authorization.
type PlanAction struct {
	Title   string `json:"title"`
	After   []int  `json:"after"`
	Minutes int    `json:"minutes"`
	Spend   bool   `json:"spend"`
	WaitFor string `json:"wait_for"`
}

type EvaluationPlan struct {
	Outcome             string       `json:"outcome"`
	Evidence            string       `json:"evidence"`
	HowSuggestion       string       `json:"how_suggestion"`
	HowSuggestionReason string       `json:"how_suggestion_reason"`
	Actions             []PlanAction `json:"actions"`
}

func (p EvaluationPlan) Clone() EvaluationPlan {
	out := p
	out.Actions = append([]PlanAction(nil), p.Actions...)

	for i := range out.Actions {
		out.Actions[i].After = append(
			[]int(nil),
			p.Actions[i].After...,
		)
	}

	return out
}

type EvaluationResponse struct {
	RequestDigest [32]byte
	Findings      []objective.Finding
	Questions     []objective.QuestionSpec
	Plan          EvaluationPlan
}

type EvaluationProvider interface {
	Evaluate(context.Context, EvaluationRequest) (EvaluationResponse, error)
}

type EvaluationDriver struct {
	provider EvaluationProvider
	timeout  time.Duration
}

func NewEvaluationDriver(
	provider EvaluationProvider,
	timeout time.Duration,
) (*EvaluationDriver, error) {
	if provider == nil || timeout <= 0 || timeout > MaxProviderTimeout {
		return nil, ErrInvalidDriver
	}

	return &EvaluationDriver{
		provider: provider,
		timeout:  timeout,
	}, nil
}

type EvaluationPreview struct {
	Source           objective.JournalStamp
	ExpectedSequence int64
	Entry            objective.JournalEntry
	RequestDigest    [32]byte
	Assessment       objective.Assessment
	NextQuestion     *objective.QuestionCard
	Plan             EvaluationPlan
	ActiveMinutes    int64
	HasUnknownEffort bool
	DependencyCount  int
}

func (p EvaluationPreview) ValidateAgainst(
	current objective.JournalState,
) error {
	stamp, err := current.Stamp()

	if err != nil ||
		stamp != p.Source ||
		current.Sequence() != p.ExpectedSequence {
		return ErrStaleEvaluationPreview
	}

	return nil
}

func (d *EvaluationDriver) EvaluateRoot(
	ctx context.Context,
	root objective.JournalState,
	at time.Time,
) (EvaluationPreview, error) {
	if d == nil || d.provider == nil || ctx == nil || at.IsZero() {
		return EvaluationPreview{}, ErrInvalidDriver
	}

	if err := ctx.Err(); err != nil {
		return EvaluationPreview{}, err
	}

	if at.Before(root.UpdatedAt()) {
		return EvaluationPreview{}, ErrInvalidRequest
	}

	stamp, err := root.Stamp()
	if err != nil {
		return EvaluationPreview{}, err
	}

	session, ok := root.Session()
	if !ok || session.Status() != objective.NeedsAssessment {
		return EvaluationPreview{}, ErrAssistanceNotNeeded
	}

	request, err := newEvaluationRequest(root)
	if err != nil {
		return EvaluationPreview{}, err
	}

	callCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	// Exactly one provider operation.
	response, err := d.provider.Evaluate(callCtx, request)

	if ctxErr := callCtx.Err(); ctxErr != nil {
		return EvaluationPreview{}, ctxErr
	}

	if err != nil {
		return EvaluationPreview{}, err
	}

	if response.RequestDigest != request.Digest() {
		return EvaluationPreview{}, ErrEvaluationDigest
	}

	if err := validateEvaluationFindings(response.Findings, request); err != nil {
		return EvaluationPreview{}, err
	}

	if len(response.Questions) > MaxEvaluationQuestions {
		return EvaluationPreview{}, ErrInvalidEvaluation
	}

	review := objective.Review{
		Source:   session.Source(),
		Findings: append([]objective.Finding(nil), response.Findings...),
	}

	next, entry, err := root.Prepare(
		root.Sequence(),
		objective.Change{
			Kind: objective.RecordObjectiveReview,
			At:   at,
			Review: &objective.ReviewChange{
				Policy:    objective.RubricV1,
				Review:    review,
				Questions: cloneQuestionSpecs(response.Questions),
			},
		},
	)

	if err != nil {
		if errors.Is(err, objective.ErrUnknownEvidence) {
			return EvaluationPreview{}, fmt.Errorf(
				"%w: %w",
				ErrEvaluationEvidence,
				err,
			)
		}

		return EvaluationPreview{}, fmt.Errorf(
			"%w: %w",
			ErrInvalidEvaluation,
			err,
		)
	}

	nextSession, ok := next.Session()
	if !ok {
		return EvaluationPreview{}, ErrInvalidEvaluation
	}

	assessment, ok := nextSession.Assessment()
	if !ok {
		return EvaluationPreview{}, ErrInvalidEvaluation
	}

	// Explicit unassessed findings are valid. They produce no fabricated
	// percentage, but an otherwise useful plan can remain reviewable.
	nextQuestion, hasNextQuestion := nextSession.NextQuestion()

	if err := validateEvaluationPlan(
		response.Plan,
		assessment,
		hasNextQuestion,
	); err != nil {
		return EvaluationPreview{}, err
	}

	result := EvaluationPreview{
		Source:           stamp,
		ExpectedSequence: root.Sequence(),
		Entry:            entry,
		RequestDigest:    request.Digest(),
		Assessment:       cloneAssessment(assessment),
		Plan:             response.Plan.Clone(),
	}

	if hasNextQuestion {
		q := nextQuestion
		q.Suggestions = append(
			[]string(nil),
			nextQuestion.Suggestions...,
		)
		result.NextQuestion = &q
	}

	for _, action := range response.Plan.Actions {
		if action.Minutes == 0 {
			result.HasUnknownEffort = true
		} else {
			result.ActiveMinutes += int64(action.Minutes)
		}

		result.DependencyCount += len(action.After)
	}

	if err := result.ValidateAgainst(root); err != nil {
		return EvaluationPreview{}, err
	}

	return result, nil
}

func validateEvaluationFindings(
	findings []objective.Finding,
	request EvaluationRequest,
) error {
	rubric := objective.Rubric()

	if len(findings) != len(rubric) {
		return ErrIncompleteEvaluation
	}

	allowed := make(map[objective.Criterion]struct{}, len(rubric))
	for _, rule := range rubric {
		allowed[rule.Criterion] = struct{}{}
	}

	seen := make(map[objective.Criterion]struct{}, len(findings))

	for _, finding := range findings {
		if _, ok := allowed[finding.Criterion]; !ok {
			return ErrInvalidEvaluation
		}

		if _, duplicate := seen[finding.Criterion]; duplicate {
			return ErrInvalidEvaluation
		}

		seen[finding.Criterion] = struct{}{}

		if finding.Coverage == objective.Unassessed {
			if finding.EvidenceRef != "" {
				return ErrEvaluationEvidence
			}
			continue
		}

		if !request.hasEvidenceReference(finding.EvidenceRef) {
			return ErrEvaluationEvidence
		}
	}

	return nil
}

func validateEvaluationPlan(
	plan EvaluationPlan,
	assessment objective.Assessment,
	hasNextQuestion bool,
) error {
	if !validPlanText(plan.Outcome) ||
		!validPlanText(plan.Evidence) ||
		len(plan.Actions) > MaxPlanActions {
		return ErrInvalidEvaluation
	}

	if (plan.HowSuggestion == "") !=
		(plan.HowSuggestionReason == "") {
		return ErrInvalidEvaluation
	}

	if plan.HowSuggestion != "" {
		if !validPlanText(plan.HowSuggestion) ||
			!validPlanText(plan.HowSuggestionReason) {
			return ErrInvalidEvaluation
		}
	}

	if len(plan.Actions) == 0 &&
		(assessment.Decision != objective.Clarify ||
			!hasNextQuestion) {
		return ErrInvalidEvaluation
	}

	seenTitles := make(map[string]struct{}, len(plan.Actions))

	for i, action := range plan.Actions {
		title := strings.ToLower(
			strings.Join(strings.Fields(action.Title), " "),
		)

		if !validPlanText(action.Title) ||
			len(action.Title) > 512 ||
			action.Minutes < 0 ||
			action.Minutes > MaxPlanActionMinutes ||
			len(action.After) > i {
			return ErrInvalidEvaluation
		}

		if _, exists := seenTitles[title]; exists {
			return ErrInvalidEvaluation
		}

		seenTitles[title] = struct{}{}

		seenDependencies := make(map[int]struct{}, len(action.After))

		for _, predecessor := range action.After {
			if predecessor < 1 || predecessor > i {
				return ErrInvalidEvaluation
			}

			if _, exists := seenDependencies[predecessor]; exists {
				return ErrInvalidEvaluation
			}

			seenDependencies[predecessor] = struct{}{}
		}

		if action.WaitFor != "" &&
			!validPlanText(action.WaitFor) {
			return ErrInvalidEvaluation
		}
	}

	return nil
}

func validPlanText(value string) bool {
	return strings.TrimSpace(value) != "" &&
		len(value) <= MaxPlanTextBytes &&
		utf8.ValidString(value) &&
		!strings.ContainsRune(value, 0)
}

func cloneQuestionSpecs(
	in []objective.QuestionSpec,
) []objective.QuestionSpec {
	out := append([]objective.QuestionSpec(nil), in...)

	for i := range out {
		out[i].Suggestions = append(
			[]string(nil),
			in[i].Suggestions...,
		)
	}

	return out
}

func cloneAssessment(in objective.Assessment) objective.Assessment {
	out := in
	out.Findings = append([]objective.Finding(nil), in.Findings...)
	return out
}
