package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
)

const aiProviderPreviewTimeout = 7 * time.Minute

func executeAIProviderPreview(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if stdout == nil {
		stdout = io.Discard
	}

	if stderr == nil {
		stderr = io.Discard
	}

	if len(args) == 0 ||
		args[0] == "help" ||
		args[0] == "--help" ||
		args[0] == "-h" {
		printAIProviderPreviewHelp(stdout)
		return nil
	}

	if args[0] == "v2" {
		return executeAIProviderPreviewV2(
			args[1:],
			options,
			stdout,
			stderr,
		)
	}

	if hasAIProviderSavedTaskFlag(args) {
		return executeAIProviderSavedPreview(
			args,
			options,
			stdout,
			stderr,
		)
	}

	if _, err := parseAIProviderPreviewArgs(args); err != nil {
		return err
	}

	return app.ErrAIBudgetedEvaluationRequired
}

func printAIProviderPreviewHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE — AI Objective Evaluation")
	fmt.Fprintln(output, "Offline usage:")
	fmt.Fprintln(output, "  finishline ai-provider preview v2 --fixture")
	fmt.Fprintln(output, "Live evaluation:")
	fmt.Fprintln(output, "  objective-draft evaluate --id UUID --revision N --policy FILE --confirm-api-request")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Retired commands (no requests sent):")
	fmt.Fprintln(output, "  ai-provider preview --confirm-api-request")
	fmt.Fprintln(output, "  ai-provider preview --task-id UUID --confirm-api-request")
	fmt.Fprintln(output, "  ai-provider preview v2 --provider groq --confirm-api-request")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "Legacy saved objective previews are retired; revisioned drafts enforce source freshness and request budgets.")
}

func parseAIProviderPreviewArgs(
	args []string,
) (app.AIProviderChoice, error) {
	fs := flag.NewFlagSet(
		"ai-provider preview",
		flag.ContinueOnError,
	)

	fs.SetOutput(io.Discard)

	var providerName string
	var confirmed bool

	fs.StringVar(
		&providerName,
		"provider",
		"auto",
		"preferred provider or auto",
	)

	fs.BoolVar(
		&confirmed,
		"confirm-api-request",
		false,
		"authorize live AI provider requests",
	)

	if err := fs.Parse(args); err != nil {
		return "", err
	}

	if fs.NArg() != 0 {
		return "", errors.New(
			"ai-provider preview does not accept positional arguments",
		)
	}

	if !confirmed {
		return "", errors.New(
			"live provider requests require --confirm-api-request; no API request was made",
		)
	}

	providerName = strings.ToLower(
		strings.TrimSpace(providerName),
	)

	if providerName == "auto" {
		return app.AIProviderAuto, nil
	}

	provider, _, err := lookupCLIProvider(providerName)
	if err != nil {
		return "", err
	}

	return provider, nil
}
