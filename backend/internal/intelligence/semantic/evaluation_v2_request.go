package semantic

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	EvaluationProtocolVersionV2 = 2

	MaxEvaluationV2Goals           = 12
	MaxEvaluationV2CriteriaPerGoal = 8
	MaxEvaluationV2Constraints     = 24
	MaxEvaluationV2PriorResponses  = 32
	MaxEvaluationV2TitleBytes      = 512
	MaxEvaluationV2TextBytes       = 64 * 1024
	MaxEvaluationV2EvidenceRefs    = 128
	MaxEvaluationV2TimeZoneBytes   = 128
)

var ErrInvalidEvaluationRequestV2 = errors.New(
	"invalid semantic evaluation v2 request",
)

// EvaluationFieldStateV2 distinguishes an omitted field,
// an explicitly unknown value, supplied text and private text.
type EvaluationFieldStateV2 string

const (
	EvaluationFieldOmittedV2  EvaluationFieldStateV2 = "omitted"
	EvaluationFieldUnknownV2  EvaluationFieldStateV2 = "unknown"
	EvaluationFieldProvidedV2 EvaluationFieldStateV2 = "provided"
	EvaluationFieldWithheldV2 EvaluationFieldStateV2 = "withheld"
)

// EvaluationOptionalInputV2 is local input.
// ShareWithProvider controls disclosure of supplied text.
type EvaluationOptionalInputV2 struct {
	State             EvaluationFieldStateV2
	Text              string
	ShareWithProvider bool
}

// EvaluationGoalInputV2 is an ordered, pre-approval goal.
// It contains no canonical database identity.
type EvaluationGoalInputV2 struct {
	Title             string
	Outcome           string
	SuccessCriteria   []string
	ShareWithProvider bool
}

type EvaluationConstraintKindV2 string

const (
	EvaluationConstraintDeadlineV2     EvaluationConstraintKindV2 = "deadline"
	EvaluationConstraintTimeV2         EvaluationConstraintKindV2 = "time"
	EvaluationConstraintBudgetV2       EvaluationConstraintKindV2 = "budget"
	EvaluationConstraintResourceV2     EvaluationConstraintKindV2 = "resource"
	EvaluationConstraintLocationV2     EvaluationConstraintKindV2 = "location"
	EvaluationConstraintAvailabilityV2 EvaluationConstraintKindV2 = "availability"
	EvaluationConstraintScopeV2        EvaluationConstraintKindV2 = "scope"
	EvaluationConstraintOtherV2        EvaluationConstraintKindV2 = "other"
)

type EvaluationConstraintInputV2 struct {
	Kind              EvaluationConstraintKindV2
	Value             string
	ShareWithProvider bool
}

// A time zone is sent only when explicitly confirmed and shared.
// Validation here is syntactic; the application remains responsible
// for confirming that the zone matches the user's actual context.
type EvaluationTimeZoneInputV2 struct {
	IANA              string
	Confirmed         bool
	ShareWithProvider bool
}

// Prior responses are already reviewed answers.
// Deferred questions must not be placed in this collection.
type EvaluationPriorResponseInputV2 struct {
	Prompt            string
	Answer            string
	ShareWithProvider bool
}

// EvaluationInputV2 is the complete local intake.
// It must never be serialized directly to a provider.
type EvaluationInputV2 struct {
	TaskTitle      string
	Context        EvaluationOptionalInputV2
	How            EvaluationOptionalInputV2
	Goals          []EvaluationGoalInputV2
	Constraints    []EvaluationConstraintInputV2
	TimeZone       *EvaluationTimeZoneInputV2
	PriorResponses []EvaluationPriorResponseInputV2
}

// Provider-facing optional text. "withheld" reveals no supplied text.
type EvaluationOptionalTextDocumentV2 struct {
	State EvaluationFieldStateV2 `json:"state"`
	Text  string                 `json:"text"`
}

type EvaluationGoalDocumentV2 struct {
	Alias           string   `json:"alias"`
	Title           string   `json:"title"`
	Outcome         string   `json:"outcome"`
	SuccessCriteria []string `json:"success_criteria"`
}

type EvaluationConstraintDocumentV2 struct {
	Alias string                     `json:"alias"`
	Kind  EvaluationConstraintKindV2 `json:"kind"`
	Value string                     `json:"value"`
}

type EvaluationTimeZoneDocumentV2 struct {
	IANA      string `json:"iana"`
	Confirmed bool   `json:"confirmed"`
}

type EvaluationPriorResponseDocumentV2 struct {
	Alias  string `json:"alias"`
	Prompt string `json:"prompt"`
	Answer string `json:"answer"`
}

// EvaluationRequestDocumentV2 is the exact provider-facing request.
// All identifiers are request-local aliases, never canonical IDs.
type EvaluationRequestDocumentV2 struct {
	Version        int                                 `json:"version"`
	TaskTitle      string                              `json:"task_title"`
	Context        EvaluationOptionalTextDocumentV2    `json:"context"`
	How            EvaluationOptionalTextDocumentV2    `json:"how"`
	Goals          []EvaluationGoalDocumentV2          `json:"goals"`
	Constraints    []EvaluationConstraintDocumentV2    `json:"constraints"`
	TimeZone       *EvaluationTimeZoneDocumentV2       `json:"time_zone,omitempty"`
	PriorResponses []EvaluationPriorResponseDocumentV2 `json:"prior_responses"`
	EvidenceRefs   []string                            `json:"evidence_refs"`
}

type EvaluationEvidenceSourceKindV2 string

const (
	EvaluationEvidenceWhatV2       EvaluationEvidenceSourceKindV2 = "what"
	EvaluationEvidenceContextV2    EvaluationEvidenceSourceKindV2 = "context"
	EvaluationEvidenceHowV2        EvaluationEvidenceSourceKindV2 = "how"
	EvaluationEvidenceGoalV2       EvaluationEvidenceSourceKindV2 = "goal"
	EvaluationEvidenceConstraintV2 EvaluationEvidenceSourceKindV2 = "constraint"
	EvaluationEvidenceTimeZoneV2   EvaluationEvidenceSourceKindV2 = "time_zone"
	EvaluationEvidenceAnswerV2     EvaluationEvidenceSourceKindV2 = "answer"
)

// Index is zero-based for collection sources and -1 for singleton sources.
// This mapping remains local and is never included in provider JSON.
type EvaluationEvidenceSourceV2 struct {
	Kind  EvaluationEvidenceSourceKindV2
	Index int
}

// EvaluationRequestV2 is immutable provider input.
// Its private maps retain local alias mappings without exposing them.
type EvaluationRequestV2 struct {
	raw               string
	evidenceSources   map[string]EvaluationEvidenceSourceV2
	goalIndexes       map[string]int
	constraintIndexes map[string]int
	answerIndexes     map[string]int
	evidenceOrder     []string
}

func NewEvaluationRequestV2(
	input EvaluationInputV2,
) (EvaluationRequestV2, error) {
	if err := validateEvaluationInputV2(input); err != nil {
		return EvaluationRequestV2{}, err
	}

	document := EvaluationRequestDocumentV2{
		Version:        EvaluationProtocolVersionV2,
		TaskTitle:      input.TaskTitle,
		Context:        providerOptionalTextV2(input.Context),
		How:            providerOptionalTextV2(input.How),
		Goals:          make([]EvaluationGoalDocumentV2, 0, len(input.Goals)),
		Constraints:    make([]EvaluationConstraintDocumentV2, 0, len(input.Constraints)),
		PriorResponses: make([]EvaluationPriorResponseDocumentV2, 0, len(input.PriorResponses)),
		EvidenceRefs:   make([]string, 0, MaxEvaluationV2EvidenceRefs),
	}

	request := EvaluationRequestV2{
		evidenceSources:   make(map[string]EvaluationEvidenceSourceV2),
		goalIndexes:       make(map[string]int),
		constraintIndexes: make(map[string]int),
		answerIndexes:     make(map[string]int),
		evidenceOrder:     make([]string, 0, MaxEvaluationV2EvidenceRefs),
	}

	addEvidence := func(
		alias string,
		source EvaluationEvidenceSourceV2,
	) {
		document.EvidenceRefs = append(document.EvidenceRefs, alias)
		request.evidenceOrder = append(request.evidenceOrder, alias)
		request.evidenceSources[alias] = source
	}

	addEvidence(
		"objective.what",
		EvaluationEvidenceSourceV2{
			Kind:  EvaluationEvidenceWhatV2,
			Index: -1,
		},
	)

	if input.Context.State == EvaluationFieldProvidedV2 &&
		input.Context.ShareWithProvider {
		addEvidence(
			"objective.context",
			EvaluationEvidenceSourceV2{
				Kind:  EvaluationEvidenceContextV2,
				Index: -1,
			},
		)
	}

	if input.How.State == EvaluationFieldProvidedV2 &&
		input.How.ShareWithProvider {
		addEvidence(
			"objective.how",
			EvaluationEvidenceSourceV2{
				Kind:  EvaluationEvidenceHowV2,
				Index: -1,
			},
		)
	}

	for index, goal := range input.Goals {
		if !goal.ShareWithProvider {
			continue
		}

		alias := evaluationAliasV2("goal", index)

		document.Goals = append(
			document.Goals,
			EvaluationGoalDocumentV2{
				Alias:           alias,
				Title:           goal.Title,
				Outcome:         goal.Outcome,
				SuccessCriteria: append([]string{}, goal.SuccessCriteria...),
			},
		)

		request.goalIndexes[alias] = index

		addEvidence(
			alias,
			EvaluationEvidenceSourceV2{
				Kind:  EvaluationEvidenceGoalV2,
				Index: index,
			},
		)
	}

	for index, constraint := range input.Constraints {
		if !constraint.ShareWithProvider {
			continue
		}

		alias := evaluationAliasV2("constraint", index)

		document.Constraints = append(
			document.Constraints,
			EvaluationConstraintDocumentV2{
				Alias: alias,
				Kind:  constraint.Kind,
				Value: constraint.Value,
			},
		)

		request.constraintIndexes[alias] = index

		addEvidence(
			alias,
			EvaluationEvidenceSourceV2{
				Kind:  EvaluationEvidenceConstraintV2,
				Index: index,
			},
		)
	}

	if input.TimeZone != nil &&
		input.TimeZone.Confirmed &&
		input.TimeZone.ShareWithProvider {
		document.TimeZone = &EvaluationTimeZoneDocumentV2{
			IANA:      input.TimeZone.IANA,
			Confirmed: true,
		}

		addEvidence(
			"time_zone",
			EvaluationEvidenceSourceV2{
				Kind:  EvaluationEvidenceTimeZoneV2,
				Index: -1,
			},
		)
	}

	for index, response := range input.PriorResponses {
		if !response.ShareWithProvider {
			continue
		}

		alias := evaluationAliasV2("answer", index)

		document.PriorResponses = append(
			document.PriorResponses,
			EvaluationPriorResponseDocumentV2{
				Alias:  alias,
				Prompt: response.Prompt,
				Answer: response.Answer,
			},
		)

		request.answerIndexes[alias] = index

		addEvidence(
			alias,
			EvaluationEvidenceSourceV2{
				Kind:  EvaluationEvidenceAnswerV2,
				Index: index,
			},
		)
	}

	raw, err := json.Marshal(document)
	if err != nil || len(raw) == 0 || len(raw) > MaxRequestBytes {
		return EvaluationRequestV2{}, ErrInvalidEvaluationRequestV2
	}

	request.raw = string(raw)

	return request, nil
}

func validateEvaluationInputV2(input EvaluationInputV2) error {
	if !validEvaluationV2Text(
		input.TaskTitle,
		MaxEvaluationV2TitleBytes,
		true,
	) {
		return fmt.Errorf("%w: task title", ErrInvalidEvaluationRequestV2)
	}

	if err := validateOptionalInputV2(input.Context); err != nil {
		return fmt.Errorf("%w: context", ErrInvalidEvaluationRequestV2)
	}

	if err := validateOptionalInputV2(input.How); err != nil {
		return fmt.Errorf("%w: how", ErrInvalidEvaluationRequestV2)
	}

	if len(input.Goals) > MaxEvaluationV2Goals {
		return fmt.Errorf("%w: too many goals", ErrInvalidEvaluationRequestV2)
	}

	for _, goal := range input.Goals {
		if !validEvaluationV2Text(
			goal.Title,
			MaxEvaluationV2TitleBytes,
			true,
		) ||
			!validEvaluationV2Text(
				goal.Outcome,
				MaxEvaluationV2TextBytes,
				false,
			) ||
			len(goal.SuccessCriteria) > MaxEvaluationV2CriteriaPerGoal {
			return fmt.Errorf("%w: goal", ErrInvalidEvaluationRequestV2)
		}

		for _, criterion := range goal.SuccessCriteria {
			if !validEvaluationV2Text(
				criterion,
				MaxEvaluationV2TitleBytes,
				true,
			) {
				return fmt.Errorf("%w: goal success criterion", ErrInvalidEvaluationRequestV2)
			}
		}
	}

	if len(input.Constraints) > MaxEvaluationV2Constraints {
		return fmt.Errorf("%w: too many constraints", ErrInvalidEvaluationRequestV2)
	}

	for _, constraint := range input.Constraints {
		if !validEvaluationConstraintKindV2(constraint.Kind) ||
			!validEvaluationV2Text(
				constraint.Value,
				MaxEvaluationV2TextBytes,
				true,
			) {
			return fmt.Errorf("%w: constraint", ErrInvalidEvaluationRequestV2)
		}
	}

	if input.TimeZone != nil {
		zone := input.TimeZone

		if zone.IANA != "" && !validEvaluationV2TimeZone(zone.IANA) {
			return fmt.Errorf("%w: time zone", ErrInvalidEvaluationRequestV2)
		}

		if zone.Confirmed && zone.IANA == "" {
			return fmt.Errorf("%w: confirmed time zone is empty", ErrInvalidEvaluationRequestV2)
		}

		if zone.ShareWithProvider && !zone.Confirmed {
			return fmt.Errorf("%w: unconfirmed time zone disclosure", ErrInvalidEvaluationRequestV2)
		}
	}

	if len(input.PriorResponses) > MaxEvaluationV2PriorResponses {
		return fmt.Errorf("%w: too many prior responses", ErrInvalidEvaluationRequestV2)
	}

	for _, response := range input.PriorResponses {
		if !validEvaluationV2Text(response.Prompt, 2048, true) ||
			!validEvaluationV2Text(response.Answer, MaxEvaluationV2TextBytes, true) {
			return fmt.Errorf("%w: prior response", ErrInvalidEvaluationRequestV2)
		}
	}

	return nil
}

func validateOptionalInputV2(
	input EvaluationOptionalInputV2,
) error {
	switch input.State {
	case EvaluationFieldOmittedV2, EvaluationFieldUnknownV2:
		if input.Text != "" || input.ShareWithProvider {
			return ErrInvalidEvaluationRequestV2
		}

	case EvaluationFieldProvidedV2:
		if !validEvaluationV2Text(
			input.Text,
			MaxEvaluationV2TextBytes,
			true,
		) {
			return ErrInvalidEvaluationRequestV2
		}

	default:
		return ErrInvalidEvaluationRequestV2
	}

	return nil
}

func providerOptionalTextV2(
	input EvaluationOptionalInputV2,
) EvaluationOptionalTextDocumentV2 {
	switch input.State {
	case EvaluationFieldOmittedV2:
		return EvaluationOptionalTextDocumentV2{
			State: EvaluationFieldOmittedV2,
			Text:  "",
		}

	case EvaluationFieldUnknownV2:
		return EvaluationOptionalTextDocumentV2{
			State: EvaluationFieldUnknownV2,
			Text:  "",
		}

	case EvaluationFieldProvidedV2:
		if input.ShareWithProvider {
			return EvaluationOptionalTextDocumentV2{
				State: EvaluationFieldProvidedV2,
				Text:  input.Text,
			}
		}

		return EvaluationOptionalTextDocumentV2{
			State: EvaluationFieldWithheldV2,
			Text:  "",
		}

	default:
		return EvaluationOptionalTextDocumentV2{}
	}
}

func validEvaluationConstraintKindV2(
	kind EvaluationConstraintKindV2,
) bool {
	switch kind {
	case EvaluationConstraintDeadlineV2,
		EvaluationConstraintTimeV2,
		EvaluationConstraintBudgetV2,
		EvaluationConstraintResourceV2,
		EvaluationConstraintLocationV2,
		EvaluationConstraintAvailabilityV2,
		EvaluationConstraintScopeV2,
		EvaluationConstraintOtherV2:
		return true

	default:
		return false
	}
}

func validEvaluationV2TimeZone(value string) bool {
	if len(value) == 0 ||
		len(value) > MaxEvaluationV2TimeZoneBytes ||
		strings.TrimSpace(value) != value ||
		strings.HasPrefix(value, "/") ||
		strings.HasSuffix(value, "/") ||
		strings.Contains(value, "//") ||
		strings.Contains(value, "..") {
		return false
	}

	for _, r := range value {
		if (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '_' ||
			r == '+' ||
			r == '-' ||
			r == '/' {
			continue
		}

		return false
	}

	return true
}

func validEvaluationV2Text(
	value string,
	maxBytes int,
	required bool,
) bool {
	if value == "" {
		return !required
	}

	return len(value) <= maxBytes &&
		utf8.ValidString(value) &&
		strings.TrimSpace(value) != "" &&
		!strings.ContainsRune(value, 0)
}

func evaluationAliasV2(prefix string, index int) string {
	return fmt.Sprintf("%s_%03d", prefix, index+1)
}

func (r EvaluationRequestV2) JSON() string {
	return r.raw
}

func (r EvaluationRequestV2) Digest() [32]byte {
	return sha256.Sum256([]byte(r.raw))
}

func (r EvaluationRequestV2) DigestHex() string {
	digest := r.Digest()
	return hex.EncodeToString(digest[:])
}

func (r EvaluationRequestV2) Document() (
	EvaluationRequestDocumentV2,
	error,
) {
	var document EvaluationRequestDocumentV2

	if len(r.raw) == 0 || len(r.raw) > MaxRequestBytes {
		return document, ErrInvalidEvaluationRequestV2
	}

	if err := json.Unmarshal([]byte(r.raw), &document); err != nil ||
		document.Version != EvaluationProtocolVersionV2 {
		return EvaluationRequestDocumentV2{}, ErrInvalidEvaluationRequestV2
	}

	return document, nil
}

func (r EvaluationRequestV2) HasEvidenceReference(alias string) bool {
	_, ok := r.evidenceSources[alias]
	return ok
}

func (r EvaluationRequestV2) EvidenceSource(
	alias string,
) (EvaluationEvidenceSourceV2, bool) {
	source, ok := r.evidenceSources[alias]
	return source, ok
}

func (r EvaluationRequestV2) GoalIndex(alias string) (int, bool) {
	index, ok := r.goalIndexes[alias]
	return index, ok
}

func (r EvaluationRequestV2) ConstraintIndex(alias string) (int, bool) {
	index, ok := r.constraintIndexes[alias]
	return index, ok
}

func (r EvaluationRequestV2) PriorResponseIndex(alias string) (int, bool) {
	index, ok := r.answerIndexes[alias]
	return index, ok
}

func (r EvaluationRequestV2) EvidenceReferences() []string {
	return append([]string(nil), r.evidenceOrder...)
}
