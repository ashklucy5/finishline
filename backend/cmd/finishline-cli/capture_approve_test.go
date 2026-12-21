package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
)

func TestCaptureApproveCommandHelp(t *testing.T) {
	var output bytes.Buffer

	err := executeCapture(
		[]string{"approve", "--help"},
		cliOptions{},
		io.Discard,
		&output,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, flag := range []string{
		"-id",
		"-proposal-id",
		"-revision",
		"-digest",
		"-timezone",
		"-review-file",
		"-confirm",
	} {
		if !strings.Contains(output.String(), flag) {
			t.Fatalf("missing approval flag: %s", flag)
		}
	}
}

func TestCaptureApproveRequiresConfirmation(t *testing.T) {
	err := executeCapture(
		[]string{"approve"},
		cliOptions{},
		io.Discard,
		io.Discard,
	)

	if !errors.Is(
		err,
		approval.ErrCaptureApprovalConfirmation,
	) {
		t.Fatal("approval did not require explicit confirmation")
	}
}

func TestCaptureApproveRejectsInvalidIdentity(t *testing.T) {
	for _, args := range [][]string{
		{
			"approve",
			"--confirm",
		},
		{
			"approve",
			"--confirm",
			"--id", "018f0000-0000-7000-8000-000000000001",
			"--proposal-id", "invalid",
		},
		{
			"approve",
			"--confirm",
			"--id", "018f0000-0000-7000-8000-000000000001",
			"--proposal-id", "018f0000-0000-7000-8000-000000000002",
			"--revision", "0",
		},
	} {
		err := executeCapture(
			args,
			cliOptions{},
			io.Discard,
			io.Discard,
		)

		if err == nil {
			t.Fatalf(
				"accepted invalid approval arguments: %v",
				args,
			)
		}
	}
}
