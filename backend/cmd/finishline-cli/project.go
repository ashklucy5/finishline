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
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeProject(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printProjectHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeProjectCreate(
			args[1:], options, stdout, stderr,
		)

	case "list":
		return executeProjectList(
			args[1:], options, stdout, stderr,
		)

	case "show":
		return executeProjectShow(
			args[1:], options, stdout, stderr,
		)

	case "update":
		return executeProjectUpdate(
			args[1:], options, stdout, stderr,
		)

	case "status":
		return executeProjectStatus(
			args[1:], options, stdout, stderr,
		)

	case "archive":
		return executeProjectArchive(
			args[1:], options, stdout, stderr,
		)

	case "restore":
		return executeProjectRestore(
			args[1:], options, stdout, stderr,
		)

	case "help", "--help", "-h":
		printProjectHelp(stdout)
		return nil

	default:
		return fmt.Errorf(
			"unknown project command %q",
			args[0],
		)
	}
}

func executeProjectCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newProjectFlagSet(
		"project create",
		stderr,
	)

	title := fs.String(
		"title",
		"",
		"Project title (required)",
	)

	description := fs.String(
		"description",
		"",
		"Project description",
	)

	priorityValue := fs.Int(
		"priority",
		3,
		"Priority from 1 (highest) to 5 (lowest)",
	)

	startDateValue := fs.String(
		"start-date",
		"",
		"Start date in YYYY-MM-DD format",
	)

	targetDateValue := fs.String(
		"target-date",
		"",
		"Target date in YYYY-MM-DD format",
	)

	timezone := fs.String(
		"timezone",
		"UTC",
		"IANA timezone name",
	)

	parsed, err := parseProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"project create does not accept positional arguments",
		)
	}

	priority, err := parseProjectPriority(*priorityValue)
	if err != nil {
		return err
	}

	startDate, err := parseProjectDate(*startDateValue)
	if err != nil {
		return fmt.Errorf("start date: %w", err)
	}

	targetDate, err := parseProjectDate(*targetDateValue)
	if err != nil {
		return fmt.Errorf("target date: %w", err)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			project, err := application.Projects().CreateProject(
				ctx,
				projectmodule.CreateProjectCommand{
					Title:       *title,
					Description: *description,
					Priority:    priority,
					StartDate:   startDate,
					TargetDate:  targetDate,
					Timezone:    *timezone,
				},
			)
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Project created successfully.")
			return printProject(stdout, project)
		},
	)
}

func executeProjectList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newProjectFlagSet(
		"project list",
		stderr,
	)

	statusValue := fs.String(
		"status",
		"",
		"Filter by project status",
	)

	priorityValue := fs.Int(
		"priority",
		0,
		"Filter by priority (1-5)",
	)

	includeArchived := fs.Bool(
		"include-archived",
		false,
		"Include archived projects",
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

	parsed, err := parseProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"project list does not accept positional arguments",
		)
	}

	var status *projectmodule.Status

	if *statusValue != "" {
		parsedStatus := projectmodule.Status(*statusValue)

		if !parsedStatus.IsValid() {
			return fmt.Errorf(
				"invalid project status %q",
				*statusValue,
			)
		}

		status = &parsedStatus
	}

	var priority *projectmodule.Priority

	if flagWasSet(fs, "priority") {
		parsedPriority, err := parseProjectPriority(
			*priorityValue,
		)
		if err != nil {
			return err
		}

		priority = &parsedPriority
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			projects, err := application.Projects().ListProjects(
				ctx,
				projectmodule.ListProjectsQuery{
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

			return printProjectList(stdout, projects)
		},
	)
}

func executeProjectShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	_ io.Writer,
) error {
	if len(args) != 1 {
		return errors.New(
			"usage: finishline project show <project-id>",
		)
	}

	projectID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf(
			"invalid project ID: %w",
			err,
		)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			project, err := application.Projects().GetProject(
				ctx,
				projectID,
			)
			if err != nil {
				return err
			}

			return printProject(stdout, project)
		},
	)
}

func executeProjectUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return errors.New(
			"usage: finishline project update <project-id> --revision N [options]",
		)
	}

	projectID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf(
			"invalid project ID: %w",
			err,
		)
	}

	fs := newProjectFlagSet(
		"project update",
		stderr,
	)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current project revision (required)",
	)

	title := fs.String(
		"title",
		"",
		"New project title",
	)

	description := fs.String(
		"description",
		"",
		"New project description",
	)

	priorityValue := fs.Int(
		"priority",
		0,
		"New priority (1-5)",
	)

	startDateValue := fs.String(
		"start-date",
		"",
		"New start date (YYYY-MM-DD)",
	)

	targetDateValue := fs.String(
		"target-date",
		"",
		"New target date (YYYY-MM-DD)",
	)

	clearStartDate := fs.Bool(
		"clear-start-date",
		false,
		"Remove the start date",
	)

	clearTargetDate := fs.Bool(
		"clear-target-date",
		false,
		"Remove the target date",
	)

	timezone := fs.String(
		"timezone",
		"",
		"New IANA timezone",
	)

	parsed, err := parseProjectFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"unexpected positional arguments",
		)
	}

	if *revision < 1 {
		return errors.New(
			"--revision must be provided and greater than zero",
		)
	}

	if *clearStartDate && *startDateValue != "" {
		return errors.New(
			"cannot combine --start-date and --clear-start-date",
		)
	}

	if *clearTargetDate && *targetDateValue != "" {
		return errors.New(
			"cannot combine --target-date and --clear-target-date",
		)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			service := application.Projects()

			current, err := service.GetProject(
				ctx,
				projectID,
			)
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

			nextTitle := current.Title()
			if flagWasSet(fs, "title") {
				nextTitle = *title
			}

			nextDescription := current.Description()
			if flagWasSet(fs, "description") {
				nextDescription = *description
			}

			nextPriority := current.Priority()
			if flagWasSet(fs, "priority") {
				nextPriority, err = parseProjectPriority(
					*priorityValue,
				)
				if err != nil {
					return err
				}
			}

			nextTimezone := current.Timezone()
			if flagWasSet(fs, "timezone") {
				nextTimezone = *timezone
			}

			nextStartDate := current.StartDate()

			if *clearStartDate {
				nextStartDate = nil
			} else if flagWasSet(fs, "start-date") {
				nextStartDate, err = parseProjectDate(
					*startDateValue,
				)
				if err != nil {
					return fmt.Errorf(
						"start date: %w",
						err,
					)
				}
			}

			nextTargetDate := current.TargetDate()

			if *clearTargetDate {
				nextTargetDate = nil
			} else if flagWasSet(fs, "target-date") {
				nextTargetDate, err = parseProjectDate(
					*targetDateValue,
				)
				if err != nil {
					return fmt.Errorf(
						"target date: %w",
						err,
					)
				}
			}

			updated, err := service.UpdateProject(
				ctx,
				projectmodule.UpdateProjectCommand{
					ProjectID:        projectID,
					ExpectedRevision: *revision,
					Title:            nextTitle,
					Description:      nextDescription,
					Priority:         nextPriority,
					StartDate:        nextStartDate,
					TargetDate:       nextTargetDate,
					Timezone:         nextTimezone,
				},
			)
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Project updated successfully.")
			return printProject(stdout, updated)
		},
	)
}

func executeProjectStatus(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return errors.New(
			"usage: finishline project status <project-id> --revision N --to STATUS",
		)
	}

	projectID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf(
			"invalid project ID: %w",
			err,
		)
	}

	fs := newProjectFlagSet(
		"project status",
		stderr,
	)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current project revision (required)",
	)

	nextStatusValue := fs.String(
		"to",
		"",
		"Target status",
	)

	parsed, err := parseProjectFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"unexpected positional arguments",
		)
	}

	if *revision < 1 {
		return errors.New("--revision must be positive")
	}

	nextStatus := projectmodule.Status(*nextStatusValue)
	if !nextStatus.IsValid() {
		return fmt.Errorf(
			"invalid target status %q",
			*nextStatusValue,
		)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			project, err := application.Projects().ChangeProjectStatus(
				ctx,
				projectmodule.ChangeProjectStatusCommand{
					ProjectID:        projectID,
					ExpectedRevision: *revision,
					Status:           nextStatus,
				},
			)
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Project status updated.")
			return printProject(stdout, project)
		},
	)
}

func executeProjectArchive(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeProjectArchiveAction(
		"archive",
		args,
		options,
		stdout,
		stderr,
	)
}

func executeProjectRestore(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	return executeProjectArchiveAction(
		"restore",
		args,
		options,
		stdout,
		stderr,
	)
}

func executeProjectArchiveAction(
	action string,
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return fmt.Errorf(
			"usage: finishline project %s <project-id> --revision N",
			action,
		)
	}

	projectID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf(
			"invalid project ID: %w",
			err,
		)
	}

	fs := newProjectFlagSet(
		"project "+action,
		stderr,
	)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current project revision (required)",
	)

	parsed, err := parseProjectFlags(fs, args[1:])
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"unexpected positional arguments",
		)
	}

	if *revision < 1 {
		return errors.New("--revision must be positive")
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			service := application.Projects()

			var project *projectmodule.Project

			if action == "archive" {
				project, err = service.ArchiveProject(
					ctx,
					projectmodule.ArchiveProjectCommand{
						ProjectID:        projectID,
						ExpectedRevision: *revision,
					},
				)
			} else {
				project, err = service.RestoreProject(
					ctx,
					projectmodule.RestoreProjectCommand{
						ProjectID:        projectID,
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
				"Project %s successfully.\n",
				verb,
			); err != nil {
				return err
			}

			return printProject(stdout, project)
		},
	)
}

func newProjectFlagSet(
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

func parseProjectFlags(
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

func flagWasSet(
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

func parseProjectID(value string) (id.UUID, error) {
	parsed, err := id.Parse(value)
	if err != nil {
		return id.UUID{}, fmt.Errorf(
			"invalid project ID: %w",
			err,
		)
	}

	return parsed, nil
}

func parseProjectDate(value string) (*time.Time, error) {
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

func parseProjectPriority(
	value int,
) (projectmodule.Priority, error) {
	priority := projectmodule.Priority(value)

	if !priority.IsValid() {
		return 0, fmt.Errorf(
			"priority must be between 1 and 5; got %d",
			value,
		)
	}

	return priority, nil
}

func printProjectList(
	output io.Writer,
	projects []*projectmodule.Project,
) error {
	if len(projects) == 0 {
		_, err := fmt.Fprintln(
			output,
			"No projects found.",
		)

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
		"ID\tSTATUS\tPRIORITY\tTITLE\tTARGET DATE\tREVISION",
	); err != nil {
		return err
	}

	for _, project := range projects {
		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%s\t%d\n",
			project.ID().String(),
			project.Status(),
			project.Priority().String(),
			project.Title(),
			formatProjectDate(project.TargetDate()),
			project.Revision(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printProject(
	output io.Writer,
	project *projectmodule.Project,
) error {
	if project == nil {
		return errors.New("cannot print nil project")
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:          %s\n"+
			"Title:       %s\n"+
			"Description: %s\n"+
			"Status:      %s\n"+
			"Priority:    %s\n"+
			"Start date:  %s\n"+
			"Target date: %s\n"+
			"Timezone:    %s\n"+
			"Revision:    %d\n"+
			"Created:     %s\n"+
			"Updated:     %s\n"+
			"Archived:    %t\n\n",
		project.ID().String(),
		project.Title(),
		project.Description(),
		project.Status(),
		project.Priority().String(),
		formatProjectDate(project.StartDate()),
		formatProjectDate(project.TargetDate()),
		project.Timezone(),
		project.Revision(),
		project.CreatedAt().Format(time.RFC3339),
		project.UpdatedAt().Format(time.RFC3339),
		project.IsArchived(),
	)

	return err
}

func formatProjectDate(value *time.Time) string {
	if value == nil {
		return "-"
	}

	return value.Format("2006-01-02")
}

func printProjectHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Project Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  project create --title TITLE [options]")
	fmt.Fprintln(output, "  project list [options]")
	fmt.Fprintln(output, "  project show ID")
	fmt.Fprintln(output, "  project update ID --revision N [options]")
	fmt.Fprintln(output, "  project status ID --revision N --to STATUS")
	fmt.Fprintln(output, "  project archive ID --revision N")
	fmt.Fprintln(output, "  project restore ID --revision N")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Project statuses:")
	fmt.Fprintln(output, "  planning, active, on_hold, completed, cancelled")
}
