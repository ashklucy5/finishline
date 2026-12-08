package logging

import (
	"io"
	"log/slog"
	"strings"
)

const redactedValue = "[REDACTED]"

var sensitiveNames = map[string]struct{}{
	// Authentication and credentials.
	"password":       {},
	"passwd":         {},
	"secret":         {},
	"token":          {},
	"access_token":   {},
	"refresh_token":  {},
	"api_key":        {},
	"authorization":  {},
	"cookie":         {},
	"set_cookie":     {},
	"session":        {},
	"session_id":     {},
	"credential":     {},
	"credentials":    {},
	"private_key":    {},
	"encryption_key": {},
	"database_key":   {},
	"master_key":     {},
	"key":            {},

	// Private application content.
	"title":         {},
	"description":   {},
	"raw_text":      {},
	"content":       {},
	"body":          {},
	"payload":       {},
	"prompt":        {},
	"transcript":    {},
	"note":          {},
	"notes":         {},
	"message":       {},
	"text":          {},
	"project_title": {},
	"task_title":    {},
	"project_name":  {},
	"task_name":     {},

	// Potentially sensitive diagnostic information.
	"error":         {},
	"err":           {},
	"cause":         {},
	"error_message": {},
	"error_detail":  {},
}

// New creates the production JSON logger.
//
// Windows and other platforms use their default output writer.
// Android sends structured logs directly to Android Logcat.
func New(level slog.Level) *slog.Logger {
	return NewWithWriter(defaultWriter(), level)
}

// NewWithWriter creates a logger using the supplied output writer.
// It is primarily useful for testing and controlled output streams.
func NewWithWriter(
	output io.Writer,
	level slog.Level,
) *slog.Logger {
	if output == nil {
		output = io.Discard
	}

	handler := slog.NewJSONHandler(
		output,
		&slog.HandlerOptions{
			Level:       level,
			AddSource:   true,
			ReplaceAttr: redactAttribute,
		},
	)

	return slog.New(handler)
}

// redactAttribute removes sensitive values before they reach
// the JSON output handler.
//
// The groups argument allows nested sensitive groups to be
// redacted, including attributes attached with WithGroup.
func redactAttribute(
	groups []string,
	attribute slog.Attr,
) slog.Attr {
	if isSensitiveName(attribute.Key) {
		return slog.String(attribute.Key, redactedValue)
	}

	for _, group := range groups {
		if isSensitiveName(group) {
			return slog.String(attribute.Key, redactedValue)
		}
	}

	return attribute
}

// isSensitiveName recognizes sensitive attribute and group names.
// Matching is case-insensitive and supports common separators.
func isSensitiveName(name string) bool {
	normalized := strings.ToLower(
		strings.TrimSpace(name),
	)

	normalized = strings.NewReplacer(
		"-", "_",
		".", "_",
		" ", "_",
	).Replace(normalized)

	if _, exists := sensitiveNames[normalized]; exists {
		return true
	}

	sensitiveFragments := map[string]struct{}{
		// Credentials.
		"password":      {},
		"passwd":        {},
		"secret":        {},
		"token":         {},
		"authorization": {},
		"cookie":        {},
		"credential":    {},
		"credentials":   {},
		"private":       {},
		"encryption":    {},
		"master":        {},
		"key":           {},

		// Private application content.
		"title":       {},
		"description": {},
		"content":     {},
		"body":        {},
		"payload":     {},
		"prompt":      {},
		"transcript":  {},
		"note":        {},
		"notes":       {},
		"message":     {},
		"text":        {},
	}

	for _, part := range strings.Split(normalized, "_") {
		if _, exists := sensitiveFragments[part]; exists {
			return true
		}
	}

	return false
}
