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

func executeMilestone(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printMilestoneHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeMilestoneCreate(args[1:], options, stdout, stderr)

	case "list":
		return executeMilestoneList(args[1:], options, stdout, stderr)

	case "show":
		return executeMilestoneShow(args[1:], options, stdout, stderr)

	case "update":
		return executeMilestoneUpdate(args[1:], options, stdout, stderr)

	case "status":
		return executeMilestoneStatus(args[1:], options, stdout, stderr)

	case "archive":
		return executeMilestoneArchive(args[1:], options, stdout, stderr)

	case "restore":
		return executeMilestoneRestore(args[1:], options, stdout, stderr)

	case "help", "--help", "-h":
		printMilestoneHelp(stdout)
		return nil

	default:
		return fmt.Errorf("unknown milestone command %q", args[0])
	}
}

func executeMilestoneCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("milestone create", stderr)

	projectIDValue := fs.String("project-id", "", "Parent Project UUID (required)")
	title := fs.String("title", "", "Milestone title (required)")
	description := fs.String("description", "", "Milestone description")
	targetAtValue := fs.String("target-at", "", "Target date: RFC3339 or YYYY-MM-DD")
	sequence := fs.Int("sequence", 0, "Unique sequence within the Project (required)")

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
	if !planningFlagWasSet(fs, "sequence") {
		return errors.New("--sequence is required")
	}

	projectID, err := id.Parse(*projectIDValue)
	if err != nil {
		return fmt.Errorf("invalid project ID: %w", err)
	}

	targetAt, err := parsePlanningDate(*targetAtValue)
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		milestone, err := application.Planning().CreateMilestone(
			ctx,
			projectmodule.CreateMilestoneCommand{
				ProjectID:   projectID,
				Title:       *title,
				Description: *description,
				TargetAt:    targetAt,
				Sequence:    *sequence,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Milestone created successfully."); err != nil {
			return err
		}

		return printMilestone(stdout, milestone)
	})
}

func executeMilestoneList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("milestone list", stderr)

	projectIDValue := fs.String("project-id", "", "Parent Project UUID (required)")
	includeArchived := fs.Bool("include-archived", false, "Include archived milestones")
	limit := fs.Int("limit", 50, "Maximum number of results (1-200)")
	offset := fs.Int("offset", 0, "Result offset")

	parsed, err := parsePlanningFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if *projectIDValue == "" {
		return errors.New("--project-id is required")
	}

	projectID, err := id.Parse(*projectIDValue)
	if err != nil {
		return fmt.Errorf("invalid project ID: %w", err)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		milestones, err := application.Planning().ListMilestones(
			ctx,
			projectmodule.ListMilestonesQuery{
				ProjectID:       projectID,
				IncludeArchived: *includeArchived,
				Limit:           *limit,
				Offset:          *offset,
			},
		)
		if err != nil {
			return err
		}

		return printMilestones(stdout, milestones)
	})
}

func executeMilestoneShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("milestone show", stderr)

	milestoneID, parsed, err := parsePlanningEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		milestone, err := application.Planning().GetMilestone(
			ctx,
			milestoneID,
		)
		if err != nil {
			return err
		}

		return printMilestone(stdout, milestone)
	})
}

func executeMilestoneUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("milestone update", stderr)

	revision := fs.Int64("revision", 0, "Expected current revision (required)")
	title := fs.String("title", "", "Updated title")
	description := fs.String("description", "", "Updated description")
	targetAtValue := fs.String("target-at", "", "New target date: RFC3339 or YYYY-MM-DD")
	clearTargetAt := fs.Bool("clear-target-at", false, "Remove the existing target date")
	sequence := fs.Int("sequence", 0, "New Project sequence")

	milestoneID, parsed, err := parsePlanningEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requirePlanningRevision(fs, *revision); err != nil {
		return err
	}
	if planningFlagWasSet(fs, "target-at") && *clearTargetAt {
		return errors.New("--target-at and --clear-target-at cannot be used together")
	}

	newTargetAt, err := parsePlanningDate(*targetAtValue)
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		service := application.Planning()

		current, err := service.GetMilestone(ctx, milestoneID)
		if err != nil {
			return err
		}

		if current.Revision() != *revision {
			return fmt.Errorf(
				"milestone revision conflict: expected %d, actual %d",
				*revision,
				current.Revision(),
			)
		}

		updatedTitle := current.Title()
		if planningFlagWasSet(fs, "title") {
			updatedTitle = *title
		}

		updatedDescription := current.Description()
		if planningFlagWasSet(fs, "description") {
			updatedDescription = *description
		}

		updatedSequence := current.Sequence()
		if planningFlagWasSet(fs, "sequence") {
			updatedSequence = *sequence
		}

		updatedTargetAt := current.TargetAt()
		if planningFlagWasSet(fs, "target-at") {
			updatedTargetAt = newTargetAt
		}
		if *clearTargetAt {
			updatedTargetAt = nil
		}

		milestone, err := service.UpdateMilestone(
			ctx,
			projectmodule.UpdateMilestoneCommand{
				MilestoneID:      milestoneID,
				ExpectedRevision: *revision,
				Title:            updatedTitle,
				Description:      updatedDescription,
				TargetAt:         updatedTargetAt,
				Sequence:         updatedSequence,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Milestone updated successfully."); err != nil {
			return err
		}

		return printMilestone(stdout, milestone)
	})
}

func executeMilestoneStatus(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newPlanningFlagSet("milestone status", stderr)

	revision := fs.Int64("revision", 0, "Expected current revision (required)")
	to := fs.String("to", "", "New status (required)")

	milestoneID, parsed, err := parsePlanningEntityFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if err := requirePlanningRevision(fs, *revision); err != nil {
		return err
	}
	if *to == "" {
		return errors.New("--to is required")
	}

	status := projectmodule.MilestoneStatus(*to)
	if !status.IsValid() {
		return fmt.Errorf("invalid milestone status %q", *to)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		milestone, err := application.Planning().ChangeMilestoneStatus(
			ctx,
			projectmodule.ChangeMilestoneStatusCommand{
				MilestoneID:      milestoneID,
				ExpectedRevision: *revision,
				Status:           status,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Milestone status updated successfully."); err != nil {
			return err
		}

		return printMilestone(stdout, milestone)
	})
}

func executeMilestoneArchive(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeMilestoneArchiveAction(
		args,
		options,
		stdout,
		stderr,
		false,
	)
}

func executeMilestoneRestore(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeMilestoneArchiveAction(
		args,
		options,
		stdout,
		stderr,
		true,
	)
}

func executeMilestoneArchiveAction(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
	restore bool,
) error {
	name := "milestone archive"
	if restore {
		name = "milestone restore"
	}

	fs := newPlanningFlagSet(name, stderr)
	revision := fs.Int64("revision", 0, "Expected current revision (required)")

	milestoneID, parsed, err := parsePlanningEntityFlags(fs, args)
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

		var milestone *projectmodule.Milestone
		var err error

		if restore {
			milestone, err = service.RestoreMilestone(
				ctx,
				projectmodule.RestoreMilestoneCommand{
					MilestoneID:      milestoneID,
					ExpectedRevision: *revision,
				},
			)
		} else {
			milestone, err = service.ArchiveMilestone(
				ctx,
				projectmodule.ArchiveMilestoneCommand{
					MilestoneID:      milestoneID,
					ExpectedRevision: *revision,
				},
			)
		}

		if err != nil {
			return err
		}

		message := "Milestone archived successfully."
		if restore {
			message = "Milestone restored successfully."
		}

		if _, err := fmt.Fprintln(stdout, message); err != nil {
			return err
		}

		return printMilestone(stdout, milestone)
	})
}

func printMilestoneHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Milestone Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  milestone create --project-id ID --title TITLE --sequence N [options]")
	fmt.Fprintln(output, "  milestone list --project-id ID [--include-archived --limit N --offset N]")
	fmt.Fprintln(output, "  milestone show ID")
	fmt.Fprintln(output, "  milestone update ID --revision N [options]")
	fmt.Fprintln(output, "  milestone status ID --revision N --to STATUS")
	fmt.Fprintln(output, "  milestone archive ID --revision N")
	fmt.Fprintln(output, "  milestone restore ID --revision N")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Milestone statuses:")
	fmt.Fprintln(output, "  planned, in_progress, completed, missed, cancelled")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Date formats:")
	fmt.Fprintln(output, "  RFC3339 timestamp or YYYY-MM-DD")
	fmt.Fprintln(output, "  Example: 2027-01-15T18:00:00Z")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Update options:")
	fmt.Fprintln(output, "  --title TEXT")
	fmt.Fprintln(output, "  --description TEXT")
	fmt.Fprintln(output, "  --target-at DATE")
	fmt.Fprintln(output, "  --clear-target-at")
	fmt.Fprintln(output, "  --sequence N")
}
