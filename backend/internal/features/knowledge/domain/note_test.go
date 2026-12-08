package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestNewNoteRequiresExactlyOneOwner(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	noteID, _ := id.NewUUIDv7At(now)
	projectID, _ := id.NewUUIDv7At(now.Add(time.Second))
	taskID, _ := id.NewUUIDv7At(now.Add(2 * time.Second))

	_, err := NewNote(noteID, NoteCreateParams{
		Title: "A",
		Body:  "B",
	}, now)

	if !errors.Is(err, ErrInvalidOwner) {
		t.Fatalf("no owner error = %v, want ErrInvalidOwner", err)
	}

	_, err = NewNote(noteID, NoteCreateParams{
		ProjectID: &projectID,
		TaskID:    &taskID,
		Title:     "A",
		Body:      "B",
	}, now)

	if !errors.Is(err, ErrInvalidOwner) {
		t.Fatalf("two owners error = %v, want ErrInvalidOwner", err)
	}

	if _, err := NewNote(noteID, NoteCreateParams{
		ProjectID: &projectID,
		Title:     "A",
		Body:      "B",
	}, now); err != nil {
		t.Fatalf("valid Project-owned Note: %v", err)
	}

	if _, err := NewNote(noteID, NoteCreateParams{
		TaskID: &taskID,
		Title:  "A",
		Body:   "B",
	}, now); err != nil {
		t.Fatalf("valid Task-owned Note: %v", err)
	}
}

func TestNoteRevisionAndArchiveLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	noteID, _ := id.NewUUIDv7At(now)
	projectID, _ := id.NewUUIDv7At(now.Add(time.Second))

	note, err := NewNote(noteID, NoteCreateParams{
		ProjectID: &projectID,
		Title:     "Initial title",
		Body:      "Initial body",
	}, now)

	if err != nil {
		t.Fatal(err)
	}

	if note.Revision() != 1 {
		t.Fatalf("initial revision = %d, want 1", note.Revision())
	}

	if err := note.Update(
		NoteUpdateParams{
			Title: "Updated title",
			Body:  "Updated body",
		},
		now.Add(time.Minute),
	); err != nil {
		t.Fatal(err)
	}

	if note.Revision() != 2 {
		t.Fatalf("updated revision = %d, want 2", note.Revision())
	}

	if err := note.Archive(now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if !note.IsArchived() || note.Revision() != 3 {
		t.Fatal("Note archive state or revision was not updated")
	}

	if err := note.Update(
		NoteUpdateParams{
			Title: "No",
			Body:  "No",
		},
		now.Add(3*time.Minute),
	); !errors.Is(err, ErrNoteArchived) {
		t.Fatalf("update archived Note error = %v, want ErrNoteArchived", err)
	}

	if err := note.Restore(now.Add(4 * time.Minute)); err != nil {
		t.Fatal(err)
	}

	if note.IsArchived() || note.Revision() != 4 {
		t.Fatal("Note restore state or revision was not updated")
	}
}
