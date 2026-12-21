package documenttext

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func TestPhase8DTextNormalization(t *testing.T) {
	ctx := context.Background()

	expected := "alpha beta\n\n世界🙂"
	source := []byte("  alpha\t beta\r\n\r\n世界🙂  ")

	got, err := Extract(
		ctx,
		"notes.txt",
		"text/plain",
		source,
	)

	if err != nil ||
		got.Status != StatusIndexed ||
		got.Extractor != "text_utf8" ||
		len(got.Chunks) != 1 ||
		got.Chunks[0].Body != expected ||
		got.ExtractedRunes != utf8.RuneCountInString(expected) {

		t.Fatalf(
			"invalid normalized UTF-8: %+v, %v",
			got,
			err,
		)
	}

	for _, tc := range []struct {
		order     binary.ByteOrder
		bom       []byte
		extractor string
	}{
		{
			binary.LittleEndian,
			[]byte{0xff, 0xfe},
			"text_utf16le",
		},
		{
			binary.BigEndian,
			[]byte{0xfe, 0xff},
			"text_utf16be",
		},
	} {
		data := append([]byte{}, tc.bom...)

		for _, u := range utf16.Encode([]rune(expected)) {
			var encoded [2]byte

			tc.order.PutUint16(encoded[:], u)
			data = append(data, encoded[:]...)
		}

		got, err := Extract(
			ctx,
			"notes.txt",
			"application/octet-stream",
			data,
		)

		if err != nil ||
			got.Status != StatusIndexed ||
			got.Extractor != tc.extractor ||
			len(got.Chunks) != 1 ||
			got.Chunks[0].Body != expected {

			t.Fatalf(
				"invalid UTF-16: %+v %v",
				got,
				err,
			)
		}
	}

	t.Log("DOCUMENT_TEXT_NORMALIZATION=PASS")
}

func TestPhase8DChunkCoverage(t *testing.T) {
	ctx := context.Background()

	source := strings.Repeat(
		"Architecture decision: encrypted vault. 依据原文。\n",
		250,
	)

	expected := strings.TrimSpace(source)

	first, err := Extract(
		ctx,
		"decision.md",
		"text/markdown",
		[]byte(source),
	)

	if err != nil ||
		first.Status != StatusIndexed ||
		len(first.Chunks) < 2 {
		t.Fatalf("chunking failed: %v", err)
	}

	second, err := Extract(
		ctx,
		"decision.md",
		"text/markdown",
		[]byte(source),
	)

	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("non-deterministic extraction")
	}

	runes := []rune(expected)

	if first.ExtractedRunes != len(runes) {
		t.Fatal("incorrect extracted length")
	}

	for i, c := range first.Chunks {
		if c.Ordinal != i ||
			c.StartRune < 0 ||
			c.EndRune > len(runes) ||
			c.EndRune <= c.StartRune ||
			c.EndRune-c.StartRune > MaxChunkRunes ||
			c.Body != string(runes[c.StartRune:c.EndRune]) {

			t.Fatalf(
				"invalid chunk offsets at %d",
				i,
			)
		}

		if i == 0 && c.StartRune != 0 {
			t.Fatal("missing initial text")
		}

		if i > 0 &&
			c.StartRune != first.Chunks[i-1].EndRune-ChunkOverlapRunes {

			t.Fatal("incorrect overlap")
		}
	}

	if first.Chunks[len(first.Chunks)-1].EndRune != len(runes) {
		t.Fatal("missing final text")
	}

	t.Log("DOCUMENT_CHUNK_COVERAGE=PASS")
}

func TestPhase8DExtractionRejections(t *testing.T) {
	for _, tc := range []struct {
		name, mime     string
		data           []byte
		status, reason string
	}{
		{
			"file.pdf",
			"application/pdf",
			[]byte("%PDF"),
			StatusUnsupported,
			"unsupported_format",
		},
		{
			"file.txt",
			"application/pdf",
			[]byte("%PDF"),
			StatusUnsupported,
			"format_mismatch",
		},
		{
			"file.txt",
			"text/plain",
			[]byte{0xff},
			StatusRejected,
			"invalid_encoding",
		},
		{
			"file.txt",
			"text/plain",
			[]byte{0xff, 0xfe, 0, 0xd8},
			StatusRejected,
			"invalid_encoding",
		},
		{
			"file.txt",
			"text/plain",
			[]byte("a\x00b"),
			StatusRejected,
			"invalid_text",
		},
		{
			"file.txt",
			"text/plain",
			[]byte(" \n\t"),
			StatusEmpty,
			"no_text",
		},
		{
			"file.txt",
			"text/plain",
			make([]byte, MaxSourceBytes+1),
			StatusRejected,
			"source_too_large",
		},
		{
			"file.txt",
			"text/plain",
			[]byte(strings.Repeat("字", MaxTextRunes+1)),
			StatusRejected,
			"text_limit",
		},
		{
			"file.docx",
			"application/zip",
			[]byte("not a ZIP"),
			StatusRejected,
			"invalid_docx",
		},
	} {
		got, err := Extract(
			context.Background(),
			tc.name,
			tc.mime,
			tc.data,
		)

		if err != nil ||
			got.Status != tc.status ||
			got.ReasonCode != tc.reason ||
			len(got.Chunks) != 0 ||
			got.ExtractedRunes != 0 {

			t.Fatalf(
				"%s (%s): result=%+v error=%v",
				tc.name,
				tc.reason,
				got,
				err,
			)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := Extract(
		ctx,
		"file.txt",
		"text/plain",
		[]byte("data"),
	); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation not respected")
	}

	t.Log("DOCUMENT_EXTRACTION_LIMITS=PASS")
}

type zipPart struct {
	name string
	body string
}

func docxFixture(
	t *testing.T,
	parts ...zipPart,
) []byte {
	t.Helper()

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)

	for _, part := range parts {
		f, err := w.Create(part.name)
		if err != nil {
			t.Fatal(err)
		}

		if _, err = f.Write([]byte(part.body)); err != nil {
			t.Fatal(err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestPhase8DDOCXMainText(t *testing.T) {
	body := `<w:document xmlns:w="` + wordNamespace + `"><w:body>
	<w:p>
	<w:r>
	<w:t>Decision:</w:t>
	<w:tab/>
	<w:t>Use encrypted vault.</w:t>
	</w:r>
	</w:p>
	<w:del>
	<w:r>
	<w:t>Deleted secret</w:t>
	</w:r>
	</w:del>
	<w:p>
	<w:r>
	<w:instrText>FIELD SECRET</w:instrText>
	<w:t>Rationale &amp; privacy.</w:t>
	</w:r>
	</w:p>
	</w:body></w:document>`

	source := docxFixture(
		t,
		zipPart{
			"word/document.xml",
			body,
		},
		zipPart{
			"word/header1.xml",
			"HEADER SECRET",
		},
	)

	got, err := Extract(
		context.Background(),
		"decision.docx",
		"application/zip",
		source,
	)

	if err != nil ||
		got.Status != StatusIndexed ||
		got.Extractor != "docx_main" ||
		len(got.Chunks) != 1 ||
		got.Chunks[0].Body !=
			"Decision: Use encrypted vault.\nRationale & privacy." {

		t.Fatalf(
			"incorrect main document text: %+v %v",
			got,
			err,
		)
	}

	for _, tc := range []struct {
		name, reason string
		parts        []zipPart
	}{
		{
			"duplicate main part",
			"invalid_docx",
			[]zipPart{
				{"word/document.xml", body},
				{"word/document.xml", body},
			},
		},
		{
			"wrong root",
			"invalid_docx",
			[]zipPart{
				{"word/document.xml", "<other/>"},
			},
		},
		{
			"DTD",
			"invalid_docx",
			[]zipPart{
				{
					"word/document.xml",
					`<!DOCTYPE doc [<!ENTITY x "unsafe">]>` + body,
				},
			},
		},
		{
			"depth",
			"container_limit",
			[]zipPart{
				{
					"word/document.xml",
					`<w:document xmlns:w="` +
						wordNamespace +
						`"><w:body>` +
						strings.Repeat("<w:p>", maxXMLDepth) +
						strings.Repeat("</w:p>", maxXMLDepth) +
						"</w:body></w:document>",
				},
			},
		},
		{
			"expanded limit",
			"container_limit",
			[]zipPart{
				{
					"word/document.xml",
					strings.Repeat("x", MaxExpandedBytes+1),
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Extract(
				context.Background(),
				"file.docx",
				"application/zip",
				docxFixture(t, tc.parts...),
			)

			if err != nil ||
				got.Status != StatusRejected ||
				got.ReasonCode != tc.reason ||
				len(got.Chunks) != 0 {

				t.Fatalf(
					"unexpected result: %+v %v",
					got,
					err,
				)
			}
		})
	}

	t.Log("DOCX_MAIN_TEXT_AND_CONTAINER_SAFETY=PASS")
}
