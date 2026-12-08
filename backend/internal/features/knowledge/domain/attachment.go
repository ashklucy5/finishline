package domain

import (
	"encoding/hex"
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type AttachmentLifecycleState string

const (
	AttachmentStateActive   AttachmentLifecycleState = "active"
	AttachmentStateDeleting AttachmentLifecycleState = "deleting"
	AttachmentStateMissing  AttachmentLifecycleState = "missing"
)

type Attachment struct {
	id                id.UUID
	noteID            id.UUID
	fileName          string
	relativePath      string
	mimeType          string
	sizeBytes         int64
	sha256            string
	encryptionVersion int
	lifecycleState    AttachmentLifecycleState
	createdAt         time.Time
	revision          int64
}

type AttachmentCreateParams struct {
	NoteID            id.UUID
	FileName          string
	RelativePath      string
	MIMEType          string
	SizeBytes         int64
	SHA256            string
	EncryptionVersion int
	LifecycleState    AttachmentLifecycleState
}

type AttachmentSnapshot struct {
	ID                id.UUID
	NoteID            id.UUID
	FileName          string
	RelativePath      string
	MIMEType          string
	SizeBytes         int64
	SHA256            string
	EncryptionVersion int
	LifecycleState    AttachmentLifecycleState
	CreatedAt         time.Time
	Revision          int64
}

func NewAttachment(
	attachmentID id.UUID,
	params AttachmentCreateParams,
	now time.Time,
) (*Attachment, error) {
	if attachmentID.IsZero() {
		return nil, ErrInvalidAttachmentID
	}
	if params.NoteID.IsZero() {
		return nil, ErrInvalidNoteID
	}
	if strings.TrimSpace(params.FileName) == "" {
		return nil, ErrInvalidAttachmentName
	}
	if strings.TrimSpace(params.MIMEType) == "" {
		return nil, ErrInvalidAttachmentMIME
	}
	if params.SizeBytes < 0 {
		return nil, ErrInvalidAttachmentSize
	}
	if len(params.SHA256) != 64 {
		return nil, ErrInvalidAttachmentHash
	}
	if _, err := hex.DecodeString(params.SHA256); err != nil {
		return nil, ErrInvalidAttachmentHash
	}
	if params.EncryptionVersion < 1 {
		return nil, ErrInvalidEncryptionVer
	}
	if now.IsZero() {
		return nil, ErrInvalidTimestamp
	}

	expectedPath := "attachments/" + attachmentID.String() + ".flatt"
	relativePath := strings.ReplaceAll(
		strings.TrimSpace(params.RelativePath),
		"\\",
		"/",
	)
	if relativePath != expectedPath {
		return nil, ErrInvalidAttachmentPath
	}

	lifecycleState := params.LifecycleState
	if lifecycleState == "" {
		lifecycleState = AttachmentStateActive
	}
	if lifecycleState != AttachmentStateActive &&
		lifecycleState != AttachmentStateDeleting &&
		lifecycleState != AttachmentStateMissing {
		return nil, ErrInvalidAttachmentState
	}

	return &Attachment{
		id:                attachmentID,
		noteID:            params.NoteID,
		fileName:          strings.TrimSpace(params.FileName),
		relativePath:      relativePath,
		mimeType:          strings.TrimSpace(params.MIMEType),
		sizeBytes:         params.SizeBytes,
		sha256:            strings.ToLower(params.SHA256),
		encryptionVersion: params.EncryptionVersion,
		lifecycleState:    lifecycleState,
		createdAt:         now.UTC(),
		revision:          1,
	}, nil
}

func ReconstituteAttachment(snapshot AttachmentSnapshot) (*Attachment, error) {
	if snapshot.Revision < 1 {
		return nil, ErrInvalidRevision
	}

	attachment, err := NewAttachment(
		snapshot.ID,
		AttachmentCreateParams{
			NoteID:            snapshot.NoteID,
			FileName:          snapshot.FileName,
			RelativePath:      snapshot.RelativePath,
			MIMEType:          snapshot.MIMEType,
			SizeBytes:         snapshot.SizeBytes,
			SHA256:            snapshot.SHA256,
			EncryptionVersion: snapshot.EncryptionVersion,
			LifecycleState:    snapshot.LifecycleState,
		},
		snapshot.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	attachment.revision = snapshot.Revision
	return attachment, nil
}

func (a *Attachment) Snapshot() AttachmentSnapshot {
	return AttachmentSnapshot{
		ID:                a.id,
		NoteID:            a.noteID,
		FileName:          a.fileName,
		RelativePath:      a.relativePath,
		MIMEType:          a.mimeType,
		SizeBytes:         a.sizeBytes,
		SHA256:            a.sha256,
		EncryptionVersion: a.encryptionVersion,
		LifecycleState:    a.lifecycleState,
		CreatedAt:         a.createdAt,
		Revision:          a.revision,
	}
}

func (a *Attachment) ID() id.UUID                              { return a.id }
func (a *Attachment) NoteID() id.UUID                          { return a.noteID }
func (a *Attachment) FileName() string                         { return a.fileName }
func (a *Attachment) RelativePath() string                     { return a.relativePath }
func (a *Attachment) MIMEType() string                         { return a.mimeType }
func (a *Attachment) SizeBytes() int64                         { return a.sizeBytes }
func (a *Attachment) SHA256() string                           { return a.sha256 }
func (a *Attachment) EncryptionVersion() int                   { return a.encryptionVersion }
func (a *Attachment) LifecycleState() AttachmentLifecycleState { return a.lifecycleState }
func (a *Attachment) CreatedAt() time.Time                     { return a.createdAt }
func (a *Attachment) Revision() int64                          { return a.revision }
