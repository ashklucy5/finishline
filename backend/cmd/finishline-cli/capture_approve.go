package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeCaptureApprove(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	fs := newProjectFlagSet("capture approve", stderr)

	captureText := fs.String(
		"id",
		"",
		"Capture UUID",
	)

	proposalText := fs.String(
		"proposal-id",
		"",
		"Exact proposal UUID from the reviewed preview",
	)

	revision := fs.Int64(
		"revision",
		0,
		"Reviewed proposal revision",
	)

	digest := fs.String(
		"digest",
		"",
		"Exact reviewed plan SHA-256 digest",
	)

	zone := fs.String(
		"timezone",
		"",
		"Time zone used during review",
	)

	reviewFile := fs.String(
		"review-file",
		"",
		"Original reviewed JSON input file",
	)

	confirmed := fs.Bool(
		"confirm",
		false,
		"Explicitly approve creation of the reviewed project and tasks",
	)

	parsed, err := parseProjectFlags(fs, args)
	if err != nil || !parsed {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New(
			"capture approve does not accept positional arguments",
		)
	}

	if !*confirmed {
		return approval.ErrCaptureApprovalConfirmation
	}

	captureID, err := id.Parse(*captureText)
	if err != nil || captureID.IsZero() {
		return errors.New("--id must be a valid capture UUID")
	}

	proposalID, err := id.Parse(*proposalText)
	if err != nil || proposalID.IsZero() {
		return errors.New(
			"--proposal-id must be a valid reviewed proposal UUID",
		)
	}

	if *revision < 1 {
		return errors.New("--revision must be positive")
	}

	input, err := readCaptureReviewFile(*reviewFile)
	if err != nil {
		return err
	}

	command, err := approval.NormalizeCaptureApprovalCommand(
		approval.CaptureApprovalCommand{
			CaptureID:        captureID,
			ProposalID:       proposalID,
			ExpectedRevision: *revision,
			ReviewDigest:     *digest,
			TimeZone:         *zone,
			Input:            input,
			Actor:            "local_user",
			OccurredAt:       time.Now().UTC(),
			Confirmed:        *confirmed,
		},
	)
	if err != nil {
		return err
	}

	return withApplication(
		options,
		func(
			ctx context.Context,
			application *app.Application,
		) error {
			command.OccurredAt = time.Now().UTC()

			result, err := application.ApproveCaptureReview(
				ctx,
				command,
			)
			if err != nil {
				return err
			}

			encoder := json.NewEncoder(stdout)
			encoder.SetIndent("", "  ")

			return encoder.Encode(result)
		},
	)
}
