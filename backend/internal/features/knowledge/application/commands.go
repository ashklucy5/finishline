package application

import (
	"io"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateNoteCommand struct {
	ProjectID *id.UUID
	TaskID    *id.UUID
	Title     string
	Body      string
}

type UpdateNoteCommand struct {
	NoteID           id.UUID
	ExpectedRevision int64
	Title            string
	Body             string
}

type NoteIDQuery struct {
	NoteID id.UUID
}

type ListNotesQuery struct {
	OwnerType       *domain.NoteOwnerType
	OwnerID         *id.UUID
	IncludeArchived bool
	Limit           int
	Offset          int
}

type CreateProjectDecisionCommand struct {
	ProjectID    id.UUID
	Title        string
	Context      string
	Decision     string
	Rationale    string
	Consequences string
}

type UpdateProjectDecisionCommand struct {
	DecisionID       id.UUID
	ExpectedRevision int64
	Title            string
	Context          string
	Decision         string
	Rationale        string
	Consequences     string
}

type ProjectDecisionIDQuery struct {
	DecisionID id.UUID
}

type ListProjectDecisionsQuery struct {
	ProjectID       id.UUID
	IncludeArchived bool
	Limit           int
	Offset          int
}

type AddAttachmentCommand struct {
	NoteID    id.UUID
	FileName  string
	MIMEType  string
	SizeBytes int64
	Source    io.Reader
}

type AttachmentIDQuery struct {
	AttachmentID id.UUID
}

type ListAttachmentsQuery struct {
	NoteID id.UUID
}
