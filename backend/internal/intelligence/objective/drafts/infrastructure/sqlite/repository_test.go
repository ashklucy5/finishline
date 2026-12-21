package sqlite

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var testTime = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
var draftID = id.UUID{1}
var projectID = id.UUID{2}

type fixture struct {
	config platformsqlite.Config
	db     *platformsqlite.Database
	repo   *Repository
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		config: platformsqlite.Config{
			Path:           filepath.Join(t.TempDir(), "drafts.db"),
			Key:            key,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},
	}

	t.Cleanup(func() {
		if f.db != nil {
			if err := f.db.Close(); err != nil {
				t.Error(err)
			}
		}

		clear(key)
	})

	f.open(t)

	if _, err := migrator.Apply(
		context.Background(),
		f.db.Writer(),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	); err != nil {
		t.Fatal(err)
	}

	return f
}

func (f *fixture) open(t *testing.T) {
	t.Helper()

	db, err := platformsqlite.Open(
		context.Background(),
		f.config,
	)
	if err != nil {
		t.Fatal(err)
	}

	f.db = db

	f.repo, err = NewRepository(db.Writer(), db.Reader())
	if err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) restart(t *testing.T) {
	t.Helper()

	if err := f.db.Close(); err != nil {
		t.Fatal(err)
	}

	f.db = nil
	f.open(t)
}

func (f *fixture) create(t *testing.T) drafts.Aggregate {
	t.Helper()

	a, err := f.repo.Create(
		context.Background(),
		drafts.CreateCommand{
			ID:        draftID,
			Timezone:  "Asia/Tokyo",
			Actor:     "user",
			InputJSON: `{"objective":"Build an application"}`,
			At:        testTime,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	return a
}

func (f *fixture) projectCount(t *testing.T) int {
	t.Helper()

	var n int

	err := f.db.Reader().QueryRowContext(
		context.Background(),
		"SELECT count(*) FROM projects",
	).Scan(&n)

	if err != nil {
		t.Fatal(err)
	}

	return n
}

func TestDraftHistoryAndRestart(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	created := f.create(t)

	edit := drafts.EditCommand{
		ID:               draftID,
		ExpectedRevision: 1,
		Kind:             drafts.InputEdited,
		Actor:            "user",
		InputJSON:        `{"objective":"Build a local application"}`,
		At:               testTime.Add(time.Second),
	}

	next, err := f.repo.AppendManual(ctx, edit)
	if err != nil {
		t.Fatal(err)
	}

	if next.Draft.CurrentRevision != 2 ||
		next.Revisions[0].InputDigest != created.Revisions[0].InputDigest ||
		next.Revisions[1].Parent != 1 {
		t.Fatal("revision history changed")
	}

	if _, err := f.repo.AppendManual(ctx, edit); !errors.Is(err, drafts.ErrStale) {
		t.Fatalf("expected stale revision rejection, got %v", err)
	}

	edit.ExpectedRevision = 2

	if _, err := f.repo.AppendManual(ctx, edit); !errors.Is(err, drafts.ErrNoChange) {
		t.Fatalf("expected no-change rejection, got %v", err)
	}

	edit.Kind = drafts.ProposalEdited
	edit.ProposalJSON = `{"plan":"Manual plan"}`

	a, err := f.repo.AppendManual(ctx, edit)
	if err != nil {
		t.Fatal(err)
	}

	if a.Draft.CurrentRevision != 3 ||
		a.Revisions[2].ProposalDigest == nil {
		t.Fatal("proposal was not recorded")
	}

	if f.projectCount(t) != 0 {
		t.Fatal("draft creation materialized project")
	}

	resolved, err := f.repo.Reject(ctx, drafts.ResolveCommand{
		ID:               draftID,
		ExpectedRevision: 3,
		Actor:            "user",
		Reason:           "Changed direction",
		At:               testTime.Add(2 * time.Second),
	})

	if err != nil || resolved.Draft.Status != drafts.Rejected {
		t.Fatalf("reject failed: %v", err)
	}

	f.restart(t)

	loaded, err := f.repo.Load(ctx, draftID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Draft.Status != drafts.Rejected ||
		len(loaded.Revisions) != 3 ||
		loaded.Revisions[0].InputDigest != created.Revisions[0].InputDigest ||
		loaded.Revisions[2].ProposalDigest == nil ||
		*loaded.Revisions[2].ProposalDigest != *a.Revisions[2].ProposalDigest {
		t.Fatal("restart did not preserve history")
	}

	edit.ExpectedRevision = 3
	edit.At = testTime.Add(3 * time.Second)

	if _, err := f.repo.AppendManual(ctx, edit); !errors.Is(err, drafts.ErrResolved) {
		t.Fatalf("expected resolved draft rejection, got %v", err)
	}

	t.Log("PRE_TASK_DRAFT_HISTORY_AND_RESTART=PASS")
}

func TestDraftApprovalAtomicity(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	created := f.create(t)

	a, err := f.repo.AppendManual(ctx, drafts.EditCommand{
		ID:               draftID,
		ExpectedRevision: 1,
		Kind:             drafts.ProposalEdited,
		Actor:            "user",
		InputJSON:        created.Revisions[0].InputJSON,
		ProposalJSON:     `{"plan":"Confirmed plan"}`,
		At:               testTime,
	})

	if err != nil {
		t.Fatal(err)
	}

	cmd := drafts.ApprovalCommand{
		ResolveCommand: drafts.ResolveCommand{
			ID:               draftID,
			ExpectedRevision: 2,
			Actor:            "user",
			At:               testTime,
		},
		ProposalDigest: drafts.Digest{},
	}

	called := false
	failure := errors.New("materialization failed")

	materialize := func(
		ctx context.Context,
		tx *sql.Tx,
		rev drafts.Revision,
	) (id.UUID, error) {
		called = true

		if rev.Number != 2 ||
			rev.ProposalDigest == nil ||
			*rev.ProposalDigest != *a.Revisions[1].ProposalDigest {
			return id.UUID{}, errors.New("incorrect revision supplied")
		}

		_, err := tx.ExecContext(ctx, `
			INSERT INTO projects (
				id,
				title,
				created_at_ms,
				updated_at_ms
			)
			VALUES (?, ?, ?, ?)`,
			projectID.Bytes(),
			"Confirmed project",
			testTime.UnixMilli(),
			testTime.UnixMilli(),
		)

		return projectID, err
	}

	if _, err := f.repo.Approve(ctx, cmd, materialize); !errors.Is(
		err,
		drafts.ErrProposalMismatch,
	) || called {
		t.Fatalf("incorrect digest was accepted: %v", err)
	}

	cmd.ProposalDigest = *a.Revisions[1].ProposalDigest

	_, err = f.repo.Approve(
		ctx,
		cmd,
		func(
			ctx context.Context,
			tx *sql.Tx,
			rev drafts.Revision,
		) (id.UUID, error) {
			if _, err := materialize(ctx, tx, rev); err != nil {
				return id.UUID{}, err
			}

			return id.UUID{}, failure
		},
	)

	if !errors.Is(err, failure) || f.projectCount(t) != 0 {
		t.Fatalf("materialization was not rolled back: %v", err)
	}

	loaded, err := f.repo.Load(ctx, draftID)
	if err != nil ||
		loaded.Draft.Status != drafts.Open ||
		loaded.Approval != nil {
		t.Fatalf("failed approval changed draft: %v", err)
	}

	approved, err := f.repo.Approve(ctx, cmd, materialize)
	if err != nil {
		t.Fatal(err)
	}

	if approved.Draft.Status != drafts.Approved ||
		approved.Approval == nil ||
		approved.Approval.ProjectID != projectID ||
		f.projectCount(t) != 1 {
		t.Fatal("approval not committed atomically")
	}

	f.restart(t)

	loaded, err = f.repo.Load(ctx, draftID)

	if err != nil ||
		loaded.Approval == nil ||
		loaded.Approval.ProposalDigest != cmd.ProposalDigest {
		t.Fatalf("approval not durable: %v", err)
	}

	called = false

	if _, err := f.repo.Approve(ctx, cmd, materialize); !errors.Is(
		err,
		drafts.ErrResolved,
	) || called {
		t.Fatalf("repeat approval reached materializer: %v", err)
	}

	t.Log("EXACT_REVISION_APPROVAL_AND_ROLLBACK=PASS")
}

func TestConcurrentManualRevision(t *testing.T) {
	f := newFixture(t)
	f.create(t)

	ctx := context.Background()
	results := make(chan error, 2)

	var wg sync.WaitGroup

	for _, input := range []string{
		`{"objective":"First"}`,
		`{"objective":"Second"}`,
	} {
		wg.Add(1)

		go func(input string) {
			defer wg.Done()

			_, err := f.repo.AppendManual(ctx, drafts.EditCommand{
				ID:               draftID,
				ExpectedRevision: 1,
				Kind:             drafts.InputEdited,
				Actor:            "user",
				InputJSON:        input,
				At:               testTime,
			})

			results <- err
		}(input)
	}

	wg.Wait()
	close(results)

	var successes, stale int

	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, drafts.ErrStale):
			stale++
		default:
			t.Fatal(err)
		}
	}

	if successes != 1 || stale != 1 {
		t.Fatalf("success=%d stale=%d", successes, stale)
	}

	t.Log("CONCURRENT_REVISION_PROTECTION=PASS")
}

func TestDraftCorruptDigestRejected(t *testing.T) {
	f := newFixture(t)
	f.create(t)

	ctx := context.Background()

	// Deliberately corrupt a disposable test database only.
	if _, err := f.db.Writer().ExecContext(
		ctx,
		"UPDATE ai_objective_draft_revisions SET input_json = ? WHERE draft_id = ?",
		`{"objective":"Changed outside repository"}`,
		draftID.Bytes(),
	); err != nil {
		t.Fatal(err)
	}

	if _, err := f.repo.Load(ctx, draftID); !errors.Is(err, drafts.ErrInvalid) {
		t.Fatalf("corrupt history accepted: %v", err)
	}

	t.Log("CORRUPT_DRAFT_HISTORY_REJECTED=PASS")
}

func TestActiveOperationBlocksEditAndResolution(t *testing.T) {
	f := newFixture(t)
	f.create(t)

	ctx := context.Background()
	digest := drafts.HashJSON(`{"request":"initial"}`)

	if _, err := f.db.Writer().ExecContext(ctx, `
		INSERT INTO ai_operations (
			id,
			draft_id,
			draft_revision,
			operation_kind,
			trigger_kind,
			actor,
			idempotency_key,
			request_digest,
			status,
			requested_provider,
			created_at_ms
		)
		VALUES (
			?, ?, 1, 'initial_evaluation', 'creation', 'user',
			'initial', ?, 'reserved', 'groq', ?
		)`,
		id.UUID{3}.Bytes(),
		draftID.Bytes(),
		digest[:],
		testTime.UnixMilli(),
	); err != nil {
		t.Fatal(err)
	}

	if _, err := f.repo.AppendManual(ctx, drafts.EditCommand{
		ID:               draftID,
		ExpectedRevision: 1,
		Kind:             drafts.InputEdited,
		Actor:            "user",
		InputJSON:        `{"objective":"Edited"}`,
		At:               testTime,
	}); !errors.Is(err, drafts.ErrOperationActive) {
		t.Fatalf("edit during active operation accepted: %v", err)
	}

	if _, err := f.repo.Reject(ctx, drafts.ResolveCommand{
		ID:               draftID,
		ExpectedRevision: 1,
		Actor:            "user",
		Reason:           "Stop",
		At:               testTime,
	}); !errors.Is(err, drafts.ErrOperationActive) {
		t.Fatalf("resolution during active operation accepted: %v", err)
	}

	t.Log("ACTIVE_AI_OPERATION_GUARD=PASS")
}
