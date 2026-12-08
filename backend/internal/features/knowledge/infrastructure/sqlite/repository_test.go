package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newKnowledgeContractRepository(t *testing.T) (*Repository, id.UUID) {
	t.Helper()

	ctx := context.Background()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate test database key: %v", err)
	}

	database, err := platformsqlite.Open(ctx, platformsqlite.Config{
		Path:           filepath.Join(t.TempDir(), "knowledge-contract.db"),
		Key:            key,
		ReaderPoolSize: 2,
		BusyTimeout:    5 * time.Second,
	})
	clear(key)

	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	projectID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().UnixMilli()

	if _, err := database.Writer().ExecContext(ctx, `
        INSERT INTO projects (
            id, title, description, status, priority, start_date, target_date,
            timezone, created_at_ms, updated_at_ms, revision, deleted_at_ms
        ) VALUES (?, ?, '', 'active', 3, NULL, NULL, 'UTC', ?, ?, 1, NULL);`,
		projectID.Bytes(),
		"Knowledge test project",
		now,
		now,
	); err != nil {
		t.Fatalf("insert test Project: %v", err)
	}

	repository, err := NewRepository(database.Writer(), database.Reader())
	if err != nil {
		t.Fatalf("construct Knowledge repository: %v", err)
	}

	return repository, projectID
}

func TestRepositoryPersistsNotesDecisionsAndAttachmentMetadata(t *testing.T) {
	repository, projectID := newKnowledgeContractRepository(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	noteID, _ := id.NewUUIDv7At(now)

	note, err := domain.NewNote(noteID, domain.NoteCreateParams{
		ProjectID: &projectID,
		Title:     "Research notes",
		Body:      "Preserve the original technical findings.",
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.CreateNote(ctx, note); err != nil {
		t.Fatalf("create Note: %v", err)
	}

	loadedNote, err := repository.FindNote(ctx, noteID)
	if err != nil {
		t.Fatalf("find Note: %v", err)
	}

	if loadedNote.Title() != note.Title() ||
		loadedNote.Body() != note.Body() ||
		loadedNote.OwnerType() != domain.NoteOwnerProject {
		t.Fatal("Note round-trip mismatch")
	}

	ownerType := domain.NoteOwnerProject

	notes, err := repository.ListNotes(ctx, ports.ListNotesOptions{
		OwnerType: &ownerType,
		OwnerID:   &projectID,
		Limit:     50,
	})
	if err != nil || len(notes) != 1 {
		t.Fatalf(
			"ListNotes returned %d Notes, error %v; want 1 Note",
			len(notes),
			err,
		)
	}

	if err := loadedNote.Update(domain.NoteUpdateParams{
		Title: "Updated research notes",
		Body:  "Updated technical findings.",
	}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := repository.SaveNote(ctx, loadedNote, 1); err != nil {
		t.Fatalf("save Note revision: %v", err)
	}

	if err := repository.SaveNote(ctx, loadedNote, 1); !errors.Is(err, ports.ErrRevisionConflict) {
		t.Fatalf("stale Note save error = %v, want ErrRevisionConflict", err)
	}

	decisionID, _ := id.NewUUIDv7At(now.Add(2 * time.Minute))

	decision, err := domain.NewProjectDecision(decisionID, domain.ProjectDecisionCreateParams{
		ProjectID:    projectID,
		Title:        "Database choice",
		Context:      "Offline-first requirements",
		Decision:     "Keep SQLCipher",
		Rationale:    "Local encryption and transaction support",
		Consequences: "A secure key provider is required",
	}, now.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.CreateProjectDecision(ctx, decision); err != nil {
		t.Fatalf("create Project decision: %v", err)
	}

	loadedDecision, err := repository.FindProjectDecision(ctx, decisionID)
	if err != nil {
		t.Fatalf("find Project decision: %v", err)
	}

	if loadedDecision.Decision() != decision.Decision() ||
		loadedDecision.Rationale() != decision.Rationale() {
		t.Fatal("Project decision round-trip mismatch")
	}

	attachmentID, _ := id.NewUUIDv7At(now.Add(3 * time.Minute))

	attachment, err := domain.NewAttachment(attachmentID, domain.AttachmentCreateParams{
		NoteID:            noteID,
		FileName:          "design.pdf",
		RelativePath:      "attachments/" + attachmentID.String() + ".flatt",
		MIMEType:          "application/pdf",
		SizeBytes:         128,
		SHA256:            "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		EncryptionVersion: 1,
		LifecycleState:    domain.AttachmentStateActive,
	}, now.Add(3*time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.CreateAttachment(ctx, attachment); err != nil {
		t.Fatalf("create attachment metadata: %v", err)
	}

	attachments, err := repository.ListAttachmentsByNote(ctx, noteID)
	if err != nil || len(attachments) != 1 {
		t.Fatalf(
			"ListAttachmentsByNote returned %d items, error %v; want 1",
			len(attachments),
			err,
		)
	}

	if attachments[0].SHA256() != attachment.SHA256() {
		t.Fatal("attachment checksum round-trip mismatch")
	}
}
