package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"reflect"

	"github.com/ashklucy5/finishline/backend/internal/app"
)

func executeLocalJobs(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if len(args) == 0 ||
		args[0] == "help" ||
		args[0] == "--help" ||
		args[0] == "-h" {

		fmt.Fprintln(stdout, "Local jobs:")
		fmt.Fprintln(stdout, "  jobs list [--limit 1..100]")
		fmt.Fprintln(stdout, "  jobs tick [--limit 1..10]")

		return nil
	}

	command := args[0]

	fs := flag.NewFlagSet(
		"jobs "+command,
		flag.ContinueOnError,
	)

	fs.SetOutput(stderr)

	var limit *int

	switch command {
	case "list":
		limit = fs.Int(
			"limit",
			20,
			"maximum jobs (1..100)",
		)

	case "tick":
		limit = fs.Int(
			"limit",
			3,
			"maximum jobs to process (1..10)",
		)

	default:
		return errors.New("unknown jobs command")
	}

	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if fs.NArg() != 0 ||
		*limit < 1 ||
		(command == "list" && *limit > 100) ||
		(command == "tick" && *limit > 10) {

		return errors.New("invalid jobs arguments")
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			a *app.Application,
		) error {
			var result any
			var err error

			if command == "list" {
				result, err = a.ListLocalJobs(
					ctx,
					*limit,
				)
			} else {
				result, err = a.RunLocalJobsOnce(
					ctx,
					*limit,
				)
			}

			if err != nil {
				return err
			}

			encoder := json.NewEncoder(stdout)
			encoder.SetIndent("", "  ")

			return encoder.Encode(
				executionOutput(
					reflect.ValueOf(result),
				),
			)
		},
	)
}
