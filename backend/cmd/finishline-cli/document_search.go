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
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeDocumentSearch(
	args []string,
	options cliOptions,
	stdout, stderr io.Writer,
) error {
	if len(args) == 0 ||
		args[0] == "help" ||
		args[0] == "--help" ||
		args[0] == "-h" {

		fmt.Fprintln(stdout, "Document intelligence commands:")

		fmt.Fprintln(
			stdout,
			"  search documents index --id ATTACHMENT_UUID [--force]",
		)

		fmt.Fprintln(
			stdout,
			"  search documents status --id ATTACHMENT_UUID",
		)

		fmt.Fprintln(
			stdout,
			"  search documents index-pending [--limit 1..20]",
		)

		fmt.Fprintln(
			stdout,
			"  search context --project UUID|--task UUID --text TEXT",
		)

		return nil
	}

	command := args[0]

	flags := flag.NewFlagSet(
		"search documents "+command,
		flag.ContinueOnError,
	)

	flags.SetOutput(stderr)

	var raw string
	var force bool
	var limit int

	switch command {
	case "index":
		flags.StringVar(
			&raw,
			"id",
			"",
			"attachment UUID",
		)

		flags.BoolVar(
			&force,
			"force",
			false,
			"reauthenticate and replace derived text",
		)

	case "status":
		flags.StringVar(
			&raw,
			"id",
			"",
			"attachment UUID",
		)

	case "index-pending":
		flags.IntVar(
			&limit,
			"limit",
			5,
			"attachment limit (1..20)",
		)

	default:
		return fmt.Errorf(
			"unknown document command %q",
			command,
		)
	}

	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if flags.NArg() != 0 {
		return errors.New(
			"unexpected document command arguments",
		)
	}

	var key id.UUID
	var err error

	if command != "index-pending" {
		key, err = id.Parse(raw)

		if err != nil || key.IsZero() {
			return errors.New(
				"valid attachment UUID required",
			)
		}
	} else if limit < 1 || limit > 20 {
		return errors.New(
			"document limit must be 1..20",
		)
	}

	return withApplication(
		options,
		func(ctx context.Context, a *app.Application) error {
			service, ok := a.Knowledge().(knowledge.DocumentService)

			if !ok {
				return errors.New(
					"document intelligence is unavailable",
				)
			}

			var value any
			var err error

			switch command {
			case "index":
				value, err = service.IndexDocument(
					ctx,
					key,
					force,
				)

			case "status":
				value, err = service.DocumentStatus(
					ctx,
					key,
				)

			case "index-pending":
				value, err = service.IndexPendingDocuments(
					ctx,
					limit,
				)
			}

			if err != nil {
				return err
			}

			encoder := json.NewEncoder(stdout)
			encoder.SetIndent("", "  ")

			return encoder.Encode(
				executionOutput(reflect.ValueOf(value)),
			)
		},
	)
}
