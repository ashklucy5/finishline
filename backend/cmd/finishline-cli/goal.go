package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	goalsmodule "github.com/ashklucy5/finishline/backend/internal/features/goals"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeGoal(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printGoalHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeGoalCreate(args[1:], options, stdout, stderr)
	case "list":
		return executeGoalList(args[1:], options, stdout, stderr)
	case "show":
		return executeGoalShow(args[1:], options, stdout)
	case "update":
		return executeGoalUpdate(args[1:], options, stdout, stderr)
	case "status":
		return executeGoalStatus(args[1:], options, stdout, stderr)
	case "archive":
		return executeGoalArchiveAction("archive", args[1:], options, stdout, stderr)
	case "restore":
		return executeGoalArchiveAction("restore", args[1:], options, stdout, stderr)
	case "help", "--help", "-h":
		printGoalHelp(stdout)
		return nil
	default:
		return fmt.Errorf("unknown goal command %q", args[0])
	}
}

func executeGoalCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalFlagSet("goal create", stderr)

	areaIDValue := fs.String(
		"area-id",
		"",
		"Owning life area UUID (required)",
	)
	title := fs.String(
		"title",
		"",
		"Goal title (required)",
	)
	outcome := fs.String(
		"outcome",
		"",
		"Desired outcome",
	)
	successCriteria := fs.String(
		"success-criteria",
		"",
		"Definition of success",
	)
	targetDateValue := fs.String(
		"target-date",
		"",
		"Target date in YYYY-MM-DD format",
	)
	priorityValue := fs.Int(
		"priority",
		3,
		"Priority from 1 (highest) to 5 (lowest); default 3",
	)

	parsed, err := parseGoalFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"goal create does not accept positional arguments",
		)
	}

	if *areaIDValue == "" {
		return errors.New("--area-id is required")
	}

	areaID, err := id.Parse(*areaIDValue)
	if err != nil {
		return fmt.Errorf("invalid life area ID: %w", err)
	}

	priority, err := parseGoalPriority(*priorityValue)
	if err != nil {
		return err
	}

	targetDate, err := parseGoalDate(*targetDateValue)
	if err != nil {
		return fmt.Errorf("target date: %w", err)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			goal, err := application.Goals().CreateGoal(
				ctx,
				goalsmodule.CreateGoalCommand{
					AreaID:          areaID,
					Title:           *title,
					Outcome:         *outcome,
					SuccessCriteria: *successCriteria,
					TargetDate:      targetDate,
					Priority:        priority,
				},
			)
			if err != nil {
				return err
			}

			if _, err := fmt.Fprintln(
				stdout,
				"Goal created successfully.",
			); err != nil {
				return err
			}

			return printGoal(stdout, goal)
		},
	)
}

func executeGoalList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalFlagSet("goal list", stderr)

	areaIDValue := fs.String(
		"area-id",
		"",
		"Filter by owning life area UUID",
	)
	statusValue := fs.String(
		"status",
		"",
		"Filter by status: draft, active, paused, completed or cancelled",
	)
	priorityValue := fs.Int(
		"priority",
		0,
		"Filter by priority (1-5)",
	)
	includeArchived := fs.Bool(
		"include-archived",
		false,
		"Include archived goals",
	)
	limit := fs.Int(
		"limit",
		50,
		"Maximum number of results",
	)
	offset := fs.Int(
		"offset",
		0,
		"Result offset",
	)

	parsed, err := parseGoalFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"goal list does not accept positional arguments",
		)
	}

	var areaID *id.UUID

	if goalFlagWasSet(fs, "area-id") {
		if *areaIDValue == "" {
			return errors.New("--area-id cannot be empty")
		}

		parsedID, err := id.Parse(*areaIDValue)
		if err != nil {
			return fmt.Errorf("invalid life area ID: %w", err)
		}

		areaID = &parsedID
	}

	var status *goalsmodule.GoalStatus

	if *statusValue != "" {
		parsedStatus := goalsmodule.GoalStatus(*statusValue)

		if !parsedStatus.IsValid() {
			return fmt.Errorf(
				"invalid goal status %q",
				*statusValue,
			)
		}

		status = &parsedStatus
	}

	var priority *goalsmodule.GoalPriority

	if goalFlagWasSet(fs, "priority") {
		parsedPriority, err := parseGoalPriority(*priorityValue)
		if err != nil {
			return err
		}

		priority = &parsedPriority
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			goals, err := application.Goals().ListGoals(
				ctx,
				goalsmodule.ListGoalsQuery{
					AreaID:          areaID,
					Status:          status,
					Priority:        priority,
					IncludeArchived: *includeArchived,
					Limit:           *limit,
					Offset:          *offset,
				},
			)
			if err != nil {
				return err
			}

			return printGoalList(stdout, goals)
		},
	)
}

func executeGoalShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
) error {
	if len(args) != 1 {
		return errors.New(
			"usage: finishline goal show <goal-id>",
		)
	}

	goalID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			goal, err := application.Goals().GetGoal(ctx, goalID)
			if err != nil {
				return err
			}

			return printGoal(stdout, goal)
		},
	)
}

func executeGoalUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return errors.New(
			"usage: finishline goal update <goal-id> --revision N [options]",
		)
	}

	goalID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}

	fs := newGoalFlagSet("goal update", stderr)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current goal revision (required)",
	)
	areaIDValue := fs.String(
		"area-id",
		"",
		"New owning life area UUID",
	)
	title := fs.String(
		"title",
		"",
		"New goal title",
	)
	outcome := fs.String(
		"outcome",
		"",
		"New desired outcome",
	)
	successCriteria := fs.String(
		"success-criteria",
		"",
		"New success criteria",
	)
	priorityValue := fs.Int(
		"priority",
		0,
		"New priority (1-5)",
	)
	targetDateValue := fs.String(
		"target-date",
		"",
		"New target date (YYYY-MM-DD)",
	)
	clearTargetDate := fs.Bool(
		"clear-target-date",
		false,
		"Remove the target date",
	)

	parsed, err := parseGoalFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	if *revision < 1 {
		return errors.New("--revision must be positive")
	}

	if *clearTargetDate && goalFlagWasSet(fs, "target-date") {
		return errors.New(
			"cannot combine --target-date and --clear-target-date",
		)
	}

	if !goalFlagWasSet(fs, "area-id") &&
		!goalFlagWasSet(fs, "title") &&
		!goalFlagWasSet(fs, "outcome") &&
		!goalFlagWasSet(fs, "success-criteria") &&
		!goalFlagWasSet(fs, "priority") &&
		!goalFlagWasSet(fs, "target-date") &&
		!*clearTargetDate {
		return errors.New("provide at least one field to update")
	}

	var requestedAreaID *id.UUID

	if goalFlagWasSet(fs, "area-id") {
		if *areaIDValue == "" {
			return errors.New("--area-id cannot be empty")
		}

		parsedID, err := id.Parse(*areaIDValue)
		if err != nil {
			return fmt.Errorf("invalid life area ID: %w", err)
		}

		requestedAreaID = &parsedID
	}

	var requestedPriority *goalsmodule.GoalPriority

	if goalFlagWasSet(fs, "priority") {
		parsedPriority, err := parseGoalPriority(*priorityValue)
		if err != nil {
			return err
		}

		requestedPriority = &parsedPriority
	}

	var requestedTargetDate *time.Time

	if goalFlagWasSet(fs, "target-date") {
		requestedTargetDate, err = parseGoalDate(*targetDateValue)
		if err != nil {
			return fmt.Errorf("target date: %w", err)
		}
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			service := application.Goals()

			current, err := service.GetGoal(ctx, goalID)
			if err != nil {
				return err
			}

			if current.Revision() != *revision {
				return fmt.Errorf(
					"revision conflict: expected %d, actual %d",
					*revision,
					current.Revision(),
				)
			}

			nextAreaID := current.AreaID()
			if requestedAreaID != nil {
				nextAreaID = *requestedAreaID
			}

			nextTitle := current.Title()
			if goalFlagWasSet(fs, "title") {
				nextTitle = *title
			}

			nextOutcome := current.Outcome()
			if goalFlagWasSet(fs, "outcome") {
				nextOutcome = *outcome
			}

			nextSuccessCriteria := current.SuccessCriteria()
			if goalFlagWasSet(fs, "success-criteria") {
				nextSuccessCriteria = *successCriteria
			}

			nextPriority := current.Priority()
			if requestedPriority != nil {
				nextPriority = *requestedPriority
			}

			nextTargetDate := current.TargetDate()
			if *clearTargetDate {
				nextTargetDate = nil
			} else if goalFlagWasSet(fs, "target-date") {
				nextTargetDate = requestedTargetDate
			}

			updated, err := service.UpdateGoal(
				ctx,
				goalsmodule.UpdateGoalCommand{
					GoalID:           goalID,
					ExpectedRevision: *revision,
					AreaID:           nextAreaID,
					Title:            nextTitle,
					Outcome:          nextOutcome,
					SuccessCriteria:  nextSuccessCriteria,
					TargetDate:       nextTargetDate,
					Priority:         nextPriority,
				},
			)
			if err != nil {
				return err
			}

			if _, err := fmt.Fprintln(
				stdout,
				"Goal updated successfully.",
			); err != nil {
				return err
			}

			return printGoal(stdout, updated)
		},
	)
}

func executeGoalStatus(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return errors.New(
			"usage: finishline goal status <goal-id> --revision N --to STATUS",
		)
	}

	goalID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}

	fs := newGoalFlagSet("goal status", stderr)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current goal revision (required)",
	)
	nextStatusValue := fs.String(
		"to",
		"",
		"Target goal status",
	)

	parsed, err := parseGoalFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	if *revision < 1 {
		return errors.New("--revision must be positive")
	}

	nextStatus := goalsmodule.GoalStatus(*nextStatusValue)
	if !nextStatus.IsValid() {
		return fmt.Errorf(
			"invalid target goal status %q",
			*nextStatusValue,
		)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			goal, err := application.Goals().ChangeGoalStatus(
				ctx,
				goalsmodule.ChangeGoalStatusCommand{
					GoalID:           goalID,
					ExpectedRevision: *revision,
					Status:           nextStatus,
				},
			)
			if err != nil {
				return err
			}

			if _, err := fmt.Fprintln(
				stdout,
				"Goal status updated successfully.",
			); err != nil {
				return err
			}

			return printGoal(stdout, goal)
		},
	)
}

func executeGoalArchiveAction(
	action string,
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return fmt.Errorf(
			"usage: finishline goal %s <goal-id> --revision N",
			action,
		)
	}

	goalID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}

	fs := newGoalFlagSet("goal "+action, stderr)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current goal revision (required)",
	)

	parsed, err := parseGoalFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	if *revision < 1 {
		return errors.New("--revision must be positive")
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			service := application.Goals()

			var (
				goal *goalsmodule.Goal
				err  error
			)

			if action == "archive" {
				goal, err = service.ArchiveGoal(
					ctx,
					goalsmodule.ArchiveGoalCommand{
						GoalID:           goalID,
						ExpectedRevision: *revision,
					},
				)
			} else {
				goal, err = service.RestoreGoal(
					ctx,
					goalsmodule.RestoreGoalCommand{
						GoalID:           goalID,
						ExpectedRevision: *revision,
					},
				)
			}

			if err != nil {
				return err
			}

			verb := "archived"
			if action == "restore" {
				verb = "restored"
			}

			if _, err := fmt.Fprintf(
				stdout,
				"Goal %s successfully.\n",
				verb,
			); err != nil {
				return err
			}

			return printGoal(stdout, goal)
		},
	)
}

func newGoalFlagSet(
	name string,
	output io.Writer,
) *flag.FlagSet {
	fs := flag.NewFlagSet(
		name,
		flag.ContinueOnError,
	)

	fs.SetOutput(output)

	fs.Usage = func() {
		fmt.Fprintf(
			output,
			"Usage: finishline %s [options]\n\nOptions:\n",
			name,
		)
		fs.PrintDefaults()
	}

	return fs
}

func parseGoalFlags(
	fs *flag.FlagSet,
	args []string,
) (bool, error) {
	err := fs.Parse(args)

	if errors.Is(err, flag.ErrHelp) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func goalFlagWasSet(
	fs *flag.FlagSet,
	name string,
) bool {
	found := false

	fs.Visit(func(current *flag.Flag) {
		if current.Name == name {
			found = true
		}
	})

	return found
}

func parseGoalDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(
		"2006-01-02",
		value,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"expected YYYY-MM-DD: %w",
			err,
		)
	}

	return &parsed, nil
}

func parseGoalPriority(
	value int,
) (goalsmodule.GoalPriority, error) {
	priority := goalsmodule.GoalPriority(value)

	if !priority.IsValid() {
		return 0, fmt.Errorf(
			"priority must be between 1 and 5; got %d",
			value,
		)
	}

	return priority, nil
}

func printGoalList(
	output io.Writer,
	goals []*goalsmodule.Goal,
) error {
	if len(goals) == 0 {
		_, err := fmt.Fprintln(output, "No goals found.")
		return err
	}

	writer := tabwriter.NewWriter(
		output,
		0,
		4,
		2,
		' ',
		0,
	)

	if _, err := fmt.Fprintln(
		writer,
		"ID\tAREA ID\tSTATUS\tPRIORITY\tTITLE\tTARGET DATE\tREVISION",
	); err != nil {
		return err
	}

	for _, goal := range goals {
		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
			goal.ID().String(),
			goal.AreaID().String(),
			goal.Status(),
			goal.Priority().String(),
			goal.Title(),
			formatGoalDate(goal.TargetDate()),
			goal.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printGoal(
	output io.Writer,
	goal *goalsmodule.Goal,
) error {
	if goal == nil {
		return errors.New("cannot print nil goal")
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:               %s\n"+
			"Life area ID:     %s\n"+
			"Title:            %s\n"+
			"Outcome:          %s\n"+
			"Success criteria: %s\n"+
			"Status:           %s\n"+
			"Priority:         %s\n"+
			"Target date:      %s\n"+
			"Revision:         %d\n"+
			"Created:          %s\n"+
			"Updated:          %s\n"+
			"Archived:         %t\n\n",
		goal.ID().String(),
		goal.AreaID().String(),
		goal.Title(),
		goal.Outcome(),
		goal.SuccessCriteria(),
		goal.Status(),
		goal.Priority().String(),
		formatGoalDate(goal.TargetDate()),
		goal.Revision(),
		goal.CreatedAt().Format(time.RFC3339),
		goal.UpdatedAt().Format(time.RFC3339),
		goal.IsArchived(),
	)

	return err
}

func formatGoalDate(value *time.Time) string {
	if value == nil {
		return "-"
	}

	return value.Format("2006-01-02")
}

func printGoalHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Goal Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  goal create --area-id ID --title TITLE [options]")
	fmt.Fprintln(output, "  goal list [options]")
	fmt.Fprintln(output, "  goal show ID")
	fmt.Fprintln(output, "  goal update ID --revision N [options]")
	fmt.Fprintln(output, "  goal status ID --revision N --to STATUS")
	fmt.Fprintln(output, "  goal archive ID --revision N")
	fmt.Fprintln(output, "  goal restore ID --revision N")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Goal statuses:")
	fmt.Fprintln(output, "  draft, active, paused, completed, cancelled")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Priorities:")
	fmt.Fprintln(output, "  1 (highest) through 5 (lowest)")
}
