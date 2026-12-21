package intake

import (
	"context"
	"errors"
	"testing"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

func reviewedThesisInput() ReviewInput {
	return ReviewInput{
		Title:       "Research manuscript",
		PlaybookID:  "thesis-project",
		Scope:       "Prepare and verify the manuscript.",
		Done:        "A complete manuscript is ready for submission.",
		Progress:    "Not started.",
		Constraints: "Respect existing commitments.",
		TargetDate:  "2026-12-22",
		Answers: map[string]string{
			"thesis.topic": "Hydraulic system diagnosis",
		},
		TaskMinutes: map[string]int{
			"clarify-research-topic":     10,
			"define-research-objectives": 10,
			"review-relevant-literature": 10,
			"develop-methodology":        10,
			"collect-research-material":  10,
			"analyze-research-results":   10,
			"prepare-thesis-draft":       10,
			"review-supervisor-feedback": 10,
			"prepare-submission":         10,
		},
		MaxFocusMinutes:     30,
		BufferBeforeMinutes: 1,
		BreakAfterMinutes:   1,
	}
}

func reviewedTestTime() time.Time {
	return time.Date(
		2026, 12, 21,
		0, 0, 0, 0,
		time.UTC,
	)
}

func TestReviewedPlanPreservesEvidenceAndIdentity(t *testing.T) {
	at := reviewedTestTime()

	raw := "I need to finish my research paper in 30 days"

	item := intakeCapture(
		t,
		raw,
		capture.SourceManual,
		at,
	)

	input := reviewedThesisInput()

	first, err := PrepareCaptureReview(
		item,
		"Asia/Tokyo",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	second, err := PrepareCaptureReview(
		item,
		"Asia/Tokyo",
		input,
		at.Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}

	if first.Digest == "" ||
		first.Digest != second.Digest ||
		first.Proposal.ID != second.Proposal.ID {
		t.Fatal("unchanged review has unstable identity")
	}

	if !first.ReadOnly ||
		first.CommitAllowed ||
		first.Source.RawText != raw ||
		item.RawText() != raw ||
		item.Status() != capture.StatusInbox {
		t.Fatal("review modified original capture evidence")
	}

	if first.KnownWorkMinutes != 90 {
		t.Fatalf(
			"unexpected total estimated work: %d",
			first.KnownWorkMinutes,
		)
	}

	if first.CriticalPathMinutes == nil ||
		*first.CriticalPathMinutes != 80 {
		t.Fatalf(
			"unexpected critical path: %v",
			first.CriticalPathMinutes,
		)
	}

	expectedTarget := time.Date(
		2026, 12, 22,
		15, 0, 0, 0,
		time.UTC,
	)

	if first.TargetAt == nil ||
		!first.TargetAt.Equal(expectedTarget) {
		t.Fatal("incorrect local date-only deadline")
	}

	input.TaskMinutes["prepare-submission"] = 20

	changed, err := PrepareCaptureReview(
		item,
		"Asia/Tokyo",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	if changed.Digest == first.Digest {
		t.Fatal("changed estimate did not change review identity")
	}

	if changed.CriticalPathMinutes == nil ||
		*changed.CriticalPathMinutes != 90 {
		t.Fatal("changed estimate did not update the critical path")
	}
}

func TestReviewedPlanResolvesClarifications(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	input := reviewedThesisInput()

	result, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	found := false

	for _, reference := range result.Proposal.FactReferences {
		if reference.Key == "thesis.topic" {
			found = true
		}
	}

	if !found {
		t.Fatal("explicit review answer was not retained")
	}

	for _, gap := range result.Proposal.FactGaps {
		if gap.Key == "thesis.topic" {
			t.Fatal("answered playbook fact remains unresolved")
		}
	}
}

func TestReviewedPlanDoesNotInventMissingEstimates(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	input := reviewedThesisInput()

	delete(input.TaskMinutes, "prepare-submission")

	plan, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	if plan.CriticalPathMinutes != nil {
		t.Fatal("critical path invented a missing duration")
	}

	if len(plan.MissingEstimates) != 1 ||
		plan.MissingEstimates[0] != "prepare-submission" {
		t.Fatal("missing task estimate was not identified")
	}

	if plan.KnownWorkMinutes != 80 {
		t.Fatal("known effort was not preserved")
	}
}

func TestReviewedPlanRejectsInvalidInput(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	cases := []struct {
		name   string
		change func(*ReviewInput)
	}{
		{
			name: "missing_scope",
			change: func(input *ReviewInput) {
				input.Scope = ""
			},
		},
		{
			name: "unknown_playbook",
			change: func(input *ReviewInput) {
				input.PlaybookID = "unknown"
			},
		},
		{
			name: "unknown_answer",
			change: func(input *ReviewInput) {
				input.Answers["unknown.answer"] = "value"
			},
		},
		{
			name: "unknown_task",
			change: func(input *ReviewInput) {
				input.TaskMinutes["unknown-task"] = 10
			},
		},
		{
			name: "negative_duration",
			change: func(input *ReviewInput) {
				input.TaskMinutes["prepare-submission"] = -1
			},
		},
		{
			name: "invalid_date",
			change: func(input *ReviewInput) {
				input.TargetDate = "2026-02-30"
			},
		},
		{
			name: "invalid_focus_policy",
			change: func(input *ReviewInput) {
				input.MaxFocusMinutes = -10
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := reviewedThesisInput()
			testCase.change(&input)

			_, err := PrepareCaptureReview(
				item,
				"UTC",
				input,
				at,
			)

			if err == nil {
				t.Fatal("invalid review was accepted")
			}
		})
	}
}

func TestReviewedSchedulePreservesCommitmentsAndDependencies(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	plan, err := PrepareCaptureReview(
		item,
		"Asia/Tokyo",
		reviewedThesisInput(),
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	horizon := scheduling.Interval{
		Start: at,
		End:   at.Add(3 * time.Hour),
	}

	reserved := scheduling.Interval{
		Start: at.Add(20 * time.Minute),
		End:   at.Add(50 * time.Minute),
	}

	result, err := PreviewReviewedSchedule(
		context.Background(),
		plan,
		horizon,
		true,
		[]scheduling.Interval{horizon},
		[]scheduling.Interval{reserved},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.State != "all_tasks_placed" ||
		result.PlacedTasks != 9 ||
		result.UnplacedTasks != 0 {
		t.Fatalf(
			"unexpected schedule: %+v",
			result,
		)
	}

	if result.CandidateCompletion == nil {
		t.Fatal("candidate completion missing")
	}

	byTask := make(map[string]scheduling.Interval)
	occupied := []scheduling.Interval{reserved}

	for _, placement := range result.Placements {
		if placement.Block == nil {
			t.Fatal("expected a work block")
		}

		byTask[placement.TaskID] = *placement.Block

		for _, interval := range []*scheduling.Interval{
			placement.Preparation,
			placement.Block,
			placement.Recovery,
		} {
			if interval == nil {
				continue
			}

			if interval.Start.Before(horizon.Start) ||
				interval.End.After(horizon.End) {
				t.Fatal("placement outside the planning horizon")
			}

			for _, existing := range occupied {
				if interval.Start.Before(existing.End) &&
					existing.Start.Before(interval.End) {
					t.Fatal("overlapping work or reservation")
				}
			}

			occupied = append(occupied, *interval)
		}
	}

	for _, dependency := range plan.Graph.Dependencies {
		predecessor := byTask[dependency.Predecessor]
		successor := byTask[dependency.Successor]

		if successor.Start.Before(predecessor.End) {
			t.Fatal("dependency order violated")
		}
	}
}

func TestReviewedScheduleExplainsUnknownCapacity(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	plan, err := PrepareCaptureReview(
		item,
		"UTC",
		reviewedThesisInput(),
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := PreviewReviewedSchedule(
		context.Background(),
		plan,
		scheduling.Interval{
			Start: at,
			End:   at.Add(24 * time.Hour),
		},
		false,
		nil,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.State != "availability_unknown" ||
		result.PlacedTasks != 0 ||
		result.CandidateCompletion != nil {
		t.Fatal("schedule invented availability")
	}
}

func TestReviewedScheduleRejectsChangedPlan(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	plan, err := PrepareCaptureReview(
		item,
		"UTC",
		reviewedThesisInput(),
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	plan.Review.TaskMinutes["prepare-submission"] = 20

	_, err = PreviewReviewedSchedule(
		context.Background(),
		plan,
		scheduling.Interval{
			Start: at,
			End:   at.Add(24 * time.Hour),
		},
		true,
		nil,
		nil,
	)

	if !errors.Is(err, ErrInvalidInput) {
		t.Fatal("accepted modified review content")
	}
}

func TestReviewedScheduleRespectsMaximumFocusDuration(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	input := reviewedThesisInput()
	input.TaskMinutes["clarify-research-topic"] = 60

	plan, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	horizon := scheduling.Interval{
		Start: at,
		End:   at.Add(72 * time.Hour),
	}

	result, err := PreviewReviewedSchedule(
		context.Background(),
		plan,
		horizon,
		true,
		[]scheduling.Interval{horizon},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	found := false

	for _, placement := range result.Placements {
		if placement.TaskID == "clarify-research-topic" {
			found = true

			if placement.Block != nil ||
				placement.Reason != "focus_limit_exceeded" {
				t.Fatal("maximum focus duration was ignored")
			}
		}
	}

	if !found || result.UnplacedTasks == 0 {
		t.Fatal("focus constraint failure was not reported")
	}
}
