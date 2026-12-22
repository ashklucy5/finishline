package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

type privateLogValue struct{}

func (privateLogValue) LogValue() slog.Value {
	panic("custom log valuer must never execute")
}

func TestLoggerRedactsOpaqueApplicationValues(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(&output, slog.LevelDebug)

	type privateRecord struct {
		Title string
	}

	logger.With(
		"details", map[string]string{
			"apiKey": "hidden-map-value",
		},
		"lazy", privateLogValue{},
	).Info(
		"diagnostic event",
		"status", "ready",
		"record", privateRecord{
			Title: "hidden-struct-value",
		},
		"binary", []byte("hidden-byte-value"),
		slog.Group(
			"metadata",
			slog.String("accessToken", "hidden-token-value"),
			slog.String("APIKey", "hidden-key-value"),
			slog.String("request_id", "request-42"),
		),
	)

	raw := output.Bytes()

	var entry map[string]any

	if err := json.Unmarshal(raw, &entry); err != nil {
		t.Fatal(err)
	}

	for _, value := range []string{
		"hidden-map-value",
		"hidden-struct-value",
		"hidden-byte-value",
		"hidden-token-value",
		"hidden-key-value",
		"custom log valuer",
	} {
		if bytes.Contains(raw, []byte(value)) {
			t.Fatal("private diagnostic value leaked")
		}
	}

	for _, key := range []string{
		"details",
		"lazy",
		"record",
		"binary",
	} {
		if entry[key] != redactedValue {
			t.Fatalf(
				"opaque attribute %q was not redacted",
				key,
			)
		}
	}

	metadata, ok := entry["metadata"].(map[string]any)

	if !ok ||
		metadata["request_id"] != "request-42" ||
		metadata["accessToken"] != redactedValue ||
		metadata["APIKey"] != redactedValue ||
		entry["status"] != "ready" {
		t.Fatal("safe diagnostic fields were not preserved")
	}
}

func TestLoggerDoesNotExposeSourceDirectory(t *testing.T) {
	var output bytes.Buffer

	NewWithWriter(
		&output,
		slog.LevelInfo,
	).Info("diagnostic event")

	var entry struct {
		Source struct {
			File string `json:"file"`
			Line int    `json:"line"`
		} `json:"source"`
	}

	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	if entry.Source.File == "" ||
		entry.Source.Line < 1 ||
		strings.ContainsAny(entry.Source.File, "/\\") {
		t.Fatalf(
			"unexpected source metadata: %+v",
			entry.Source,
		)
	}
}
