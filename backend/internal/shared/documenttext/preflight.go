package documenttext

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Screen rejects unsupported formats and oversized sources
// before decryption.
func Screen(
	fileName, mimeType string,
	size int64,
) (Result, bool) {
	_, reason := selectFormat(fileName, mimeType)

	if reason != "" {
		return result(
			StatusUnsupported,
			reason,
			"none",
		), false
	}

	if size < 0 || size > MaxSourceBytes {
		return result(
			StatusRejected,
			"source_too_large",
			"none",
		), false
	}

	return Result{}, true
}

// ValidateResult protects the storage boundary from malformed
// or inconsistent extraction output.
func ValidateResult(v Result) error {
	invalid := errors.New("invalid extracted document result")

	if v.ExtractorVersion != EngineVersion {
		return invalid
	}

	switch v.Extractor {
	case "none",
		"text_utf8",
		"text_utf16le",
		"text_utf16be",
		"docx_main":
	default:
		return invalid
	}

	switch v.Status {
	case StatusIndexed:
		if v.ReasonCode != "" ||
			v.Extractor == "none" ||
			v.ExtractedRunes < 1 ||
			v.ExtractedRunes > MaxTextRunes ||
			len(v.Chunks) < 1 ||
			len(v.Chunks) > MaxChunks {

			return invalid
		}

	case StatusEmpty:
		if v.ReasonCode != "no_text" {
			return invalid
		}

	case StatusUnsupported:
		if v.ReasonCode != "unsupported_format" &&
			v.ReasonCode != "format_mismatch" {

			return invalid
		}

	case StatusRejected:
		switch v.ReasonCode {
		case "source_too_large",
			"invalid_encoding",
			"invalid_text",
			"invalid_docx",
			"container_limit",
			"text_limit":
		default:
			return invalid
		}

	case StatusFailed:
		if v.ReasonCode != "attachment_integrity" &&
			v.ReasonCode != "attachment_read" {

			return invalid
		}

	default:
		return invalid
	}

	if v.Status != StatusIndexed {
		if v.ExtractedRunes != 0 || len(v.Chunks) != 0 {
			return invalid
		}

		return nil
	}

	var previous []rune
	previousEnd := 0

	for i, chunk := range v.Chunks {
		if chunk.Ordinal != i ||
			chunk.StartRune < 0 ||
			chunk.EndRune <= chunk.StartRune ||
			chunk.EndRune > v.ExtractedRunes ||
			chunk.EndRune-chunk.StartRune > MaxChunkRunes ||
			!utf8.ValidString(chunk.Body) ||
			strings.ContainsRune(chunk.Body, 0) {

			return invalid
		}

		body := []rune(chunk.Body)

		if len(body) != chunk.EndRune-chunk.StartRune {
			return invalid
		}

		if i == 0 {
			if chunk.StartRune != 0 {
				return invalid
			}
		} else {
			if chunk.StartRune != previousEnd-ChunkOverlapRunes ||
				chunk.EndRune <= previousEnd ||
				len(previous) < ChunkOverlapRunes ||
				len(body) < ChunkOverlapRunes ||
				string(previous[len(previous)-ChunkOverlapRunes:]) !=
					string(body[:ChunkOverlapRunes]) {

				return invalid
			}
		}

		previous = body
		previousEnd = chunk.EndRune
	}

	if previousEnd != v.ExtractedRunes {
		return invalid
	}

	return nil
}
