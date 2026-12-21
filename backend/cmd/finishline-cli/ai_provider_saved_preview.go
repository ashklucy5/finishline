package main

import (
	"errors"
	"flag"
	"io"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type aiProviderSavedPreviewOptions struct {
	TaskID   id.UUID
	Provider app.AIProviderChoice
}

func hasAIProviderSavedTaskFlag(args []string) bool {
	for _, argument := range args {
		if argument == "--task-id" ||
			strings.HasPrefix(argument, "--task-id=") {
			return true
		}
	}

	return false
}

func parseAIProviderSavedPreviewArgs(
	args []string,
) (aiProviderSavedPreviewOptions, error) {
	fs := flag.NewFlagSet(
		"ai-provider preview saved objective",
		flag.ContinueOnError,
	)
	fs.SetOutput(io.Discard)

	var taskIDValue string
	var providerName string
	var confirmed bool

	fs.StringVar(
		&taskIDValue,
		"task-id",
		"",
		"existing Task UUID",
	)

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
		return aiProviderSavedPreviewOptions{}, err
	}

	if fs.NArg() != 0 {
		return aiProviderSavedPreviewOptions{},
			errors.New(
				"saved objective preview does not accept positional arguments",
			)
	}

	if strings.TrimSpace(taskIDValue) == "" {
		return aiProviderSavedPreviewOptions{},
			errors.New(
				"--task-id is required for saved objective preview",
			)
	}

	taskID, err := id.Parse(
		strings.TrimSpace(taskIDValue),
	)
	if err != nil || taskID.IsZero() {
		return aiProviderSavedPreviewOptions{},
			errors.New(
				"--task-id must be a valid canonical Task UUID",
			)
	}

	if !confirmed {
		return aiProviderSavedPreviewOptions{},
			errors.New(
				"saved objective provider requests require --confirm-api-request; no API request was made",
			)
	}

	providerName = strings.ToLower(
		strings.TrimSpace(providerName),
	)

	var provider app.AIProviderChoice

	if providerName == "auto" {
		provider = app.AIProviderAuto
	} else {
		provider, _, err = lookupCLIProvider(providerName)
		if err != nil {
			return aiProviderSavedPreviewOptions{}, err
		}
	}

	return aiProviderSavedPreviewOptions{
		TaskID:   taskID,
		Provider: provider,
	}, nil
}

func executeAIProviderSavedPreview(
	args []string,
	_ cliOptions,
	_ io.Writer,
	_ io.Writer,
) error {
	if _, err := parseAIProviderSavedPreviewArgs(args); err != nil {
		return err
	}

	return app.ErrAIBudgetedEvaluationRequired
}
