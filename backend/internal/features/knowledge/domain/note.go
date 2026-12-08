package domain

import (
	"strings"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type NoteOwnerType string

const (
	NoteOwnerProject NoteOwnerType = "project"
	NoteOwnerTask    NoteOwnerType = "task"
)

type Note struct {
	id         id.UUID
	ownerType  NoteOwnerType
	projectID  *id.UUID
	taskID     *id.UUID
	title      string
	body       string
	createdAt  time.Time
	updatedAt  time.Time
	revision   int64
	archivedAt *time.Time
}

type NoteCreateParams struct {
	ProjectID *id.UUID
	TaskID    *id.UUID
	Title     string
	Body      string
}

type NoteUpdateParams struct {
	Title string
	Body  string
}

type NoteSnapshot struct {
	ID         id.UUID
	OwnerType  NoteOwnerType
	ProjectID  *id.UUID
	TaskID     *id.UUID
	Title      string
	Body       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Revision   int64
	ArchivedAt *time.Time
}

func NewNote(noteID id.UUID, params NoteCreateParams, now time.Time) (*Note, error) {
	if noteID.IsZero() {
		return nil, ErrInvalidNoteID
	}
	if now.IsZero() {
		return nil, ErrInvalidTimestamp
	}

	ownerType, err := validateOwner(params.ProjectID, params.TaskID)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return nil, ErrInvalidTitle
	}
	if strings.TrimSpace(params.Body) == "" {
		return nil, ErrInvalidBody
	}

	timestamp := now.UTC()

	return &Note{
		id:        noteID,
		ownerType: ownerType,
		projectID: cloneUUID(params.ProjectID),
		taskID:    cloneUUID(params.TaskID),
		title:     title,
		body:      params.Body,
		createdAt: timestamp,
		updatedAt: timestamp,
		revision:  1,
	}, nil
}

func ReconstituteNote(snapshot NoteSnapshot) (*Note, error) {
	if snapshot.ID.IsZero() {
		return nil, ErrInvalidNoteID
	}

	ownerType, err := validateOwner(snapshot.ProjectID, snapshot.TaskID)
	if err != nil || ownerType != snapshot.OwnerType {
		return nil, ErrInvalidOwner
	}

	title := strings.TrimSpace(snapshot.Title)
	if title == "" {
		return nil, ErrInvalidTitle
	}
	if strings.TrimSpace(snapshot.Body) == "" {
		return nil, ErrInvalidBody
	}

	if snapshot.CreatedAt.IsZero() ||
		snapshot.UpdatedAt.IsZero() ||
		snapshot.UpdatedAt.Before(snapshot.CreatedAt) {
		return nil, ErrInvalidTimestamp
	}

	if snapshot.Revision < 1 {
		return nil, ErrInvalidRevision
	}

	archivedAt := cloneTime(snapshot.ArchivedAt)
	if archivedAt != nil &&
		(archivedAt.Before(snapshot.CreatedAt) ||
			archivedAt.After(snapshot.UpdatedAt)) {
		return nil, ErrInvalidTimestamp
	}

	return &Note{
		id:         snapshot.ID,
		ownerType:  ownerType,
		projectID:  cloneUUID(snapshot.ProjectID),
		taskID:     cloneUUID(snapshot.TaskID),
		title:      title,
		body:       snapshot.Body,
		createdAt:  snapshot.CreatedAt.UTC(),
		updatedAt:  snapshot.UpdatedAt.UTC(),
		revision:   snapshot.Revision,
		archivedAt: archivedAt,
	}, nil
}

func (n *Note) Update(params NoteUpdateParams, now time.Time) error {
	if n.IsArchived() {
		return ErrNoteArchived
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		return ErrInvalidTitle
	}
	if strings.TrimSpace(params.Body) == "" {
		return ErrInvalidBody
	}

	if n.title == title && n.body == params.Body {
		return nil
	}

	if err := n.touch(now); err != nil {
		return err
	}

	n.title = title
	n.body = params.Body
	return nil
}

func (n *Note) Archive(now time.Time) error {
	if n.IsArchived() {
		return nil
	}

	if err := n.touch(now); err != nil {
		return err
	}

	timestamp := n.updatedAt
	n.archivedAt = &timestamp
	return nil
}

func (n *Note) Restore(now time.Time) error {
	if !n.IsArchived() {
		return ErrNoteNotArchived
	}

	if err := n.touch(now); err != nil {
		return err
	}

	n.archivedAt = nil
	return nil
}

func (n *Note) Snapshot() NoteSnapshot {
	return NoteSnapshot{
		ID:         n.id,
		OwnerType:  n.ownerType,
		ProjectID:  cloneUUID(n.projectID),
		TaskID:     cloneUUID(n.taskID),
		Title:      n.title,
		Body:       n.body,
		CreatedAt:  n.createdAt,
		UpdatedAt:  n.updatedAt,
		Revision:   n.revision,
		ArchivedAt: cloneTime(n.archivedAt),
	}
}

func (n *Note) ID() id.UUID              { return n.id }
func (n *Note) OwnerType() NoteOwnerType { return n.ownerType }
func (n *Note) ProjectID() *id.UUID      { return cloneUUID(n.projectID) }
func (n *Note) TaskID() *id.UUID         { return cloneUUID(n.taskID) }
func (n *Note) Title() string            { return n.title }
func (n *Note) Body() string             { return n.body }
func (n *Note) CreatedAt() time.Time     { return n.createdAt }
func (n *Note) UpdatedAt() time.Time     { return n.updatedAt }
func (n *Note) Revision() int64          { return n.revision }
func (n *Note) ArchivedAt() *time.Time   { return cloneTime(n.archivedAt) }
func (n *Note) IsArchived() bool         { return n.archivedAt != nil }

func (n *Note) touch(now time.Time) error {
	if now.IsZero() {
		return ErrInvalidTimestamp
	}

	timestamp := now.UTC()
	if timestamp.Before(n.updatedAt) {
		timestamp = n.updatedAt
	}

	n.updatedAt = timestamp
	n.revision++
	return nil
}

func validateOwner(projectID, taskID *id.UUID) (NoteOwnerType, error) {
	if (projectID == nil) == (taskID == nil) {
		return "", ErrInvalidOwner
	}

	if projectID != nil {
		if projectID.IsZero() {
			return "", ErrInvalidProjectID
		}
		return NoteOwnerProject, nil
	}

	if taskID.IsZero() {
		return "", ErrInvalidTaskID
	}

	return NoteOwnerTask, nil
}

func cloneUUID(value *id.UUID) *id.UUID {
	if value == nil {
		return nil
	}

	copyValue := *value
	return &copyValue
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	copyValue := value.UTC()
	return &copyValue
}
