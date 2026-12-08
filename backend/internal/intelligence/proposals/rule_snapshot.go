package proposals

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
)

func snapshotRuleEvaluation(
	result rules.Result,
	revisions *sourceRevisionBuilder,
) (RuleEvaluation, error) {
	if !validRuleID(result.RuleID) || !result.RuleVersion.IsValid() ||
		!validEvaluationStatus(result.Status) || len(result.Reasons) == 0 ||
		len(result.Reasons) > 256 || len(result.InputSources) > 256 ||
		len(result.Outputs) > 256 {
		return RuleEvaluation{}, fmt.Errorf("%w: %s", ErrInvalidRuleEvaluation, result.RuleID)
	}

	snapshot := RuleEvaluation{
		RuleID:       result.RuleID,
		RuleVersion:  result.RuleVersion,
		Status:       result.Status,
		Outputs:      make([]RuleOutput, 0, len(result.Outputs)),
		Reasons:      make([]RuleReason, 0, len(result.Reasons)),
		InputSources: make([]RuleInputReference, 0, len(result.InputSources)),
	}

	seenOutputs := make(map[string]struct{}, len(result.Outputs))
	for _, output := range result.Outputs {
		if !validFactKey(output.FactKey) || !output.Status.IsValid() {
			return RuleEvaluation{}, ErrInvalidRuleEvaluation
		}
		if _, exists := seenOutputs[output.FactKey]; exists {
			return RuleEvaluation{}, ErrInvalidRuleEvaluation
		}
		seenOutputs[output.FactKey] = struct{}{}
		if output.Status == facts.FactStatusUnknown {
			if output.Value.IsSet() {
				return RuleEvaluation{}, ErrInvalidRuleEvaluation
			}
		} else if !output.Value.IsSet() || !output.Value.Type().IsValid() {
			return RuleEvaluation{}, ErrInvalidRuleEvaluation
		}
		snapshot.Outputs = append(snapshot.Outputs, RuleOutput{
			FactKey:   output.FactKey,
			ValueType: output.Value.Type(),
			Status:    output.Status,
		})
	}

	for _, reason := range result.Reasons {
		if !validReasonCode(reason.Code) || strings.TrimSpace(reason.Message) == "" ||
			len([]rune(reason.Message)) > 1000 {
			return RuleEvaluation{}, ErrInvalidRuleEvaluation
		}
		factKeys := append([]string(nil), reason.FactKeys...)
		seenReasonFacts := make(map[string]struct{}, len(factKeys))
		for _, key := range factKeys {
			if !validFactKey(key) {
				return RuleEvaluation{}, ErrInvalidRuleEvaluation
			}
			if _, exists := seenReasonFacts[key]; exists {
				return RuleEvaluation{}, ErrInvalidRuleEvaluation
			}
			seenReasonFacts[key] = struct{}{}
		}
		sort.Strings(factKeys)
		snapshot.Reasons = append(snapshot.Reasons, RuleReason{
			Code:     reason.Code,
			Message:  reason.Message,
			FactKeys: factKeys,
		})
	}
	sort.Slice(snapshot.Reasons, func(i, j int) bool {
		if snapshot.Reasons[i].Code != snapshot.Reasons[j].Code {
			return snapshot.Reasons[i].Code < snapshot.Reasons[j].Code
		}
		return snapshot.Reasons[i].Message < snapshot.Reasons[j].Message
	})

	seenInputs := make(map[string]struct{}, len(result.InputSources))
	for _, input := range result.InputSources {
		if !validFactKey(input.FactKey) || input.FactID.IsZero() || !input.Status.IsValid() {
			return RuleEvaluation{}, ErrInvalidRuleEvaluation
		}
		if _, exists := seenInputs[input.FactKey]; exists {
			return RuleEvaluation{}, ErrInvalidRuleEvaluation
		}
		seenInputs[input.FactKey] = struct{}{}
		evidence, err := snapshotEvidence(input.Evidence, revisions)
		if err != nil {
			return RuleEvaluation{}, err
		}
		snapshot.InputSources = append(snapshot.InputSources, RuleInputReference{
			FactKey:  input.FactKey,
			FactID:   input.FactID.String(),
			Status:   input.Status,
			Evidence: evidence,
		})
	}

	sort.Slice(snapshot.Outputs, func(i, j int) bool {
		return snapshot.Outputs[i].FactKey < snapshot.Outputs[j].FactKey
	})
	sort.Slice(snapshot.InputSources, func(i, j int) bool {
		return snapshot.InputSources[i].FactKey < snapshot.InputSources[j].FactKey
	})

	return snapshot, nil
}

func validEvaluationStatus(status rules.EvaluationStatus) bool {
	return status == rules.EvaluationApplied ||
		status == rules.EvaluationNotApplicable ||
		status == rules.EvaluationNeedsInformation
}
