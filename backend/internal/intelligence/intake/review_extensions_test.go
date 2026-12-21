package intake

import (
	"context"
	"testing"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func customReviewInput() ReviewInput {
	dependencies := []SuggestedDependency{
		{
			Predecessor: "prepare-materials",
			Successor:   "deliver-package",
			Type:        task.DependencyFinishToStart,
			LagMinutes:  10,
			Reason:      "Preparation precedes delivery.",
		},
	}

	return ReviewInput{
		Title:       "Custom delivery project",
		PlaybookID:  "custom",
		Scope:       "Prepare and deliver the package.",
		Done:        "Delivery is confirmed.",
		Progress:    "Not started.",
		Constraints: "Preserve existing commitments.",
		TargetDate:  "2026-12-22",

		Outline: &ReviewOutline{
			FactRequirements: []templates.FactRequirement{
				{
					Key:                      "custom.materials_ready",
					ValueType:                facts.ValueTypeBoolean,
					RequiredForInstantiation: true,
					Prompt:                   "Are the necessary materials available?",
				},
			},

			WorkItems: []templates.WorkItemTemplate{
				{
					ID:       "delivery",
					Kind:     templates.WorkItemKindMilestone,
					Title:    "Delivery",
					Position: 0,
				},
				{
					ID:            "prepare-materials",
					Kind:          templates.WorkItemKindTask,
					Title:         "Prepare materials",
					ParentID:      "delivery",
					Position:      0,
					ActivityLevel: templates.ActivityLevelRecommended,
					FactKeys:      []string{"custom.materials_ready"},
				},
				{
					ID:            "deliver-package",
					Kind:          templates.WorkItemKindTask,
					Title:         "Deliver package",
					ParentID:      "delivery",
					Position:      1,
					ActivityLevel: templates.ActivityLevelRecommended,
				},
			},
		},

		Answers: map[string]string{
			"custom.materials_ready": "true",
		},

		Dependencies: &dependencies,

		TaskEstimates: map[string]EstimateRange{
			"prepare-materials": {
				OptimisticMinutes:  10,
				LikelyMinutes:      20,
				PessimisticMinutes: 40,
			},

			"deliver-package": {
				OptimisticMinutes:  10,
				LikelyMinutes:      20,
				PessimisticMinutes: 40,
			},
		},
	}
}

func TestCustomReviewSupportsTypedFactsAndScenarios(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Prepare and deliver a package",
		capture.SourceManual,
		at,
	)

	plan, err := PrepareCaptureReview(
		item,
		"UTC",
		customReviewInput(),
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(plan.Proposal.Milestones) != 1 ||
		len(plan.Proposal.Tasks) != 2 ||
		len(plan.Graph.Dependencies) != 1 {
		t.Fatal("custom outline was not decomposed correctly")
	}

	if len(plan.MissingEstimates) != 0 ||
		len(plan.MissingRanges) != 0 ||
		len(plan.Scenarios) != 3 {
		t.Fatal("three-point estimates were not recognized")
	}

	expected := map[string]int64{
		"optimistic":  30,
		"likely":      50,
		"pessimistic": 90,
	}

	for _, scenario := range plan.Scenarios {
		if scenario.CriticalPathMinutes != expected[scenario.Kind] {
			t.Fatalf("incorrect critical path: %+v", scenario)
		}
	}

	found := false

	for _, fact := range plan.Proposal.FactReferences {
		if fact.Key == "custom.materials_ready" &&
			fact.ValueType == facts.ValueTypeBoolean &&
			fact.Status == facts.FactStatusConfirmed {
			found = true
		}
	}

	if !found {
		t.Fatal("typed clarification answer was lost")
	}

	input := customReviewInput()

	delete(input.Answers, "custom.materials_ready")

	unresolved, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	foundGap := false

	for _, gap := range unresolved.Proposal.FactGaps {
		if gap.Key == "custom.materials_ready" &&
			gap.RequiredForInstantiation {
			foundGap = true
		}
	}

	if !foundGap {
		t.Fatal("required typed clarification was not preserved")
	}

	t.Log("CUSTOM_TYPED_PROJECT_REVIEW=PASS")
	t.Log("THREE_POINT_CRITICAL_PATH=PASS")
}

func TestCustomReviewSupportsEditingWorkAndDependencies(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Prepare and deliver a package",
		capture.SourceManual,
		at,
	)

	input := customReviewInput()

	original, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	input.Outline.WorkItems[1].Title = "Verify delivery materials"

	input.Outline.WorkItems[2] = templates.WorkItemTemplate{
		ID:            "arrange-pickup",
		Kind:          templates.WorkItemKindTask,
		Title:         "Arrange pickup",
		ParentID:      "delivery",
		Position:      1,
		ActivityLevel: templates.ActivityLevelRecommended,
	}

	delete(input.TaskEstimates, "deliver-package")

	input.TaskEstimates["arrange-pickup"] = EstimateRange{
		OptimisticMinutes:  5,
		LikelyMinutes:      10,
		PessimisticMinutes: 20,
	}

	edges := []SuggestedDependency{
		{
			Predecessor: "prepare-materials",
			Successor:   "arrange-pickup",
			Type:        task.DependencyFinishToStart,
			Reason:      "Verify before arranging pickup.",
		},
	}

	input.Dependencies = &edges

	edited, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at.Add(time.Minute),
	)
	if err != nil {
		t.Fatal(err)
	}

	if original.Digest == edited.Digest {
		t.Fatal("edited work retained the original review digest")
	}

	if len(edited.Proposal.Tasks) != 2 ||
		edited.KnownWorkMinutes != 30 {
		t.Fatal("edited work was not recalculated")
	}

	for _, item := range edited.Proposal.Tasks {
		if item.LocalID == "deliver-package" {
			t.Fatal("removed task remains in edited proposal")
		}
	}

	if edited.Graph.Dependencies[0].Successor != "arrange-pickup" {
		t.Fatal("edited dependency was not preserved")
	}

	if original.EditableOutline.WorkItems[1].Title != "Prepare materials" {
		t.Fatal("editing mutated the original review snapshot")
	}

	t.Log("REVIEWED_PROJECT_EDITING=PASS")
}

func TestCustomReviewRejectsInvalidGraphsAndEstimates(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Prepare and deliver a package",
		capture.SourceManual,
		at,
	)

	cases := []struct {
		name   string
		change func(*ReviewInput)
	}{
		{
			name: "implicit_dependencies",
			change: func(input *ReviewInput) {
				input.Dependencies = nil
			},
		},
		{
			name: "unknown_endpoint",
			change: func(input *ReviewInput) {
				(*input.Dependencies)[0].Successor = "unknown-task"
			},
		},
		{
			name: "cycle",
			change: func(input *ReviewInput) {
				edges := append(
					*input.Dependencies,
					SuggestedDependency{
						Predecessor: "deliver-package",
						Successor:   "prepare-materials",
					},
				)

				input.Dependencies = &edges
			},
		},
		{
			name: "duplicate_edge",
			change: func(input *ReviewInput) {
				edges := append(
					*input.Dependencies,
					(*input.Dependencies)[0],
				)

				input.Dependencies = &edges
			},
		},
		{
			name: "invalid_estimate_range",
			change: func(input *ReviewInput) {
				input.TaskEstimates["prepare-materials"] = EstimateRange{
					OptimisticMinutes:  40,
					LikelyMinutes:      20,
					PessimisticMinutes: 10,
				}
			},
		},
		{
			name: "competing_estimates",
			change: func(input *ReviewInput) {
				input.TaskMinutes = map[string]int{
					"prepare-materials": 20,
				}
			},
		},
		{
			name: "invalid_typed_answer",
			change: func(input *ReviewInput) {
				input.Answers["custom.materials_ready"] = "perhaps"
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := customReviewInput()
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

func TestCustomReviewAllowsExplicitIndependentTasks(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Prepare and deliver a package",
		capture.SourceManual,
		at,
	)

	input := customReviewInput()

	edges := []SuggestedDependency{}
	input.Dependencies = &edges

	plan, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(plan.Graph.Dependencies) != 0 ||
		plan.CriticalPathMinutes == nil ||
		*plan.CriticalPathMinutes != 20 {
		t.Fatal("independent tasks received invented dependencies")
	}
}

func TestReviewEstimatesUseHistoryBeforeTemplatePrior(t *testing.T) {
	at := reviewedTestTime()

	item := intakeCapture(
		t,
		"Finish my thesis",
		capture.SourceManual,
		at,
	)

	area, err := id.NewUUIDv7At(at)
	if err != nil {
		t.Fatal(err)
	}

	input := reviewedThesisInput()

	delete(input.TaskMinutes, "prepare-submission")

	input.TaskLifeAreas = map[string]string{
		"prepare-submission": area.String(),
	}

	plan, err := PrepareCaptureReview(
		item,
		"UTC",
		input,
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	prior, err := ReviewEstimateSuggestions(plan, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(prior) != 1 ||
		prior[0].Source != "template_prior" ||
		prior[0].Range == nil {
		t.Fatal("template estimate fallback missing")
	}

	history := make(
		[]estimation.CompletedEffort,
		0,
		estimation.MinimumHistoryTasks,
	)

	for index := 0; index < estimation.MinimumHistoryTasks; index++ {
		key, err := id.NewUUIDv7At(
			at.Add(time.Duration(index+1) * time.Millisecond),
		)
		if err != nil {
			t.Fatal(err)
		}

		history = append(
			history,
			estimation.CompletedEffort{
				TaskID:        key,
				TaskType:      task.TaskTypeTask,
				LifeAreaID:    area,
				ActiveMinutes: 20 + index*10,
			},
		)
	}

	suggestions, err := ReviewEstimateSuggestions(plan, history)
	if err != nil {
		t.Fatal(err)
	}

	if len(suggestions) != 1 ||
		suggestions[0].Source != "category_history" ||
		suggestions[0].Range == nil ||
		!suggestions[0].Range.IsValid() ||
		!suggestions[0].RequiresConfirmation {
		t.Fatalf("historical evidence not used: %+v", suggestions)
	}

	if len(plan.MissingEstimates) != 1 ||
		plan.CriticalPathMinutes != nil {
		t.Fatal("suggestions silently became confirmed estimates")
	}

	t.Log("HISTORICAL_ESTIMATE_PRECEDENCE=PASS")
	t.Log("UNCONFIRMED_ESTIMATE_SAFETY=PASS")
}

func TestReviewedForecastDetectsDeadlineSensitivity(t *testing.T) {
	at := time.Date(
		2026, 12, 21,
		23, 0, 0, 0,
		time.UTC,
	)

	item := intakeCapture(
		t,
		"Prepare and deliver a package",
		capture.SourceManual,
		at,
	)

	input := customReviewInput()
	input.TargetDate = "2026-12-21"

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
		End:   at.Add(2 * time.Hour),
	}

	reservation := scheduling.Interval{
		Start: at,
		End:   at.Add(10 * time.Minute),
	}

	result, err := PreviewReviewedSchedule(
		context.Background(),
		plan,
		horizon,
		true,
		[]scheduling.Interval{horizon},
		[]scheduling.Interval{reservation},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Forecasts) != 3 {
		t.Fatal("forecast scenarios missing")
	}

	expected := map[string]time.Duration{
		"optimistic":  40 * time.Minute,
		"likely":      60 * time.Minute,
		"pessimistic": 100 * time.Minute,
	}

	for _, forecast := range result.Forecasts {
		if forecast.CandidateCompletion == nil ||
			!forecast.CandidateCompletion.Equal(
				at.Add(expected[forecast.Kind]),
			) {
			t.Fatalf("incorrect calendar forecast: %+v", forecast)
		}

		if forecast.Kind == "pessimistic" &&
			forecast.DeadlineAssessment != "after_target" {
			t.Fatal("pessimistic deadline risk not detected")
		}

		if forecast.Kind != "pessimistic" &&
			forecast.DeadlineAssessment != "within_target" {
			t.Fatal("incorrect deadline assessment")
		}
	}

	t.Log("THREE_SCENARIO_CALENDAR_FORECAST=PASS")
	t.Log("DEADLINE_SENSITIVITY=PASS")
}

func TestReviewedForecastDoesNotInventUncertaintyRange(t *testing.T) {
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

	if len(plan.Scenarios) != 1 ||
		plan.Scenarios[0].Kind != "likely" ||
		len(plan.MissingRanges) != len(plan.Proposal.Tasks) {
		t.Fatal("engine invented unsupported estimate ranges")
	}
}
