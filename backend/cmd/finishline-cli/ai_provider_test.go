package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/app"
)

func TestExecuteAIProviderHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeAIProvider(
		[]string{"help"},
		cliOptions{},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatalf("execute AI provider help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE AI Provider Commands",
		"ai-provider list",
		"ai-provider set-key",
		"ai-provider remove-key",
		"ai-provider order",
		"ai-provider reset-order",
		"API keys are encrypted locally",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf(
				"AI provider help is missing %q",
				expected,
			)
		}
	}
}

func TestExecuteAIProviderRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeAIProvider(
		[]string{"unknown"},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected unknown AI provider command error")
	}
}

func TestExecuteAIProviderSetKeyRequiresProvider(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeAIProvider(
		[]string{"set-key"},
		cliOptions{},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected provider argument validation error")
	}
}

func TestParseAIProviderOrder(t *testing.T) {
	got, err := parseAIProviderOrder([]string{
		"GROQ",
		"OpenRouter",
		"deepseek",
	})
	if err != nil {
		t.Fatalf("parse provider order: %v", err)
	}

	want := []app.AIProviderChoice{
		app.AIProviderGroq,
		app.AIProviderOpenRouter,
		app.AIProviderDeepSeek,
	}

	if len(got) != len(want) {
		t.Fatalf(
			"provider count = %d, want %d",
			len(got),
			len(want),
		)
	}

	for index := range want {
		if got[index] != want[index] {
			t.Errorf(
				"provider at position %d = %q, want %q",
				index,
				got[index],
				want[index],
			)
		}
	}
}

func TestParseAIProviderOrderRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input []string
	}{
		{
			name: "empty",
		},
		{
			name:  "unknown provider",
			input: []string{"groq", "unknown"},
		},
		{
			name:  "duplicate provider",
			input: []string{"groq", "GROQ"},
		},
		{
			name: "too many providers",
			input: []string{
				"groq",
				"openrouter",
				"deepseek",
				"huggingface",
				"groq",
			},
		},
		{
			name:  "empty provider",
			input: []string{"groq", ""},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseAIProviderOrder(test.input); err == nil {
				t.Fatal("expected invalid provider order error")
			}
		})
	}
}

func TestExecuteHelpIncludesAIProvider(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := executeWithIO(
		[]string{"help"},
		&stdout,
		&stderr,
	); err != nil {
		t.Fatalf("execute main help: %v", err)
	}

	if !strings.Contains(
		stdout.String(),
		"ai-provider <command>",
	) {
		t.Fatal("main help does not list the AI provider command")
	}
}
