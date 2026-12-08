package domain

import (
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestNewTaskTagLink(t *testing.T) {
	now := time.Now().UTC()

	taskID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}
	tagID, err := id.NewUUIDv7At(now.Add(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}

	link, err := NewTaskTagLink(taskID, tagID)
	if err != nil {
		t.Fatal(err)
	}

	if link.TaskID() != taskID || link.TagID() != tagID {
		t.Fatal("Task-Tag relationship changed its identifiers")
	}
}

func TestNewTaskTagLinkRejectsZeroIDs(t *testing.T) {
	now := time.Now().UTC()
	validID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewTaskTagLink(id.UUID{}, validID); err != ErrInvalidTaskTagLink {
		t.Fatalf("got %v, want invalid Task-Tag relationship", err)
	}

	if _, err := NewTaskTagLink(validID, id.UUID{}); err != ErrInvalidTaskTagLink {
		t.Fatalf("got %v, want invalid Task-Tag relationship", err)
	}
}
