package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestAIPreviewFixtureCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	err := executeWithIO([]string{
		"ai-preview", "fixture", "--provider", "fixture", "--action", "preview",
	}, &stdout, &stderr)

	if err != nil {
		t.Fatalf("command failed: %v\n%s", err, stderr.String())
	}

	for _, want := range []string{
		"Status: preview_ready",
		"Score: 85.00%",
		"95% quality target: not reached (guidance only; not a blocker)",
		"OPTIONAL CLARIFICATION",
		"What size should the organizer print?",
		"Known active effort: 55 minutes",
		"Dependency links: 3",
		"no task, project, dependency, schedule or objective journal was created or changed",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("output missing %q:\n%s", want, stdout.String())
		}
	}
}
