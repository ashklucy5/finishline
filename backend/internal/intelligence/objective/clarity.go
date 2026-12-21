package objective

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// RubricV1 is a provisional engineering policy, not a calibrated measure of
// human ability or probability of success. Scores use exact integer basis points.
const (
	RubricV1             = "clarity-v1"
	ThresholdBasisPoints = 9500
)

var (
	ErrInvalidReview = errors.New("invalid clarity review")
	ErrStaleReview   = errors.New("clarity review does not match current objective")
)

type Criterion string

const (
	Outcome       Criterion = "outcome"
	Method        Criterion = "method"
	Prerequisites Criterion = "prerequisites"
	Resources     Criterion = "resources_and_constraints"
	Dependencies  Criterion = "dependencies"
	Verification  Criterion = "verification"
)

type CriterionRule struct {
	Criterion          Criterion
	Weight             int
	AllowNotApplicable bool
}

func Rubric() []CriterionRule {
	return []CriterionRule{
		{Outcome, 20, false},
		{Method, 30, false},
		{Prerequisites, 20, true},
		{Resources, 15, true},
		{Dependencies, 10, true},
		{Verification, 5, true},
	}
}

type Coverage string

const (
	Unassessed    Coverage = "unassessed"
	Unresolved    Coverage = "unresolved"
	Partial       Coverage = "partial"
	Resolved      Coverage = "resolved"
	NotApplicable Coverage = "not_applicable"
)

// Finding is a reviewed criterion-level judgment. EvidenceRef identifies the
// supporting answer, fact or review record; the policy does not verify the
// underlying semantic judgment. Raw model output must not be trusted as input.
type Finding struct {
	Criterion   Criterion
	Coverage    Coverage
	CriticalGap bool
	Reason      string
	EvidenceRef string
}

type Review struct {
	Source   SourceStamp
	Findings []Finding
}

type Decision string

const (
	AwaitAssessment Decision = "await_assessment"
	Clarify         Decision = "clarify"
	Dormant         Decision = "dormant"
)

type Assessment struct {
	Source           SourceStamp
	Policy           string
	Findings         []Finding
	ScoreKnown       bool
	ScoreBasisPoints int
	HasCriticalGap   bool
	Decision         Decision
}

// Assess is a pure policy evaluation, not a natural-language evaluator or AI
// invocation. An incomplete review cannot produce a numerical score. Known
// gaps are distinct from unknown coverage. A critical gap overrides the score.
func Assess(
	d Draft,
	review Review,
) (Assessment, error) {
	source, err := d.Source()
	if err != nil {
		return Assessment{}, err
	}

	if source != review.Source {
		return Assessment{}, ErrStaleReview
	}

	rubric := Rubric()

	if len(review.Findings) > len(rubric) {
		return Assessment{}, ErrInvalidReview
	}

	rules := make(
		map[Criterion]CriterionRule,
		len(rubric),
	)

	for _, rule := range rubric {
		rules[rule.Criterion] = rule
	}

	findings := make(
		map[Criterion]Finding,
		len(review.Findings),
	)

	for _, f := range review.Findings {
		rule, exists := rules[f.Criterion]

		if !exists {
			return Assessment{}, ErrInvalidReview
		}

		if _, duplicate := findings[f.Criterion]; duplicate {
			return Assessment{}, ErrInvalidReview
		}

		if !validReviewText(f.Reason, 2048) {
			return Assessment{}, ErrInvalidReview
		}

		switch f.Coverage {
		case Unassessed:
			if f.EvidenceRef != "" {
				return Assessment{}, ErrInvalidReview
			}

		case Unresolved,
			Partial,
			Resolved,
			NotApplicable:

			if !validReviewText(f.EvidenceRef, 512) {
				return Assessment{}, ErrInvalidReview
			}

		default:
			return Assessment{}, ErrInvalidReview
		}

		if f.Coverage == NotApplicable &&
			!rule.AllowNotApplicable {

			return Assessment{}, ErrInvalidReview
		}

		if f.CriticalGap &&
			(f.Coverage == Resolved ||
				f.Coverage == NotApplicable) {

			return Assessment{}, ErrInvalidReview
		}

		findings[f.Criterion] = f
	}

	result := Assessment{
		Source:     source,
		Policy:     RubricV1,
		ScoreKnown: true,
	}

	var numerator, denominator int

	for _, rule := range rubric {
		f, exists := findings[rule.Criterion]

		if !exists {
			f = Finding{
				Criterion: rule.Criterion,
				Coverage:  Unassessed,
				Reason:    "No reviewed evidence supplied",
			}
		}

		result.Findings = append(
			result.Findings,
			f,
		)

		result.HasCriticalGap =
			result.HasCriticalGap || f.CriticalGap

		if f.Coverage == Unassessed {
			result.ScoreKnown = false
			continue
		}

		if f.Coverage == NotApplicable {
			continue
		}

		denominator += rule.Weight

		switch f.Coverage {
		case Resolved:
			numerator += rule.Weight * 10000

		case Partial:
			numerator += rule.Weight * 5000
		}
	}

	if !result.ScoreKnown {
		result.Decision = AwaitAssessment

		return result, nil
	}

	if denominator == 0 {
		return Assessment{}, fmt.Errorf(
			"%w: no applicable criteria",
			ErrInvalidReview,
		)
	}

	// Round down, never up to the threshold.
	result.ScoreBasisPoints = numerator / denominator

	result.Decision = Clarify

	if result.ScoreBasisPoints >= ThresholdBasisPoints &&
		!result.HasCriticalGap {

		result.Decision = Dormant
	}

	return result, nil
}

func validReviewText(text string, max int) bool {
	return len(text) <= max &&
		utf8.ValidString(text) &&
		strings.TrimSpace(text) != "" &&
		!strings.ContainsRune(text, 0)
}
