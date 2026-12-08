package sqlite

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type searchSQLiteFixture struct {
	database *platformsqlite.Database
	repo     *Repository
	now      time.Time
}

func newSearchSQLiteFixture(t *testing.T) *searchSQLiteFixture {
	t.Helper()

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("generate SQLCipher test key: %v", err)
	}

	database, err := platformsqlite.Open(context.Background(), platformsqlite.Config{
		Path:           filepath.Join(t.TempDir(), "search.db"),
		Key:            key,
		ReaderPoolSize: 2,
		BusyTimeout:    5 * time.Second,
	})
	clear(key)
	if err != nil {
		t.Fatalf("open Search SQLCipher database: %v", err)
	}

	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close Search SQLCipher database: %v", err)
		}
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := migrator.Apply(context.Background(), database.Writer(), logger); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	repository, err := NewRepository(database.Reader())
	if err != nil {
		t.Fatalf("construct Search repository: %v", err)
	}

	return &searchSQLiteFixture{
		database: database,
		repo:     repository,
		now:      time.Date(2026, 12, 7, 11, 0, 0, 0, time.UTC),
	}
}

func (f *searchSQLiteFixture) newID(t *testing.T, offset time.Duration) id.UUID {
	t.Helper()
	value, err := id.NewUUIDv7At(f.now.Add(offset))
	if err != nil {
		t.Fatalf("generate UUID: %v", err)
	}
	return value
}

func (f *searchSQLiteFixture) insertProject(t *testing.T, projectID id.UUID, title, description string, offset time.Duration) {
	t.Helper()
	at := f.now.Add(offset).UnixMilli()
	_, err := f.database.Writer().ExecContext(context.Background(), `
		INSERT INTO projects (
			id, title, description, status, priority, timezone,
			created_at_ms, updated_at_ms, revision
		) VALUES (?, ?, ?, 'planning', 3, 'UTC', ?, ?, 1);
	`, projectID.Bytes(), title, description, at, at)
	if err != nil {
		t.Fatalf("insert Search test Project: %v", err)
	}
}

func (f *searchSQLiteFixture) insertTask(t *testing.T, taskID, projectID id.UUID, title, description string, offset time.Duration) {
	t.Helper()
	at := f.now.Add(offset).UnixMilli()
	_, err := f.database.Writer().ExecContext(context.Background(), `
		INSERT INTO tasks (
			id, project_id, title, description, task_type, status,
			priority, created_at_ms, updated_at_ms, revision
		) VALUES (?, ?, ?, ?, 'task', 'ready', 3, ?, ?, 1);
	`, taskID.Bytes(), projectID.Bytes(), title, description, at, at)
	if err != nil {
		t.Fatalf("insert Search test Task: %v", err)
	}
}

func (f *searchSQLiteFixture) insertNote(t *testing.T, noteID, projectID id.UUID, title, body string, offset time.Duration) {
	t.Helper()
	at := f.now.Add(offset).UnixMilli()
	_, err := f.database.Writer().ExecContext(context.Background(), `
		INSERT INTO notes (
			id, owner_type, project_id, task_id, title, body,
			created_at_ms, updated_at_ms, revision
		) VALUES (?, 'project', ?, NULL, ?, ?, ?, ?, 1);
	`, noteID.Bytes(), projectID.Bytes(), title, body, at, at)
	if err != nil {
		t.Fatalf("insert Search test Note: %v", err)
	}
}

func (f *searchSQLiteFixture) insertDecision(t *testing.T, decisionID, projectID id.UUID, title, contextText, decision, rationale, consequences string, offset time.Duration) {
	t.Helper()
	at := f.now.Add(offset).UnixMilli()
	_, err := f.database.Writer().ExecContext(context.Background(), `
		INSERT INTO project_decisions (
			id, project_id, title, context, decision, rationale,
			consequences, created_at_ms, updated_at_ms, revision
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1);
	`, decisionID.Bytes(), projectID.Bytes(), title, contextText, decision, rationale, consequences, at, at)
	if err != nil {
		t.Fatalf("insert Search test Project decision: %v", err)
	}
}

func (f *searchSQLiteFixture) install(t *testing.T) {
	t.Helper()
	if err := EnsureSchema(context.Background(), f.database.Writer()); err != nil {
		t.Fatalf("EnsureSchema(): %v", err)
	}
}

func (f *searchSQLiteFixture) search(t *testing.T, term string, entityType domain.EntityType) []domain.SearchResult {
	t.Helper()
	results, err := f.repo.Search(context.Background(), `"`+term+`"*`, entityType, 50, 0)
	if err != nil {
		t.Fatalf("Search(%q): %v", term, err)
	}
	return results
}

func TestEnsureSchemaBackfillsExistingRecordsAndIsIdempotent(t *testing.T) {
	fixture := newSearchSQLiteFixture(t)

	projectID := fixture.newID(t, 0)
	taskID := fixture.newID(t, time.Second)
	noteID := fixture.newID(t, 2*time.Second)
	decisionID := fixture.newID(t, 3*time.Second)

	// Seed canonical records before installing the derived FTS5 projection.
	fixture.insertProject(t, projectID, "Robotics Project", "Autonomous robotics programme", 0)
	fixture.insertTask(t, taskID, projectID, "Build Robotics Prototype", "Assemble robotic arm", time.Second)
	fixture.insertNote(t, noteID, projectID, "Robotics Research Notes", "Quantum sensor research", 2*time.Second)
	fixture.insertDecision(t, decisionID, projectID, "Robotics Platform Decision", "Platform review", "Use modular robotics", "Maintain replaceable components", "Supports future expansion", 3*time.Second)

	fixture.install(t)

	results := fixture.search(t, "robotics", "")
	if len(results) != 4 {
		t.Fatalf("backfilled Search results = %d, want 4", len(results))
	}

	seen := make(map[domain.EntityType]bool)
	for _, result := range results {
		seen[result.EntityType] = true
		if result.OwnerID == nil {
			t.Errorf("result %s has no owner ID", result.EntityID)
		}
	}
	for _, entityType := range []domain.EntityType{
		domain.EntityProject,
		domain.EntityTask,
		domain.EntityNote,
		domain.EntityProjectDecision,
	} {
		if !seen[entityType] {
			t.Errorf("backfill omitted entity type %q", entityType)
		}
	}

	fixture.install(t)

	var indexedRows int
	if err := fixture.database.Writer().QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM search_index;
	`).Scan(&indexedRows); err != nil {
		t.Fatalf("count FTS5 rows: %v", err)
	}
	if indexedRows != 4 {
		t.Fatalf("FTS5 row count after repeated initialization = %d, want 4", indexedRows)
	}
}

func TestSearchTriggersTrackCreateUpdateArchiveAndRestore(t *testing.T) {
	fixture := newSearchSQLiteFixture(t)
	fixture.install(t)

	ctx := context.Background()
	projectID := fixture.newID(t, 0)
	taskID := fixture.newID(t, time.Second)
	noteID := fixture.newID(t, 2*time.Second)
	decisionID := fixture.newID(t, 3*time.Second)

	fixture.insertProject(t, projectID, "Comet Observatory", "Observe deep space", 0)
	fixture.insertTask(t, taskID, projectID, "Comet Imaging", "Capture comet images", time.Second)
	fixture.insertNote(t, noteID, projectID, "Comet Fieldbook", "Comet observation notes", 2*time.Second)
	fixture.insertDecision(t, decisionID, projectID, "Comet Mission Decision", "Mission planning", "Study comet trajectory", "Scientific value", "Long-term research", 3*time.Second)

	for _, term := range []string{"observatory", "imaging", "fieldbook", "mission"} {
		if got := len(fixture.search(t, term, "")); got != 1 {
			t.Fatalf("search %q returned %d results after insert, want 1", term, got)
		}
	}

	updates := []struct {
		name       string
		statement  string
		args       []any
		oldTerm    string
		newTerm    string
		archiveSQL string
		restoreSQL string
		entityID   id.UUID
	}{
		{
			name:       "project",
			statement:  `UPDATE projects SET title = 'Nebula Survey', description = 'Survey distant nebulae', revision = 2, updated_at_ms = ? WHERE id = ?`,
			args:       []any{fixture.now.Add(10 * time.Second).UnixMilli(), projectID.Bytes()},
			oldTerm:    "observatory",
			newTerm:    "nebula",
			archiveSQL: `UPDATE projects SET deleted_at_ms = ?, revision = 3, updated_at_ms = ? WHERE id = ?`,
			restoreSQL: `UPDATE projects SET deleted_at_ms = NULL, revision = 4, updated_at_ms = ? WHERE id = ?`,
			entityID:   projectID,
		},
		{
			name:       "task",
			statement:  `UPDATE tasks SET title = 'Satellite Frames', description = 'Capture satellite photographs', revision = 2, updated_at_ms = ? WHERE id = ?`,
			args:       []any{fixture.now.Add(11 * time.Second).UnixMilli(), taskID.Bytes()},
			oldTerm:    "imaging",
			newTerm:    "satellite",
			archiveSQL: `UPDATE tasks SET deleted_at_ms = ?, revision = 3, updated_at_ms = ? WHERE id = ?`,
			restoreSQL: `UPDATE tasks SET deleted_at_ms = NULL, revision = 4, updated_at_ms = ? WHERE id = ?`,
			entityID:   taskID,
		},
		{
			name:       "note",
			statement:  `UPDATE notes SET title = 'Orbit Notebook', body = 'Orbital observation notebook', revision = 2, updated_at_ms = ? WHERE id = ?`,
			args:       []any{fixture.now.Add(12 * time.Second).UnixMilli(), noteID.Bytes()},
			oldTerm:    "fieldbook",
			newTerm:    "notebook",
			archiveSQL: `UPDATE notes SET archived_at_ms = ?, revision = 3, updated_at_ms = ? WHERE id = ?`,
			restoreSQL: `UPDATE notes SET archived_at_ms = NULL, revision = 4, updated_at_ms = ? WHERE id = ?`,
			entityID:   noteID,
		},
		{
			name:       "decision",
			statement:  `UPDATE project_decisions SET title = 'Launch Strategy', context = 'Launch planning', decision = 'Launch satellite', rationale = 'Scientific value', consequences = 'New research data', revision = 2, updated_at_ms = ? WHERE id = ?`,
			args:       []any{fixture.now.Add(13 * time.Second).UnixMilli(), decisionID.Bytes()},
			oldTerm:    "mission",
			newTerm:    "strategy",
			archiveSQL: `UPDATE project_decisions SET archived_at_ms = ?, revision = 3, updated_at_ms = ? WHERE id = ?`,
			restoreSQL: `UPDATE project_decisions SET archived_at_ms = NULL, revision = 4, updated_at_ms = ? WHERE id = ?`,
			entityID:   decisionID,
		},
	}

	for index, update := range updates {
		t.Run(update.name, func(t *testing.T) {
			if _, err := fixture.database.Writer().ExecContext(ctx, update.statement, update.args...); err != nil {
				t.Fatalf("update %s: %v", update.name, err)
			}

			if got := len(fixture.search(t, update.oldTerm, "")); got != 0 {
				t.Fatalf("old term %q returned %d results after update, want 0", update.oldTerm, got)
			}
			if got := len(fixture.search(t, update.newTerm, "")); got != 1 {
				t.Fatalf("new term %q returned %d results after update, want 1", update.newTerm, got)
			}

			archivedAt := fixture.now.Add(time.Duration(20+index) * time.Second).UnixMilli()
			if _, err := fixture.database.Writer().ExecContext(ctx, update.archiveSQL, archivedAt, archivedAt, update.entityID.Bytes()); err != nil {
				t.Fatalf("archive %s: %v", update.name, err)
			}
			if got := len(fixture.search(t, update.newTerm, "")); got != 0 {
				t.Fatalf("archived %s remained searchable: %d results", update.name, got)
			}

			restoredAt := fixture.now.Add(time.Duration(30+index) * time.Second).UnixMilli()
			if _, err := fixture.database.Writer().ExecContext(ctx, update.restoreSQL, restoredAt, update.entityID.Bytes()); err != nil {
				t.Fatalf("restore %s: %v", update.name, err)
			}
			if got := len(fixture.search(t, update.newTerm, "")); got != 1 {
				t.Fatalf("restored %s returned %d results, want 1", update.name, got)
			}
		})
	}
}

func TestDuplicateCandidatesIncludeOnlyTasksAndNotes(t *testing.T) {
	fixture := newSearchSQLiteFixture(t)
	fixture.install(t)

	projectID := fixture.newID(t, 0)
	taskID := fixture.newID(t, time.Second)
	noteID := fixture.newID(t, 2*time.Second)
	decisionID := fixture.newID(t, 3*time.Second)

	fixture.insertProject(t, projectID, "Project Roadmap", "Project roadmap overview", 0)
	fixture.insertTask(t, taskID, projectID, "Prepare Project Roadmap", "Draft the project roadmap", time.Second)
	fixture.insertNote(t, noteID, projectID, "Project Roadmap Notes", "Notes about the project roadmap", 2*time.Second)
	fixture.insertDecision(t, decisionID, projectID, "Project Roadmap Decision", "Roadmap review", "Approve roadmap", "Align work", "Milestones", 3*time.Second)

	candidates, err := fixture.repo.FindDuplicateCandidates(
		context.Background(),
		`"project"* OR "roadmap"*`,
		100,
	)
	if err != nil {
		t.Fatalf("FindDuplicateCandidates(): %v", err)
	}

	if len(candidates) != 2 {
		t.Fatalf("duplicate candidate count = %d, want 2", len(candidates))
	}

	for _, candidate := range candidates {
		if candidate.EntityType != domain.EntityTask && candidate.EntityType != domain.EntityNote {
			t.Errorf("duplicate candidate has unsupported entity type %q", candidate.EntityType)
		}
	}
}
