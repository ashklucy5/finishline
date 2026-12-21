package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/search/application"
	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/memory"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestPhase8CScopedMemory(t *testing.T) {
	ctx := context.Background()
	f := newSearchSQLiteFixture(t)

	p := id.UUID{1}
	other := id.UUID{2}
	task := id.UUID{3}
	pred := id.UUID{4}
	foreign := id.UUID{5}
	solo := id.UUID{6}

	projectNote := id.UUID{7}
	directNote := id.UUID{8}
	relatedNote := id.UUID{9}
	otherNote := id.UUID{10}
	soloNote := id.UUID{11}
	archived := id.UUID{12}
	decision := id.UUID{13}

	f.insertProject(t, p, "Project", "Context", 0)
	f.insertProject(t, other, "Other", "Private", 0)

	f.insertTask(t, task, p, "Implement", "Task", 0)
	f.insertTask(t, pred, p, "Review prerequisite", "Dependency", 0)
	f.insertTask(t, foreign, other, "Other project prerequisite", "Private", 0)

	f.insertNote(t, projectNote, p, "Vault project", "vault", 0)
	f.insertNote(t, otherNote, other, "Other project", "vault", 0)
	f.insertNote(t, archived, p, "Archived", "vault", 0)

	f.insertDecision(
		t,
		decision,
		p,
		"Vault decision",
		"Storage",
		"Use vault",
		"Privacy",
		"",
		0,
	)

	at := f.now.UnixMilli()

	exec := func(q string, args ...any) {
		t.Helper()

		if _, err := f.database.Writer().ExecContext(
			ctx, q, args...,
		); err != nil {
			t.Fatal(err)
		}
	}

	exec(`
		INSERT INTO tasks(
			id, title, created_at_ms, updated_at_ms
		) VALUES (?, ?, ?, ?)
	`, solo.Bytes(), "Solo", at, at)

	for _, pair := range [][2]id.UUID{
		{directNote, task},
		{relatedNote, pred},
		{soloNote, solo},
	} {
		exec(`
			INSERT INTO notes(
				id, owner_type, task_id, title, body,
				created_at_ms, updated_at_ms
			) VALUES (?, 'task', ?, 'Vault note', 'vault', ?, ?)
		`, pair[0].Bytes(), pair[1].Bytes(), at, at)
	}

	exec(`
		UPDATE notes
		SET archived_at_ms = ?
		WHERE id = ?
	`, at, archived.Bytes())

	exec(`
		INSERT INTO task_dependencies
		VALUES (?, ?, 'finish_to_start', 0)
	`, pred.Bytes(), task.Bytes())

	exec(`
		INSERT INTO task_dependencies
		VALUES (?, ?, 'finish_to_finish', 0)
	`, foreign.Bytes(), task.Bytes())

	criterion := id.UUID{14}

	exec(`
		INSERT INTO task_definition_items(
			id, task_id, title, created_at_ms, updated_at_ms
		) VALUES (?, ?, ?, ?, ?)
	`, criterion.Bytes(), task.Bytes(), "Verify result", at, at)

	session := id.UUID{15}

	exec(`
		INSERT INTO focus_sessions(
			id, task_id, task_type, status,
			started_at_ms, ended_at_ms,
			last_observed_at_ms, updated_at_ms
		) VALUES (?, ?, 'task', 'ended', ?, ?, ?, ?)
	`,
		session.Bytes(),
		task.Bytes(),
		at,
		at+100,
		at+100,
		at+100,
	)

	exec(`
		INSERT INTO focus_session_reviews(
			session_id, version, outcome,
			confirmed_effort_ms, remaining_minutes, reviewed_at_ms
		) VALUES (?, 1, 'blocked', 100, 5, ?)
	`, session.Bytes(), at+100)

	f.install(t)

	svc, err := application.NewService(f.repo)
	if err != nil {
		t.Fatal(err)
	}

	query := domain.ContextQuery{
		TaskID: &task,
		Text:   "Why did we choose the vault?",
		Limit:  10,
	}

	read := func(q domain.ContextQuery) domain.ContextSnapshot {
		t.Helper()

		s, err := svc.ReadContext(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	s := read(query)

	if s.Project == nil ||
		s.Project.ID != p ||
		s.OpenRequiredCriteria != 1 {
		t.Fatalf("invalid scope or criterion count: %+v", s)
	}

	seen := map[id.UUID]bool{}

	for _, m := range s.Matches.Items {
		seen[m.ID] = true
	}

	for _, key := range []id.UUID{
		projectNote,
		directNote,
		relatedNote,
		decision,
	} {
		if !seen[key] {
			t.Fatalf("missing scoped record %s", key.String())
		}
	}

	if len(seen) != 4 || len(s.Matches.Items) != 4 {
		t.Fatalf("scope leak or duplicate: %+v", s.Matches)
	}

	if len(s.Dependencies) != 2 {
		t.Fatal("dependency facts missing")
	}

	for _, d := range s.Dependencies {
		if d.PredecessorID == foreign &&
			(d.InScope || d.Title != "" ||
				d.Status != "" || d.Revision != 0) {
			t.Fatal("foreign dependency content leaked")
		}
	}

	if s.LatestFocus == nil ||
		s.LatestFocus.Review == nil ||
		s.LatestFocus.Review.Outcome != "blocked" {
		t.Fatal("latest review not returned")
	}

	report, err := memory.Build(ctx, s)
	if err != nil {
		t.Fatal(err)
	}

	if report.StartGate != "blocked" ||
		report.FinishGate != "unverified" {
		t.Fatalf(
			"incorrect gates: %s %s",
			report.StartGate,
			report.FinishGate,
		)
	}

	for _, a := range report.Advice {
		if a.RuleID == "memory.start_prerequisites" &&
			(len(a.Evidence) != 2 || a.Evidence[1].ID != pred) {
			t.Fatal("unrelated start-gate evidence")
		}
	}

	mismatch := query
	mismatch.ProjectID = &other

	if _, err := svc.ReadContext(ctx, mismatch); !errors.Is(
		err,
		domain.ErrContextScope,
	) {
		t.Fatalf("mismatch: %v", err)
	}

	standalone := read(domain.ContextQuery{
		TaskID: &solo,
		Text:   "vault",
	})

	if standalone.Project != nil ||
		len(standalone.Matches.Items) != 1 ||
		standalone.Matches.Items[0].ID != soloNote {
		t.Fatal("standalone scope leak")
	}

	exec(`
		UPDATE search_index
		SET body = 'phantom vault'
		WHERE entity_type = 'note'
		  AND entity_id = lower(hex(?))
	`, directNote.Bytes())

	stale := read(domain.ContextQuery{
		TaskID: &task,
		Text:   "phantom",
	})

	if len(stale.Matches.Items) != 0 {
		t.Fatal("stale FTS body used as evidence")
	}

	newSession := id.UUID{16}

	exec(`
		INSERT INTO focus_sessions(
			id, task_id, task_type, status,
			started_at_ms, ended_at_ms,
			last_observed_at_ms, updated_at_ms
		) VALUES (?, ?, 'task', 'ended', ?, ?, ?, ?)
	`,
		newSession.Bytes(),
		task.Bytes(),
		at+200,
		at+300,
		at+300,
		at+300,
	)

	s = read(query)

	if s.LatestFocus == nil ||
		s.LatestFocus.ID != newSession ||
		s.LatestFocus.Review != nil {
		t.Fatal("older review substituted for new unreviewed session")
	}

	t.Log("SCOPED_MEMORY_AND_EVIDENCE=PASS")
}
