package app

import (
	"strings"
	"unicode"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
)

// FirstStepTip is optional execution advice. Code identifies the rule that
// produced it so clients can explain or evaluate the suggestion.
type FirstStepTip struct {
	Code   string `json:"code"`
	Action string `json:"action"`
	Why    string `json:"why"`
}

// attachFirstStep only offers starting advice on pending work with no
// existing criteria. Completed or waived criteria are also evidence that
// the user has already defined how to approach this Task.
func attachFirstStep(
	action *SuggestedAction,
	state graph.NodeState,
	criterionCount int,
) {
	if action == nil || state != graph.NodePending || criterionCount != 0 {
		return
	}

	tip := firstStepForTitle(action.Title)
	if tip == nil {
		return
	}
	action.FirstStep = tip
}

// firstStepForTitle matches the action and work product together.
// A title merely mentioning a slide or presentation is insufficient.
func firstStepForTitle(title string) *FirstStepTip {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) < 2 {
		return nil
	}

	// Handle common task titles such as "Draft the decision slide" and
	// "Compare my options". Preserve word order for the work product.
	object := words[1:]
	switch object[0] {
	case "a", "an", "the", "my", "our":
		object = object[1:]
	}
	if len(object) == 0 {
		return nil
	}

	switch words[0] {
	case "draft", "prepare", "create", "write", "build":
		if len(object) < 2 {
			return nil
		}
		switch {
		case object[0] == "decision" && object[1] == "slide":
			return &FirstStepTip{
				Code:   "decision_slide_state_decision",
				Action: "Write the decision you want the audience to make as one sentence.",
				Why:    "That sentence gives you a way to choose which evidence belongs on the slide.",
			}
		case object[0] == "presentation" && object[1] == "outline":
			return &FirstStepTip{
				Code:   "presentation_outline_takeaway",
				Action: "Write the one takeaway the audience should remember.",
				Why:    "You can use that takeaway to select and order the supporting points before drafting slides.",
			}
		}
	case "compare":
		if object[0] == "options" || object[0] == "alternatives" {
			return &FirstStepTip{
				Code:   "compare_options_choose_criterion",
				Action: "Write down the criterion that matters most for this decision, then compare each option against it.",
				Why:    "Using the same criterion makes the differences between options easier to see.",
			}
		}
	}
	return nil
}
