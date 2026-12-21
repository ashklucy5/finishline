package semantic

import (
	"strings"
	"testing"
)

func TestEvaluationPromptSeparatesCriterionGaps(t *testing.T) {
	required := []string{
		"CRITERION BOUNDARIES AND NON-DUPLICATION",
		"Evaluate each criterion independently according to its actual meaning.",
		"Evaluate whether the user's chosen approach, steps and sequence are sufficiently described.",
		"Evaluate materials, tools, people, budget, available time, formats, dimensions, sizes, capacity and other practical constraints.",
		"Do not mark Method partial merely because a resource or parameter is undecided when the steps themselves are clear.",
		"Do not count the same missing parameter as separate critical gaps in multiple criteria",
		"POSTER EXAMPLE",
		"method: resolved",
		"resources_and_constraints: partial",
		"verification: partial",
	}

	for _, phrase := range required {
		if !strings.Contains(evaluationInstructions, phrase) {
			t.Errorf(
				"evaluation instructions are missing criterion separation rule: %q",
				phrase,
			)
		}
	}
}
