package domain

import (
	"errors"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrDocumentUnavailable = errors.New(
		"document attachment or owner is unavailable",
	)

	ErrDocumentInvalid = errors.New(
		"invalid document index request or result",
	)

	ErrDocumentStorageUnavailable = errors.New(
		"document index repository unavailable",
	)
)

type DocumentIndex struct {
	AttachmentID, NoteID              id.UUID
	FileName                          string
	AttachmentRevision                int64
	AttachmentSHA256, AttachmentState string
	Eligible, Current                 bool
	Status, StoredStatus, ReasonCode  string
	SourceRevision                    int64
	SourceSHA256                      string
	ExtractorVersion                  int
	Extractor                         string
	ExtractedRunes, ChunkCount        int
	ProcessedAt                       *time.Time
	Revision                          int64
}

type DocumentBatch struct {
	Results   []DocumentIndex
	Conflicts int
	HasMore   bool
}
