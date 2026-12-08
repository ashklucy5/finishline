package ports

import (
	"context"
	"errors"
	"io"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrNoteNotFound            = errors.New("note not found")
	ErrProjectDecisionNotFound = errors.New("project decision not found")
	ErrAttachmentNotFound      = errors.New("attachment metadata not found")
	ErrRevisionConflict        = errors.New("knowledge revision conflict")
)

type ListNotesOptions struct {
	OwnerType       *domain.NoteOwnerType
	OwnerID         *id.UUID
	IncludeArchived bool
	Limit           int
	Offset          int
}

type ListProjectDecisionsOptions struct {
	ProjectID       id.UUID
	IncludeArchived bool
	Limit           int
	Offset          int
}

type Repository interface {
	CreateNote(context.Context, *domain.Note) error
	FindNote(context.Context, id.UUID) (*domain.Note, error)
	ListNotes(context.Context, ListNotesOptions) ([]*domain.Note, error)
	SaveNote(context.Context, *domain.Note, int64) error

	CreateProjectDecision(context.Context, *domain.ProjectDecision) error
	FindProjectDecision(context.Context, id.UUID) (*domain.ProjectDecision, error)
	ListProjectDecisions(context.Context, ListProjectDecisionsOptions) ([]*domain.ProjectDecision, error)
	SaveProjectDecision(context.Context, *domain.ProjectDecision, int64) error

	CreateAttachment(context.Context, *domain.Attachment) error
	FindAttachment(context.Context, id.UUID) (*domain.Attachment, error)
	ListAttachmentsByNote(context.Context, id.UUID) ([]*domain.Attachment, error)
}

type ProjectReader interface {
	ValidateProject(context.Context, id.UUID) error
}

type TaskReader interface {
	ValidateTask(context.Context, id.UUID) error
}

// EncryptedAttachmentStore is implemented by the platform security vault.
// The feature stores metadata in SQLite and never stores plaintext blobs there.
type EncryptedAttachmentStore interface {
	FormatVersion() int
	Put(context.Context, id.UUID, io.Reader, int64) error
	ReadTo(context.Context, id.UUID, io.Writer) (int64, error)
	Verify(context.Context, id.UUID) (int64, error)
	Delete(context.Context, id.UUID) error
	Close() error
}
