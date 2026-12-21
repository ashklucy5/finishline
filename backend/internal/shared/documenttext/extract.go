// Package documenttext provides bounded, deterministic, offline
// document text extraction.
//
// The caller must authenticate and verify the source attachment
// before passing its contents to this package.
package documenttext

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"mime"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	EngineVersion     = 1
	MaxSourceBytes    = 16 << 20
	MaxExpandedBytes  = 16 << 20
	MaxTextRunes      = 500000
	MaxChunkRunes     = 1200
	ChunkOverlapRunes = 160
	MaxChunks         = 1000
)

const (
	StatusIndexed     = "indexed"
	StatusEmpty       = "empty"
	StatusUnsupported = "unsupported"
	StatusRejected    = "rejected"
	StatusFailed      = "failed"
)

var ErrInvalidContext = errors.New(
	"document extraction requires a context",
)

type Chunk struct {
	Ordinal   int
	StartRune int
	EndRune   int
	Body      string
}

type Result struct {
	Status           string
	ReasonCode       string
	Extractor        string
	ExtractorVersion int
	ExtractedRunes   int
	Chunks           []Chunk
}

func result(
	status, reason, extractor string,
) Result {
	return Result{
		Status:           status,
		ReasonCode:       reason,
		Extractor:        extractor,
		ExtractorVersion: EngineVersion,
		Chunks:           []Chunk{},
	}
}

// Extract processes verified source bytes without accessing
// the filesystem or network.
//
// Chunk offsets refer to normalized text, not original byte
// positions or rendered document pages.
func Extract(
	ctx context.Context,
	fileName, mimeType string,
	source []byte,
) (Result, error) {
	if ctx == nil {
		return Result{}, ErrInvalidContext
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	format, reason := selectFormat(fileName, mimeType)

	if reason != "" {
		return result(
			StatusUnsupported,
			reason,
			"none",
		), nil
	}

	if len(source) > MaxSourceBytes {
		return result(
			StatusRejected,
			"source_too_large",
			"none",
		), nil
	}

	var raw, extractor string
	var err error

	switch format {
	case "text":
		raw, extractor, reason = decodeText(source)

	case "docx":
		extractor = "docx_main"
		raw, reason, err = extractDOCX(ctx, source)
	}

	if err != nil {
		return Result{}, err
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	if reason != "" {
		return result(
			StatusRejected,
			reason,
			extractor,
		), nil
	}

	normalized, reason, err := normalizeText(ctx, raw)
	if err != nil {
		return Result{}, err
	}

	if reason != "" {
		return result(
			StatusRejected,
			reason,
			extractor,
		), nil
	}

	if len(normalized) == 0 {
		return result(
			StatusEmpty,
			"no_text",
			extractor,
		), nil
	}

	chunks, err := makeChunks(ctx, normalized)
	if err != nil {
		return Result{}, err
	}

	if len(chunks) > MaxChunks {
		return result(
			StatusRejected,
			"text_limit",
			extractor,
		), nil
	}

	out := result(StatusIndexed, "", extractor)
	out.ExtractedRunes = len(normalized)
	out.Chunks = chunks

	return out, nil
}

// selectFormat conservatively checks both file extension
// and declared MIME type.
func selectFormat(
	fileName, mimeType string,
) (string, string) {
	ext := strings.ToLower(filepath.Ext(fileName))

	media, _, err := mime.ParseMediaType(mimeType)
	if err != nil {
		return "", "format_mismatch"
	}

	media = strings.ToLower(media)

	plainMIME := media == "text/plain" ||
		media == "text/markdown" ||
		media == "text/csv" ||
		media == "application/json" ||
		media == "application/xml" ||
		media == "text/xml" ||
		media == "text/tab-separated-values"

	generic := media == "application/octet-stream"

	const docxMIME = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

	switch ext {
	case ".txt",
		".md",
		".markdown",
		".csv",
		".tsv",
		".json",
		".xml",
		".log":

		if plainMIME || generic {
			return "text", ""
		}

		return "", "format_mismatch"

	case ".docx":
		if media == docxMIME ||
			generic ||
			media == "application/zip" ||
			media == "application/x-zip-compressed" {
			return "docx", ""
		}

		return "", "format_mismatch"

	case "":
		if plainMIME {
			return "text", ""
		}

		if media == docxMIME {
			return "docx", ""
		}
	}

	return "", "unsupported_format"
}

func decodeText(
	source []byte,
) (string, string, string) {
	var order binary.ByteOrder

	extractor := "text_utf8"

	switch {
	case bytes.HasPrefix(source, []byte{0xff, 0xfe}):
		order = binary.LittleEndian
		extractor = "text_utf16le"
		source = source[2:]

	case bytes.HasPrefix(source, []byte{0xfe, 0xff}):
		order = binary.BigEndian
		extractor = "text_utf16be"
		source = source[2:]

	default:
		source = bytes.TrimPrefix(
			source,
			[]byte{0xef, 0xbb, 0xbf},
		)

		if !utf8.Valid(source) {
			return "", extractor, "invalid_encoding"
		}

		return string(source), extractor, ""
	}

	if len(source)%2 != 0 {
		return "", extractor, "invalid_encoding"
	}

	units := make([]uint16, len(source)/2)
	defer clear(units)

	for i := range units {
		units[i] = order.Uint16(
			source[2*i : 2*i+2],
		)
	}

	// Reject malformed surrogate pairs instead of
	// silently replacing invalid source characters.
	for i := 0; i < len(units); i++ {
		u := units[i]

		if u >= 0xd800 && u <= 0xdbff {
			if i+1 >= len(units) ||
				units[i+1] < 0xdc00 ||
				units[i+1] > 0xdfff {
				return "", extractor, "invalid_encoding"
			}

			i++
		} else if u >= 0xdc00 && u <= 0xdfff {
			return "", extractor, "invalid_encoding"
		}
	}

	decoded := utf16.Decode(units)
	defer clear(decoded)

	return string(decoded), extractor, ""
}

// normalizeText preserves paragraph boundaries while normalizing
// whitespace. It rejects binary control characters.
//
// Oversized text is rejected explicitly rather than truncated.
func normalizeText(
	ctx context.Context,
	source string,
) ([]rune, string, error) {
	out := make(
		[]rune,
		0,
		min(len(source), MaxTextRunes),
	)

	pendingSpace := false
	pendingLines := 0
	prevCR := false
	count := 0

	for _, r := range source {
		count++

		if count&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, "", err
			}
		}

		if r == '\r' || r == '\n' {
			if !(r == '\n' && prevCR) {
				pendingLines = min(pendingLines+1, 2)
			}

			prevCR = r == '\r'
			pendingSpace = false

			continue
		}

		prevCR = false

		if unicode.IsControl(r) && r != '\t' {
			return nil, "invalid_text", nil
		}

		if unicode.IsSpace(r) {
			if pendingLines == 0 {
				pendingSpace = true
			}

			continue
		}

		if len(out) > 0 {
			if pendingLines > 0 {
				for range pendingLines {
					out = append(out, '\n')
				}
			} else if pendingSpace {
				out = append(out, ' ')
			}
		}

		pendingLines = 0
		pendingSpace = false

		out = append(out, r)

		if len(out) > MaxTextRunes {
			return nil, "text_limit", nil
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, "", err
	}

	return out, "", nil
}

func makeChunks(
	ctx context.Context,
	text []rune,
) ([]Chunk, error) {
	out := []Chunk{}

	for start := 0; start < len(text); {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		end := min(
			start+MaxChunkRunes,
			len(text),
		)

		if end < len(text) {
			floor := start + 900
			boundary := 0

			// Priority 1: paragraph or line boundary.
			for i := end - 1; i >= floor; i-- {
				if text[i] == '\n' {
					boundary = i + 1
					break
				}
			}

			// Priority 2: sentence boundary.
			if boundary == 0 {
				for i := end - 1; i >= floor; i-- {
					switch text[i] {
					case '。', '！', '？':
						boundary = i + 1

					case '.', '!', '?':
						if unicode.IsSpace(text[i+1]) {
							boundary = i + 1
						}
					}

					if boundary != 0 {
						break
					}
				}
			}

			// Priority 3: word boundary.
			if boundary == 0 {
				for i := end - 1; i >= floor; i-- {
					if text[i] == ' ' {
						boundary = i + 1
						break
					}
				}
			}

			// Priority 4: bounded Unicode character split.
			if boundary != 0 {
				end = boundary
			}
		}

		out = append(out, Chunk{
			Ordinal:   len(out),
			StartRune: start,
			EndRune:   end,
			Body:      string(text[start:end]),
		})

		if end == len(text) {
			break
		}

		start = end - ChunkOverlapRunes
	}

	return out, nil
}
