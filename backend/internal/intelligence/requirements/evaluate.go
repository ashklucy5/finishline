package requirements

import (
	"fmt"
	"sort"
)

func (set *RequirementSet) Evaluate(
	input EvaluationInput,
) (EvaluationResult, error) {
	if set == nil {
		return EvaluationResult{}, ErrInvalidEvaluation
	}

	result := EvaluationResult{
		Target:             set.document.Target,
		Readiness:          ReadinessReady,
		Groups:             make([]GroupResult, 0, len(set.document.Groups)),
		BlockingGroups:     make([]string, 0),
		PendingGroups:      make([]string, 0),
		NextActions:        make([]NodeRef, 0),
		RecommendedActions: make([]NodeRef, 0),
		OptionalActions:    make([]NodeRef, 0),
		AlternativeRoutes:  make([]AlternativeRoute, 0),
	}

	nextActions := make(map[NodeRef]struct{})
	recommendedActions := make(map[NodeRef]struct{})
	optionalActions := make(map[NodeRef]struct{})

	for _, group := range set.document.Groups {
		groupResult, err := evaluateGroup(group, input.States)
		if err != nil {
			return EvaluationResult{}, err
		}

		result.Groups = append(result.Groups, groupResult)

		if group.Mode == GroupModeAny &&
			groupResult.Outcome != GroupSatisfied &&
			len(groupResult.Alternatives) > 0 {
			result.AlternativeRoutes = append(
				result.AlternativeRoutes,
				AlternativeRoute{
					GroupID: group.ID,
					Options: append(
						[]NodeRef(nil),
						groupResult.Alternatives...,
					),
				},
			)
		}

		switch group.Strength {
		case RequirementRequired:
			switch groupResult.Outcome {
			case GroupBlocked:
				result.Readiness = ReadinessBlocked
				result.BlockingGroups = append(
					result.BlockingGroups,
					group.ID,
				)

			case GroupNeedsAction:
				if result.Readiness != ReadinessBlocked {
					result.Readiness = ReadinessNeedsAction
				}

				result.PendingGroups = append(
					result.PendingGroups,
					group.ID,
				)

				for _, member := range groupResult.Members {
					if member.Viable && member.State != MemberSatisfied {
						nextActions[member.Reference] = struct{}{}
					}
				}
			}

		case RequirementRecommended:
			if groupResult.Outcome == GroupAdvisory {
				for _, member := range groupResult.Members {
					if member.Viable && member.State != MemberSatisfied {
						recommendedActions[member.Reference] = struct{}{}
					}
				}
			}

		case RequirementOptional:
			if groupResult.Outcome == GroupAdvisory {
				for _, member := range groupResult.Members {
					if member.Viable && member.State != MemberSatisfied {
						optionalActions[member.Reference] = struct{}{}
					}
				}
			}
		}
	}

	result.NextActions = sortedReferences(nextActions)
	result.RecommendedActions = sortedReferences(recommendedActions)
	result.OptionalActions = sortedReferences(optionalActions)

	sort.Strings(result.BlockingGroups)
	sort.Strings(result.PendingGroups)

	sort.Slice(result.Groups, func(i, j int) bool {
		return result.Groups[i].GroupID < result.Groups[j].GroupID
	})

	sort.Slice(result.AlternativeRoutes, func(i, j int) bool {
		return result.AlternativeRoutes[i].GroupID <
			result.AlternativeRoutes[j].GroupID
	})

	return result, nil
}

func evaluateGroup(
	group RequirementGroup,
	states map[NodeRef]MemberState,
) (GroupResult, error) {
	result := GroupResult{
		GroupID:      group.ID,
		Description:  group.Description,
		Mode:         group.Mode,
		Strength:     group.Strength,
		Members:      make([]MemberResult, 0, len(group.Members)),
		Alternatives: make([]NodeRef, 0),
	}

	allSatisfied := true
	anySatisfied := false
	anyActionable := false
	anyImpossible := false

	for _, reference := range group.Members {
		state, exists := states[reference]

		if !exists {
			state = MemberPending
		}

		if !validMemberState(state) {
			return GroupResult{}, fmt.Errorf(
				"%w: %s has state %q",
				ErrInvalidMemberState,
				reference.ID,
				state,
			)
		}

		viable := state == MemberSatisfied ||
			state == MemberPending ||
			state == MemberInProgress

		result.Members = append(result.Members, MemberResult{
			Reference: reference,
			State:     state,
			Viable:    viable,
		})

		if state == MemberSatisfied {
			anySatisfied = true
		} else {
			allSatisfied = false
		}

		if state == MemberPending || state == MemberInProgress {
			anyActionable = true
		}

		if state == MemberUnavailable || state == MemberSkipped {
			anyImpossible = true
		}

		if group.Mode == GroupModeAny &&
			state != MemberSatisfied &&
			viable {
			result.Alternatives = append(
				result.Alternatives,
				reference,
			)
		}
	}

	if allSatisfied {
		result.Outcome = GroupSatisfied
		result.ReasonCode = "all_prerequisites_satisfied"
		return result, nil
	}

	if group.Strength != RequirementRequired {
		if group.Mode == GroupModeAny && anySatisfied {
			result.Outcome = GroupSatisfied
			result.ReasonCode = "an_advisory_route_is_already_satisfied"
			result.Alternatives = nil
			return result, nil
		}

		if group.Mode == GroupModeAll && anyImpossible {
			result.Outcome = GroupNotPursued
			result.ReasonCode = "advisory_prerequisite_not_pursued"
			return result, nil
		}

		if anyActionable {
			result.Outcome = GroupAdvisory

			if group.Strength == RequirementRecommended {
				result.ReasonCode = "recommended_support_available"
			} else {
				result.ReasonCode = "optional_activity_available"
			}

			return result, nil
		}

		result.Outcome = GroupNotPursued

		if group.Strength == RequirementRecommended {
			result.ReasonCode = "recommended_support_not_pursued"
		} else {
			result.ReasonCode = "optional_activity_not_pursued"
		}

		return result, nil
	}

	if group.Mode == GroupModeAny {
		if anySatisfied {
			result.Outcome = GroupSatisfied
			result.ReasonCode = "alternative_requirement_satisfied"
			result.Alternatives = nil
			return result, nil
		}

		if anyActionable {
			result.Outcome = GroupNeedsAction
			result.ReasonCode = "alternative_route_available"
			return result, nil
		}

		result.Outcome = GroupBlocked
		result.ReasonCode = "no_viable_alternative_route"
		result.Alternatives = nil
		return result, nil
	}

	// An AND group requires every member. One unavailable or skipped
	// member means the group cannot currently be completed.
	if anyImpossible {
		result.Outcome = GroupBlocked
		result.ReasonCode = "required_prerequisite_unavailable"
		return result, nil
	}

	result.Outcome = GroupNeedsAction
	result.ReasonCode = "required_prerequisites_pending"

	return result, nil
}

func sortedReferences(
	values map[NodeRef]struct{},
) []NodeRef {
	result := make([]NodeRef, 0, len(values))

	for reference := range values {
		result = append(result, reference)
	}

	sort.Slice(result, func(i, j int) bool {
		return nodeRefLess(result[i], result[j])
	})

	return result
}
