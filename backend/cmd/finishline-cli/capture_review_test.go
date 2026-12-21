package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestCaptureReviewCommandHelp(t *testing.T) {
	var output bytes.Buffer

	err := executeCapture(
		[]string{"review", "--help"},
		cliOptions{},
		io.Discard,
		&output,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, flag := range []string{
		"-id",
		"-timezone",
		"-review-file",
	} {
		if !strings.Contains(output.String(), flag) {
			t.Fatalf("missing review flag %s", flag)
		}
	}
}

func TestCaptureReviewRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"review"},
		{
			"review",
			"--id", "invalid",
			"--timezone", "UTC",
		},
		{
			"review",
			"--id", "018f0000-0000-7000-8000-000000000001",
			"--timezone", "Local",
		},
		{
			"review",
			"--id", "018f0000-0000-7000-8000-000000000001",
			"--timezone", "UTC",
		},
	} {
		err := executeCapture(
			args,
			cliOptions{},
			io.Discard,
			io.Discard,
		)
		if err == nil {
			t.Fatalf("accepted invalid arguments: %v", args)
		}
	}
}

func TestCaptureReviewDocumentValidation(t *testing.T) {
	valid := []byte(`{
		"title":"Research manuscript",
		"playbook_id":"thesis-project",
		"scope":"Prepare manuscript",
		"done":"Ready for submission",
		"task_minutes":{
			"prepare-submission":20
		}
	}`)

	result, err := decodeCaptureReview(valid)
	if err != nil {
		t.Fatal(err)
	}

	if result.Title != "Research manuscript" ||
		result.TaskMinutes["prepare-submission"] != 20 {
		t.Fatal("review input was not decoded correctly")
	}

	for _, raw := range [][]byte{
		nil,
		[]byte(`{"unknown":true}`),
		[]byte(`{"title":1}`),
		[]byte(`{} {}`),
		[]byte(`{"task_minutes":{"task":"20"}}`),
		make([]byte, maxReviewFileBytes+1),
	} {
		if _, err := decodeCaptureReview(raw); err == nil {
			t.Fatal("accepted invalid review document")
		}
	}
}
