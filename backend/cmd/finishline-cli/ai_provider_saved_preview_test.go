package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestParseAIProviderSavedPreviewValidAuto(t *testing.T) {
	taskID := id.UUID{1}

	got, err := parseAIProviderSavedPreviewArgs(
		[]string{
			"--task-id",
			taskID.String(),
			"--provider",
			"auto",
			"--confirm-api-request",
		},
	)
	if err != nil {
		t.Fatalf("parse saved objective preview: %v", err)
	}

	if got.TaskID != taskID {
		t.Fatalf("Task ID = %s, want %s", got.TaskID, taskID)
	}

	if got.Provider != app.AIProviderAuto {
		t.Fatalf("provider = %s, want %s", got.Provider, app.AIProviderAuto)
	}
}

func TestParseAIProviderSavedPreviewSpecificProvider(t *testing.T) {
	taskID := id.UUID{1}

	got, err := parseAIProviderSavedPreviewArgs(
		[]string{
			"--task-id=" + taskID.String(),
			"--provider",
			"groq",
			"--confirm-api-request",
		},
	)
	if err != nil {
		t.Fatalf("parse Groq saved objective preview: %v", err)
	}

	if got.Provider != app.AIProviderGroq {
		t.Fatalf("provider = %s, want %s", got.Provider, app.AIProviderGroq)
	}
}

func TestParseAIProviderSavedPreviewRejectsInvalidInput(t *testing.T) {
	validTaskID := id.UUID{1}.String()

	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "missing Task ID",
			args: []string{"--confirm-api-request"},
			want: "--task-id is required",
		},
		{
			name: "invalid Task UUID",
			args: []string{
				"--task-id", "not-a-uuid",
				"--confirm-api-request",
			},
			want: "valid canonical Task UUID",
		},
		{
			name: "missing API confirmation",
			args: []string{"--task-id", validTaskID},
			want: "--confirm-api-request",
		},
		{
			name: "unknown provider",
			args: []string{
				"--task-id", validTaskID,
				"--provider", "unknown",
				"--confirm-api-request",
			},
			want: "unsupported provider",
		},
		{
			name: "unexpected positional argument",
			args: []string{
				"--task-id", validTaskID,
				"--confirm-api-request",
				"unexpected",
			},
			want: "positional arguments",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parseAIProviderSavedPreviewArgs(test.args)

			if err == nil {
				t.Fatal("expected input validation error")
			}

			if !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %q, want it to contain %q", err.Error(), test.want)
			}
		})
	}
}

func TestHasAIProviderSavedTaskFlag(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{
			name: "separate Task ID flag",
			args: []string{"--task-id", id.UUID{1}.String()},
			want: true,
		},
		{
			name: "inline Task ID flag",
			args: []string{"--task-id=" + id.UUID{1}.String()},
			want: true,
		},
		{
			name: "synthetic preview",
			args: []string{"--provider", "auto", "--confirm-api-request"},
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := hasAIProviderSavedTaskFlag(test.args)

			if got != test.want {
				t.Fatalf("has saved Task flag = %t, want %t", got, test.want)
			}
		})
	}
}

func TestAIProviderPreviewRoutesSavedTaskBeforeBootstrap(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeAIProviderPreview(
		[]string{
			"--task-id",
			"",
			"--confirm-api-request",
		},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected missing Task ID error")
	}

	if !strings.Contains(err.Error(), "--task-id is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAIProviderPreviewHelpIncludesSavedObjective(t *testing.T) {
	var output bytes.Buffer

	printAIProviderPreviewHelp(&output)

	for _, expected := range []string{
		"ai-provider preview --task-id UUID",
		"--task-id UUID",
		"saved objective",
		"freshness",
	} {
		if !strings.Contains(
			strings.ToLower(output.String()),
			strings.ToLower(expected),
		) {
			t.Errorf("preview help is missing %q", expected)
		}
	}
}
