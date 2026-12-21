package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/app"
)

func TestAIProviderLivePreviewsRequireBudgetedLifecycle(
	t *testing.T,
) {
	tests := [][]string{
		{
			"preview",
			"--confirm-api-request",
		},
		{
			"preview",
			"--task-id",
			"11111111-1111-4111-8111-111111111111",
			"--confirm-api-request",
		},
		{
			"preview",
			"v2",
			"--provider",
			"groq",
			"--confirm-api-request",
		},
	}

	for _, args := range tests {
		var stdout bytes.Buffer
		var stderr bytes.Buffer

		err := executeAIProvider(
			args,
			cliOptions{},
			&stdout,
			&stderr,
		)

		if !errors.Is(err, app.ErrAIBudgetedEvaluationRequired) {
			t.Fatalf("%v: unexpected error: %v", args, err)
		}

		if stdout.Len() != 0 {
			t.Fatalf("%v returned unexpected proposal", args)
		}
	}
}
