package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/ashklucy5/finishline/backend/internal/app"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeDeliverable(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printDeliverableHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeDeliverableCreate(args[1:], options, stdout, stderr)

	case "list":
		return executeDeliverableList(args[1:], options, stdout, stderr)

	case "show":
		return executeDeliverableShow(args[1:], options, stdout, stderr)

	case "update":
		return executeDeliverableUpdate(args[1:], options, stdout, stderr)

	case "status":
		return executeDeliverableStatus(args[1:], options, stdout, stderr)

	case "archive":
		return executeDeliverableArchive(args[1:], options, stdout, stderr)

	case "restore":
		return executeDeliverableRestore(args[1:], options, stdout, stderr)

	case "help", "--help", "-h":
		printDeliverableHelp(stdout)
		return nil

	default:
		return fmt.Errorf("unknown deliverable command %q", args[0])
	}
}

func executeDeliverableCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("deliverable create", stderr)

	projectIDValue := fs.String("project-id", "", "Parent Project UUID (required)")
	milestoneIDValue := fs.String("milestone-id", "", "Optional Milestone UUID")
	title := fs.String("title", "", "Deliverable title (required)")
	criteria := fs.String("acceptance-criteria", "", "Acceptance criteria")

	parsed, err := parsePlanningFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if *projectIDValue == "" {
		return errors.New("--project-id is required")
	}
	if *title == "" {
		return errors.New("--title is required")
	}

	projectID, err := id.Parse(*projectIDValue)
	if err != nil {
		return fmt.Errorf("invalid project ID: %w", err)
	}

	var milestoneID *id.UUID
	if *milestoneIDValue != "" {
		parsedID, err := id.Parse(*milestoneIDValue)
		if err != nil {
			return fmt.Errorf("invalid milestone ID: %w", err)
		}
		milestoneID = &parsedID
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		deliverable, err := application.Planning().CreateDeliverable(
			ctx,
			projectmodule.CreateDeliverableCommand{
				ProjectID:          projectID,
				MilestoneID:        milestoneID,
				Title:              *title,
				AcceptanceCriteria: *criteria,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Deliverable created successfully."); err != nil {
			return err
		}

		return printDeliverable(stdout, deliverable)
	})
}

func executeDeliverableList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("deliverable list", stderr)

	projectIDValue := fs.String("project-id", "", "Parent Project UUID")
	milestoneIDValue := fs.String("milestone-id", "", "Milestone UUID")
	includeArchived := fs.Bool("include-archived", false, "Include archived deliverables")
	limit := fs.Int("limit", 50, "Maximum number of results (1-200)")
	offset := fs.Int("offset", 0, "Result offset")

	parsed, err := parsePlanningFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if (*projectIDValue == "") == (*milestoneIDValue == "") {
		return errors.New(
			"provide exactly one of --project-id or --milestone-id",
		)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service := application.Planning()

		var deliverables []*projectmodule.Deliverable
		var err error

		if *projectIDValue != "" {
			projectID, parseErr := id.Parse(*projectIDValue)
			if parseErr != nil {
				return fmt.Errorf("invalid project ID: %w", parseErr)
			}

			deliverables, err = service.ListDeliverablesByProject(
				ctx,
				projectmodule.ListDeliverablesByProjectQuery{
					ProjectID:       projectID,
					IncludeArchived: *includeArchived,
					Limit:           *limit,
					Offset:          *offset,
				},
			)
		} else {
			milestoneID, parseErr := id.Parse(*milestoneIDValue)
			if parseErr != nil {
				return fmt.Errorf("invalid milestone ID: %w", parseErr)
			}

			deliverables, err = service.ListDeliverablesByMilestone(
				ctx,
				projectmodule.ListDeliverablesByMilestoneQuery{
					MilestoneID:     milestoneID,
					IncludeArchived: *includeArchived,
					Limit:           *limit,
					Offset:          *offset,
				},
			)
		}

		if err != nil {
			return err
		}

		return printDeliverables(stdout, deliverables)
	})
}

func executeDeliverableShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("deliverable show", stderr)

	deliverableID, parsed, err := parsePlanningEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		deliverable, err := application.Planning().GetDeliverable(
			ctx,
			deliverableID,
		)
		if err != nil {
			return err
		}

		return printDeliverable(stdout, deliverable)
	})
}

func executeDeliverableUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("deliverable update", stderr)

	revision := fs.Int64("revision", 0, "Expected current revision (required)")
	title := fs.String("title", "", "Updated title")
	criteria := fs.String("acceptance-criteria", "", "Updated acceptance criteria")
	milestoneIDValue := fs.String("milestone-id", "", "New Milestone UUID")
	clearMilestone := fs.Bool("clear-milestone", false, "Remove existing milestone assignment")

	deliverableID, parsed, err := parsePlanningEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requirePlanningRevision(fs, *revision); err != nil {
		return err
	}
	if planningFlagWasSet(fs, "milestone-id") && *clearMilestone {
		return errors.New("--milestone-id and --clear-milestone cannot be used together")
	}

	var requestedMilestoneID *id.UUID
	if planningFlagWasSet(fs, "milestone-id") {
		if *milestoneIDValue == "" {
			return errors.New("--milestone-id cannot be empty")
		}

		parsedID, err := id.Parse(*milestoneIDValue)
		if err != nil {
			return fmt.Errorf("invalid milestone ID: %w", err)
		}
		requestedMilestoneID = &parsedID
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service := application.Planning()

		current, err := service.GetDeliverable(ctx, deliverableID)
		if err != nil {
			return err
		}

		if current.Revision() != *revision {
			return fmt.Errorf(
				"deliverable revision conflict: expected %d, actual %d",
				*revision,
				current.Revision(),
			)
		}

		updatedTitle := current.Title()
		if planningFlagWasSet(fs, "title") {
			updatedTitle = *title
		}

		updatedCriteria := current.AcceptanceCriteria()
		if planningFlagWasSet(fs, "acceptance-criteria") {
			updatedCriteria = *criteria
		}

		updatedMilestoneID := current.MilestoneID()

		if planningFlagWasSet(fs, "milestone-id") {
			updatedMilestoneID = requestedMilestoneID
		}
		if *clearMilestone {
			updatedMilestoneID = nil
		}

		deliverable, err := service.UpdateDeliverable(
			ctx,
			projectmodule.UpdateDeliverableCommand{
				DeliverableID:      deliverableID,
				ExpectedRevision:   *revision,
				MilestoneID:        updatedMilestoneID,
				Title:              updatedTitle,
				AcceptanceCriteria: updatedCriteria,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Deliverable updated successfully."); err != nil {
			return err
		}

		return printDeliverable(stdout, deliverable)
	})
}

func executeDeliverableStatus(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("deliverable status", stderr)

	revision := fs.Int64("revision", 0, "Expected current revision (required)")
	to := fs.String("to", "", "New status (required)")

	deliverableID, parsed, err := parsePlanningEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requirePlanningRevision(fs, *revision); err != nil {
		return err
	}
	if *to == "" {
		return errors.New("--to is required")
	}

	status := projectmodule.DeliverableStatus(*to)
	if !status.IsValid() {
		return fmt.Errorf("invalid deliverable status %q", *to)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		deliverable, err := application.Planning().ChangeDeliverableStatus(
			ctx,
			projectmodule.ChangeDeliverableStatusCommand{
				DeliverableID:    deliverableID,
				ExpectedRevision: *revision,
				Status:           status,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Deliverable status updated successfully."); err != nil {
			return err
		}

		return printDeliverable(stdout, deliverable)
	})
}

func executeDeliverableArchive(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeDeliverableArchiveAction(
		args,
		options,
		stdout,
		stderr,
		false,
	)
}

func executeDeliverableRestore(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeDeliverableArchiveAction(
		args,
		options,
		stdout,
		stderr,
		true,
	)
}

func executeDeliverableArchiveAction(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
	restore bool,
) error {
	name := "deliverable archive"
	if restore {
		name = "deliverable restore"
	}

	fs := newPlanningFlagSet(name, stderr)
	revision := fs.Int64("revision", 0, "Expected current revision (required)")

	deliverableID, parsed, err := parsePlanningEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requirePlanningRevision(fs, *revision); err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service := application.Planning()

		var deliverable *projectmodule.Deliverable
		var err error

		if restore {
			deliverable, err = service.RestoreDeliverable(
				ctx,
				projectmodule.RestoreDeliverableCommand{
					DeliverableID:    deliverableID,
					ExpectedRevision: *revision,
				},
			)
		} else {
			deliverable, err = service.ArchiveDeliverable(
				ctx,
				projectmodule.ArchiveDeliverableCommand{
					DeliverableID:    deliverableID,
					ExpectedRevision: *revision,
				},
			)
		}

		if err != nil {
			return err
		}

		message := "Deliverable archived successfully."
		if restore {
			message = "Deliverable restored successfully."
		}

		if _, err := fmt.Fprintln(stdout, message); err != nil {
			return err
		}

		return printDeliverable(stdout, deliverable)
	})
}

func printDeliverableHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Deliverable Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  deliverable create --project-id ID --title TITLE [options]")
	fmt.Fprintln(output, "  deliverable list (--project-id ID | --milestone-id ID) [options]")
	fmt.Fprintln(output, "  deliverable show ID")
	fmt.Fprintln(output, "  deliverable update ID --revision N [options]")
	fmt.Fprintln(output, "  deliverable status ID --revision N --to STATUS")
	fmt.Fprintln(output, "  deliverable archive ID --revision N")
	fmt.Fprintln(output, "  deliverable restore ID --revision N")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Deliverable statuses:")
	fmt.Fprintln(output, "  planned, in_progress, accepted, rejected")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Create options:")
	fmt.Fprintln(output, "  --milestone-id ID")
	fmt.Fprintln(output, "  --acceptance-criteria TEXT")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Update options:")
	fmt.Fprintln(output, "  --title TEXT")
	fmt.Fprintln(output, "  --acceptance-criteria TEXT")
	fmt.Fprintln(output, "  --milestone-id ID")
	fmt.Fprintln(output, "  --clear-milestone")
}
