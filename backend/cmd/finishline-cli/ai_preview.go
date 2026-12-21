package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type aiPreviewFixtureProvider struct{}

func (aiPreviewFixtureProvider) Evaluate(ctx context.Context, request semantic.EvaluationRequest) (semantic.EvaluationResponse, error) {
	if err := ctx.Err(); err != nil {
		return semantic.EvaluationResponse{}, err
	}

	findings := make([]objective.Finding, 0, len(objective.Rubric()))

	for _, rule := range objective.Rubric() {
		f := objective.Finding{
			Criterion:   rule.Criterion,
			Coverage:    objective.Resolved,
			Reason:      "Supported by the supplied objective.",
			EvidenceRef: objective.HowFactKey,
		}

		if rule.Criterion == objective.Outcome {
			f.EvidenceRef = objective.WhatFactKey
			f.Reason = "A one-page PDF poster is specified."
		}

		if rule.Criterion == objective.Method {
			f.Coverage, f.CriticalGap = objective.Partial, true
			f.Reason = "The print dimensions are not yet confirmed."
		}

		findings = append(findings, f)
	}

	return semantic.EvaluationResponse{
		RequestDigest: request.Digest(),
		Findings:      findings,
		Questions: []objective.QuestionSpec{{
			Key:         "print_size",
			Criterion:   objective.Method,
			Prompt:      "What size should the organizer print?",
			Reason:      "The page size determines the layout and export settings.",
			Suggestions: []string{"A3", "A4"},
		}},
		Plan: semantic.EvaluationPlan{
			Outcome:  "One print-ready exhibition poster PDF",
			Evidence: "The exported PDF opens as one page at the confirmed size with no clipping.",
			Actions: []semantic.PlanAction{
				{Title: "Collect the approved artwork and text in the editor", After: []int{}, Minutes: 10},
				{Title: "Lay out the poster at the confirmed print size", After: []int{1}, Minutes: 35, WaitFor: "Print dimensions confirmed"},
				{Title: "Export the one-page PDF", After: []int{2}, Minutes: 5},
				{Title: "Reopen the PDF and inspect the page edges", After: []int{3}, Minutes: 5},
			},
		},
	}, nil
}

func executeAIPreview(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printAIPreviewHelp(stdout)
		return nil
	}

	if args[0] != "fixture" {
		return fmt.Errorf("unknown AI preview command %q; use ai-preview help", args[0])
	}

	return executeAIPreviewFixture(args[1:], stdout, stderr)
}

func printAIPreviewHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE AI Objective Preview")
	fmt.Fprintln(output, "Usage:")
	fmt.Fprintln(output, "  finishline ai-preview fixture --provider fixture --action preview|decline|cancel")
	fmt.Fprintln(output, "The fixture is deterministic, offline and does not open the production database.")
	fmt.Fprintln(output, "95% is a clarity quality target, not a pass/fail gate.")
}

func executeAIPreviewFixture(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ai-preview fixture", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var providerName, actionName string

	fs.StringVar(&providerName, "provider", "", "fixture")
	fs.StringVar(&actionName, "action", "", "preview, decline or cancel")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New("ai-preview fixture does not accept positional arguments")
	}

	if providerName != string(app.AIProviderFixture) {
		return errors.New("explicit --provider fixture is required")
	}

	action := app.AIReviewAction(actionName)

	switch action {
	case app.AIReviewActionPreview, app.AIReviewActionDecline, app.AIReviewActionCancel:
	default:
		return errors.New("explicit --action preview|decline|cancel is required")
	}

	now := time.Now().UTC()

	state, err := newAIWorkshopPosterFixture(now)
	if err != nil {
		return fmt.Errorf("prepare synthetic objective: %w", err)
	}

	driver, err := semantic.NewEvaluationDriver(aiPreviewFixtureProvider{}, 5*time.Second)
	if err != nil {
		return err
	}

	service, err := app.NewAIObjectivePreviewService(map[app.AIProviderChoice]app.AIObjectiveEvaluator{
		app.AIProviderFixture: driver,
	})
	if err != nil {
		return err
	}

	draft, _ := state.Draft()

	result, err := service.Preview(context.Background(), app.AIObjectivePreviewRequest{
		State: state, ExpectedJournalSequence: state.Sequence(),
		ExpectedDraftRevision: draft.Snapshot().Revision,
		Provider:              app.AIProviderFixture, Action: action, At: now,
	})
	if err != nil {
		return err
	}

	if err := printAIObjectivePreview(stdout, result); err != nil {
		return err
	}

	if result.Failure != nil {
		return fmt.Errorf("AI preview failed: %s", result.Failure.Code)
	}

	return nil
}

func newAIWorkshopPosterFixture(now time.Time) (objective.JournalState, error) {
	state, err := objective.NewJournal(id.UUID{1})
	if err != nil {
		return objective.JournalState{}, err
	}

	state, _, err = state.Prepare(0, objective.Change{
		Kind: objective.BeginObjective,
		At:   now,
	})
	if err != nil {
		return objective.JournalState{}, err
	}

	for _, answer := range []objective.AnswerChange{
		{Question: objective.What, Text: "Produce a one-page PDF poster for the campus exhibition."},
		{Question: objective.Why, Text: "The organizer will print it for visitors."},
		{Question: objective.How, Text: "Use approved artwork and copy, lay out the poster, export the PDF and inspect it. The print size is still undecided."},
	} {
		state, _, err = state.Prepare(state.Sequence(), objective.Change{
			Kind: objective.SubmitObjectiveAnswer, At: now, Answer: &answer,
		})
		if err != nil {
			return objective.JournalState{}, err
		}
	}

	return state, nil
}

func printAIObjectivePreview(w io.Writer, r app.AIObjectivePreviewResult) error {
	fmt.Fprintf(w, "\nFINISHLINE — AI OBJECTIVE PREVIEW\nStatus: %s\nAction: %s\nProvider: %s\n",
		r.Status, r.Action, r.Provider)

	fmt.Fprintf(w, "Draft revision: %d\nJournal sequence: %d\n",
		r.Source.Source.Revision, r.Source.Sequence)

	if r.Failure != nil {
		fmt.Fprintf(w, "Failure: %s\n%s\n", r.Failure.Code, r.Failure.Message)
		return nil
	}

	if r.Status != app.AIReviewStatusReady {
		fmt.Fprintln(w, "No provider request was made. No canonical records were changed.")
		return nil
	}

	if r.Assessment != nil {
		fmt.Fprintln(w, "\nCLARITY")

		if r.Assessment.ScoreKnown {
			fmt.Fprintf(w, "Score: %d.%02d%%\n",
				r.Assessment.ScoreBasisPoints/100,
				r.Assessment.ScoreBasisPoints%100)

			if r.Assessment.QualityTargetReached {
				fmt.Fprintln(w, "95% quality target: reached (guidance only)")
			} else {
				fmt.Fprintln(w, "95% quality target: not reached (guidance only; not a blocker)")
			}
		} else {
			fmt.Fprintln(w, "Score: UNASSESSED — no numeric score invented")
		}

		fmt.Fprintf(w, "Assessment signal: %s (not execution permission)\nCritical gap: %t\n",
			r.Assessment.Decision, r.Assessment.HasCriticalGap)

		for _, f := range r.Assessment.Findings {
			fmt.Fprintf(w, "- %s: %s — %s [evidence: %s]\n",
				f.Criterion, f.Coverage, f.Reason, f.Evidence)
		}
	}

	if r.NextQuestion != nil {
		fmt.Fprintln(w, "\nOPTIONAL CLARIFICATION")
		fmt.Fprintf(w, "%s\nReason: %s\n", r.NextQuestion.Prompt, r.NextQuestion.Reason)

		if len(r.NextQuestion.Suggestions) > 0 {
			fmt.Fprintln(w, "Suggestions:", strings.Join(r.NextQuestion.Suggestions, " | "))
		}

		fmt.Fprintln(w, "This does not block review of independent work.")
	}

	if r.Plan != nil {
		fmt.Fprintln(w, "\nPROPOSED PLAN")
		fmt.Fprintln(w, "Outcome:", r.Plan.Outcome)
		fmt.Fprintln(w, "Verification:", r.Plan.Evidence)

		for i, a := range r.Plan.Actions {
			effort := "UNKNOWN"
			if a.EffortKnown {
				effort = strconv.Itoa(a.Minutes) + " minutes"
			}

			deps := make([]string, 0, len(a.After))
			for _, dep := range a.After {
				deps = append(deps, strconv.Itoa(dep))
			}

			depText := "none"
			if len(deps) > 0 {
				depText = strings.Join(deps, ", ")
			}

			fmt.Fprintf(w, "%d. %s\n   Effort: %s | Depends on: %s\n",
				i+1, a.Title, effort, depText)

			if a.Spend {
				fmt.Fprintln(w, "   Spending: requires separate approval")
			}

			if a.WaitFor != "" {
				fmt.Fprintln(w, "   Wait for:", a.WaitFor)
			}
		}
	}

	fmt.Fprintf(w, "\nKnown active effort: %d minutes\nUnknown effort: %t\nDependency links: %d\n",
		r.ActiveMinutes, r.HasUnknownEffort, r.DependencyCount)

	for _, warning := range r.Warnings {
		fmt.Fprintln(w, "WARNING:", warning)
	}

	fmt.Fprintln(w, "\nREAD-ONLY: no task, project, dependency, schedule or objective journal was created or changed.")

	return nil
}
