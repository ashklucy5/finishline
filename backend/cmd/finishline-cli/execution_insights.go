package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"reflect"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeExecutionInsights(
	args []string,
	options cliOptions,
	stdout, stderr io.Writer,
) (runErr error) {
	flags := flag.NewFlagSet("execution insights", flag.ContinueOnError)
	flags.SetOutput(stderr)

	var query execution.AnalyticsQuery
	var dashboardQuery readmodel.DashboardQuery
	var project string
	var dashboardMode bool

	flags.BoolVar(
		&dashboardMode,
		"dashboard",
		false,
		"native dashboard and project health instead of date analytics",
	)

	flags.IntVar(
		&dashboardQuery.Limit,
		"limit",
		0,
		"dashboard project limit (default 20, max 50)",
	)

	flags.IntVar(
		&dashboardQuery.HorizonDays,
		"horizon-days",
		0,
		"dashboard capacity horizon (default 14, max 30)",
	)

	flags.IntVar(
		&dashboardQuery.LookbackDays,
		"lookback-days",
		0,
		"dashboard evidence lookback (default 30, max 90)",
	)

	flags.StringVar(
		&query.From,
		"from",
		"",
		"inclusive local date (YYYY-MM-DD)",
	)

	flags.StringVar(
		&query.Until,
		"until",
		"",
		"exclusive local date (YYYY-MM-DD)",
	)

	flags.StringVar(
		&query.Zone,
		"timezone",
		"",
		"IANA reporting time zone; default execution time zone",
	)

	flags.StringVar(
		&project,
		"project",
		"",
		"optional project UUID",
	)

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if flags.NArg() != 0 {
		return execution.ErrInvalid
	}

	if dashboardMode {
		if query.From != "" ||
			query.Until != "" ||
			query.Zone != "" {
			return execution.ErrInvalid
		}
	} else if query.From == "" ||
		query.Until == "" ||
		dashboardQuery.Limit != 0 ||
		dashboardQuery.HorizonDays != 0 ||
		dashboardQuery.LookbackDays != 0 {
		return execution.ErrInvalid
	}

	if project != "" {
		key, err := id.Parse(project)
		if err != nil {
			return err
		}

		query.ProjectID = &key
		dashboardQuery.ProjectID = &key
	}

	if dashboardMode {
		if _, err := dashboardQuery.Normalize(); err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	a, err := bootstrap.NewWithOptions(ctx, config.Options{
		DataDir:  options.dataDir,
		LogLevel: options.logLevel,
	})
	if err != nil {
		return err
	}

	defer func() {
		runErr = errors.Join(runErr, a.Close())
	}()

	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")

	if dashboardMode {
		report, err := a.Dashboard(ctx, dashboardQuery)
		if err != nil {
			return err
		}

		return encoder.Encode(
			executionOutput(reflect.ValueOf(report)),
		)
	}

	report, err := a.ExecutionInsights(ctx, query)
	if err != nil {
		return err
	}

	return encoder.Encode(
		executionOutput(reflect.ValueOf(report)),
	)
}
