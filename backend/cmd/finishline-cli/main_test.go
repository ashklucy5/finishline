package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecuteVersion(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"version"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute version: %v", err)
	}

	if !strings.Contains(stdout.String(), "FINISHLINE") {
		t.Fatalf("unexpected version output: %s", stdout.String())
	}
}

func TestExecuteHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"help"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute help: %v", err)
	}

	for _, expected := range []string{
		"Usage:",
		"capture add",
		"project create",
		"project list",
		"project update",
		"life-area create",
		"life-area list",
		"goal create",
		"goal list",
		"goal status ID",
		"--data-dir",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("help output missing %q", expected)
		}
	}
}

func TestExecuteCaptureHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"capture"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute capture help: %v", err)
	}

	for _, expected := range []string{
		"Capture Commands",
		"capture add",
		"capture process ID",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("capture help missing %q", expected)
		}
	}
}

func TestExecuteUnknownCaptureCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"capture", "unknown"},
		&stdout,
		&stderr,
	)
	if err == nil {
		t.Fatal("expected unknown capture command error")
	}
}

func TestExecuteProjectHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"project"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute project help: %v", err)
	}

	if !strings.Contains(stdout.String(), "Project Commands") {
		t.Fatalf("unexpected project help: %s", stdout.String())
	}
}

func TestExecuteLifeAreaHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"life-area"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute life-area help: %v", err)
	}

	for _, expected := range []string{
		"Life Area Commands",
		"life-area create",
		"life-area list",
		"life-area update ID",
		"life-area archive ID",
		"life-area restore ID",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("life-area help missing %q", expected)
		}
	}
}

func TestExecuteGoalHelp(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"goal"},
		&stdout,
		&stderr,
	)
	if err != nil {
		t.Fatalf("execute goal help: %v", err)
	}

	for _, expected := range []string{
		"FINISHLINE Goal Commands",
		"goal create",
		"goal list",
		"goal show ID",
		"goal update ID",
		"goal status ID",
		"goal archive ID",
		"goal restore ID",
		"draft, active, paused, completed, cancelled",
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("goal help missing %q", expected)
		}
	}
}

func TestExecuteUnknownGoalCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"goal", "unknown"},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected unknown goal command error")
	}
}

func TestExecuteUnknownLifeAreaCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"life-area", "unknown"},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected unknown life-area command error")
	}
}

func TestExecuteUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"unknown"},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected unknown command error")
	}
}

func TestExecuteUnknownProjectCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"project", "unknown"},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected unknown project command error")
	}
}

func TestExecuteVersionRejectsExtraArguments(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"version", "unexpected"},
		&stdout,
		&stderr,
	)

	if err == nil {
		t.Fatal("expected argument validation error")
	}
}

func TestExecuteRootHelpFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := executeWithIO(
		[]string{"--help"},
		&stdout,
		&stderr,
	)

	if err != nil {
		t.Fatalf("execute help flag: %v", err)
	}

	if !strings.Contains(stdout.String(), "FINISHLINE") {
		t.Fatal("expected help output")
	}
}
