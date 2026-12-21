package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"reflect"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/features/search"
	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeMemoryContext(
	args []string,
	options cliOptions,
	stdout, stderr io.Writer,
) error {
	flags := flag.NewFlagSet("search context", flag.ContinueOnError)
	flags.SetOutput(stderr)

	var q search.ContextQuery
	var project, task string

	flags.StringVar(
		&project, "project", "",
		"project UUID",
	)

	flags.StringVar(
		&task, "task", "",
		"task UUID; project inferred if linked",
	)

	flags.StringVar(
		&q.Text, "text", "",
		"optional lexical question or search terms",
	)

	flags.IntVar(
		&q.Limit, "limit", 0,
		"maximum per-section results (default 10, max 25)",
	)

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if flags.NArg() != 0 {
		return domain.ErrInvalidContext
	}

	parse := func(value string) (*id.UUID, error) {
		if value == "" {
			return nil, nil
		}

		key, err := id.Parse(value)
		if err != nil {
			return nil, err
		}

		return &key, nil
	}

	var err error

	q.ProjectID, err = parse(project)
	if err != nil {
		return err
	}

	q.TaskID, err = parse(task)
	if err != nil {
		return err
	}

	q, err = q.Normalize()
	if err != nil {
		return err
	}

	return withApplication(
		options,
		func(ctx context.Context, a *app.Application) error {
			report, err := a.MemoryContext(ctx, q)
			if err != nil {
				return err
			}

			encoder := json.NewEncoder(stdout)
			encoder.SetIndent("", "  ")

			return encoder.Encode(
				executionOutput(reflect.ValueOf(report)),
			)
		},
	)
}
