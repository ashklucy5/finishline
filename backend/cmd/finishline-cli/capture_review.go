package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const maxReviewFileBytes = 64 * 1024

func executeCaptureReview(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newProjectFlagSet("capture review", stderr)

	keyText := fs.String(
		"id",
		"",
		"Capture UUID",
	)

	zone := fs.String(
		"timezone",
		"",
		"Explicit IANA time zone",
	)

	reviewFile := fs.String(
		"review-file",
		"",
		"Local JSON file containing explicitly reviewed project inputs",
	)

	parsed, err := parseProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"capture review does not accept positional arguments",
		)
	}

	key, err := id.Parse(*keyText)
	if err != nil || key.IsZero() {
		return errors.New(
			"--id must be a valid capture UUID",
		)
	}

	if *zone == "" || *zone == "Local" {
		return errors.New(
			"--timezone must be an explicit IANA time zone",
		)
	}

	if _, err := time.LoadLocation(*zone); err != nil {
		return err
	}

	input, err := readCaptureReviewFile(*reviewFile)
	if err != nil {
		return err
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			application *app.Application,
		) error {
			report, err := application.ReviewCapture(
				ctx,
				key,
				*zone,
				input,
			)
			if err != nil {
				return err
			}

			encoder := json.NewEncoder(stdout)
			encoder.SetIndent("", "  ")

			return encoder.Encode(report)
		},
	)
}

func decodeCaptureReview(raw []byte) (intake.ReviewInput, error) {
	var input intake.ReviewInput

	if len(raw) == 0 || len(raw) > maxReviewFileBytes {
		return input, errors.New(
			"review file exceeds supported size or is empty",
		)
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		return intake.ReviewInput{}, fmt.Errorf(
			"invalid review document: %w",
			err,
		)
	}

	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		return intake.ReviewInput{}, errors.New(
			"review file must contain exactly one JSON document",
		)
	}

	return input, nil
}

func readCaptureReviewFile(
	path string,
) (intake.ReviewInput, error) {
	if path == "" {
		return intake.ReviewInput{},
			errors.New("--review-file is required")
	}

	file, err := os.Open(path)
	if err != nil {
		return intake.ReviewInput{}, err
	}
	defer file.Close()

	raw, err := io.ReadAll(
		io.LimitReader(file, maxReviewFileBytes+1),
	)
	if err != nil {
		return intake.ReviewInput{}, err
	}

	return decodeCaptureReview(raw)
}
