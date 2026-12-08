package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	tagsmodule "github.com/ashklucy5/finishline/backend/internal/features/tags"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeTag(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printTagHelp(stdout)
		return nil
	}

	switch args[0] {
	case "create":
		return executeTagCreate(args[1:], options, stdout, stderr)

	case "list":
		return executeTagList(args[1:], options, stdout, stderr)

	case "show":
		return executeTagShow(args[1:], options, stdout, stderr)

	case "link":
		return executeTagLink(args[1:], options, stdout, stderr)

	case "unlink":
		return executeTagUnlink(args[1:], options, stdout, stderr)

	case "list-by-task":
		return executeTagListByTask(args[1:], options, stdout, stderr)

	case "list-by-tag":
		return executeTagListByTag(args[1:], options, stdout, stderr)

	case "help", "--help", "-h":
		printTagHelp(stdout)
		return nil

	default:
		return fmt.Errorf("unknown Tag command %q", args[0])
	}
}

func executeTagCreate(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTagFlagSet("tag create", stderr)

	name := fs.String("name", "", "Tag name (required)")
	color := fs.String("color", "", "Optional Tag color, for example #2563EB")

	parsed, err := parseTagFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if strings.TrimSpace(*name) == "" {
		return errors.New("--name is required")
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		tag, err := application.Tags().CreateTag(
			ctx,
			tagsmodule.CreateTagCommand{
				Name:  *name,
				Color: *color,
			},
		)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(stdout, "Tag created successfully."); err != nil {
			return err
		}

		return printTag(stdout, tag)
	})
}

func executeTagList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTagFlagSet("tag list", stderr)

	parsed, err := parseTagFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		tags, err := application.Tags().ListTags(ctx)
		if err != nil {
			return err
		}

		return printTags(stdout, tags)
	})
}

func executeTagShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	tagID, parsed, err := parseTagEntityID(args, stderr, "tag show")
	if err != nil || !parsed {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		tag, err := application.Tags().GetTag(ctx, tagID)
		if err != nil {
			return err
		}

		return printTag(stdout, tag)
	})
}

func executeTagLink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTagFlagSet("tag link", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")
	tagIDValue := fs.String("tag-id", "", "Tag UUID (required)")

	parsed, err := parseTagFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTagID(*taskIDValue, "task")
	if err != nil {
		return err
	}

	tagID, err := parseRequiredTagID(*tagIDValue, "tag")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		link, err := application.Tags().LinkTaskTag(
			ctx,
			tagsmodule.LinkTaskTagCommand{
				TaskID: taskID,
				TagID:  tagID,
			},
		)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(
			stdout,
			"Tag linked to Task successfully.\nTask ID: %s\nTag ID:  %s\n",
			link.TaskID().String(),
			link.TagID().String(),
		)

		return err
	})
}

func executeTagUnlink(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTagFlagSet("tag unlink", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")
	tagIDValue := fs.String("tag-id", "", "Tag UUID (required)")

	parsed, err := parseTagFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTagID(*taskIDValue, "task")
	if err != nil {
		return err
	}

	tagID, err := parseRequiredTagID(*tagIDValue, "tag")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		if err := application.Tags().UnlinkTaskTag(
			ctx,
			tagsmodule.UnlinkTaskTagCommand{
				TaskID: taskID,
				TagID:  tagID,
			},
		); err != nil {
			return err
		}

		_, err := fmt.Fprintln(stdout, "Tag unlinked from Task successfully.")
		return err
	})
}

func executeTagListByTask(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTagFlagSet("tag list-by-task", stderr)

	taskIDValue := fs.String("task-id", "", "Task UUID (required)")

	parsed, err := parseTagFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	taskID, err := parseRequiredTagID(*taskIDValue, "task")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		tags, err := application.Tags().ListTaskTags(ctx, taskID)
		if err != nil {
			return err
		}

		return printTags(stdout, tags)
	})
}

func executeTagListByTag(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newTagFlagSet("tag list-by-tag", stderr)

	tagIDValue := fs.String("tag-id", "", "Tag UUID (required)")

	parsed, err := parseTagFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	tagID, err := parseRequiredTagID(*tagIDValue, "tag")
	if err != nil {
		return err
	}

	return withApplication(options, func(
		ctx context.Context,
		application *app.Application,
	) error {
		taskIDs, err := application.Tags().ListTasksByTag(ctx, tagID)
		if err != nil {
			return err
		}

		return printTaggedTaskIDs(stdout, taskIDs)
	})
}

func newTagFlagSet(name string, output io.Writer) *flag.FlagSet {
	if output == nil {
		output = io.Discard
	}

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)

	fs.Usage = func() {
		fmt.Fprintf(output, "Usage: finishline %s [options]\n\nOptions:\n", name)
		fs.PrintDefaults()
	}

	return fs
}

func parseTagFlags(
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
	if fs.NArg() != 0 {
		return false, fmt.Errorf(
			"%s does not accept positional arguments",
			fs.Name(),
		)
	}

	return true, nil
}

func parseTagEntityID(
	args []string,
	output io.Writer,
	command string,
) (id.UUID, bool, error) {
	if len(args) == 0 {
		return id.UUID{}, false, fmt.Errorf("%s requires a Tag ID", command)
	}
	if strings.HasPrefix(args[0], "-") {
		return id.UUID{}, false, fmt.Errorf("%s requires a Tag ID as its first argument", command)
	}

	tagID, err := id.Parse(args[0])
	if err != nil {
		return id.UUID{}, false, fmt.Errorf("invalid Tag ID: %w", err)
	}

	fs := newTagFlagSet(command, output)

	parsed, err := parseTagFlags(fs, args[1:])
	if err != nil || !parsed {
		return id.UUID{}, parsed, err
	}

	return tagID, true, nil
}

func parseRequiredTagID(
	value string,
	label string,
) (id.UUID, error) {
	if strings.TrimSpace(value) == "" {
		return id.UUID{}, fmt.Errorf("--%s-id is required", label)
	}

	parsed, err := id.Parse(value)
	if err != nil {
		return id.UUID{}, fmt.Errorf("invalid %s ID: %w", label, err)
	}

	return parsed, nil
}

func printTag(
	output io.Writer,
	tag *tagsmodule.Tag,
) error {
	if tag == nil {
		return errors.New("cannot print nil Tag")
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:         %s\n"+
			"Name:       %s\n"+
			"Color:      %s\n"+
			"Created:    %s\n\n",
		tag.ID().String(),
		tag.Name(),
		displayTagColor(tag.Color()),
		tag.CreatedAt().UTC().Format(time.RFC3339),
	)

	return err
}

func printTags(
	output io.Writer,
	tags []*tagsmodule.Tag,
) error {
	if len(tags) == 0 {
		_, err := fmt.Fprintln(output, "No Tags found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(writer, "TAG ID\tNAME\tCOLOR\tCREATED"); err != nil {
		return err
	}

	for _, tag := range tags {
		if tag == nil {
			return errors.New("Tag service returned nil Tag")
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\n",
			tag.ID().String(),
			tag.Name(),
			displayTagColor(tag.Color()),
			tag.CreatedAt().UTC().Format(time.RFC3339),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printTaggedTaskIDs(
	output io.Writer,
	taskIDs []id.UUID,
) error {
	if len(taskIDs) == 0 {
		_, err := fmt.Fprintln(output, "No Tasks are associated with this Tag.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)

	if _, err := fmt.Fprintln(writer, "TASK ID"); err != nil {
		return err
	}

	for _, taskID := range taskIDs {
		if taskID.IsZero() {
			return errors.New("Tag service returned a zero Task ID")
		}

		if _, err := fmt.Fprintln(writer, taskID.String()); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func displayTagColor(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func printTagHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE Classification - Tag Commands")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "  tag create --name NAME [--color HEX]")
	fmt.Fprintln(output, "  tag list")
	fmt.Fprintln(output, "  tag show TAG_ID")
	fmt.Fprintln(output, "  tag link --task-id TASK_ID --tag-id TAG_ID")
	fmt.Fprintln(output, "  tag unlink --task-id TASK_ID --tag-id TAG_ID")
	fmt.Fprintln(output, "  tag list-by-task --task-id TASK_ID")
	fmt.Fprintln(output, "  tag list-by-tag --tag-id TAG_ID")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Tags provide reusable classification across Tasks.")
	fmt.Fprintln(output, "A Task may have multiple Tags.")
	fmt.Fprintln(output, "A Tag may be associated with multiple Tasks.")
}
