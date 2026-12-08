package application

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	knowledgesqlite "github.com/ashklucy5/finishline/backend/internal/features/knowledge/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/security"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type attachmentLifecycleProjectReader struct{}

func (attachmentLifecycleProjectReader) ValidateProject(
	ctx context.Context,
	projectID id.UUID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if projectID.IsZero() {
		return domain.ErrInvalidProjectID
	}
	return nil
}

type attachmentLifecycleTaskReader struct{}

func (attachmentLifecycleTaskReader) ValidateTask(
	ctx context.Context,
	taskID id.UUID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if taskID.IsZero() {
		return domain.ErrInvalidTaskID
	}
	return nil
}

type attachmentLifecycleFixture struct {
	service    *Service
	repository *knowledgesqlite.Repository
	store      *security.AttachmentStore
	projectID  id.UUID
	vaultPath  string
}

func newAttachmentLifecycleFixture(
	t *testing.T,
) *attachmentLifecycleFixture {
	t.Helper()

	ctx := context.Background()

	databaseKey := make([]byte, 32)
	if _, err := rand.Read(databaseKey); err != nil {
		t.Fatalf("generate SQLCipher key: %v", err)
	}

	database, err := platformsqlite.Open(ctx, platformsqlite.Config{
		Path:           filepath.Join(t.TempDir(), "knowledge-attachments.db"),
		Key:            databaseKey,
		ReaderPoolSize: 2,
		BusyTimeout:    5 * time.Second,
	})
	clear(databaseKey)

	if err != nil {
		t.Fatalf("open encrypted test database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close encrypted test database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := migrator.Apply(ctx, database.Writer(), logger); err != nil {
		t.Fatalf("apply Atlas migrations: %v", err)
	}

	projectID, err := id.NewUUIDv7()
	if err != nil {
		t.Fatalf("generate Project ID: %v", err)
	}

	now := time.Now().UTC().UnixMilli()

	_, err = database.Writer().ExecContext(ctx, `
		INSERT INTO projects (
			id,
			title,
			description,
			status,
			priority,
			start_date,
			target_date,
			timezone,
			created_at_ms,
			updated_at_ms,
			revision,
			deleted_at_ms
		) VALUES (
			?,
			'Attachment recovery test Project',
			'',
			'active',
			3,
			NULL,
			NULL,
			'UTC',
			?,
			?,
			1,
			NULL
		);
	`,
		projectID.Bytes(),
		now,
		now,
	)
	if err != nil {
		t.Fatalf("insert test Project: %v", err)
	}

	repository, err := knowledgesqlite.NewRepository(
		database.Writer(),
		database.Reader(),
	)
	if err != nil {
		t.Fatalf("construct Knowledge repository: %v", err)
	}

	vaultPath := filepath.Join(t.TempDir(), "attachment-vault")

	vaultKey := make([]byte, 32)
	if _, err := rand.Read(vaultKey); err != nil {
		t.Fatalf("generate attachment vault key: %v", err)
	}

	store, err := security.NewAttachmentStore(vaultPath, vaultKey)
	clear(vaultKey)

	if err != nil {
		t.Fatalf("create encrypted attachment vault: %v", err)
	}

	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close attachment vault: %v", err)
		}
	})

	service, err := NewService(
		repository,
		attachmentLifecycleProjectReader{},
		attachmentLifecycleTaskReader{},
		store,
		sharedclock.SystemClock{},
	)
	if err != nil {
		t.Fatalf("construct Knowledge service: %v", err)
	}

	return &attachmentLifecycleFixture{
		service:    service,
		repository: repository,
		store:      store,
		projectID:  projectID,
		vaultPath:  vaultPath,
	}
}

func (f *attachmentLifecycleFixture) createNote(
	t *testing.T,
) *domain.Note {
	t.Helper()

	note, err := f.service.CreateNote(
		context.Background(),
		CreateNoteCommand{
			ProjectID: &f.projectID,
			Title:     "Attachment recovery test Note",
			Body:      "Testing encrypted attachment recovery.",
		},
	)
	if err != nil {
		t.Fatalf("create Note: %v", err)
	}

	return note
}

func (f *attachmentLifecycleFixture) addAttachment(
	t *testing.T,
	noteID id.UUID,
	content []byte,
) *domain.Attachment {
	t.Helper()

	attachment, err := f.service.AddAttachment(
		context.Background(),
		AddAttachmentCommand{
			NoteID:    noteID,
			FileName:  "recovery-test.txt",
			MIMEType:  "text/plain",
			SizeBytes: int64(len(content)),
			Source:    bytes.NewReader(content),
		},
	)
	if err != nil {
		t.Fatalf("add encrypted attachment: %v", err)
	}

	return attachment
}

func newAttachmentTestID(t *testing.T) id.UUID {
	t.Helper()

	value, err := id.NewUUIDv7()
	if err != nil {
		t.Fatalf("generate attachment ID: %v", err)
	}

	return value
}

func assertAttachmentNotFound(
	t *testing.T,
	fixture *attachmentLifecycleFixture,
	attachmentID id.UUID,
) {
	t.Helper()

	_, err := fixture.repository.FindAttachment(
		context.Background(),
		attachmentID,
	)
	if !errors.Is(err, ports.ErrAttachmentNotFound) {
		t.Fatalf(
			"FindAttachment() error = %v, want ErrAttachmentNotFound",
			err,
		)
	}

	_, err = fixture.store.Verify(
		context.Background(),
		attachmentID,
	)
	if !errors.Is(err, security.ErrAttachmentNotFound) {
		t.Fatalf(
			"vault Verify() error = %v, want ErrAttachmentNotFound",
			err,
		)
	}
}

func TestRecoverAttachmentsRemovesStagedAndOrphanFiles(t *testing.T) {
	fixture := newAttachmentLifecycleFixture(t)
	ctx := context.Background()

	orphanID := newAttachmentTestID(t)
	orphanContent := []byte("orphaned encrypted attachment")

	if err := fixture.store.Put(
		ctx,
		orphanID,
		bytes.NewReader(orphanContent),
		int64(len(orphanContent)),
	); err != nil {
		t.Fatalf("create orphan encrypted file: %v", err)
	}

	stagedPath := filepath.Join(
		fixture.vaultPath,
		".attachment-interrupted-upload.tmp",
	)

	if err := os.WriteFile(
		stagedPath,
		[]byte("incomplete encrypted staging data"),
		0600,
	); err != nil {
		t.Fatalf("create abandoned staging file: %v", err)
	}

	unrelatedPath := filepath.Join(
		fixture.vaultPath,
		"unrelated.tmp",
	)

	if err := os.WriteFile(
		unrelatedPath,
		[]byte("unrelated file"),
		0600,
	); err != nil {
		t.Fatalf("create unrelated file: %v", err)
	}

	result, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("RecoverAttachments(): %v", err)
	}

	if result.RemovedStagedFiles != 1 {
		t.Errorf(
			"RemovedStagedFiles = %d, want 1",
			result.RemovedStagedFiles,
		)
	}

	if result.RemovedOrphanFiles != 1 {
		t.Errorf(
			"RemovedOrphanFiles = %d, want 1",
			result.RemovedOrphanFiles,
		)
	}

	if result.CompletedDeletes != 0 ||
		result.MarkedMissing != 0 ||
		result.RestoredMissing != 0 ||
		result.IntegrityFailures != 0 {
		t.Errorf("unexpected recovery counters: %+v", result)
	}

	if _, err := os.Stat(stagedPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("abandoned staging file still exists: %v", err)
	}

	if _, err := os.Stat(unrelatedPath); err != nil {
		t.Fatalf("unrelated file was incorrectly removed: %v", err)
	}

	_, err = fixture.store.Verify(ctx, orphanID)
	if !errors.Is(err, security.ErrAttachmentNotFound) {
		t.Fatalf(
			"orphan verification error = %v, want ErrAttachmentNotFound",
			err,
		)
	}

	// Recovery must be idempotent.
	second, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("second RecoverAttachments(): %v", err)
	}

	if second != (AttachmentRecoveryResult{}) {
		t.Fatalf("second recovery was not idempotent: %+v", second)
	}
}

func TestRecoverAttachmentsMarksMissingAndRestoresVerifiedFile(t *testing.T) {
	fixture := newAttachmentLifecycleFixture(t)
	ctx := context.Background()

	note := fixture.createNote(t)
	content := []byte("verified attachment content")

	attachment := fixture.addAttachment(t, note.ID(), content)

	if err := fixture.store.Delete(ctx, attachment.ID()); err != nil {
		t.Fatalf("simulate missing encrypted file: %v", err)
	}

	missingResult, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("recover missing attachment: %v", err)
	}

	if missingResult.MarkedMissing != 1 {
		t.Fatalf(
			"MarkedMissing = %d, want 1",
			missingResult.MarkedMissing,
		)
	}

	if missingResult.RestoredMissing != 0 {
		t.Fatalf(
			"RestoredMissing = %d, want 0",
			missingResult.RestoredMissing,
		)
	}

	missing, err := fixture.repository.FindAttachment(ctx, attachment.ID())
	if err != nil {
		t.Fatalf("find missing attachment metadata: %v", err)
	}

	if missing.LifecycleState() != domain.AttachmentStateMissing {
		t.Fatalf(
			"state = %q, want missing",
			missing.LifecycleState(),
		)
	}

	if missing.Revision() != attachment.Revision()+1 {
		t.Fatalf(
			"missing revision = %d, want %d",
			missing.Revision(),
			attachment.Revision()+1,
		)
	}

	// Simulate the original encrypted file becoming available again.
	if err := fixture.store.Put(
		ctx,
		attachment.ID(),
		bytes.NewReader(content),
		int64(len(content)),
	); err != nil {
		t.Fatalf("restore encrypted attachment file: %v", err)
	}

	restoredResult, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("recover restored attachment: %v", err)
	}

	if restoredResult.RestoredMissing != 1 {
		t.Fatalf(
			"RestoredMissing = %d, want 1",
			restoredResult.RestoredMissing,
		)
	}

	restored, err := fixture.repository.FindAttachment(ctx, attachment.ID())
	if err != nil {
		t.Fatalf("find restored attachment metadata: %v", err)
	}

	if restored.LifecycleState() != domain.AttachmentStateActive {
		t.Fatalf(
			"state = %q, want active",
			restored.LifecycleState(),
		)
	}

	if restored.Revision() != missing.Revision()+1 {
		t.Fatalf(
			"restored revision = %d, want %d",
			restored.Revision(),
			missing.Revision()+1,
		)
	}

	if err := fixture.service.VerifyAttachment(
		ctx,
		AttachmentIDQuery{AttachmentID: attachment.ID()},
	); err != nil {
		t.Fatalf("VerifyAttachment() after restoration: %v", err)
	}

	second, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("repeat recovery: %v", err)
	}

	if second != (AttachmentRecoveryResult{}) {
		t.Fatalf("recovery was not idempotent: %+v", second)
	}
}

func TestRecoverAttachmentsRejectsCorruptReappearedFile(t *testing.T) {
	fixture := newAttachmentLifecycleFixture(t)
	ctx := context.Background()

	note := fixture.createNote(t)

	original := []byte("original trusted attachment")
	attachment := fixture.addAttachment(t, note.ID(), original)

	if err := fixture.store.Delete(ctx, attachment.ID()); err != nil {
		t.Fatalf("remove original attachment: %v", err)
	}

	missingResult, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("mark attachment missing: %v", err)
	}
	if missingResult.MarkedMissing != 1 {
		t.Fatalf("MarkedMissing = %d, want 1", missingResult.MarkedMissing)
	}

	corrupt := []byte("different untrusted attachment")

	if err := fixture.store.Put(
		ctx,
		attachment.ID(),
		bytes.NewReader(corrupt),
		int64(len(corrupt)),
	); err != nil {
		t.Fatalf("create reappeared corrupt attachment: %v", err)
	}

	result, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("recover corrupt attachment: %v", err)
	}

	if result.IntegrityFailures != 1 {
		t.Fatalf(
			"IntegrityFailures = %d, want 1",
			result.IntegrityFailures,
		)
	}

	loaded, err := fixture.repository.FindAttachment(ctx, attachment.ID())
	if err != nil {
		t.Fatalf("find corrupt attachment metadata: %v", err)
	}

	if loaded.LifecycleState() != domain.AttachmentStateMissing {
		t.Fatalf(
			"corrupt attachment state = %q, want missing",
			loaded.LifecycleState(),
		)
	}

	// A corrupt file must never be promoted to active.
	if err := fixture.store.Delete(ctx, attachment.ID()); err != nil {
		t.Fatalf("remove corrupt attachment: %v", err)
	}

	if err := fixture.store.Put(
		ctx,
		attachment.ID(),
		bytes.NewReader(original),
		int64(len(original)),
	); err != nil {
		t.Fatalf("restore original attachment: %v", err)
	}

	verifiedResult, err := fixture.service.RecoverAttachments(ctx)
	if err != nil {
		t.Fatalf("recover verified original attachment: %v", err)
	}

	if verifiedResult.RestoredMissing != 1 {
		t.Fatalf(
			"RestoredMissing = %d, want 1",
			verifiedResult.RestoredMissing,
		)
	}

	restored, err := fixture.repository.FindAttachment(ctx, attachment.ID())
	if err != nil {
		t.Fatalf("find restored attachment: %v", err)
	}

	if restored.LifecycleState() != domain.AttachmentStateActive {
		t.Fatalf(
			"restored state = %q, want active",
			restored.LifecycleState(),
		)
	}
}

func TestRecoverAttachmentsFinishesInterruptedDeletion(t *testing.T) {
	tests := []struct {
		name            string
		removeFileFirst bool
	}{
		{
			name:            "encrypted file still exists",
			removeFileFirst: false,
		},
		{
			name:            "encrypted file already removed",
			removeFileFirst: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newAttachmentLifecycleFixture(t)
			ctx := context.Background()

			note := fixture.createNote(t)
			attachment := fixture.addAttachment(
				t,
				note.ID(),
				[]byte("interrupted deletion content"),
			)

			persisted, err := fixture.repository.FindAttachment(
				ctx,
				attachment.ID(),
			)
			if err != nil {
				t.Fatalf("load attachment: %v", err)
			}

			expectedRevision := persisted.Revision()

			if err := persisted.MarkDeleting(); err != nil {
				t.Fatalf("mark deletion intent: %v", err)
			}

			if err := fixture.repository.SaveAttachment(
				ctx,
				persisted,
				expectedRevision,
			); err != nil {
				t.Fatalf("persist deletion intent: %v", err)
			}

			if test.removeFileFirst {
				if err := fixture.store.Delete(ctx, attachment.ID()); err != nil {
					t.Fatalf("simulate interrupted physical deletion: %v", err)
				}
			}

			result, err := fixture.service.RecoverAttachments(ctx)
			if err != nil {
				t.Fatalf("recover interrupted deletion: %v", err)
			}

			if result.CompletedDeletes != 1 {
				t.Fatalf(
					"CompletedDeletes = %d, want 1",
					result.CompletedDeletes,
				)
			}

			assertAttachmentNotFound(t, fixture, attachment.ID())

			// A subsequent recovery must not generate another deletion.
			second, err := fixture.service.RecoverAttachments(ctx)
			if err != nil {
				t.Fatalf("repeat deletion recovery: %v", err)
			}

			if second != (AttachmentRecoveryResult{}) {
				t.Fatalf("deletion recovery was not idempotent: %+v", second)
			}
		})
	}
}

func TestDeleteAttachmentRemovesVaultFileAndMetadata(t *testing.T) {
	fixture := newAttachmentLifecycleFixture(t)
	ctx := context.Background()

	note := fixture.createNote(t)
	attachment := fixture.addAttachment(
		t,
		note.ID(),
		[]byte("attachment deletion content"),
	)

	if err := fixture.service.DeleteAttachment(
		ctx,
		AttachmentIDQuery{AttachmentID: attachment.ID()},
	); err != nil {
		t.Fatalf("DeleteAttachment(): %v", err)
	}

	assertAttachmentNotFound(t, fixture, attachment.ID())
}

func TestRecoverAttachmentsRejectsCancelledContext(t *testing.T) {
	fixture := newAttachmentLifecycleFixture(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fixture.service.RecoverAttachments(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("RecoverAttachments() error = %v, want context.Canceled", err)
	}
}
