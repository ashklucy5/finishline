package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeCaptureAnalyze(args []string, options cliOptions, stdout, stderr io.Writer) error {
	fs := newProjectFlagSet("capture analyze", stderr)
	keyText := fs.String("id", "", "Capture UUID")
	zone := fs.String("timezone", "", "Explicit IANA time zone")
	parsed, err := parseProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("capture analyze does not accept positional arguments")
	}
	key, err := id.Parse(*keyText)
	if err != nil || key.IsZero() {
		return errors.New("--id must be a valid capture UUID")
	}
	if *zone == "" || *zone == "Local" {
		return errors.New("--timezone must be an explicit IANA time zone")
	}
	if _, err := time.LoadLocation(*zone); err != nil {
		return err
	}
	return withApplication(options, func(ctx context.Context, application *app.Application) error {
		report, err := application.AnalyzeCapture(ctx, key, *zone)
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	})
}
