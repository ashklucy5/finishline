package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestAttachmentRequiresValidMetadata(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	attachmentID, _ := id.NewUUIDv7At(now)
	noteID, _ := id.NewUUIDv7At(now.Add(time.Second))

	_, err := NewAttachment(attachmentID, AttachmentCreateParams{
		NoteID:            noteID,
		FileName:          "report.pdf",
		RelativePath:      "attachments/" + attachmentID.String() + ".flatt",
		MIMEType:          "application/pdf",
		SizeBytes:         10,
		SHA256:            strings.Repeat("z", 64),
		EncryptionVersion: 1,
	}, now)

	if !errors.Is(err, ErrInvalidAttachmentHash) {
		t.Fatalf("invalid checksum error = %v, want ErrInvalidAttachmentHash", err)
	}

	attachment, err := NewAttachment(attachmentID, AttachmentCreateParams{
		NoteID:            noteID,
		FileName:          "report.pdf",
		RelativePath:      "attachments/" + attachmentID.String() + ".flatt",
		MIMEType:          "application/pdf",
		SizeBytes:         10,
		SHA256:            strings.Repeat("a", 64),
		EncryptionVersion: 1,
	}, now)

	if err != nil {
		t.Fatal(err)
	}

	if attachment.Revision() != 1 || attachment.SizeBytes() != 10 {
		t.Fatal("attachment metadata was not initialized correctly")
	}
}
