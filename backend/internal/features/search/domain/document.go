package domain

import "github.com/ashklucy5/finishline/backend/internal/shared/id"

type DocumentCoverage struct {
	Total       int64
	Indexed     int64
	Unprocessed int64
	Stale       int64
	Empty       int64
	Unsupported int64
	Rejected    int64
	Failed      int64
	Unavailable int64
}

type DocumentMatch struct {
	AttachmentID, NoteID             id.UUID
	FileName, Relationship           string
	SourceRevision, DocumentRevision int64
	SourceSHA256                     string
	ExtractorVersion                 int
	Ordinal, StartRune, EndRune      int
	Body, MatchSnippet               string
	LexicalRank                      float64
}

type DocumentMatchPage struct {
	Items   []DocumentMatch
	HasMore bool
}
