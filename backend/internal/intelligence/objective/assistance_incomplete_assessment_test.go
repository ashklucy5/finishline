package objective

import (
	"errors"
	"testing"
)

func TestAssistanceQuestionAvailableWithIncompleteAssessment(t *testing.T) {
	d := complete(
		t,
		"Produce a one-page PDF poster for the campus exhibition.",
		"The organizer will print it for visitors.",
		"Use approved artwork and copy, lay out the poster, export the PDF and inspect it. The print size is still undecided.",
	)

	s, err := NewSession(d)
	if err != nil {
		t.Fatal(err)
	}

	review := assistanceReview(t, d)

	for i := range review.Findings {
		switch review.Findings[i].Criterion {
		case Prerequisites, Dependencies:
			review.Findings[i].Coverage = Unassessed
			review.Findings[i].CriticalGap = false
			review.Findings[i].EvidenceRef = ""

		case Resources:
			review.Findings[i].Coverage = Partial
			review.Findings[i].CriticalGap = true
			review.Findings[i].EvidenceRef = HowFactKey

		case Verification:
			review.Findings[i].Coverage = Partial
			review.Findings[i].CriticalGap = false
			review.Findings[i].EvidenceRef = HowFactKey
		}
	}

	// A question about an unassessed criterion must still be rejected.
	_, err = s.ApplyReview(
		d,
		s.Revision(),
		review,
		[]QuestionSpec{
			{
				Key:       "prerequisites",
				Criterion: Prerequisites,
				Prompt:    "Which prerequisites are required?",
				Reason:    "The prerequisite information is not established.",
			},
		},
		testTime,
	)

	if !errors.Is(err, ErrInvalidQuestion) {
		t.Fatalf(
			"question for unassessed criterion error = %v, want ErrInvalidQuestion",
			err,
		)
	}

	// A question supported by a Partial finding is valid even though
	// other criteria remain unassessed.
	specs := []QuestionSpec{
		{
			Key:       "print_size",
			Criterion: Resources,
			Prompt:    "What print size should the poster be?",
			Reason:    "The final dimensions determine the layout and export settings.",
			Suggestions: []string{
				"A3",
				"A4",
				"Letter",
			},
		},
	}

	next, err := s.ApplyReview(
		d,
		s.Revision(),
		review,
		specs,
		testTime,
	)
	if err != nil {
		t.Fatalf("ApplyReview rejected valid clarification: %v", err)
	}

	if next.Status() != QuestionAvailable {
		t.Fatalf(
			"status = %s, want %s",
			next.Status(),
			QuestionAvailable,
		)
	}

	assessment, ok := next.Assessment()

	if !ok {
		t.Fatal("assessment missing")
	}

	if assessment.ScoreKnown {
		t.Fatal("incomplete assessment must not produce a numerical score")
	}

	if assessment.Decision != AwaitAssessment {
		t.Fatalf(
			"decision = %s, want %s",
			assessment.Decision,
			AwaitAssessment,
		)
	}

	if !assessment.HasCriticalGap {
		t.Fatal("known critical print-size gap was lost")
	}

	question, ok := next.NextQuestion()

	if !ok {
		t.Fatal("valid pending clarification was not available")
	}

	if question.Criterion != Resources {
		t.Fatalf(
			"question criterion = %s, want %s",
			question.Criterion,
			Resources,
		)
	}

	if question.Question.Prompt != "What print size should the poster be?" {
		t.Fatalf(
			"question prompt = %q",
			question.Question.Prompt,
		)
	}

	if len(question.Suggestions) != 3 {
		t.Fatalf(
			"suggestions = %v, want three suggestions",
			question.Suggestions,
		)
	}

	// Deferring the question must not invent evidence or a clarity score.
	deferred, err := next.Respond(
		d,
		next.Revision(),
		question.Question.ID,
		Deferred,
		"",
		testTime,
	)
	if err != nil {
		t.Fatalf("defer clarification: %v", err)
	}

	if deferred.Status() != NeedsAssessment {
		t.Fatalf(
			"status after deferral = %s, want %s",
			deferred.Status(),
			NeedsAssessment,
		)
	}

	after, ok := deferred.Assessment()

	if !ok || after.ScoreKnown {
		t.Fatal("deferral incorrectly resolved the assessment")
	}

	if _, ok := deferred.NextQuestion(); ok {
		t.Fatal("deferred question remained active")
	}

	if len(deferred.Responses()) != 1 ||
		deferred.Responses()[0].Kind != Deferred {
		t.Fatal("deferral history was not preserved")
	}
}
