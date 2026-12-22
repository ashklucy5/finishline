package logging

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"unicode"
)

const redactedValue = "[REDACTED]"

var sensitiveNames = map[string]struct{}{
	"password": {}, "passwd": {}, "secret": {}, "token": {},
	"access_token": {}, "refresh_token": {}, "api_key": {},
	"authorization": {}, "cookie": {}, "set_cookie": {},
	"session": {}, "session_id": {}, "credential": {}, "credentials": {},
	"private_key": {}, "encryption_key": {}, "database_key": {}, "master_key": {},
	"key": {}, "title": {}, "description": {}, "raw_text": {},
	"content": {}, "body": {}, "payload": {}, "prompt": {},
	"transcript": {}, "note": {}, "notes": {}, "message": {}, "text": {},
	"project_title": {}, "task_title": {}, "project_name": {}, "task_name": {},
	"error": {}, "err": {}, "cause": {}, "error_message": {}, "error_detail": {},
	"path": {}, "file_path": {}, "filename": {}, "file_name": {},
	"url": {}, "uri": {}, "query": {}, "email": {}, "username": {},
	"user_name": {}, "attachment_name": {}, "recovery_phrase": {},
	"recovery_code": {}, "answer": {}, "answers": {}, "obstacles": {},
	"progress": {}, "reason": {}, "reason_text": {},
}

var sensitiveFragments = map[string]struct{}{
	"password": {}, "passwd": {}, "secret": {}, "token": {},
	"authorization": {}, "cookie": {}, "credential": {}, "credentials": {},
	"private": {}, "encryption": {}, "master": {}, "key": {},
	"title": {}, "description": {}, "content": {}, "body": {},
	"payload": {}, "prompt": {}, "transcript": {}, "note": {},
	"notes": {}, "message": {}, "text": {}, "path": {},
	"filename": {}, "url": {}, "uri": {}, "email": {},
}

func New(level slog.Level) *slog.Logger {
	return NewWithWriter(defaultWriter(), level)
}

func NewWithWriter(output io.Writer, level slog.Level) *slog.Logger {
	if output == nil {
		output = io.Discard
	}

	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level:       level,
		AddSource:   true,
		ReplaceAttr: redactAttribute,
	})

	return slog.New(privacyHandler{next: handler})
}

// Only explicit scalar diagnostic values and named slog groups are accepted.
// Never reflect arbitrary application objects or execute custom LogValuers.
type privacyHandler struct {
	next slog.Handler
}

func (h privacyHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h privacyHandler) Handle(ctx context.Context, record slog.Record) error {
	safe := slog.NewRecord(
		record.Time,
		record.Level,
		record.Message,
		record.PC,
	)

	record.Attrs(func(attr slog.Attr) bool {
		safe.AddAttrs(sanitizeAttribute(attr))
		return true
	})

	return h.next.Handle(ctx, safe)
}

func (h privacyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	safe := make([]slog.Attr, len(attrs))

	for i, attr := range attrs {
		safe[i] = sanitizeAttribute(attr)
	}

	return privacyHandler{
		next: h.next.WithAttrs(safe),
	}
}

func (h privacyHandler) WithGroup(name string) slog.Handler {
	return privacyHandler{
		next: h.next.WithGroup(name),
	}
}

func sanitizeAttribute(attr slog.Attr) slog.Attr {
	if attr.Key == "" &&
		attr.Value.Kind() == slog.KindAny &&
		attr.Value.Any() == nil {
		return attr
	}

	if isSensitiveName(attr.Key) {
		return slog.String(attr.Key, redactedValue)
	}

	switch attr.Value.Kind() {
	case slog.KindAny, slog.KindLogValuer:
		return slog.String(attr.Key, redactedValue)

	case slog.KindGroup:
		children := attr.Value.Group()
		safe := make([]slog.Attr, len(children))

		for i, child := range children {
			safe[i] = sanitizeAttribute(child)
		}

		return slog.Attr{
			Key:   attr.Key,
			Value: slog.GroupValue(safe...),
		}

	default:
		return attr
	}
}

// ReplaceAttr also protects groups created with WithGroup and the built-in
// source location. Keep the filename and line, not the local directory.
func redactAttribute(groups []string, attr slog.Attr) slog.Attr {
	if isSensitiveName(attr.Key) {
		return slog.String(attr.Key, redactedValue)
	}

	for _, group := range groups {
		if isSensitiveName(group) {
			return slog.String(attr.Key, redactedValue)
		}
	}

	if len(groups) == 0 && attr.Key == slog.SourceKey {
		if source, ok := attr.Value.Any().(*slog.Source); ok && source != nil {
			safe := *source

			if safe.File != "" {
				safe.File = filepath.Base(safe.File)
			}

			return slog.Any(attr.Key, &safe)
		}
	}

	return attr
}

func isSensitiveName(name string) bool {
	normalized := normalizeAttributeName(name)

	if _, exists := sensitiveNames[normalized]; exists {
		return true
	}

	for _, part := range strings.Split(normalized, "_") {
		if _, exists := sensitiveFragments[part]; exists {
			return true
		}
	}

	return false
}

// Recognize snake_case, kebab-case, camelCase, PascalCase and acronyms.
func normalizeAttributeName(name string) string {
	runes := []rune(strings.TrimSpace(name))
	var normalized strings.Builder

	for i, current := range runes {
		if !unicode.IsLetter(current) && !unicode.IsDigit(current) {
			normalized.WriteByte('_')
			continue
		}

		if i > 0 && unicode.IsUpper(current) {
			previous := runes[i-1]

			nextLower := i+1 < len(runes) &&
				unicode.IsLower(runes[i+1])

			if unicode.IsLower(previous) ||
				unicode.IsDigit(previous) ||
				(unicode.IsUpper(previous) && nextLower) {
				normalized.WriteByte('_')
			}
		}

		normalized.WriteRune(unicode.ToLower(current))
	}

	return normalized.String()
}
