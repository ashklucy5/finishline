package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactsSensitiveAttributes(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(
		&output,
		slog.LevelDebug,
	)

	logger.Info(
		"project updated",
		"password", "super-secret-password",
		"api_key", "private-api-key",
		"database_key", "encryption-master-key",
		"project_title", "Private Project",
		"task_description", "Confidential task",
		"status", "active",
	)

	result := output.String()

	secrets := []string{
		"super-secret-password",
		"private-api-key",
		"encryption-master-key",
		"Private Project",
		"Confidential task",
	}

	for _, secret := range secrets {
		if strings.Contains(result, secret) {
			t.Errorf(
				"sensitive value leaked into log output: %q",
				secret,
			)
		}
	}

	if !strings.Contains(result, redactedValue) {
		t.Fatal("redaction marker was not written")
	}

	if !strings.Contains(result, "active") {
		t.Fatal("non-sensitive status was unexpectedly redacted")
	}
}

func TestRedactsCompoundCredentialNames(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(
		&output,
		slog.LevelInfo,
	)

	logger.Info(
		"authentication event",
		"database_password", "db-secret",
		"auth_token", "auth-secret",
		"storage_encryption_key", "storage-secret",
	)

	result := output.String()

	for _, secret := range []string{
		"db-secret",
		"auth-secret",
		"storage-secret",
	} {
		if strings.Contains(result, secret) {
			t.Errorf("credential leaked: %q", secret)
		}
	}
}

func TestRedactsNestedSensitiveGroups(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(
		&output,
		slog.LevelInfo,
	)

	logger.Info(
		"request processed",
		slog.Group(
			"metadata",
			slog.String("request_id", "request-123"),
			slog.String("access-token", "nested-secret"),
		),
	)

	result := output.String()

	if strings.Contains(result, "nested-secret") {
		t.Fatal("nested token was not redacted")
	}

	if !strings.Contains(result, "request-123") {
		t.Fatal("safe request ID was unexpectedly redacted")
	}
}

func TestRedactsSensitiveWithAttrs(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(
		&output,
		slog.LevelInfo,
	)

	scopedLogger := logger.With(
		"refresh_token",
		"bound-secret",
	)

	scopedLogger.Info(
		"application initialized",
		"component",
		"projects",
	)

	result := output.String()

	if strings.Contains(result, "bound-secret") {
		t.Fatal("sensitive With attribute was not redacted")
	}

	if !strings.Contains(result, "projects") {
		t.Fatal("safe component attribute was lost")
	}
}

func TestRedactsSensitiveWithGroup(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(
		&output,
		slog.LevelInfo,
	)

	scopedLogger := logger.WithGroup("credentials")

	scopedLogger.Info(
		"credential inspection",
		"username", "private-user",
		"status", "authenticated",
	)

	result := output.String()

	if strings.Contains(result, "private-user") {
		t.Fatal("sensitive group content was not redacted")
	}

	if strings.Contains(result, "authenticated") {
		t.Fatal("sensitive group status was not redacted")
	}
}

func TestLoggerRespectsMinimumLevel(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(
		&output,
		slog.LevelWarn,
	)

	logger.Info("this should not appear")
	logger.Warn("this should appear")

	result := output.String()

	if strings.Contains(result, "this should not appear") {
		t.Fatal("logger emitted a message below its minimum level")
	}

	if !strings.Contains(result, "this should appear") {
		t.Fatal("logger omitted a warning")
	}
}

func TestLoggerProducesJSON(t *testing.T) {
	var output bytes.Buffer

	logger := NewWithWriter(
		&output,
		slog.LevelInfo,
	)

	logger.Info(
		"application started",
		"component",
		"bootstrap",
	)

	result := output.String()

	for _, expected := range []string{
		`"level":"INFO"`,
		`"msg":"application started"`,
		`"component":"bootstrap"`,
		`"source"`,
	} {
		if !strings.Contains(result, expected) {
			t.Errorf(
				"JSON output does not contain %q",
				expected,
			)
		}
	}
}

func TestNilWriterDoesNotPanic(t *testing.T) {
	logger := NewWithWriter(
		nil,
		slog.LevelInfo,
	)

	logger.Info("safe discard")
}
