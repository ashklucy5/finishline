package sqlite

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	knowledgesqlite "github.com/ashklucy5/finishline/backend/internal/features/knowledge/infrastructure/sqlite"
	knowledgeports "github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	"github.com/ashklucy5/finishline/backend/internal/features/search/application"
	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/documenttext"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestPhase8DScopedDocumentIndex(t *testing.T) {
	ctx := context.Background()
	f := newSearchSQLiteFixture(t)

	p := id.UUID{41}
	other := id.UUID{42}
	solo := id.UUID{43}

	note := id.UUID{44}
	foreignNote := id.UUID{45}
	soloNote := id.UUID{46}

	attachment := id.UUID{47}
	foreign := id.UUID{48}
	standalone := id.UUID{49}

	f.insertProject(t, p, "Main", "Project", 0)
	f.insertProject(t, other, "Other", "Project", 0)

	f.insertNote(
		t, note, p,
		"Main note", "No matching word", 0,
	)

	f.insertNote(
		t, foreignNote, other,
		"Foreign note", "No matching word", 0,
	)

	at := f.now.UnixMilli()

	exec := func(query string, args ...any) {
		t.Helper()

		if _, err := f.database.Writer().ExecContext(
			ctx,
			query,
			args...,
		); err != nil {

			t.Fatal(err)
		}
	}

	exec(`
		INSERT INTO tasks(
			id, title, created_at_ms, updated_at_ms
		) VALUES (?, 'Standalone', ?, ?)
	`, solo.Bytes(), at, at)

	exec(`
		INSERT INTO notes(
			id, owner_type, task_id,
			title, body, created_at_ms, updated_at_ms
		) VALUES (
			?, 'task', ?, 'Solo note',
			'No matching word', ?, ?
		)
	`, soloNote.Bytes(), solo.Bytes(), at, at)

	raw := []byte("Vaulttoken authoritative reference")
	hash := sha256.Sum256(raw)

	for _, pair := range [][2]id.UUID{
		{attachment, note},
		{foreign, foreignNote},
		{standalone, soloNote},
	} {
		exec(`
			INSERT INTO attachment_metadata(
				id, note_id, file_name, relative_path,
				mime_type, size_bytes, sha256, created_at_ms
			) VALUES (
				?, ?, 'reference.txt', ?,
				'text/plain', ?, ?, ?
			)
		`,
			pair[0].Bytes(),
			pair[1].Bytes(),
			"attachments/"+pair[0].String()+".flatt",
			len(raw),
			hex.EncodeToString(hash[:]),
			at,
		)
	}

	f.install(t)

	knowledgeRepository, err := knowledgesqlite.NewRepository(
		f.database.Writer(),
		f.database.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	search, err := application.NewService(f.repo)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := documenttext.Extract(
		ctx,
		"reference.txt",
		"text/plain",
		raw,
	)
	if err != nil {
		t.Fatal(err)
	}

	index := func(key id.UUID, revision int64) {
		t.Helper()

		meta, err := knowledgeRepository.FindAttachment(
			ctx,
			key,
		)
		if err != nil {
			t.Fatal(err)
		}

		state, err := knowledgeRepository.CommitDocument(
			ctx,
			meta.Snapshot(),
			revision,
			parsed,
			f.now,
		)

		if err != nil ||
			!state.Current ||
			state.Status != "indexed" ||
			state.Revision != revision+1 {

			t.Fatalf("index result: %+v %v", state, err)
		}
	}

	pending, err := knowledgeRepository.PendingDocumentIDs(
		ctx,
		10,
	)
	if err != nil || len(pending) != 3 {
		t.Fatalf("pending: %v %v", pending, err)
	}

	index(attachment, 0)
	index(foreign, 0)
	index(standalone, 0)

	read := func(
		project, task *id.UUID,
		text string,
	) domain.ContextSnapshot {
		t.Helper()

		snapshot, err := search.ReadContext(
			ctx,
			domain.ContextQuery{
				ProjectID: project,
				TaskID:    task,
				Text:      text,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		return snapshot
	}

	// Cross-project isolation.
	snapshot := read(&p, nil, "vaulttoken")

	if snapshot.DocumentCoverage.Indexed != 1 ||
		len(snapshot.DocumentMatches.Items) != 1 ||
		snapshot.DocumentMatches.Items[0].AttachmentID != attachment {

		t.Fatal("cross-project leak or missing passage")
	}

	// Standalone task isolation.
	snapshot = read(nil, &solo, "vaulttoken")

	if len(snapshot.DocumentMatches.Items) != 1 ||
		snapshot.DocumentMatches.Items[0].AttachmentID != standalone {

		t.Fatal("standalone scope leak")
	}

	meta, err := knowledgeRepository.FindAttachment(
		ctx,
		attachment,
	)
	if err != nil {
		t.Fatal(err)
	}

	// An older index writer cannot overwrite current text.
	if _, err := knowledgeRepository.CommitDocument(
		ctx,
		meta.Snapshot(),
		0,
		parsed,
		f.now,
	); !errors.Is(err, knowledgeports.ErrRevisionConflict) {

		t.Fatalf("stale document revision: %v", err)
	}

	// Archived notes cannot provide document evidence.
	exec(`
		UPDATE notes
		SET archived_at_ms = ?
		WHERE id = ?
	`, at, note.Bytes())

	if len(read(&p, nil, "vaulttoken").DocumentMatches.Items) != 0 {
		t.Fatal("archived note leaked")
	}

	exec(`
		UPDATE notes
		SET archived_at_ms = NULL
		WHERE id = ?
	`, note.Bytes())

	// A changed attachment revision invalidates old extraction.
	exec(`
		UPDATE attachment_metadata
		SET revision = revision + 1
		WHERE id = ?
	`, attachment.Bytes())

	snapshot = read(&p, nil, "vaulttoken")

	if snapshot.DocumentCoverage.Stale != 1 ||
		len(snapshot.DocumentMatches.Items) != 0 {

		t.Fatal("stale source evidence")
	}

	if _, err := knowledgeRepository.CommitDocument(
		ctx,
		meta.Snapshot(),
		1,
		parsed,
		f.now,
	); !errors.Is(err, knowledgeports.ErrRevisionConflict) {

		t.Fatalf("stale attachment revision: %v", err)
	}

	index(attachment, 1)

	// A corrupted FTS projection must never become evidence.
	exec(`
		UPDATE document_search
		SET body = 'phantomtoken'
		WHERE document_id = lower(hex(?))
	`, attachment.Bytes())

	if len(read(&p, nil, "phantomtoken").DocumentMatches.Items) != 0 {
		t.Fatal("stale FTS content accepted")
	}

	// Repeated startup repairs the derived projection.
	f.install(t)

	if len(read(&p, nil, "vaulttoken").DocumentMatches.Items) != 1 {
		t.Fatal("projection repair failed")
	}

	meta, err = knowledgeRepository.FindAttachment(
		ctx,
		attachment,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Failed reprocessing cannot retain older searchable text.
	failed := documenttext.Result{
		Status:           documenttext.StatusFailed,
		ReasonCode:       "attachment_integrity",
		Extractor:        "none",
		ExtractorVersion: documenttext.EngineVersion,
	}

	if _, err := knowledgeRepository.CommitDocument(
		ctx,
		meta.Snapshot(),
		2,
		failed,
		f.now,
	); err != nil {

		t.Fatal(err)
	}

	snapshot = read(&p, nil, "vaulttoken")

	if snapshot.DocumentCoverage.Failed != 1 ||
		len(snapshot.DocumentMatches.Items) != 0 {

		t.Fatal("failed index retained passages")
	}

	index(attachment, 3)

	// Attachment deletion must remove the document,
	// chunks and FTS5 projection.
	exec(`
		DELETE FROM attachment_metadata
		WHERE id = ?
	`, attachment.Bytes())

	var count int

	err = f.database.Reader().QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM document_search
		WHERE document_id = lower(hex(?))
	`, attachment.Bytes()).Scan(&count)

	if err != nil || count != 0 {
		t.Fatalf(
			"cascade projection deletion: %d %v",
			count,
			err,
		)
	}

	if len(read(&p, nil, "vaulttoken").DocumentMatches.Items) != 0 {
		t.Fatal("deleted document evidence")
	}

	t.Log("DOCUMENT_SCOPE_REVISION_PROJECTION_LIFECYCLE=PASS")
}
