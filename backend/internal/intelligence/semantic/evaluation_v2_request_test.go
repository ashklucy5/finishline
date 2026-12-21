package semantic

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func validEvaluationInputV2ForTest() EvaluationInputV2 {
	return EvaluationInputV2{
		TaskTitle: "Prepare the workshop registration page",
		Context: EvaluationOptionalInputV2{
			State: EvaluationFieldProvidedV2,
			Text:  "Private organizer context must remain local.",
		},
		How: EvaluationOptionalInputV2{
			State: EvaluationFieldUnknownV2,
		},
		Goals: []EvaluationGoalInputV2{
			{
				Title:             "Launch workshop registration",
				Outcome:           "The registration page is available.",
				SuccessCriteria:   []string{"The registration form accepts a valid submission."},
				ShareWithProvider: true,
			},
			{
				Title:             "Private personal goal",
				Outcome:           "Private goal outcome.",
				SuccessCriteria:   []string{"Private success condition."},
				ShareWithProvider: false,
			},
			{
				Title:             "Reach 40 attendees",
				Outcome:           "Forty people confirm attendance.",
				SuccessCriteria:   []string{"At least 40 confirmations are recorded."},
				ShareWithProvider: true,
			},
		},
		Constraints: []EvaluationConstraintInputV2{
			{
				Kind:              EvaluationConstraintBudgetV2,
				Value:             "No paid advertising.",
				ShareWithProvider: true,
			},
			{
				Kind:              EvaluationConstraintLocationV2,
				Value:             "Private location information.",
				ShareWithProvider: false,
			},
		},
		TimeZone: &EvaluationTimeZoneInputV2{
			IANA:              "Asia/Tokyo",
			Confirmed:         true,
			ShareWithProvider: true,
		},
		PriorResponses: []EvaluationPriorResponseInputV2{
			{
				Prompt: "Private question",
				Answer: "Private answer that must not leave the device.",
			},
			{
				Prompt:            "Is the registration link ready?",
				Answer:            "Yes, the registration link is ready.",
				ShareWithProvider: true,
			},
		},
	}
}

func TestNewEvaluationRequestV2RedactsPrivateInputsAndCreatesAliases(
	t *testing.T,
) {
	input := validEvaluationInputV2ForTest()

	request, err := NewEvaluationRequestV2(input)
	if err != nil {
		t.Fatalf("NewEvaluationRequestV2() error = %v", err)
	}

	document, err := request.Document()
	if err != nil {
		t.Fatalf("Document() error = %v", err)
	}

	if document.Version != EvaluationProtocolVersionV2 {
		t.Fatalf("version = %d", document.Version)
	}

	if document.TaskTitle != input.TaskTitle {
		t.Fatal("task title was changed")
	}

	if document.Context.State != EvaluationFieldWithheldV2 ||
		document.Context.Text != "" {
		t.Fatalf("private context was not withheld: %+v", document.Context)
	}

	if document.How.State != EvaluationFieldUnknownV2 ||
		document.How.Text != "" {
		t.Fatalf("unknown HOW state was not preserved: %+v", document.How)
	}

	if len(document.Goals) != 2 {
		t.Fatalf("provider received %d goals, want 2", len(document.Goals))
	}

	if document.Goals[0].Alias != "goal_001" ||
		document.Goals[1].Alias != "goal_003" {
		t.Fatalf("goal aliases lost original positions: %+v", document.Goals)
	}

	if len(document.Constraints) != 1 ||
		document.Constraints[0].Alias != "constraint_001" {
		t.Fatalf("unexpected provider constraints: %+v", document.Constraints)
	}

	if document.TimeZone == nil ||
		document.TimeZone.IANA != "Asia/Tokyo" ||
		!document.TimeZone.Confirmed {
		t.Fatalf("confirmed time zone missing: %+v", document.TimeZone)
	}

	if len(document.PriorResponses) != 1 ||
		document.PriorResponses[0].Alias != "answer_002" {
		t.Fatalf("unexpected prior responses: %+v", document.PriorResponses)
	}

	expectedEvidence := []string{
		"objective.what",
		"goal_001",
		"goal_003",
		"constraint_001",
		"time_zone",
		"answer_002",
	}

	if !reflect.DeepEqual(document.EvidenceRefs, expectedEvidence) {
		t.Fatalf(
			"evidence references = %v, want %v",
			document.EvidenceRefs,
			expectedEvidence,
		)
	}

	for _, privateText := range []string{
		"Private organizer context",
		"Private personal goal",
		"Private goal outcome",
		"Private success condition",
		"Private location information",
		"Private question",
		"Private answer that must not leave the device",
	} {
		if strings.Contains(request.JSON(), privateText) {
			t.Errorf("private text leaked into provider request: %q", privateText)
		}
	}

	if !request.HasEvidenceReference("objective.what") {
		t.Fatal("WHAT evidence reference missing")
	}

	if request.HasEvidenceReference("objective.context") {
		t.Fatal("withheld context must not be usable as evidence")
	}

	if request.HasEvidenceReference("objective.how") {
		t.Fatal("unknown HOW must not become evidence")
	}

	if _, ok := request.GoalIndex("goal_001"); !ok {
		t.Fatal("shared goal alias missing")
	}

	if _, ok := request.GoalIndex("goal_002"); ok {
		t.Fatal("private goal alias must not be exposed")
	}

	if index, ok := request.GoalIndex("goal_003"); !ok || index != 2 {
		t.Fatalf("goal index = %d, %v; want 2, true", index, ok)
	}

	if index, ok := request.ConstraintIndex("constraint_001"); !ok || index != 0 {
		t.Fatalf("constraint index = %d, %v; want 0, true", index, ok)
	}

	if index, ok := request.PriorResponseIndex("answer_002"); !ok || index != 1 {
		t.Fatalf("answer index = %d, %v; want 1, true", index, ok)
	}

	source, ok := request.EvidenceSource("goal_003")
	if !ok ||
		source.Kind != EvaluationEvidenceGoalV2 ||
		source.Index != 2 {
		t.Fatalf("goal evidence mapping = %+v, %v", source, ok)
	}

	source, ok = request.EvidenceSource("answer_002")
	if !ok ||
		source.Kind != EvaluationEvidenceAnswerV2 ||
		source.Index != 1 {
		t.Fatalf("answer evidence mapping = %+v, %v", source, ok)
	}
}

func TestNewEvaluationRequestV2IncludesSharedOptionalText(
	t *testing.T,
) {
	input := EvaluationInputV2{
		TaskTitle: "Prepare a research report",
		Context: EvaluationOptionalInputV2{
			State:             EvaluationFieldProvidedV2,
			Text:              "The report is for an academic submission.",
			ShareWithProvider: true,
		},
		How: EvaluationOptionalInputV2{
			State:             EvaluationFieldProvidedV2,
			Text:              "Review the literature and analyze the evidence.",
			ShareWithProvider: true,
		},
	}

	request, err := NewEvaluationRequestV2(input)
	if err != nil {
		t.Fatalf("NewEvaluationRequestV2() error = %v", err)
	}

	document, err := request.Document()
	if err != nil {
		t.Fatalf("Document() error = %v", err)
	}

	if document.Context.State != EvaluationFieldProvidedV2 ||
		document.Context.Text != input.Context.Text {
		t.Fatalf("shared context was not included: %+v", document.Context)
	}

	if document.How.State != EvaluationFieldProvidedV2 ||
		document.How.Text != input.How.Text {
		t.Fatalf("shared HOW was not included: %+v", document.How)
	}

	expectedEvidence := []string{
		"objective.what",
		"objective.context",
		"objective.how",
	}

	if !reflect.DeepEqual(document.EvidenceRefs, expectedEvidence) {
		t.Fatalf(
			"evidence references = %v, want %v",
			document.EvidenceRefs,
			expectedEvidence,
		)
	}

	if document.Goals == nil ||
		document.Constraints == nil ||
		document.PriorResponses == nil {
		t.Fatal("empty collections must serialize as empty arrays, not null")
	}
}

func TestNewEvaluationRequestV2OmitsUnconfirmedTimeZone(
	t *testing.T,
) {
	input := EvaluationInputV2{
		TaskTitle: "Prepare a report",
		Context: EvaluationOptionalInputV2{
			State: EvaluationFieldOmittedV2,
		},
		How: EvaluationOptionalInputV2{
			State: EvaluationFieldOmittedV2,
		},
		TimeZone: &EvaluationTimeZoneInputV2{
			IANA: "Asia/Tokyo",
		},
	}

	request, err := NewEvaluationRequestV2(input)
	if err != nil {
		t.Fatalf("NewEvaluationRequestV2() error = %v", err)
	}

	document, err := request.Document()
	if err != nil {
		t.Fatalf("Document() error = %v", err)
	}

	if document.TimeZone != nil {
		t.Fatal("unconfirmed time zone must not be sent")
	}

	if request.HasEvidenceReference("time_zone") {
		t.Fatal("unconfirmed time zone must not become evidence")
	}
}

func TestNewEvaluationRequestV2RejectsInvalidInput(
	t *testing.T,
) {
	tests := []struct {
		name   string
		mutate func(*EvaluationInputV2)
	}{
		{
			name: "empty task title",
			mutate: func(input *EvaluationInputV2) {
				input.TaskTitle = ""
			},
		},
		{
			name: "missing context state",
			mutate: func(input *EvaluationInputV2) {
				input.Context = EvaluationOptionalInputV2{}
			},
		},
		{
			name: "omitted context with text",
			mutate: func(input *EvaluationInputV2) {
				input.Context = EvaluationOptionalInputV2{
					State: EvaluationFieldOmittedV2,
					Text:  "unexpected text",
				}
			},
		},
		{
			name: "unknown context with text",
			mutate: func(input *EvaluationInputV2) {
				input.Context = EvaluationOptionalInputV2{
					State: EvaluationFieldUnknownV2,
					Text:  "unexpected text",
				}
			},
		},
		{
			name: "unknown context marked shared",
			mutate: func(input *EvaluationInputV2) {
				input.Context = EvaluationOptionalInputV2{
					State:             EvaluationFieldUnknownV2,
					ShareWithProvider: true,
				}
			},
		},
		{
			name: "provided context without text",
			mutate: func(input *EvaluationInputV2) {
				input.Context = EvaluationOptionalInputV2{
					State: EvaluationFieldProvidedV2,
				}
			},
		},
		{
			name: "withheld is not a valid local input state",
			mutate: func(input *EvaluationInputV2) {
				input.Context = EvaluationOptionalInputV2{
					State: EvaluationFieldWithheldV2,
				}
			},
		},
		{
			name: "too many goals",
			mutate: func(input *EvaluationInputV2) {
				for i := 0; i <= MaxEvaluationV2Goals; i++ {
					input.Goals = append(input.Goals, EvaluationGoalInputV2{
						Title: "Additional goal",
					})
				}
			},
		},
		{
			name: "empty goal title",
			mutate: func(input *EvaluationInputV2) {
				input.Goals[0].Title = ""
			},
		},
		{
			name: "too many success criteria",
			mutate: func(input *EvaluationInputV2) {
				input.Goals[0].SuccessCriteria = make(
					[]string,
					MaxEvaluationV2CriteriaPerGoal+1,
				)
				for i := range input.Goals[0].SuccessCriteria {
					input.Goals[0].SuccessCriteria[i] = "Criterion"
				}
			},
		},
		{
			name: "invalid constraint kind",
			mutate: func(input *EvaluationInputV2) {
				input.Constraints[0].Kind = "invented_kind"
			},
		},
		{
			name: "empty constraint value",
			mutate: func(input *EvaluationInputV2) {
				input.Constraints[0].Value = ""
			},
		},
		{
			name: "unconfirmed time zone shared",
			mutate: func(input *EvaluationInputV2) {
				input.TimeZone.Confirmed = false
				input.TimeZone.ShareWithProvider = true
			},
		},
		{
			name: "invalid time zone",
			mutate: func(input *EvaluationInputV2) {
				input.TimeZone.IANA = "../private"
			},
		},
		{
			name: "confirmed time zone without value",
			mutate: func(input *EvaluationInputV2) {
				input.TimeZone.IANA = ""
				input.TimeZone.Confirmed = true
			},
		},
		{
			name: "prior response without answer",
			mutate: func(input *EvaluationInputV2) {
				input.PriorResponses[1].Answer = ""
			},
		},
		{
			name: "too many prior responses",
			mutate: func(input *EvaluationInputV2) {
				for i := 0; i <= MaxEvaluationV2PriorResponses; i++ {
					input.PriorResponses = append(
						input.PriorResponses,
						EvaluationPriorResponseInputV2{
							Prompt: "Question",
							Answer: "Answer",
						},
					)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := validEvaluationInputV2ForTest()
			test.mutate(&input)

			_, err := NewEvaluationRequestV2(input)
			if !errors.Is(err, ErrInvalidEvaluationRequestV2) {
				t.Fatalf(
					"error = %v, want ErrInvalidEvaluationRequestV2",
					err,
				)
			}
		})
	}
}

func TestEvaluationRequestV2DigestIsDeterministic(
	t *testing.T,
) {
	input := validEvaluationInputV2ForTest()

	first, err := NewEvaluationRequestV2(input)
	if err != nil {
		t.Fatalf("first request error = %v", err)
	}

	second, err := NewEvaluationRequestV2(input)
	if err != nil {
		t.Fatalf("second request error = %v", err)
	}

	if first.JSON() != second.JSON() {
		t.Fatal("identical input produced different request JSON")
	}

	if first.Digest() != second.Digest() {
		t.Fatal("identical input produced different request digests")
	}

	if len(first.DigestHex()) != 64 {
		t.Fatalf("digest hex length = %d, want 64", len(first.DigestHex()))
	}

	refs := first.EvidenceReferences()
	refs[0] = "modified"

	if first.EvidenceReferences()[0] != "objective.what" {
		t.Fatal("EvidenceReferences exposed mutable internal state")
	}
}
