package domain

import "errors"

var (
	ErrInvalidNoteID          = errors.New("invalid note ID")
	ErrInvalidProjectID       = errors.New("invalid project ID")
	ErrInvalidTaskID          = errors.New("invalid task ID")
	ErrInvalidOwner           = errors.New("a note must belong to exactly one project or task")
	ErrInvalidTitle           = errors.New("title is required")
	ErrInvalidBody            = errors.New("content is required")
	ErrInvalidTimestamp       = errors.New("invalid knowledge timestamp")
	ErrInvalidRevision        = errors.New("invalid knowledge revision")
	ErrNoteArchived           = errors.New("note is archived")
	ErrNoteNotArchived        = errors.New("note is not archived")
	ErrInvalidDecisionID      = errors.New("invalid project decision ID")
	ErrInvalidDecision        = errors.New("decision text is required")
	ErrInvalidRationale       = errors.New("decision rationale is required")
	ErrDecisionArchived       = errors.New("project decision is archived")
	ErrDecisionNotArchived    = errors.New("project decision is not archived")
	ErrInvalidAttachmentID    = errors.New("invalid attachment ID")
	ErrInvalidAttachmentName  = errors.New("attachment filename is required")
	ErrInvalidAttachmentPath  = errors.New("attachment relative path is invalid")
	ErrInvalidAttachmentState = errors.New("attachment lifecycle state is invalid")
	ErrInvalidAttachmentMIME  = errors.New("attachment MIME type is required")
	ErrInvalidAttachmentSize  = errors.New("attachment size cannot be negative")
	ErrInvalidAttachmentHash  = errors.New("attachment SHA-256 checksum is invalid")
	ErrInvalidEncryptionVer   = errors.New("attachment encryption version must be positive")
)
