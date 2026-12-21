package sqlite

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var fixtureTime = time.Date(
	2026,
	12,
	9,
	12,
	0,
	0,
	0,
	time.UTC,
)

type fixture struct {
	config platformsqlite.Config
	db     *platformsqlite.Database
	repo   *Repository
	taskID id.UUID
}

func newFixture(
	t *testing.T,
) *fixture {
	t.Helper()

	secret := make([]byte, 32)

	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		config: platformsqlite.Config{
			Path: filepath.Join(
				t.TempDir(),
				"objective.db",
			),
			Key:            secret,
			ReaderPoolSize: 2,
			BusyTimeout:    5 * time.Second,
		},

		taskID: id.UUID{1},
	}

	t.Cleanup(func() {
		if f.db != nil {
			if err := f.db.Close(); err != nil {
				t.Error(err)
			}
		}

		clear(secret)
	})

	f.open(t)

	ctx := context.Background()

	if _, err := migrator.Apply(
		ctx,
		f.db.Writer(),
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	); err != nil {
		t.Fatal(err)
	}

	f.exec(
		t,
		`
		INSERT INTO tasks (
			id,
			title,
			created_at_ms,
			updated_at_ms
		)
		VALUES (?, ?, ?, ?)
		`,
		f.taskID.Bytes(),
		"Build a website",
		fixtureTime.UnixMilli(),
		fixtureTime.UnixMilli(),
	)

	return f
}

func (f *fixture) open(
	t *testing.T,
) {
	t.Helper()

	db, err := platformsqlite.Open(
		context.Background(),
		f.config,
	)
	if err != nil {
		t.Fatal(err)
	}

	f.db = db

	repo, err := NewRepository(
		db.Writer(),
		db.Reader(),
	)
	if err != nil {
		t.Fatal(err)
	}

	f.repo = repo
}

func (f *fixture) reopen(
	t *testing.T,
) {
	t.Helper()

	if err := f.db.Close(); err != nil {
		t.Fatal(err)
	}

	f.db = nil

	f.open(t)
}

func (f *fixture) exec(
	t *testing.T,
	query string,
	args ...any,
) {
	t.Helper()

	if _, err := f.db.Writer().ExecContext(
		context.Background(),
		query,
		args...,
	); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) append(
	t *testing.T,
	state objective.JournalState,
	change objective.Change,
) objective.JournalState {
	t.Helper()

	next, entry, err := state.Prepare(
		state.Sequence(),
		change,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Append(
		context.Background(),
		state.Sequence(),
		entry,
	); err != nil {
		t.Fatal(err)
	}

	return next
}

func (f *fixture) load(
	t *testing.T,
) []objective.JournalEntry {
	t.Helper()

	entries, err := f.repo.Load(
		context.Background(),
		f.taskID,
	)
	if err != nil {
		t.Fatal(err)
	}

	return entries
}

func (f *fixture) begin(
	t *testing.T,
) objective.JournalState {
	t.Helper()

	state, err := objective.NewJournal(
		f.taskID,
	)
	if err != nil {
		t.Fatal(err)
	}

	return f.append(
		t,
		state,
		objective.Change{
			Kind: objective.BeginObjective,
			At:   fixtureTime,
		},
	)
}

func answerChange(
	question objective.Question,
	text string,
) objective.Change {
	return objective.Change{
		Kind: objective.SubmitObjectiveAnswer,
		At:   fixtureTime,

		Answer: &objective.AnswerChange{
			Question: question,
			Text:     text,
		},
	}
}

func (f *fixture) completeDraft(
	t *testing.T,
) objective.JournalState {
	t.Helper()

	state := f.begin(t)

	for _, answer := range []struct {
		question objective.Question
		text     string
	}{
		{
			objective.What,
			"Finish a website tomorrow at noon",
		},
		{
			objective.Why,
			"Build a commercial product",
		},
		{
			objective.How,
			"Build backend and frontend and deploy",
		},
	} {
		state = f.append(
			t,
			state,
			answerChange(
				answer.question,
				answer.text,
			),
		)
	}

	return state
}

func makeReview(
	t *testing.T,
	state objective.JournalState,
) objective.Review {
	t.Helper()

	draft, ok := state.Draft()
	if !ok {
		t.Fatal("missing draft")
	}

	source, err := draft.Source()
	if err != nil {
		t.Fatal(err)
	}

	review := objective.Review{
		Source: source,
	}

	for _, rule := range objective.Rubric() {
		finding := objective.Finding{
			Criterion:   rule.Criterion,
			Coverage:    objective.Resolved,
			Reason:      "Reviewed test fixture",
			EvidenceRef: objective.HowFactKey,
		}

		if rule.Criterion == objective.Outcome {
			finding.EvidenceRef = objective.WhatFactKey
		}

		if rule.Criterion == objective.Method {
			finding.Coverage = objective.Partial
			finding.CriticalGap = true
			finding.Reason = "Storage method is unclear"
		}

		review.Findings = append(
			review.Findings,
			finding,
		)
	}

	return review
}

func TestRepositoryConstructor(
	t *testing.T,
) {
	if _, err := NewRepository(
		nil,
		nil,
	); !errors.Is(
		err,
		ErrInvalidRepository,
	) {
		t.Fatal(err)
	}
}

func TestObjectiveJournalRestartRecovery(
	t *testing.T,
) {
	f := newFixture(t)

	ctx := context.Background()

	if _, err := f.repo.Load(
		ctx,
		f.taskID,
	); !errors.Is(
		err,
		objective.ErrJournalNotFound,
	) {
		t.Fatal(err)
	}

	state := f.completeDraft(t)

	review := makeReview(
		t,
		state,
	)

	state = f.append(
		t,
		state,
		objective.Change{
			Kind: objective.RecordObjectiveReview,
			At:   fixtureTime,

			Review: &objective.ReviewChange{
				Policy: objective.RubricV1,
				Review: review,

				Questions: []objective.QuestionSpec{
					{
						Key:       "storage",
						Criterion: objective.Method,
						Prompt:    "How will data be stored?",
						Reason:    "The storage method is unclear",

						Suggestions: []string{
							"Existing database",
							"Local storage",
						},
					},
				},
			},
		},
	)

	session, ok := state.Session()
	if !ok {
		t.Fatal("missing session")
	}

	before, ok := session.NextQuestion()
	if !ok {
		t.Fatal("missing question")
	}

	history := f.load(t)

	f.reopen(t)

	loaded := f.load(t)

	if !reflect.DeepEqual(
		history,
		loaded,
	) {
		t.Fatal("history changed across restart")
	}

	restored, err := objective.RestoreJournal(
		f.taskID,
		loaded,
	)
	if err != nil {
		t.Fatal(err)
	}

	restoredSession, ok := restored.Session()
	if !ok {
		t.Fatal("missing restored session")
	}

	after, ok := restoredSession.NextQuestion()

	if !ok ||
		!reflect.DeepEqual(before, after) ||
		restored.Sequence() != state.Sequence() {

		t.Fatal("question was not restored correctly")
	}

	answer := "  Reuse my existing encrypted database  "

	state = f.append(
		t,
		restored,
		objective.Change{
			Kind: objective.RecordObjectiveResponse,
			At:   fixtureTime,

			Response: &objective.ResponseChange{
				QuestionID: after.Question.ID,
				Kind:       objective.Answered,
				Text:       answer,
			},
		},
	)

	f.reopen(t)

	state, err = objective.RestoreJournal(
		f.taskID,
		f.load(t),
	)
	if err != nil {
		t.Fatal(err)
	}

	session, ok = state.Session()
	if !ok {
		t.Fatal("missing restored answer session")
	}

	responses := session.Responses()

	if len(responses) != 1 ||
		responses[0].Text != answer ||
		session.Status() != objective.NeedsAssessment {

		t.Fatal(
			"answer or reassessment state lost",
		)
	}

	draft, ok := state.Draft()

	if !ok ||
		draft.Snapshot().How !=
			"Build backend and frontend and deploy" {

		t.Fatal("original HOW was modified")
	}

	oldHistory := f.load(t)

	state = f.append(
		t,
		state,
		answerChange(
			objective.How,
			"Reuse an existing backend and build only the UI",
		),
	)

	f.reopen(t)

	newHistory := f.load(t)

	if len(newHistory) != len(oldHistory)+1 ||
		!reflect.DeepEqual(
			newHistory[:len(oldHistory)],
			oldHistory,
		) {

		t.Fatal("previous execution path was overwritten")
	}

	state, err = objective.RestoreJournal(
		f.taskID,
		newHistory,
	)
	if err != nil {
		t.Fatal(err)
	}

	session, ok = state.Session()

	if !ok ||
		session.Status() != objective.NeedsAssessment ||
		len(session.Responses()) != 0 {

		t.Fatal("old session carried into new HOW")
	}
}

func TestObjectiveJournalConcurrentAppend(
	t *testing.T,
) {
	f := newFixture(t)

	state := f.begin(t)

	_, first, err := state.Prepare(
		state.Sequence(),
		answerChange(
			objective.What,
			"First objective",
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, second, err := state.Prepare(
		state.Sequence(),
		answerChange(
			objective.What,
			"Second objective",
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	results := make(chan error, 2)

	var wg sync.WaitGroup

	for _, entry := range []objective.JournalEntry{
		first,
		second,
	} {
		wg.Add(1)

		go func(entry objective.JournalEntry) {
			defer wg.Done()

			<-start

			results <- f.repo.Append(
				context.Background(),
				state.Sequence(),
				entry,
			)
		}(entry)
	}

	close(start)

	wg.Wait()

	close(results)

	var succeeded, stale int

	for err := range results {
		switch {
		case err == nil:
			succeeded++

		case errors.Is(
			err,
			objective.ErrStaleRevision,
		):
			stale++

		default:
			t.Fatal(err)
		}
	}

	if succeeded != 1 || stale != 1 {
		t.Fatalf(
			"success=%d stale=%d",
			succeeded,
			stale,
		)
	}

	entries := f.load(t)

	if len(entries) != 2 {
		t.Fatal(
			"concurrent update produced duplicate history",
		)
	}

	restored, err := objective.RestoreJournal(
		f.taskID,
		entries,
	)
	if err != nil {
		t.Fatal(err)
	}

	if restored.Sequence() != 2 {
		t.Fatal(restored.Sequence())
	}
}

func TestObjectiveJournalRollbackAndRetry(
	t *testing.T,
) {
	f := newFixture(t)

	state := f.begin(t)

	before := f.load(t)

	_, entry, err := state.Prepare(
		state.Sequence(),
		answerChange(
			objective.What,
			"Build an offline prototype",
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	// Fault injection in the disposable test database.
	// This is not a production schema migration.
	f.exec(
		t,
		`
		CREATE TRIGGER reject_objective_append
		AFTER INSERT ON objective_journal_entries
		WHEN NEW.sequence = 2
		BEGIN
			SELECT RAISE(ABORT, 'injected failure');
		END
		`,
	)

	if err := f.repo.Append(
		context.Background(),
		state.Sequence(),
		entry,
	); err == nil {
		t.Fatal("injected failure did not fail")
	}

	after := f.load(t)

	if !reflect.DeepEqual(
		before,
		after,
	) {
		t.Fatal("failed append changed history")
	}

	f.exec(
		t,
		"DROP TRIGGER reject_objective_append",
	)

	if err := f.repo.Append(
		context.Background(),
		state.Sequence(),
		entry,
	); err != nil {
		t.Fatal(err)
	}

	after = f.load(t)

	if len(after) != 2 ||
		after[1] != entry {

		t.Fatal("retry did not preserve exact record")
	}

	if err := f.repo.Append(
		context.Background(),
		state.Sequence(),
		entry,
	); !errors.Is(
		err,
		objective.ErrStaleRevision,
	) {
		t.Fatal(err)
	}
}

func TestObjectiveJournalRejectsCorruptRecords(
	t *testing.T,
) {
	f := newFixture(t)

	state := f.begin(t)

	_, valid, err := state.Prepare(
		state.Sequence(),
		answerChange(
			objective.What,
			"Valid objective",
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	before := f.load(t)

	for _, corrupt := range []objective.JournalEntry{
		{
			TaskID:    valid.TaskID,
			Sequence:  valid.Sequence,
			Format:    valid.Format,
			EntryJSON: valid.EntryJSON + " ",
		},
		{
			TaskID:    valid.TaskID,
			Sequence:  valid.Sequence + 1,
			Format:    valid.Format,
			EntryJSON: valid.EntryJSON,
		},
		{
			TaskID:    valid.TaskID,
			Sequence:  valid.Sequence,
			Format:    valid.Format + 1,
			EntryJSON: valid.EntryJSON,
		},
	} {
		if err := f.repo.Append(
			context.Background(),
			state.Sequence(),
			corrupt,
		); !errors.Is(
			err,
			objective.ErrInvalidJournal,
		) {
			t.Fatal(err)
		}
	}

	if !reflect.DeepEqual(
		before,
		f.load(t),
	) {
		t.Fatal("invalid append changed history")
	}

	// Deliberately corrupt a disposable test record to
	// prove the repository detects invalid stored history.
	f.exec(
		t,
		`
		UPDATE objective_journal_entries
		SET entry_json = '{}'
		WHERE task_id = ?
		  AND sequence = 1
		`,
		f.taskID.Bytes(),
	)

	entries, err := f.repo.Load(
		context.Background(),
		f.taskID,
	)

	if !errors.Is(
		err,
		objective.ErrInvalidJournal,
	) || entries != nil {

		t.Fatal(
			"corrupt history returned",
			err,
		)
	}

	if err := f.repo.Append(
		context.Background(),
		state.Sequence(),
		valid,
	); !errors.Is(
		err,
		objective.ErrInvalidJournal,
	) {
		t.Fatal(err)
	}
}

func TestObjectiveJournalTaskOwnership(
	t *testing.T,
) {
	f := newFixture(t)

	ctx := context.Background()

	missing := id.UUID{9}

	state, err := objective.NewJournal(missing)
	if err != nil {
		t.Fatal(err)
	}

	_, entry, err := state.Prepare(
		0,
		objective.Change{
			Kind: objective.BeginObjective,
			At:   fixtureTime,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.repo.Append(
		ctx,
		0,
		entry,
	); !errors.Is(
		err,
		ErrTaskUnavailable,
	) {
		t.Fatal(err)
	}

	state = f.begin(t)

	_, entry, err = state.Prepare(
		state.Sequence(),
		answerChange(
			objective.What,
			"New goal",
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	before := f.load(t)

	// The journal foreign key must prevent hard deletion.
	if _, err := f.db.Writer().ExecContext(
		ctx,
		"DELETE FROM tasks WHERE id = ?",
		f.taskID.Bytes(),
	); err == nil {
		t.Fatal("journal-owning Task was hard deleted")
	}

	f.exec(
		t,
		`
		UPDATE tasks
		SET deleted_at_ms = ?,
		    updated_at_ms = ?,
		    revision = revision + 1
		WHERE id = ?
		`,
		fixtureTime.UnixMilli(),
		fixtureTime.UnixMilli(),
		f.taskID.Bytes(),
	)

	if err := f.repo.Append(
		ctx,
		state.Sequence(),
		entry,
	); !errors.Is(
		err,
		ErrTaskUnavailable,
	) {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(
		before,
		f.load(t),
	) {
		t.Fatal("deleted Task history was lost")
	}
}

func TestObjectiveJournalCancelledContext(
	t *testing.T,
) {
	f := newFixture(t)

	state := f.begin(t)

	_, entry, err := state.Prepare(
		state.Sequence(),
		answerChange(
			objective.What,
			"Goal",
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	if err := f.repo.Append(
		ctx,
		state.Sequence(),
		entry,
	); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatal(err)
	}

	if entries, err := f.repo.Load(
		ctx,
		f.taskID,
	); !errors.Is(
		err,
		context.Canceled,
	) || entries != nil {

		t.Fatal(err)
	}

	if len(f.load(t)) != 1 {
		t.Fatal(
			"cancelled operation changed history",
		)
	}
}
