package main

import (
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/app"
)

func TestParseAIProviderPreviewRequiresConfirmation(t *testing.T) {
	_, err := parseAIProviderPreviewArgs(
		[]string{"--provider", "groq"},
	)

	if err == nil {
		t.Fatal("expected explicit API confirmation requirement")
	}

	if !strings.Contains(
		err.Error(),
		"--confirm-api-request",
	) {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestParseAIProviderPreviewAuto(t *testing.T) {
	got, err := parseAIProviderPreviewArgs(
		[]string{
			"--provider",
			"auto",
			"--confirm-api-request",
		},
	)

	if err != nil {
		t.Fatalf("parse auto provider: %v", err)
	}

	if got != app.AIProviderAuto {
		t.Fatalf(
			"provider = %q, want %q",
			got,
			app.AIProviderAuto,
		)
	}
}

func TestParseAIProviderPreviewSpecificProvider(t *testing.T) {
	tests := []struct {
		name string
		want app.AIProviderChoice
	}{
		{
			name: "groq",
			want: app.AIProviderGroq,
		},
		{
			name: "openrouter",
			want: app.AIProviderOpenRouter,
		},
		{
			name: "deepseek",
			want: app.AIProviderDeepSeek,
		},
		{
			name: "huggingface",
			want: app.AIProviderHuggingFace,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseAIProviderPreviewArgs(
				[]string{
					"--provider",
					test.name,
					"--confirm-api-request",
				},
			)

			if err != nil {
				t.Fatalf(
					"parse provider: %v",
					err,
				)
			}

			if got != test.want {
				t.Fatalf(
					"provider = %q, want %q",
					got,
					test.want,
				)
			}
		})
	}
}

func TestParseAIProviderPreviewRejectsUnknownProvider(t *testing.T) {
	_, err := parseAIProviderPreviewArgs(
		[]string{
			"--provider",
			"unknown",
			"--confirm-api-request",
		},
	)

	if err == nil {
		t.Fatal("expected unsupported provider error")
	}
}

func TestParseAIProviderPreviewRejectsUnexpectedArguments(t *testing.T) {
	_, err := parseAIProviderPreviewArgs(
		[]string{
			"--provider",
			"auto",
			"--confirm-api-request",
			"unexpected",
		},
	)

	if err == nil {
		t.Fatal("expected positional argument validation error")
	}
}
