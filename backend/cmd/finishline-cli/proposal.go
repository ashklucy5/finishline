package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	proposalapproval "github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	corerules "github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxProposalOutlineFileBytes = 1 << 20

type proposalOutlineFile struct {
	FactRequirements []templates.FactRequirement  `json:"fact_requirements"`
	WorkItems        []templates.WorkItemTemplate `json:"work_items"`
}

type proposalRunOptions struct {
	templateID         string
	outlineFile        string
	title              string
	description        string
	action             string
	actor              string
	reason             string
	editTitle          string
	editTaskID         string
	editTaskTitle      string
	editMilestoneID    string
	editMilestoneTitle string
}

func executeProposal(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printProposalHelp(stdout)
		return nil
	}

	switch args[0] {
	case "templates", "list-templates":
		if len(args) != 1 {
			return errors.New("proposal templates does not accept additional arguments")
		}
		return executeProposalTemplates(stdout)

	case "run":
		return executeProposalRun(args[1:], options, stdout, stderr)

	case "help", "--help", "-h":
		printProposalHelp(stdout)
		return nil

	default:
		return fmt.Errorf("unknown proposal command %q", args[0])
	}
}

func printProposalHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Proposal Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  proposal templates")
	fmt.Fprintln(output, "  proposal run --template ID --title TITLE [options]")
	fmt.Fprintln(output, "  proposal run --outline-file PATH --title TITLE [options]")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Run options:")
	fmt.Fprintln(output, "  --action preview|approve|reject   Default: preview")
	fmt.Fprintln(output, "  --description TEXT")
	fmt.Fprintln(output, "  --actor NAME                      Default: cli-user")
	fmt.Fprintln(output, "  --reason TEXT                     Required for rejection")
	fmt.Fprintln(output, "  --edit-title TEXT                 Edit the proposal objective")
	fmt.Fprintln(output, "  --edit-task-id ID --edit-task-title TEXT")
	fmt.Fprintln(output, "  --edit-milestone-id ID --edit-milestone-title TEXT")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Examples:")
	fmt.Fprintln(output, "  proposal run --template thesis-project --title \"Complete my thesis\"")
	fmt.Fprintln(output, "  proposal run --outline-file custom-project.json --title \"Organize a community workshop\"")
	fmt.Fprintln(output, "  proposal run --template software-project --title \"Build a study planner\" --action approve")
	fmt.Fprintln(output, "  proposal run --template job-search --title \"Find a new role\" --action reject --reason \"I changed my goal\"")
}

func executeProposalTemplates(output io.Writer) error {
	examples, err := templates.LoadBuiltInExamples()
	if err != nil {
		return fmt.Errorf("load built-in playbooks: %w", err)
	}

	if len(examples) == 0 {
		_, err := fmt.Fprintln(output, "No built-in playbooks are available.")
		return err
	}

	for _, item := range examples {
		if _, err := fmt.Fprintf(
			output,
			"%-20s  v%s  %s\n  %s\n",
			item.ID(),
			item.Version().String(),
			item.Domain(),
			item.Name(),
		); err != nil {
			return err
		}
	}

	return nil
}

func executeProposalRun(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := flag.NewFlagSet("proposal run", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var values proposalRunOptions

	fs.StringVar(&values.templateID, "template", "", "Built-in playbook ID")
	fs.StringVar(&values.outlineFile, "outline-file", "", "Path to a custom outline JSON file")
	fs.StringVar(&values.title, "title", "", "Objective title (required)")
	fs.StringVar(&values.description, "description", "", "Objective description")
	fs.StringVar(&values.action, "action", "preview", "preview, approve or reject")
	fs.StringVar(&values.actor, "actor", "cli-user", "Review actor")
	fs.StringVar(&values.reason, "reason", "", "Rejection reason")
	fs.StringVar(&values.editTitle, "edit-title", "", "Edit the proposal objective title")
	fs.StringVar(&values.editTaskID, "edit-task-id", "", "Local task ID to edit")
	fs.StringVar(&values.editTaskTitle, "edit-task-title", "", "Replacement task title")
	fs.StringVar(&values.editMilestoneID, "edit-milestone-id", "", "Local milestone ID to edit")
	fs.StringVar(&values.editMilestoneTitle, "edit-milestone-title", "", "Replacement milestone title")

	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: finishline proposal run (--template ID | --outline-file PATH) --title TITLE [options]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if fs.NArg() != 0 {
		return errors.New("proposal run does not accept positional arguments")
	}

	values.templateID = strings.TrimSpace(values.templateID)
	values.outlineFile = strings.TrimSpace(values.outlineFile)
	values.title = strings.TrimSpace(values.title)
	values.description = strings.TrimSpace(values.description)
	values.action = strings.TrimSpace(values.action)
	values.actor = strings.TrimSpace(values.actor)

	if (values.templateID == "") == (values.outlineFile == "") {
		return errors.New("select exactly one of --template or --outline-file")
	}
	if values.title == "" {
		return errors.New("--title is required")
	}
	if values.action != "preview" && values.action != "approve" && values.action != "reject" {
		return fmt.Errorf("invalid proposal action %q: use preview, approve or reject", values.action)
	}
	if values.actor == "" {
		return errors.New("--actor cannot be empty")
	}
	if values.action == "reject" && strings.TrimSpace(values.reason) == "" {
		return errors.New("--reason is required when --action=reject")
	}
	if (values.editTaskID == "") != (values.editTaskTitle == "") {
		return errors.New("--edit-task-id and --edit-task-title must be supplied together")
	}
	if (values.editMilestoneID == "") != (values.editMilestoneTitle == "") {
		return errors.New("--edit-milestone-id and --edit-milestone-title must be supplied together")
	}

	draft, requirements, err := buildProposalDraft(values)
	if err != nil {
		return err
	}

	clarificationResult, err := buildProposalClarification(requirements)
	if err != nil {
		return fmt.Errorf("generate proposal clarification: %w", err)
	}

	createdAt := time.Now().UTC().Truncate(time.Millisecond)
	proposalID, err := id.NewUUIDv7At(createdAt)
	if err != nil {
		return fmt.Errorf("generate proposal ID: %w", err)
	}

	proposal, err := proposals.NewProposal(proposals.ProposalParams{
		ID:            proposalID,
		CreatedAt:     createdAt,
		Draft:         draft,
		Clarification: clarificationResult,
	})
	if err != nil {
		return fmt.Errorf("create proposal snapshot: %w", err)
	}

	review, err := proposals.NewProposalReview(
		proposal,
		proposals.StartReviewParams{
			StartedAt: createdAt.Add(time.Second),
			Actor:     values.actor,
		},
	)
	if err != nil {
		return fmt.Errorf("start proposal review: %w", err)
	}

	if err := applyProposalCLIEdit(review, values, createdAt.Add(2*time.Second)); err != nil {
		return err
	}

	currentRevision := review.Proposal().Revision()

	switch values.action {
	case "preview":
		view := review.Inspect()
		if err := printProposalClarification(stdout, view.Proposal.Clarification); err != nil {
			return err
		}
		return writeProposalJSON(stdout, view)

	case "reject":
		rejected, err := review.Reject(proposals.RejectProposalCommand{
			ExpectedRevision: currentRevision,
			OccurredAt:       createdAt.Add(3 * time.Second),
			Actor:            values.actor,
			Reason:           values.reason,
		})
		if err != nil {
			return fmt.Errorf("reject proposal: %w", err)
		}

		fmt.Fprintln(stdout, "Proposal rejected. No canonical Project, Milestone or Task was created.")
		return writeProposalJSON(stdout, rejected.Inspect())

	case "approve":
		if hasRequiredProposalGaps(review.Proposal().Document()) {
			if err := printProposalClarification(stdout, review.Proposal().Document().Clarification); err != nil {
				return err
			}
			return proposalapproval.ErrProposalNeedsClarification
		}

		ready, err := review.MarkReadyForApproval(proposals.ReadyForApprovalCommand{
			ExpectedRevision: currentRevision,
			OccurredAt:       createdAt.Add(3 * time.Second),
			Actor:            values.actor,
		})
		if err != nil {
			return fmt.Errorf("complete proposal review: %w", err)
		}

		return withApplication(
			options,
			func(ctx context.Context, application *app.Application) error {
				service := application.ProposalApproval()
				if service == nil {
					return errors.New("proposal approval service is not configured")
				}

				outcome, err := service.Approve(
					ctx,
					ready,
					proposalapproval.ApproveProposalCommand{
						ExpectedRevision: ready.Proposal().Revision(),
						Actor:            values.actor,
						OccurredAt:       createdAt.Add(4 * time.Second),
					},
				)
				if err != nil {
					return err
				}

				fmt.Fprintln(stdout, "Proposal approved and committed successfully.")
				fmt.Fprintf(stdout, "Project ID: %s\n", outcome.Result.ProjectID)
				return writeProposalJSON(stdout, outcome.Result)
			},
		)
	}

	return nil
}

func buildProposalDraft(
	values proposalRunOptions,
) (decomposition.Draft, []templates.FactRequirement, error) {
	decomposer := decomposition.NewDecomposer()
	objective := decomposition.Objective{
		Title:       values.title,
		Description: values.description,
	}

	if values.templateID != "" {
		examples, err := templates.LoadBuiltInExamples()
		if err != nil {
			return decomposition.Draft{}, nil, fmt.Errorf("load built-in playbooks: %w", err)
		}

		for _, template := range examples {
			if template.ID() != values.templateID {
				continue
			}

			draft, err := decomposer.DecomposeFromTemplate(objective, template, nil)
			if err != nil {
				return decomposition.Draft{}, nil, fmt.Errorf("decompose from playbook %s: %w", values.templateID, err)
			}

			return draft, template.Document().FactRequirements, nil
		}

		return decomposition.Draft{}, nil, fmt.Errorf("unknown built-in playbook %q; run proposal templates", values.templateID)
	}

	outline, err := readProposalOutline(values.outlineFile)
	if err != nil {
		return decomposition.Draft{}, nil, err
	}

	draft, err := decomposer.DecomposeFromOutline(objective, outline, nil)
	if err != nil {
		return decomposition.Draft{}, nil, fmt.Errorf("decompose custom outline: %w", err)
	}

	return draft, outline.FactRequirements, nil
}

func readProposalOutline(path string) (decomposition.Outline, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return decomposition.Outline{}, fmt.Errorf("read custom outline: %w", err)
	}
	if len(data) == 0 || len(data) > maxProposalOutlineFileBytes {
		return decomposition.Outline{}, fmt.Errorf("custom outline must be between 1 byte and %d bytes", maxProposalOutlineFileBytes)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var document proposalOutlineFile
	if err := decoder.Decode(&document); err != nil {
		return decomposition.Outline{}, fmt.Errorf("decode custom outline JSON: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return decomposition.Outline{}, errors.New("custom outline must contain exactly one JSON object")
		}
		return decomposition.Outline{}, fmt.Errorf("read custom outline JSON ending: %w", err)
	}

	return decomposition.Outline{
		FactRequirements: document.FactRequirements,
		WorkItems:        document.WorkItems,
	}, nil
}

func buildProposalClarification(
	requirements []templates.FactRequirement,
) (clarification.Result, error) {
	needs := make([]clarification.FactNeed, 0, len(requirements))

	for _, requirement := range requirements {
		importance := clarification.ImportanceHelpful
		if requirement.RequiredForInstantiation {
			importance = clarification.ImportanceRequired
		}

		prompt := strings.TrimSpace(requirement.Prompt)
		if prompt == "" {
			prompt = fmt.Sprintf("What is the value for %s?", requirement.Key)
		}

		reason := strings.TrimSpace(requirement.Description)
		if reason == "" {
			reason = "This information helps FINISHLINE prepare the proposal accurately."
		}

		need := clarification.FactNeed{
			ID:         requirement.Key,
			FactKey:    requirement.Key,
			ValueType:  requirement.ValueType,
			Importance: importance,
			Prompt:     prompt,
			Reason:     reason,
		}

		if requirement.RequiredForInstantiation {
			need.ScopeID = "proposal.instantiate"
			need.ScopeDescription = "Instantiating this proposal"
		}

		needs = append(needs, need)
	}

	generator, err := clarification.NewGenerator(needs)
	if err != nil {
		return clarification.Result{}, err
	}

	input, err := corerules.NewRuleInput()
	if err != nil {
		return clarification.Result{}, err
	}

	return generator.Generate(input, clarification.Options{})
}

func applyProposalCLIEdit(
	review *proposals.ProposalReview,
	values proposalRunOptions,
	occurredAt time.Time,
) error {
	if values.editTitle == "" && values.editTaskID == "" && values.editMilestoneID == "" {
		return nil
	}

	command := proposals.EditProposalCommand{
		ExpectedRevision: review.Proposal().Revision(),
		OccurredAt:       occurredAt,
		Actor:            values.actor,
	}

	if values.editTitle != "" {
		command.Objective = &proposals.ObjectivePatch{
			Title: stringPointer(values.editTitle),
		}
	}

	if values.editTaskID != "" {
		command.UpdateTasks = []proposals.TaskPatch{{
			LocalID: values.editTaskID,
			Title:   stringPointer(values.editTaskTitle),
		}}
	}

	if values.editMilestoneID != "" {
		command.UpdateMilestones = []proposals.MilestonePatch{{
			LocalID: values.editMilestoneID,
			Title:   stringPointer(values.editMilestoneTitle),
		}}
	}

	updated, err := review.Edit(command)
	if err != nil {
		return fmt.Errorf("edit proposal: %w", err)
	}

	*review = *updated
	return nil
}

func stringPointer(value string) *string {
	return &value
}

func hasRequiredProposalGaps(document proposals.ProposalDocument) bool {
	for _, gap := range document.FactGaps {
		if gap.RequiredForInstantiation {
			return true
		}
	}
	return false
}

func printProposalClarification(
	output io.Writer,
	result proposals.ClarificationSnapshot,
) error {
	if len(result.Questions) == 0 {
		return nil
	}

	if _, err := fmt.Fprintln(output, "Clarification needed:"); err != nil {
		return err
	}

	for _, question := range result.Questions {
		if _, err := fmt.Fprintf(
			output,
			"- %s\n  Fact: %s\n  Scope: %s\n  Reason: %s\n",
			question.Prompt,
			question.FactKey,
			question.ScopeDescription,
			question.Reason,
		); err != nil {
			return err
		}
	}

	return nil
}

func writeProposalJSON(output io.Writer, value any) error {
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
