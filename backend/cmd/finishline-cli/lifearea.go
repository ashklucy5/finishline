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
	lifeareamodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeLifeArea(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printLifeAreaHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeLifeAreaCreate(
			args[1:], options, stdout, stderr,
		)

	case "list":
		return executeLifeAreaList(
			args[1:], options, stdout, stderr,
		)

	case "show":
		return executeLifeAreaShow(
			args[1:], options, stdout,
		)

	case "update":
		return executeLifeAreaUpdate(
			args[1:], options, stdout, stderr,
		)

	case "archive":
		return executeLifeAreaArchiveAction(
			"archive", args[1:], options, stdout, stderr,
		)

	case "restore":
		return executeLifeAreaArchiveAction(
			"restore", args[1:], options, stdout, stderr,
		)

	case "help", "--help", "-h":
		printLifeAreaHelp(stdout)
		return nil

	default:
		return fmt.Errorf(
			"unknown life-area command %q",
			args[0],
		)
	}
}

func executeLifeAreaCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newLifeAreaFlagSet(
		"life-area create",
		stderr,
	)

	name := fs.String(
		"name",
		"",
		"Life area name (required)",
	)

	description := fs.String(
		"description",
		"",
		"Life area description",
	)

	color := fs.String(
		"color",
		"",
		"Life area display color",
	)

	sortOrder := fs.Int64(
		"sort-order",
		0,
		"Display order",
	)

	parsed, err := parseLifeAreaFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"life-area create does not accept positional arguments",
		)
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			application *app.Application,
		) error {
			area, err := application.LifeAreas().CreateLifeArea(
				ctx,
				lifeareamodule.CreateLifeAreaCommand{
					Name:        *name,
					Description: *description,
					Color:       *color,
					SortOrder:   *sortOrder,
				},
			)
			if err != nil {
				return err
			}

			if _, err := fmt.Fprintln(
				stdout,
				"Life area created successfully.",
			); err != nil {
				return err
			}

			return printLifeArea(stdout, area)
		},
	)
}

func executeLifeAreaList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newLifeAreaFlagSet(
		"life-area list",
		stderr,
	)

	includeArchived := fs.Bool(
		"include-archived",
		false,
		"Include archived life areas",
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

	parsed, err := parseLifeAreaFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"life-area list does not accept positional arguments",
		)
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			application *app.Application,
		) error {
			areas, err := application.LifeAreas().ListLifeAreas(
				ctx,
				lifeareamodule.ListLifeAreasQuery{
					IncludeArchived: *includeArchived,
					Limit:           *limit,
					Offset:          *offset,
				},
			)
			if err != nil {
				return err
			}

			return printLifeAreaList(stdout, areas)
		},
	)
}

func executeLifeAreaShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
) error {
	if len(args) != 1 {
		return errors.New(
			"usage: finishline life-area show <life-area-id>",
		)
	}

	areaID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf(
			"invalid life area ID: %w",
			err,
		)
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			application *app.Application,
		) error {
			area, err := application.LifeAreas().GetLifeArea(
				ctx,
				areaID,
			)
			if err != nil {
				return err
			}

			return printLifeArea(stdout, area)
		},
	)
}

func executeLifeAreaUpdate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return errors.New(
			"usage: finishline life-area update <life-area-id> --revision N [options]",
		)
	}

	areaID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf(
			"invalid life area ID: %w",
			err,
		)
	}

	fs := newLifeAreaFlagSet(
		"life-area update",
		stderr,
	)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current revision (required)",
	)

	name := fs.String(
		"name",
		"",
		"New life area name",
	)

	description := fs.String(
		"description",
		"",
		"New description",
	)

	color := fs.String(
		"color",
		"",
		"New display color",
	)

	sortOrder := fs.Int64(
		"sort-order",
		0,
		"New display order",
	)

	parsed, err := parseLifeAreaFlags(fs, args[1:])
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

	if !lifeAreaFlagWasSet(fs, "name") &&
		!lifeAreaFlagWasSet(fs, "description") &&
		!lifeAreaFlagWasSet(fs, "color") &&
		!lifeAreaFlagWasSet(fs, "sort-order") {
		return errors.New(
			"provide at least one field to update",
		)
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			application *app.Application,
		) error {
			service := application.LifeAreas()

			current, err := service.GetLifeArea(
				ctx,
				areaID,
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

			nextName := current.Name()
			if lifeAreaFlagWasSet(fs, "name") {
				nextName = *name
			}

			nextDescription := current.Description()
			if lifeAreaFlagWasSet(fs, "description") {
				nextDescription = *description
			}

			nextColor := current.Color()
			if lifeAreaFlagWasSet(fs, "color") {
				nextColor = *color
			}

			nextSortOrder := current.SortOrder()
			if lifeAreaFlagWasSet(fs, "sort-order") {
				nextSortOrder = *sortOrder
			}

			updated, err := service.UpdateLifeArea(
				ctx,
				lifeareamodule.UpdateLifeAreaCommand{
					LifeAreaID:       areaID,
					ExpectedRevision: *revision,
					Name:             nextName,
					Description:      nextDescription,
					Color:            nextColor,
					SortOrder:        nextSortOrder,
				},
			)
			if err != nil {
				return err
			}

			if _, err := fmt.Fprintln(
				stdout,
				"Life area updated successfully.",
			); err != nil {
				return err
			}

			return printLifeArea(stdout, updated)
		},
	)
}

func executeLifeAreaArchiveAction(
	action string,
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		return fmt.Errorf(
			"usage: finishline life-area %s <life-area-id> --revision N",
			action,
		)
	}

	areaID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf(
			"invalid life area ID: %w",
			err,
		)
	}

	fs := newLifeAreaFlagSet(
		"life-area "+action,
		stderr,
	)

	revision := fs.Int64(
		"revision",
		0,
		"Expected current revision (required)",
	)

	parsed, err := parseLifeAreaFlags(fs, args[1:])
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
			"--revision must be positive",
		)
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			application *app.Application,
		) error {
			service := application.LifeAreas()

			var (
				area *lifeareamodule.LifeArea
				err  error
			)

			if action == "archive" {
				area, err = service.ArchiveLifeArea(
					ctx,
					lifeareamodule.ArchiveLifeAreaCommand{
						LifeAreaID:       areaID,
						ExpectedRevision: *revision,
					},
				)
			} else {
				area, err = service.RestoreLifeArea(
					ctx,
					lifeareamodule.RestoreLifeAreaCommand{
						LifeAreaID:       areaID,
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
				"Life area %s successfully.\n",
				verb,
			); err != nil {
				return err
			}

			return printLifeArea(stdout, area)
		},
	)
}

func newLifeAreaFlagSet(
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

func parseLifeAreaFlags(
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

func lifeAreaFlagWasSet(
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

func printLifeAreaList(
	output io.Writer,
	areas []*lifeareamodule.LifeArea,
) error {
	if len(areas) == 0 {
		_, err := fmt.Fprintln(
			output,
			"No life areas found.",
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
		"ID\tNAME\tCOLOR\tSORT ORDER\tREVISION\tARCHIVED",
	); err != nil {
		return err
	}

	for _, area := range areas {
		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%d\t%d\t%t\n",
			area.ID().String(),
			area.Name(),
			area.Color(),
			area.SortOrder(),
			area.Revision(),
			area.IsArchived(),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printLifeArea(
	output io.Writer,
	area *lifeareamodule.LifeArea,
) error {
	if area == nil {
		return errors.New(
			"cannot print nil life area",
		)
	}

	archivedAt := "-"
	if value := area.ArchivedAt(); value != nil {
		archivedAt = value.Format(time.RFC3339)
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:          %s\n"+
			"Name:        %s\n"+
			"Description: %s\n"+
			"Color:       %s\n"+
			"Sort order:  %d\n"+
			"Revision:    %d\n"+
			"Created:     %s\n"+
			"Updated:     %s\n"+
			"Archived:    %t\n"+
			"Archived at: %s\n\n",
		area.ID().String(),
		area.Name(),
		area.Description(),
		area.Color(),
		area.SortOrder(),
		area.Revision(),
		area.CreatedAt().Format(time.RFC3339),
		area.UpdatedAt().Format(time.RFC3339),
		area.IsArchived(),
		archivedAt,
	)

	return err
}

func printLifeAreaHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Life Area Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  life-area create --name NAME [options]")
	fmt.Fprintln(output, "  life-area list [options]")
	fmt.Fprintln(output, "  life-area show ID")
	fmt.Fprintln(output, "  life-area update ID --revision N [options]")
	fmt.Fprintln(output, "  life-area archive ID --revision N")
	fmt.Fprintln(output, "  life-area restore ID --revision N")
}
