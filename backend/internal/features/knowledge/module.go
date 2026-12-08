package knowledge

import (
	"context"
	"io"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/application"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Note = domain.Note
type NoteOwnerType = domain.NoteOwnerType
type ProjectDecision = domain.ProjectDecision
type Attachment = domain.Attachment
type AttachmentLifecycleState = domain.AttachmentLifecycleState

type AttachmentRecoveryResult = application.AttachmentRecoveryResult

type CreateNoteCommand = application.CreateNoteCommand
type UpdateNoteCommand = application.UpdateNoteCommand
type NoteIDQuery = application.NoteIDQuery
type ListNotesQuery = application.ListNotesQuery

type CreateProjectDecisionCommand = application.CreateProjectDecisionCommand
type UpdateProjectDecisionCommand = application.UpdateProjectDecisionCommand
type ProjectDecisionIDQuery = application.ProjectDecisionIDQuery
type ListProjectDecisionsQuery = application.ListProjectDecisionsQuery

type AddAttachmentCommand = application.AddAttachmentCommand
type AttachmentIDQuery = application.AttachmentIDQuery
type ListAttachmentsQuery = application.ListAttachmentsQuery

const (
	NoteOwnerProject = domain.NoteOwnerProject
	NoteOwnerTask    = domain.NoteOwnerTask

	AttachmentStateActive   = domain.AttachmentStateActive
	AttachmentStateDeleting = domain.AttachmentStateDeleting
	AttachmentStateMissing  = domain.AttachmentStateMissing
)

type Service interface {
	CreateNote(context.Context, CreateNoteCommand) (*Note, error)
	GetNote(context.Context, id.UUID) (*Note, error)
	ListNotes(context.Context, ListNotesQuery) ([]*Note, error)
	UpdateNote(context.Context, UpdateNoteCommand) (*Note, error)
	ArchiveNote(context.Context, NoteIDQuery) (*Note, error)
	RestoreNote(context.Context, NoteIDQuery) (*Note, error)

	CreateProjectDecision(context.Context, CreateProjectDecisionCommand) (*ProjectDecision, error)
	GetProjectDecision(context.Context, id.UUID) (*ProjectDecision, error)
	ListProjectDecisions(context.Context, ListProjectDecisionsQuery) ([]*ProjectDecision, error)
	UpdateProjectDecision(context.Context, UpdateProjectDecisionCommand) (*ProjectDecision, error)
	ArchiveProjectDecision(context.Context, ProjectDecisionIDQuery) (*ProjectDecision, error)
	RestoreProjectDecision(context.Context, ProjectDecisionIDQuery) (*ProjectDecision, error)

	AddAttachment(context.Context, AddAttachmentCommand) (*Attachment, error)
	GetAttachment(context.Context, id.UUID) (*Attachment, error)
	ListAttachments(context.Context, ListAttachmentsQuery) ([]*Attachment, error)
	ExportAttachment(context.Context, AttachmentIDQuery, io.Writer) error
	VerifyAttachment(context.Context, AttachmentIDQuery) error
	DeleteAttachment(context.Context, AttachmentIDQuery) error
	RecoverAttachments(context.Context) (AttachmentRecoveryResult, error)
}

type Module struct {
	service Service
}

var _ Service = (*application.Service)(nil)

func NewModule(
	repository ports.Repository,
	projects ports.ProjectReader,
	tasks ports.TaskReader,
	attachmentStore ports.EncryptedAttachmentStore,
	applicationClock clock.Clock,
) (*Module, error) {
	service, err := application.NewService(
		repository,
		projects,
		tasks,
		attachmentStore,
		applicationClock,
	)
	if err != nil {
		return nil, err
	}

	return &Module{service: service}, nil
}

func (m *Module) Service() Service {
	if m == nil {
		return nil
	}
	return m.service
}
