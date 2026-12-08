package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecuteTagHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"tag"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute Tag help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Classification - Tag Commands",
		"tag create",
		"tag list",
		"tag show TAG_ID",
		"tag link",
		"tag unlink",
		"tag list-by-task",
		"tag list-by-tag",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("Tag help output missing %q", expected)
		}
	}
}

func TestExecuteTagCreateRequiresName(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"tag", "create"},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--name is required") {
		t.Fatalf("got %v, want missing Tag name validation", err)
	}
}

func TestExecuteTagShowRejectsInvalidID(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"tag", "show", "invalid-id"},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "invalid Tag ID") {
		t.Fatalf("got %v, want invalid Tag ID validation", err)
	}
}

func TestExecuteTagLinkRequiresTaskAndTagIDs(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"tag", "link"},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "--task-id is required") {
		t.Fatalf("got %v, want missing Task ID validation", err)
	}
}

func TestExecuteTagRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"tag", "unknown"},
		&stdout,
		&stderr,
	)

	if err == nil || !strings.Contains(err.Error(), "unknown Tag command") {
		t.Fatalf("got %v, want unknown Tag command error", err)
	}
}
