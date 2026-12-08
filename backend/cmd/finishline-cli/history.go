package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/ashklucy5/finishline/backend/internal/app"
	historymodule "github.com/ashklucy5/finishline/backend/internal/features/history"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeHistory(
	args []string,
	options cliOptions,
	stdout, stderr io.Writer,
) error {
	if len(args) == 0 {
		printHistoryHelp(stdout)
		return nil
	}

	if args[0] != "task" && args[0] != "project" {
		return fmt.Errorf(
			"unknown history aggregate %q",
			args[0],
		)
	}

	if len(args) < 2 {
		return errors.New(
			"usage: history <task|project> AGGREGATE_ID [--limit N] [--offset N]",
		)
	}

	aggregateID, err := id.Parse(args[1])
	if err != nil {
		return fmt.Errorf("invalid aggregate ID: %w", err)
	}

	fs := flag.NewFlagSet(
		"history "+args[0],
		flag.ContinueOnError,
	)
	fs.SetOutput(stderr)

	limit := fs.Int("limit", 50, "Maximum number of events")
	offset := fs.Int("offset", 0, "Event offset")

	if err := fs.Parse(args[2:]); err != nil {
		return err
	}

	if fs.NArg() != 0 {
		return fmt.Errorf(
			"unexpected positional arguments: %s",
			strings.Join(fs.Args(), " "),
		)
	}

	return withApplication(
		options,
		func(ctx context.Context, application *app.Application) error {
			if application.History() == nil {
				return errors.New(
					"Task and Project History is unavailable",
				)
			}

			var events []*historymodule.Event

			var err error

			if args[0] == "task" {
				events, err = application.History().ListTaskHistory(
					ctx,
					aggregateID,
					*limit,
					*offset,
				)
			} else {
				events, err = application.History().ListProjectHistory(
					ctx,
					aggregateID,
					*limit,
					*offset,
				)
			}

			if err != nil {
				return err
			}

			return printHistoryEvents(stdout, events)
		},
	)
}

func printHistoryEvents(
	output io.Writer,
	events []*historymodule.Event,
) error {
	writer := tabwriter.NewWriter(
		output,
		0,
		4,
		2,
		' ',
		0,
	)

	fmt.Fprintln(
		writer,
		"OCCURRED AT\tEVENT\tAGGREGATE\tREVISION\tPAYLOAD",
	)

	for _, event := range events {
		payload, err := json.Marshal(event.Payload())
		if err != nil {
			return fmt.Errorf(
				"encode history payload: %w",
				err,
			)
		}

		fmt.Fprintf(
			writer,
			"%s\t%s\t%s:%s\t%d\t%s\n",
			event.OccurredAt().Format("2006-01-02 15:04:05"),
			event.EventType(),
			event.AggregateType(),
			event.AggregateID().String(),
			event.SourceRevision(),
			string(payload),
		)
	}

	return writer.Flush()
}

func printHistoryHelp(output io.Writer) {
	fmt.Fprintln(output, "History commands:")
	fmt.Fprintln(
		output,
		"  history task TASK_ID [--limit N] [--offset N]",
	)
	fmt.Fprintln(
		output,
		"  history project PROJECT_ID [--limit N] [--offset N]",
	)
	fmt.Fprintln(
		output,
		"Project history includes events from Tasks associated with that Project.",
	)
}
