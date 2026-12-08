package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime"
	"path"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	defaultPageSize       = 50
	maximumPageSize       = 200
	maximumAttachmentSize = int64(512 << 20)
)

var ErrAttachmentStorageUnavailable = errors.New("encrypted attachment storage is unavailable")

var ErrAttachmentIntegrityMismatch = errors.New("attachment checksum or size does not match metadata")

type Service struct {
	repository      ports.Repository
	projects        ports.ProjectReader
	tasks           ports.TaskReader
	attachmentStore ports.EncryptedAttachmentStore
	clock           clock.Clock
}

func NewService(
	repository ports.Repository,
	projects ports.ProjectReader,
	tasks ports.TaskReader,
	attachmentStore ports.EncryptedAttachmentStore,
	applicationClock clock.Clock,
) (*Service, error) {
	if repository == nil {
		return nil, errors.New("knowledge repository is required")
	}
	if projects == nil {
		return nil, errors.New("knowledge Project reader is required")
	}
	if tasks == nil {
		return nil, errors.New("knowledge Task reader is required")
	}
	if applicationClock == nil {
		return nil, errors.New("knowledge clock is required")
	}

	return &Service{
		repository:      repository,
		projects:        projects,
		tasks:           tasks,
		attachmentStore: attachmentStore,
		clock:           applicationClock,
	}, nil
}

func (s *Service) CreateNote(ctx context.Context, command CreateNoteCommand) (*domain.Note, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if (command.ProjectID == nil) == (command.TaskID == nil) {
		return nil, domain.ErrInvalidOwner
	}
	if command.ProjectID != nil {
		if err := s.projects.ValidateProject(ctx, *command.ProjectID); err != nil {
			return nil, fmt.Errorf("validate note Project owner: %w", err)
		}
	}
	if command.TaskID != nil {
		if err := s.tasks.ValidateTask(ctx, *command.TaskID); err != nil {
			return nil, fmt.Errorf("validate note Task owner: %w", err)
		}
	}

	now := s.clock.Now()
	noteID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf("generate note ID: %w", err)
	}

	note, err := domain.NewNote(noteID, domain.NoteCreateParams{
		ProjectID: command.ProjectID,
		TaskID:    command.TaskID,
		Title:     command.Title,
		Body:      command.Body,
	}, now)
	if err != nil {
		return nil, err
	}

	if err := s.repository.CreateNote(ctx, note); err != nil {
		return nil, fmt.Errorf("persist note: %w", err)
	}

	return note, nil
}

func (s *Service) GetNote(ctx context.Context, noteID id.UUID) (*domain.Note, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if noteID.IsZero() {
		return nil, domain.ErrInvalidNoteID
	}

	note, err := s.repository.FindNote(ctx, noteID)
	if err != nil {
		return nil, fmt.Errorf("retrieve note: %w", err)
	}

	return note, nil
}

func (s *Service) ListNotes(ctx context.Context, query ListNotesQuery) ([]*domain.Note, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if (query.OwnerType == nil) != (query.OwnerID == nil) {
		return nil, domain.ErrInvalidOwner
	}
	if query.OwnerType != nil {
		if *query.OwnerType != domain.NoteOwnerProject &&
			*query.OwnerType != domain.NoteOwnerTask {
			return nil, domain.ErrInvalidOwner
		}
		if query.OwnerID.IsZero() {
			return nil, domain.ErrInvalidOwner
		}
	}

	limit, offset, err := normalizePagination(query.Limit, query.Offset)
	if err != nil {
		return nil, err
	}

	items, err := s.repository.ListNotes(ctx, ports.ListNotesOptions{
		OwnerType:       query.OwnerType,
		OwnerID:         query.OwnerID,
		IncludeArchived: query.IncludeArchived,
		Limit:           limit,
		Offset:          offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}

	return items, nil
}

func (s *Service) UpdateNote(ctx context.Context, command UpdateNoteCommand) (*domain.Note, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if command.NoteID.IsZero() {
		return nil, domain.ErrInvalidNoteID
	}
	if command.ExpectedRevision < 1 {
		return nil, domain.ErrInvalidRevision
	}

	note, err := s.repository.FindNote(ctx, command.NoteID)
	if err != nil {
		return nil, err
	}
	if note.Revision() != command.ExpectedRevision {
		return nil, ports.ErrRevisionConflict
	}

	if err := note.Update(domain.NoteUpdateParams{
		Title: command.Title,
		Body:  command.Body,
	}, s.clock.Now()); err != nil {
		return nil, err
	}

	if note.Revision() == command.ExpectedRevision {
		return note, nil
	}

	if err := s.repository.SaveNote(ctx, note, command.ExpectedRevision); err != nil {
		return nil, fmt.Errorf("save note: %w", err)
	}

	return note, nil
}

func (s *Service) ArchiveNote(ctx context.Context, query NoteIDQuery) (*domain.Note, error) {
	return s.changeNoteArchiveState(ctx, query.NoteID, true)
}

func (s *Service) RestoreNote(ctx context.Context, query NoteIDQuery) (*domain.Note, error) {
	return s.changeNoteArchiveState(ctx, query.NoteID, false)
}

func (s *Service) changeNoteArchiveState(
	ctx context.Context,
	noteID id.UUID,
	archive bool,
) (*domain.Note, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if noteID.IsZero() {
		return nil, domain.ErrInvalidNoteID
	}

	note, err := s.repository.FindNote(ctx, noteID)
	if err != nil {
		return nil, err
	}

	expectedRevision := note.Revision()

	if archive {
		err = note.Archive(s.clock.Now())
	} else {
		err = note.Restore(s.clock.Now())
	}
	if err != nil {
		return nil, err
	}

	if note.Revision() == expectedRevision {
		return note, nil
	}

	if err := s.repository.SaveNote(ctx, note, expectedRevision); err != nil {
		return nil, fmt.Errorf("persist note archive state: %w", err)
	}

	return note, nil
}

func (s *Service) CreateProjectDecision(
	ctx context.Context,
	command CreateProjectDecisionCommand,
) (*domain.ProjectDecision, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if err := s.projects.ValidateProject(ctx, command.ProjectID); err != nil {
		return nil, fmt.Errorf("validate decision Project: %w", err)
	}

	now := s.clock.Now()
	decisionID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf("generate Project decision ID: %w", err)
	}

	decision, err := domain.NewProjectDecision(decisionID, domain.ProjectDecisionCreateParams{
		ProjectID:    command.ProjectID,
		Title:        command.Title,
		Context:      command.Context,
		Decision:     command.Decision,
		Rationale:    command.Rationale,
		Consequences: command.Consequences,
	}, now)
	if err != nil {
		return nil, err
	}

	if err := s.repository.CreateProjectDecision(ctx, decision); err != nil {
		return nil, fmt.Errorf("persist Project decision: %w", err)
	}

	return decision, nil
}

func (s *Service) GetProjectDecision(
	ctx context.Context,
	decisionID id.UUID,
) (*domain.ProjectDecision, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if decisionID.IsZero() {
		return nil, domain.ErrInvalidDecisionID
	}

	decision, err := s.repository.FindProjectDecision(ctx, decisionID)
	if err != nil {
		return nil, fmt.Errorf("retrieve Project decision: %w", err)
	}

	return decision, nil
}

func (s *Service) ListProjectDecisions(
	ctx context.Context,
	query ListProjectDecisionsQuery,
) ([]*domain.ProjectDecision, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if query.ProjectID.IsZero() {
		return nil, domain.ErrInvalidProjectID
	}

	limit, offset, err := normalizePagination(query.Limit, query.Offset)
	if err != nil {
		return nil, err
	}

	items, err := s.repository.ListProjectDecisions(ctx, ports.ListProjectDecisionsOptions{
		ProjectID:       query.ProjectID,
		IncludeArchived: query.IncludeArchived,
		Limit:           limit,
		Offset:          offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list Project decisions: %w", err)
	}

	return items, nil
}

func (s *Service) UpdateProjectDecision(
	ctx context.Context,
	command UpdateProjectDecisionCommand,
) (*domain.ProjectDecision, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if command.DecisionID.IsZero() {
		return nil, domain.ErrInvalidDecisionID
	}
	if command.ExpectedRevision < 1 {
		return nil, domain.ErrInvalidRevision
	}

	decision, err := s.repository.FindProjectDecision(ctx, command.DecisionID)
	if err != nil {
		return nil, err
	}
	if decision.Revision() != command.ExpectedRevision {
		return nil, ports.ErrRevisionConflict
	}

	if err := decision.Update(domain.ProjectDecisionUpdateParams{
		Title:        command.Title,
		Context:      command.Context,
		Decision:     command.Decision,
		Rationale:    command.Rationale,
		Consequences: command.Consequences,
	}, s.clock.Now()); err != nil {
		return nil, err
	}

	if decision.Revision() == command.ExpectedRevision {
		return decision, nil
	}

	if err := s.repository.SaveProjectDecision(
		ctx,
		decision,
		command.ExpectedRevision,
	); err != nil {
		return nil, fmt.Errorf("save Project decision: %w", err)
	}

	return decision, nil
}

func (s *Service) ArchiveProjectDecision(
	ctx context.Context,
	query ProjectDecisionIDQuery,
) (*domain.ProjectDecision, error) {
	return s.changeDecisionArchiveState(ctx, query.DecisionID, true)
}

func (s *Service) RestoreProjectDecision(
	ctx context.Context,
	query ProjectDecisionIDQuery,
) (*domain.ProjectDecision, error) {
	return s.changeDecisionArchiveState(ctx, query.DecisionID, false)
}

func (s *Service) changeDecisionArchiveState(
	ctx context.Context,
	decisionID id.UUID,
	archive bool,
) (*domain.ProjectDecision, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if decisionID.IsZero() {
		return nil, domain.ErrInvalidDecisionID
	}

	decision, err := s.repository.FindProjectDecision(ctx, decisionID)
	if err != nil {
		return nil, err
	}

	expectedRevision := decision.Revision()

	if archive {
		err = decision.Archive(s.clock.Now())
	} else {
		err = decision.Restore(s.clock.Now())
	}
	if err != nil {
		return nil, err
	}

	if decision.Revision() == expectedRevision {
		return decision, nil
	}

	if err := s.repository.SaveProjectDecision(
		ctx,
		decision,
		expectedRevision,
	); err != nil {
		return nil, fmt.Errorf("persist Project decision archive state: %w", err)
	}

	return decision, nil
}

func (s *Service) AddAttachment(
	ctx context.Context,
	command AddAttachmentCommand,
) (*domain.Attachment, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if command.NoteID.IsZero() {
		return nil, domain.ErrInvalidNoteID
	}
	if s.attachmentStore == nil {
		return nil, ErrAttachmentStorageUnavailable
	}
	if command.Source == nil {
		return nil, errors.New("attachment source is required")
	}
	if command.SizeBytes < 0 || command.SizeBytes > maximumAttachmentSize {
		return nil, fmt.Errorf(
			"attachment size must be between 0 and %d bytes",
			maximumAttachmentSize,
		)
	}

	note, err := s.repository.FindNote(ctx, command.NoteID)
	if err != nil {
		return nil, fmt.Errorf("find attachment Note: %w", err)
	}
	if note.IsArchived() {
		return nil, domain.ErrNoteArchived
	}

	fileName := normalizeFileName(command.FileName)
	if fileName == "" || fileName == "." || fileName == "/" {
		return nil, domain.ErrInvalidAttachmentName
	}

	mimeType, err := normalizeMIMEType(command.MIMEType, fileName)
	if err != nil {
		return nil, err
	}

	now := s.clock.Now()
	attachmentID, err := id.NewUUIDv7At(now)
	if err != nil {
		return nil, fmt.Errorf("generate attachment ID: %w", err)
	}

	checksum := sha256.New()
	if err := s.attachmentStore.Put(
		ctx,
		attachmentID,
		io.TeeReader(command.Source, checksum),
		command.SizeBytes,
	); err != nil {
		return nil, fmt.Errorf("encrypt and store attachment: %w", err)
	}

	attachment, err := domain.NewAttachment(
		attachmentID,
		domain.AttachmentCreateParams{
			NoteID:            command.NoteID,
			FileName:          fileName,
			RelativePath:      "attachments/" + attachmentID.String() + ".flatt",
			MIMEType:          mimeType,
			SizeBytes:         command.SizeBytes,
			SHA256:            hex.EncodeToString(checksum.Sum(nil)),
			EncryptionVersion: s.attachmentStore.FormatVersion(),
			LifecycleState:    domain.AttachmentStateActive,
		},
		now,
	)
	if err != nil {
		cleanupErr := s.attachmentStore.Delete(ctx, attachmentID)
		return nil, errors.Join(err, cleanupErr)
	}

	if err := s.repository.CreateAttachment(ctx, attachment); err != nil {
		cleanupErr := s.attachmentStore.Delete(ctx, attachmentID)
		return nil, errors.Join(
			fmt.Errorf("persist attachment metadata: %w", err),
			cleanupErr,
		)
	}

	return attachment, nil
}

func (s *Service) GetAttachment(
	ctx context.Context,
	attachmentID id.UUID,
) (*domain.Attachment, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if attachmentID.IsZero() {
		return nil, domain.ErrInvalidAttachmentID
	}

	attachment, err := s.repository.FindAttachment(ctx, attachmentID)
	if err != nil {
		return nil, fmt.Errorf("retrieve attachment metadata: %w", err)
	}

	return attachment, nil
}

func (s *Service) ListAttachments(
	ctx context.Context,
	query ListAttachmentsQuery,
) ([]*domain.Attachment, error) {
	if err := validateContext(ctx); err != nil {
		return nil, err
	}
	if query.NoteID.IsZero() {
		return nil, domain.ErrInvalidNoteID
	}

	items, err := s.repository.ListAttachmentsByNote(ctx, query.NoteID)
	if err != nil {
		return nil, fmt.Errorf("list Note attachments: %w", err)
	}

	return items, nil
}

func (s *Service) ExportAttachment(
	ctx context.Context,
	query AttachmentIDQuery,
	destination io.Writer,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	if query.AttachmentID.IsZero() {
		return domain.ErrInvalidAttachmentID
	}
	if destination == nil {
		return errors.New("attachment destination is required")
	}
	if s.attachmentStore == nil {
		return ErrAttachmentStorageUnavailable
	}

	attachment, err := s.repository.FindAttachment(ctx, query.AttachmentID)
	if err != nil {
		return err
	}

	checksum := sha256.New()
	writer := &checksumWriter{
		destination: destination,
		checksum:    checksum,
	}

	written, err := s.attachmentStore.ReadTo(ctx, query.AttachmentID, writer)
	if err != nil {
		return fmt.Errorf("decrypt attachment: %w", err)
	}

	if written != attachment.SizeBytes() ||
		writer.size != attachment.SizeBytes() ||
		hex.EncodeToString(checksum.Sum(nil)) != attachment.SHA256() {
		return ErrAttachmentIntegrityMismatch
	}

	return nil
}

func (s *Service) VerifyAttachment(
	ctx context.Context,
	query AttachmentIDQuery,
) error {
	if err := validateContext(ctx); err != nil {
		return err
	}
	if query.AttachmentID.IsZero() {
		return domain.ErrInvalidAttachmentID
	}
	if s.attachmentStore == nil {
		return ErrAttachmentStorageUnavailable
	}

	attachment, err := s.repository.FindAttachment(ctx, query.AttachmentID)
	if err != nil {
		return err
	}

	checksum := sha256.New()
	writer := &checksumWriter{
		destination: io.Discard,
		checksum:    checksum,
	}

	written, err := s.attachmentStore.ReadTo(ctx, query.AttachmentID, writer)
	if err != nil {
		return fmt.Errorf("authenticate encrypted attachment: %w", err)
	}

	if written != attachment.SizeBytes() ||
		writer.size != attachment.SizeBytes() ||
		hex.EncodeToString(checksum.Sum(nil)) != attachment.SHA256() {
		return ErrAttachmentIntegrityMismatch
	}

	return nil
}

type checksumWriter struct {
	destination io.Writer
	checksum    hash.Hash
	size        int64
}

func (w *checksumWriter) Write(data []byte) (int, error) {
	written, err := w.destination.Write(data)
	if written > 0 {
		_, _ = w.checksum.Write(data[:written])
		w.size += int64(written)
	}
	return written, err
}

func normalizeFileName(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return ""
	}
	return path.Base(value)
}

func normalizeMIMEType(value, fileName string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		if inferred := mime.TypeByExtension(path.Ext(fileName)); inferred != "" {
			value = inferred
		} else {
			value = "application/octet-stream"
		}
	}

	parsed, _, err := mime.ParseMediaType(value)
	if err != nil {
		return "", fmt.Errorf("invalid attachment MIME type: %w", err)
	}

	return parsed, nil
}

func normalizePagination(limit, offset int) (int, int, error) {
	if limit == 0 {
		limit = defaultPageSize
	}
	if limit < 1 || limit > maximumPageSize {
		return 0, 0, errors.New("knowledge page size must be between 1 and 200")
	}
	if offset < 0 {
		return 0, 0, errors.New("knowledge page offset cannot be negative")
	}
	return limit, offset, nil
}

func validateContext(ctx context.Context) error {
	if ctx == nil {
		return errors.New("knowledge context cannot be nil")
	}
	return ctx.Err()
}
