package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	capturemodule "github.com/ashklucy5/finishline/backend/internal/features/capture"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeCapture(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 {
		printCaptureHelp(stdout)
		return nil
	}

	switch args[0] {
	case "add":
		return executeCaptureAdd(args[1:], options, stdout, stderr)

	case "list":
		return executeCaptureList(args[1:], options, stdout, stderr)

	case "show":
		return executeCaptureShow(args[1:], options, stdout)

	case "process":
		return executeCaptureStatusAction(
			"process", args[1:], options, stdout,
		)

	case "archive":
		return executeCaptureStatusAction(
			"archive", args[1:], options, stdout,
		)
	case "analyze":
		return executeCaptureAnalyze(args[1:], options, stdout, stderr)
	case "review":
		return executeCaptureReview(args[1:], options, stdout, stderr)
	case "approve":
		return executeCaptureApprove(args[1:], options, stdout, stderr)

	case "help", "--help", "-h":
		printCaptureHelp(stdout)
		return nil

	default:
		return fmt.Errorf(
			"unknown capture command %q",
			args[0],
		)
	}
}

func executeCaptureAdd(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newProjectFlagSet("capture add", stderr)

	rawText := fs.String(
		"text",
		"",
		"Original capture text (required)",
	)
	sourceValue := fs.String(
		"source",
		string(capturemodule.SourceManual),
		"Source: manual, voice, file, link or quick_task",
	)

	parsed, err := parseProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"capture add does not accept positional arguments",
		)
	}

	source := capturemodule.Source(*sourceValue)
	if !source.IsValid() {
		return fmt.Errorf(
			"invalid capture source %q",
			*sourceValue,
		)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			item, err := application.Capture().CreateCaptureItem(
				ctx,
				capturemodule.CreateCaptureItemCommand{
					RawText: *rawText,
					Source:  source,
				},
			)
			if err != nil {
				return err
			}

			fmt.Fprintln(stdout, "Capture item saved to inbox.")
			return printCaptureItem(stdout, item)
		},
	)
}

func executeCaptureList(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newProjectFlagSet("capture list", stderr)

	statusValue := fs.String(
		"status",
		"",
		"Filter by status: inbox, processed or archived",
	)
	sourceValue := fs.String(
		"source",
		"",
		"Filter by source",
	)
	includeArchived := fs.Bool(
		"include-archived",
		false,
		"Include archived capture items",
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
			"capture list does not accept positional arguments",
		)
	}

	var status *capturemodule.Status
	if *statusValue != "" {
		parsedStatus := capturemodule.Status(*statusValue)
		if !parsedStatus.IsValid() {
			return fmt.Errorf(
				"invalid capture status %q",
				*statusValue,
			)
		}
		status = &parsedStatus
	}

	var source *capturemodule.Source
	if *sourceValue != "" {
		parsedSource := capturemodule.Source(*sourceValue)
		if !parsedSource.IsValid() {
			return fmt.Errorf(
				"invalid capture source %q",
				*sourceValue,
			)
		}
		source = &parsedSource
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			items, err := application.Capture().ListCaptureItems(
				ctx,
				capturemodule.ListCaptureItemsQuery{
					Status:          status,
					Source:          source,
					IncludeArchived: *includeArchived,
					Limit:           *limit,
					Offset:          *offset,
				},
			)
			if err != nil {
				return err
			}

			return printCaptureList(stdout, items)
		},
	)
}

func executeCaptureShow(
	args []string,
	options cliOptions,
	stdout io.Writer,
) error {
	if len(args) != 1 {
		return errors.New(
			"usage: finishline capture show <capture-item-id>",
		)
	}

	captureID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid capture item ID: %w", err)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			item, err := application.Capture().GetCaptureItem(
				ctx,
				captureID,
			)
			if err != nil {
				return err
			}

			return printCaptureItem(stdout, item)
		},
	)
}

func executeCaptureStatusAction(
	action string,
	args []string,
	options cliOptions,
	stdout io.Writer,
) error {
	if len(args) != 1 {
		return fmt.Errorf(
			"usage: finishline capture %s <capture-item-id>",
			action,
		)
	}

	captureID, err := id.Parse(args[0])
	if err != nil {
		return fmt.Errorf("invalid capture item ID: %w", err)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			service := application.Capture()

			var item *capturemodule.CaptureItem
			if action == "process" {
				item, err = service.ProcessCaptureItem(
					ctx,
					capturemodule.CaptureItemIDQuery{
						CaptureItemID: captureID,
					},
				)
			} else {
				item, err = service.ArchiveCaptureItem(
					ctx,
					capturemodule.CaptureItemIDQuery{
						CaptureItemID: captureID,
					},
				)
			}
			if err != nil {
				return err
			}

			verb := "processed"
			if action == "archive" {
				verb = "archived"
			}

			if _, err := fmt.Fprintf(stdout, "Capture item %s.\n", verb); err != nil {
				return err
			}

			return printCaptureItem(stdout, item)
		},
	)
}

func printCaptureHelp(output io.Writer) {
	fmt.Fprintln(output, "Capture Commands")
	fmt.Fprintln(output, "  capture add --text TEXT [--source manual|voice|file|link|quick_task]")
	fmt.Fprintln(output, "  capture list [--status STATUS] [--source SOURCE]")
	fmt.Fprintln(output, "  capture show ID")
	fmt.Fprintln(output, "  capture analyze --id UUID --timezone IANA")
	fmt.Fprintln(output, "  capture review --id UUID --timezone IANA --review-file PATH")
	fmt.Fprintln(output, "  capture process ID")
	fmt.Fprintln(output, "  capture archive ID")
	fmt.Fprintln(output, "  capture approve --id UUID --proposal-id UUID --revision N --digest SHA256 --timezone IANA --review-file PATH --confirm")
}

func printCaptureList(
	output io.Writer,
	items []*capturemodule.CaptureItem,
) error {
	if len(items) == 0 {
		_, err := fmt.Fprintln(output, "No capture items found.")
		return err
	}

	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(
		writer,
		"ID\tSTATUS\tSOURCE\tCAPTURED AT\tTEXT",
	); err != nil {
		return err
	}

	for _, item := range items {
		previewRunes := []rune(item.RawText())
		preview := item.RawText()
		if len(previewRunes) > 72 {
			preview = string(previewRunes[:69]) + "..."
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%s\n",
			item.ID().String(),
			item.Status(),
			item.Source(),
			formatCaptureTime(item.CapturedAt()),
			preview,
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func printCaptureItem(
	output io.Writer,
	item *capturemodule.CaptureItem,
) error {
	if item == nil {
		return errors.New("cannot print nil capture item")
	}

	processedAt := "-"
	if value := item.ProcessedAt(); value != nil {
		processedAt = formatCaptureTime(*value)
	}

	_, err := fmt.Fprintf(
		output,
		"\nID:          %s\n"+
			"Status:      %s\n"+
			"Source:      %s\n"+
			"Captured:    %s\n"+
			"Processed:   %s\n"+
			"Created:     %s\n"+
			"Updated:     %s\n"+
			"Raw text:\n%s\n\n",
		item.ID().String(),
		item.Status(),
		item.Source(),
		formatCaptureTime(item.CapturedAt()),
		processedAt,
		formatCaptureTime(item.CreatedAt()),
		formatCaptureTime(item.UpdatedAt()),
		item.RawText(),
	)
	return err
}

func formatCaptureTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}
