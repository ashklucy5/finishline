package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	taskmodule "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
)

func executeTaskDefinition(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printTaskDefinitionHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeTaskDefinitionCreate(args[1:], options, stdout, stderr)
	case "list":
		return executeTaskDefinitionList(args[1:], options, stdout, stderr)
	case "update":
		return executeTaskDefinitionUpdate(args[1:], options, stdout, stderr)
	case "complete":
		return executeTaskDefinitionComplete(args[1:], options, stdout, stderr)
	case "waive":
		return executeTaskDefinitionWaive(args[1:], options, stdout, stderr)
	case "reopen":
		return executeTaskDefinitionReopen(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printTaskDefinitionHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown Task Definition of Done command %q", args[0])
	}
}

func executeTaskDefinitionCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task definition create", stderr)

	taskIDValue := fs.String("task-id", "", "Parent Task UUID (required)")
	title := fs.String("title", "", "Criterion title (required)")
	description := fs.String("description", "", "Criterion description")
	required := fs.Bool("required", true, "Whether this criterion is required")
	position := fs.Int("position", 0, "Stable checklist position")

	parsed, err := parseTaskFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}
	if *title == "" {
		return errors.New("--title is required")
	}
	if *position < 0 {
		return errors.New("--position cannot be negative")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		item, err := application.TaskDefinitionOfDone().CreateItem(
			ctx,
			taskmodule.CreateDefinitionItemCommand{
				TaskID:      taskID,
				Title:       *title,
				Description: *description,
				Required:    *required,
				Position:    *position,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Definition of Done criterion created successfully."); err != nil {
			return err
		}

		return printTaskDefinitionItem(stdout, item)
	})
}

func executeTaskDefinitionList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task definition list", stderr)

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		items, err := application.TaskDefinitionOfDone().ListItems(ctx, taskID)
		if err != nil {
			return err
		}

		return printTaskDefinitionItems(stdout, items)
	})
}

func executeTaskDefinitionUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task definition update", stderr)

	taskIDValue := fs.String("task-id", "", "Parent Task UUID (required)")
	revision := fs.Int64("revision", 0, "Expected current criterion revision (required)")
	title := fs.String("title", "", "Updated criterion title")
	description := fs.String("description", "", "Updated criterion description")
	required := fs.Bool("required", false, "Whether this criterion is required")
	position := fs.Int("position", 0, "New checklist position")

	itemID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}

	command := taskmodule.UpdateDefinitionItemCommand{
		TaskID:           taskID,
		ItemID:           itemID,
		ExpectedRevision: *revision,
	}

	if taskFlagWasSet(fs, "title") {
		command.Title = title
	}
	if taskFlagWasSet(fs, "description") {
		command.Description = description
	}
	if taskFlagWasSet(fs, "required") {
		command.Required = required
	}
	if taskFlagWasSet(fs, "position") {
		if *position < 0 {
			return errors.New("--position cannot be negative")
		}
		command.Position = position
	}

	if command.Title == nil &&
		command.Description == nil &&
		command.Required == nil &&
		command.Position == nil {
		return errors.New("task definition update requires at least one change")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		item, err := application.TaskDefinitionOfDone().UpdateItem(ctx, command)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Definition of Done criterion updated successfully."); err != nil {
			return err
		}

		return printTaskDefinitionItem(stdout, item)
	})
}

func executeTaskDefinitionComplete(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task definition complete", stderr)

	taskIDValue := fs.String("task-id", "", "Parent Task UUID (required)")
	revision := fs.Int64("revision", 0, "Expected current criterion revision (required)")
	evidence := fs.String("evidence", "", "Completion evidence")

	itemID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		item, err := application.TaskDefinitionOfDone().CompleteItem(
			ctx,
			taskmodule.CompleteDefinitionItemCommand{
				TaskID:           taskID,
				ItemID:           itemID,
				ExpectedRevision: *revision,
				Evidence:         *evidence,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Definition of Done criterion completed."); err != nil {
			return err
		}

		return printTaskDefinitionItem(stdout, item)
	})
}

func executeTaskDefinitionWaive(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task definition waive", stderr)

	taskIDValue := fs.String("task-id", "", "Parent Task UUID (required)")
	revision := fs.Int64("revision", 0, "Expected current criterion revision (required)")
	reason := fs.String("reason", "", "Reason for waiving the criterion (required)")

	itemID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}
	if *reason == "" {
		return errors.New("--reason is required")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		item, err := application.TaskDefinitionOfDone().WaiveItem(
			ctx,
			taskmodule.WaiveDefinitionItemCommand{
				TaskID:           taskID,
				ItemID:           itemID,
				ExpectedRevision: *revision,
				Reason:           *reason,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Definition of Done criterion waived with an explicit reason."); err != nil {
			return err
		}

		return printTaskDefinitionItem(stdout, item)
	})
}

func executeTaskDefinitionReopen(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task definition reopen", stderr)

	taskIDValue := fs.String("task-id", "", "Parent Task UUID (required)")
	revision := fs.Int64("revision", 0, "Expected current criterion revision (required)")

	itemID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}

	taskID, err := parseRequiredTaskID(*taskIDValue, "Task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		item, err := application.TaskDefinitionOfDone().ReopenItem(
			ctx,
			taskmodule.ReopenDefinitionItemCommand{
				TaskID:           taskID,
				ItemID:           itemID,
				ExpectedRevision: *revision,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Definition of Done criterion reopened."); err != nil {
			return err
		}

		return printTaskDefinitionItem(stdout, item)
	})
}

func executeTaskCompletion(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printTaskCompletionHelp(stdout)
		return nil
	}

	switch args[0] {
	case "review":
		return executeTaskCompletionReview(args[1:], options, stdout, stderr)
	case "complete":
		return executeTaskCompletionComplete(args[1:], options, stdout, stderr)
	case "history":
		return executeTaskCompletionHistory(args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printTaskCompletionHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown Task completion command %q", args[0])
	}
}

func executeTaskCompletionReview(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task completion review", stderr)

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		review, err := application.TaskCompletion().ReviewTaskCompletion(
			ctx,
			taskmodule.ReviewTaskCompletionQuery{TaskID: taskID},
		)
		if err != nil {
			return err
		}

		return printTaskCompletionReview(stdout, review)
	})
}

func executeTaskCompletionComplete(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task completion complete", stderr)

	revision := fs.Int64("revision", 0, "Expected current Task revision (required)")
	withExceptions := fs.Bool("with-exceptions", false, "Record completion with outstanding required criteria")
	explanation := fs.String("explanation", "", "Required explanation when completing with exceptions")

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requireTaskRevision(fs, *revision); err != nil {
		return err
	}

	mode := taskdomain.TaskCompletionNormal

	if *withExceptions {
		mode = taskdomain.TaskCompletionWithExceptions

		if *explanation == "" {
			return errors.New("--explanation is required with --with-exceptions")
		}
	} else if *explanation != "" {
		return errors.New("--explanation requires --with-exceptions")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		result, err := application.TaskCompletion().CompleteTask(
			ctx,
			taskmodule.CompleteTaskCommand{
				TaskID:           taskID,
				ExpectedRevision: *revision,
				Mode:             mode,
				Explanation:      *explanation,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Task completion decision recorded successfully."); err != nil {
			return err
		}

		if err := printTask(stdout, result.Task); err != nil {
			return err
		}
		if err := printTaskCompletionReview(stdout, result.Review); err != nil {
			return err
		}

		return printTaskCompletionDecision(stdout, result.Decision)
	})
}

func executeTaskCompletionHistory(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTaskFlagSet("task completion history", stderr)

	taskID, parsed, err := parseTaskEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		decisions, err := application.TaskCompletion().ListDecisions(ctx, taskID)
		if err != nil {
			return err
		}

		if len(decisions) == 0 {
			_, err := fmt.Fprintln(stdout, "No Task completion history found.")
			return err
		}

		for index, decision := range decisions {
			if index > 0 {
				if _, err := fmt.Fprintln(stdout); err != nil {
					return err
				}
			}

			if err := printTaskCompletionDecision(stdout, decision); err != nil {
				return err
			}
		}

		return nil
	})
}

func printTaskDefinitionItem(
	output io.Writer,
	item *taskmodule.DefinitionOfDoneItem,
) error {
	if item == nil {
		return errors.New("cannot print nil Definition of Done item")
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:          %s\n"+
			"Task ID:     %s\n"+
			"Title:       %s\n"+
			"Description: %s\n"+
			"Required:    %t\n"+
			"Position:    %d\n"+
			"Status:      %s\n"+
			"Evidence:    %s\n"+
			"Waiver:      %s\n"+
			"Revision:    %d\n"+
			"Created:     %s\n"+
			"Updated:     %s\n\n",
		item.ID().String(),
		item.TaskID().String(),
		item.Title(),
		displayTaskText(item.Description()),
		item.Required(),
		item.Position(),
		item.Status(),
		displayTaskText(item.Evidence()),
		displayTaskText(item.WaiverReason()),
		item.Revision(),
		item.CreatedAt().Format(time.RFC3339),
		item.UpdatedAt().Format(time.RFC3339),
	)

	return err
}

func printTaskDefinitionItems(
	output io.Writer,
	items []*taskmodule.DefinitionOfDoneItem,
) error {
	if len(items) == 0 {
		_, err := fmt.Fprintln(output, "No Definition of Done criteria found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"ID\tPOSITION\tREQUIRED\tSTATUS\tTITLE\tREVISION",
	); err != nil {
		return err
	}

	for _, item := range items {
		if item == nil {
			return errors.New("Definition of Done service returned nil item")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%d\t%t\t%s\t%s\t%d\n",
			item.ID().String(),
			item.Position(),
			item.Required(),
			item.Status(),
			item.Title(),
			item.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printTaskCompletionReview(
	output io.Writer,
	review taskmodule.TaskCompletionReview,
) error {
	_, err := fmt.Fprintf(
		output,
		"\nCompletion review for Task %s\n"+
			"Total criteria:               %d\n"+
			"Required criteria:            %d\n"+
			"Completed required:           %d\n"+
			"Outstanding required:         %d\n"+
			"Waived required:              %d\n"+
			"Outstanding optional:         %d\n"+
			"Can complete normally:        %t\n"+
			"Can complete with exceptions: %t\n\n",
		review.TaskID.String(),
		review.TotalItems,
		review.RequiredItems,
		review.CompletedRequiredItems,
		len(review.OutstandingRequiredIDs),
		len(review.WaivedRequiredIDs),
		len(review.OptionalOutstandingIDs),
		review.CanCompleteNormally,
		review.CanCompleteWithExceptions,
	)

	return err
}

func printTaskCompletionDecision(
	output io.Writer,
	decision *taskmodule.TaskCompletionDecision,
) error {
	if decision == nil {
		return errors.New("cannot print nil Task completion decision")
	}

	if _, err := fmt.Fprintf(
		output,
		"Completion decision: %s\n"+
			"Task ID:             %s\n"+
			"Mode:                %s\n"+
			"Explanation:         %s\n"+
			"Decided at:           %s\n",
		decision.ID().String(),
		decision.TaskID().String(),
		decision.Mode(),
		displayTaskText(decision.Explanation()),
		decision.DecidedAt().Format(time.RFC3339),
	); err != nil {
		return err
	}

	items := decision.ChecklistItems()

	if len(items) == 0 {
		_, err := fmt.Fprintln(output, "Checklist snapshot: (no criteria)")
		return err
	}

	if _, err := fmt.Fprintln(output, "Checklist snapshot:"); err != nil {
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"POSITION\tTITLE\tREQUIRED\tSTATUS\tREVISION\tEVIDENCE / WAIVER",
	); err != nil {
		return err
	}

	for _, item := range items {
		value := item.Evidence

		if value == "" {
			value = item.WaiverReason
		}
		if value == "" {
			value = "-"
		}

		if _, err := fmt.Fprintf(
			writer,
			"%d\t%s\t%t\t%s\t%d\t%s\n",
			item.Position,
			item.Title,
			item.Required,
			item.Status,
			item.Revision,
			value,
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printTaskDefinitionHelp(output io.Writer) {
	fmt.Fprintln(output, "Definition of Done commands:")
	fmt.Fprintln(output, "  task definition create --task-id ID --title TITLE [--required true|false] [--position N]")
	fmt.Fprintln(output, "  task definition list TASK_ID")
	fmt.Fprintln(output, "  task definition update ITEM_ID --task-id ID --revision N [options]")
	fmt.Fprintln(output, "  task definition complete ITEM_ID --task-id ID --revision N [--evidence TEXT]")
	fmt.Fprintln(output, "  task definition waive ITEM_ID --task-id ID --revision N --reason TEXT")
	fmt.Fprintln(output, "  task definition reopen ITEM_ID --task-id ID --revision N")
}

func printTaskCompletionHelp(output io.Writer) {
	fmt.Fprintln(output, "Task completion commands:")
	fmt.Fprintln(output, "  task completion review TASK_ID")
	fmt.Fprintln(output, "  task completion complete TASK_ID --revision N [--with-exceptions --explanation TEXT]")
	fmt.Fprintln(output, "  task completion history TASK_ID")
	fmt.Fprintln(output, "Normal completion requires all required criteria to be completed.")
	fmt.Fprintln(output, "Optional outstanding criteria do not prevent normal completion.")
}
