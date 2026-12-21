package documenttext

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

const (
	maxContainerEntries = 4096
	maxXMLDepth         = 128

	wordNamespace = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

	strictWordNamespace = "http://purl.oclc.org/ooxml/wordprocessingml/main"
)

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.r.Read(p)
}

// extractDOCX reads only the main WordprocessingML document.
//
// It does not extract ZIP entries to disk, execute macros,
// follow external relationships or open embedded objects.
func extractDOCX(
	ctx context.Context,
	source []byte,
) (string, string, error) {
	archive, err := zip.NewReader(
		bytes.NewReader(source),
		int64(len(source)),
	)
	if err != nil {
		return "", "invalid_docx", nil
	}

	if len(archive.File) > maxContainerEntries {
		return "", "container_limit", nil
	}

	var entry *zip.File

	for _, f := range archive.File {
		if err := ctx.Err(); err != nil {
			return "", "", err
		}

		if f.Name == "word/document.xml" {
			if entry != nil || f.FileInfo().IsDir() {
				return "", "invalid_docx", nil
			}

			entry = f
		}
	}

	if entry == nil {
		return "", "invalid_docx", nil
	}

	if entry.UncompressedSize64 > MaxExpandedBytes {
		return "", "container_limit", nil
	}

	reader, err := entry.Open()
	if err != nil {
		return "", "invalid_docx", nil
	}
	defer reader.Close()

	expanded, err := io.ReadAll(
		io.LimitReader(
			contextReader{
				ctx: ctx,
				r:   reader,
			},
			int64(MaxExpandedBytes)+1,
		),
	)

	defer clear(expanded)

	if err != nil {
		if ctx.Err() != nil {
			return "", "", ctx.Err()
		}

		return "", "invalid_docx", nil
	}

	if len(expanded) > MaxExpandedBytes {
		return "", "container_limit", nil
	}

	return parseWordXML(ctx, expanded)
}

func parseWordXML(
	ctx context.Context,
	source []byte,
) (string, string, error) {
	source = bytes.TrimPrefix(
		source,
		[]byte{0xef, 0xbb, 0xbf},
	)

	decoder := xml.NewDecoder(
		contextReader{
			ctx: ctx,
			r:   bytes.NewReader(source),
		},
	)

	var text strings.Builder
	var namespace string

	depth := 0
	bodyDepth := 0
	skipDepth := 0
	textDepth := 0

	hasRoot := false
	hasBody := false

	for {
		if err := ctx.Err(); err != nil {
			return "", "", err
		}

		token, err := decoder.Token()

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			if ctx.Err() != nil {
				return "", "", ctx.Err()
			}

			return "", "invalid_docx", nil
		}

		switch t := token.(type) {
		case xml.Directive:
			// Reject DTDs and entity declarations.
			return "", "invalid_docx", nil

		case xml.StartElement:
			depth++

			if depth > maxXMLDepth {
				return "", "container_limit", nil
			}

			if depth == 1 {
				if hasRoot ||
					t.Name.Local != "document" ||
					(t.Name.Space != wordNamespace &&
						t.Name.Space != strictWordNamespace) {
					return "", "invalid_docx", nil
				}

				hasRoot = true
				namespace = t.Name.Space
			}

			if depth == 2 &&
				t.Name.Space == namespace &&
				t.Name.Local == "body" {

				if hasBody {
					return "", "invalid_docx", nil
				}

				hasBody = true
				bodyDepth = depth
			}

			if bodyDepth == 0 || skipDepth != 0 {
				continue
			}

			if textDepth != 0 {
				return "", "invalid_docx", nil
			}

			if t.Name.Space != namespace {
				continue
			}

			switch t.Name.Local {
			case "del",
				"moveFrom",
				"instrText",
				"drawing",
				"pict",
				"txbxContent":

				skipDepth = depth

			case "t":
				textDepth = depth

			case "tab":
				text.WriteByte(' ')

			case "br", "cr":
				text.WriteByte('\n')
			}

		case xml.CharData:
			if depth == 0 &&
				strings.TrimSpace(string(t)) != "" {
				return "", "invalid_docx", nil
			}

			if textDepth != 0 && skipDepth == 0 {
				text.Write([]byte(t))
			}

		case xml.EndElement:
			switch {
			case skipDepth != 0:
				if depth == skipDepth {
					skipDepth = 0
				}

			case depth == textDepth:
				textDepth = 0

			case bodyDepth != 0 &&
				t.Name.Space == namespace &&
				t.Name.Local == "p":

				text.WriteByte('\n')
			}

			if depth == bodyDepth {
				bodyDepth = 0
			}

			depth--
		}

		if text.Len() > MaxExpandedBytes {
			return "", "container_limit", nil
		}
	}

	if !hasRoot || !hasBody || depth != 0 {
		return "", "invalid_docx", nil
	}

	return text.String(), "", nil
}
