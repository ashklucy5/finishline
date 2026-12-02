package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"

	"github.com/ashklucy5/finishline/backend/internal/app"
	projectmodule "github.com/ashklucy5/finishline/backend/internal/features/projects"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeGoalProject(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printGoalProjectHelp(stdout)
		return nil
	}

	switch args[0] {
	case "link":
		return executeGoalProjectLink(args[1:], options, stdout, stderr)

	case "unlink":
		return executeGoalProjectUnlink(args[1:], options, stdout, stderr)

	case "set-weight":
		return executeGoalProjectSetWeight(args[1:], options, stdout, stderr)

	case "list-by-goal":
		return executeGoalProjectListByGoal(args[1:], options, stdout, stderr)

	case "list-by-project":
		return executeGoalProjectListByProject(args[1:], options, stdout, stderr)

	case "help", "--help", "-h":
		printGoalProjectHelp(stdout)
		return nil

	default:
		return fmt.Errorf("unknown goal-project command %q", args[0])
	}
}

func executeGoalProjectLink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalProjectFlagSet("goal-project link", stderr)

	goalIDValue := fs.String("goal-id", "", "Goal UUID (required)")
	projectIDValue := fs.String("project-id", "", "Project UUID (required)")
	weight := fs.Float64("weight", 1.0, "Contribution weight; default 1.0")

	parsed, err := parseGoalProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-project link does not accept positional arguments")
	}
	if *goalIDValue == "" {
		return errors.New("--goal-id is required")
	}
	if *projectIDValue == "" {
		return errors.New("--project-id is required")
	}

	goalID, err := id.Parse(*goalIDValue)
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}
	projectID, err := id.Parse(*projectIDValue)
	if err != nil {
		return fmt.Errorf("invalid project ID: %w", err)
	}

	var contributionWeight *float64
	if goalProjectFlagWasSet(fs, "weight") {
		contributionWeight = weight
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		link, err := application.GoalProjects().LinkProjectToGoal(
			ctx,
			projectmodule.LinkProjectToGoalCommand{
				GoalID:             goalID,
				ProjectID:          projectID,
				ContributionWeight: contributionWeight,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Project linked to Goal successfully."); err != nil {
			return err
		}

		return printGoalProjectLink(stdout, link)
	})
}

func executeGoalProjectUnlink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalProjectFlagSet("goal-project unlink", stderr)

	goalIDValue := fs.String("goal-id", "", "Goal UUID (required)")
	projectIDValue := fs.String("project-id", "", "Project UUID (required)")

	parsed, err := parseGoalProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-project unlink does not accept positional arguments")
	}
	if *goalIDValue == "" {
		return errors.New("--goal-id is required")
	}
	if *projectIDValue == "" {
		return errors.New("--project-id is required")
	}

	goalID, err := id.Parse(*goalIDValue)
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}
	projectID, err := id.Parse(*projectIDValue)
	if err != nil {
		return fmt.Errorf("invalid project ID: %w", err)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		err := application.GoalProjects().UnlinkProjectFromGoal(
			ctx,
			projectmodule.UnlinkProjectFromGoalCommand{
				GoalID:    goalID,
				ProjectID: projectID,
			},
		)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintln(stdout, "Project unlinked from Goal successfully.")
		return err
	})
}

func executeGoalProjectSetWeight(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalProjectFlagSet("goal-project set-weight", stderr)

	goalIDValue := fs.String("goal-id", "", "Goal UUID (required)")
	projectIDValue := fs.String("project-id", "", "Project UUID (required)")
	expectedWeight := fs.Float64("expected-weight", 0, "Currently stored contribution weight (required)")
	newWeight := fs.Float64("weight", 0, "New contribution weight (required)")

	parsed, err := parseGoalProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-project set-weight does not accept positional arguments")
	}
	if *goalIDValue == "" {
		return errors.New("--goal-id is required")
	}
	if *projectIDValue == "" {
		return errors.New("--project-id is required")
	}
	if !goalProjectFlagWasSet(fs, "expected-weight") {
		return errors.New("--expected-weight is required")
	}
	if !goalProjectFlagWasSet(fs, "weight") {
		return errors.New("--weight is required")
	}

	goalID, err := id.Parse(*goalIDValue)
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}
	projectID, err := id.Parse(*projectIDValue)
	if err != nil {
		return fmt.Errorf("invalid project ID: %w", err)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		link, err := application.GoalProjects().UpdateContributionWeight(
			ctx,
			projectmodule.UpdateGoalProjectWeightCommand{
				GoalID:                     goalID,
				ProjectID:                  projectID,
				ExpectedContributionWeight: *expectedWeight,
				ContributionWeight:         *newWeight,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Contribution weight updated successfully."); err != nil {
			return err
		}

		return printGoalProjectLink(stdout, link)
	})
}

func executeGoalProjectListByGoal(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalProjectFlagSet("goal-project list-by-goal", stderr)

	goalIDValue := fs.String("goal-id", "", "Goal UUID (required)")
	limit := fs.Int("limit", 50, "Maximum number of results (1-200)")
	offset := fs.Int("offset", 0, "Result offset")

	parsed, err := parseGoalProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-project list-by-goal does not accept positional arguments")
	}
	if *goalIDValue == "" {
		return errors.New("--goal-id is required")
	}

	goalID, err := id.Parse(*goalIDValue)
	if err != nil {
		return fmt.Errorf("invalid goal ID: %w", err)
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		links, err := application.GoalProjects().ListGoalProjectLinksByGoal(
			ctx,
			projectmodule.ListGoalProjectLinksByGoalQuery{
				GoalID: goalID,
				Limit:  *limit,
				Offset: *offset,
			},
		)
		if err != nil {
			return err
		}

		return printGoalProjectLinks(stdout, links)
	})
}

func executeGoalProjectListByProject(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newGoalProjectFlagSet("goal-project list-by-project", stderr)

	projectIDValue := fs.String("project-id", "", "Project UUID (required)")
	limit := fs.Int("limit", 50, "Maximum number of results (1-200)")
	offset := fs.Int("offset", 0, "Result offset")

	parsed, err := parseGoalProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("goal-project list-by-project does not accept positional arguments")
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
		links, err := application.GoalProjects().ListGoalProjectLinksByProject(
			ctx,
			projectmodule.ListGoalProjectLinksByProjectQuery{
				ProjectID: projectID,
				Limit:     *limit,
				Offset:    *offset,
			},
		)
		if err != nil {
			return err
		}

		return printGoalProjectLinks(stdout, links)
	})
}

func newGoalProjectFlagSet(name string, output io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)
	fs.Usage = func() {
		fmt.Fprintf(output, "Usage: finishline %s [options]\n\nOptions:\n", name)
		fs.PrintDefaults()
	}
	return fs
}

func parseGoalProjectFlags(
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

func goalProjectFlagWasSet(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(current *flag.Flag) {
		if current.Name == name {
			found = true
		}
	})
	return found
}

func printGoalProjectLink(
	output io.Writer,
	link *projectmodule.GoalProjectLink,
) error {
	if link == nil {
		return errors.New("cannot print nil goal-project association")
	}

	_, err := fmt.Fprintf(
		output,
		"\nGoal ID:             %s\nProject ID:          %s\nContribution weight: %s\n\n",
		link.GoalID().String(),
		link.ProjectID().String(),
		strconv.FormatFloat(link.ContributionWeight(), 'f', -1, 64),
	)
	return err
}

func printGoalProjectLinks(
	output io.Writer,
	links []*projectmodule.GoalProjectLink,
) error {
	if len(links) == 0 {
		_, err := fmt.Fprintln(output, "No Goal-Project associations found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(
		writer,
		"GOAL ID\tPROJECT ID\tCONTRIBUTION WEIGHT",
	); err != nil {
		return err
	}

	for _, link := range links {
		if link == nil {
			return errors.New("cannot print nil goal-project association")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\n",
			link.GoalID().String(),
			link.ProjectID().String(),
			strconv.FormatFloat(link.ContributionWeight(), 'f', -1, 64),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printGoalProjectHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Goal-Project Association Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  goal-project link --goal-id ID --project-id ID [--weight VALUE]")
	fmt.Fprintln(output, "  goal-project unlink --goal-id ID --project-id ID")
	fmt.Fprintln(output, "  goal-project set-weight --goal-id ID --project-id ID --expected-weight VALUE --weight VALUE")
	fmt.Fprintln(output, "  goal-project list-by-goal --goal-id ID [--limit N --offset N]")
	fmt.Fprintln(output, "  goal-project list-by-project --project-id ID [--limit N --offset N]")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Contribution weight:")
	fmt.Fprintln(output, "  Default: 1.0")
	fmt.Fprintln(output, "  Zero is allowed; negative and non-finite values are rejected.")
	fmt.Fprintln(output, "  set-weight requires the currently stored expected weight.")
}
