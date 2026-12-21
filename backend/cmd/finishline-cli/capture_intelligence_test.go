package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestCaptureAnalyzeCommandHelp(t *testing.T) {
	var output bytes.Buffer
	if err := executeCapture([]string{"help"}, cliOptions{}, &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "capture analyze --id UUID --timezone IANA") {
		t.Fatal("capture analysis is missing from CLI help")
	}
	output.Reset()
	if err := executeCapture([]string{"analyze", "--help"}, cliOptions{}, io.Discard, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "-timezone") || !strings.Contains(output.String(), "-id") {
		t.Fatal("capture analysis flags are missing")
	}
}

func TestCaptureAnalyzeRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"analyze"},
		{"analyze", "--id", "invalid", "--timezone", "UTC"},
		{"analyze", "--id", "018f0000-0000-7000-8000-000000000001"},
		{"analyze", "--id", "018f0000-0000-7000-8000-000000000001", "--timezone", "Local"},
		{"analyze", "--id", "018f0000-0000-7000-8000-000000000001", "--timezone", "UTC", "unexpected"},
	} {
		if err := executeCapture(args, cliOptions{}, io.Discard, io.Discard); err == nil {
			t.Fatalf("accepted invalid arguments: %v", args)
		}
	}
}
