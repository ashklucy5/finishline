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

	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	objectivesqlite "github.com/ashklucy5/finishline/backend/internal/intelligence/objective/infrastructure/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/platform/database/migrator"
	platformsqlite "github.com/ashklucy5/finishline/backend/internal/platform/database/sqlite"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var at = time.Date(
	2026,
	12,
	10,
	0,
	0,
	0,
	0,
	time.UTC,
)

var taskID = id.UUID{1}
var rootID = id.UUID{10}
var nodeID = id.UUID{11}

type fixture struct {
	cfg platformsqlite.Config
	db  *platformsqlite.Database

	repo       *Repository
	objectives *objectivesqlite.Repository

	root    objective.JournalState
	history cognitive.History
}

func newFixture(
	t *testing.T,
) *fixture {
	t.Helper()

	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		cfg: platformsqlite.Config{
			Path: filepath.Join(
				t.TempDir(),
				"cognitive.db",
			),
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
		taskID.Bytes(),
		"Find a job",
		at.UnixMilli(),
		at.UnixMilli(),
	)

	var err error

	f.root, err = objective.NewJournal(
		taskID,
	)

	if err != nil {
		t.Fatal(err)
	}

	f.history, err = cognitive.NewHistory(
		taskID,
	)

	if err != nil {
		t.Fatal(err)
	}

	f.rootChange(
		t,
		objective.Change{
			Kind: objective.BeginObjective,
			At:   at,
		},
	)

	for _, a := range []objective.AnswerChange{
		{
			Question: objective.What,
			Text:     "Find a job",
		},
		{
			Question: objective.Why,
			Text:     "Earn income",
		},
		{
			Question: objective.How,
			Text:     "Prepare resume and apply",
		},
	} {
		f.rootChange(
			t,
			objective.Change{
				Kind:   objective.SubmitObjectiveAnswer,
				At:     at,
				Answer: &a,
			},
		)
	}

	return f
}

func (f *fixture) open(
	t *testing.T,
) {
	t.Helper()

	var err error

	f.db, err = platformsqlite.Open(
		context.Background(),
		f.cfg,
	)

	if err != nil {
		t.Fatal(err)
	}

	f.repo, err = NewRepository(
		f.db.Writer(),
		f.db.Reader(),
	)

	if err != nil {
		t.Fatal(err)
	}

	f.objectives, err = objectivesqlite.NewRepository(
		f.db.Writer(),
		f.db.Reader(),
	)

	if err != nil {
		t.Fatal(err)
	}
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
	q string,
	args ...any,
) {
	t.Helper()

	if _, err := f.db.Writer().ExecContext(
		context.Background(),
		q,
		args...,
	); err != nil {

		t.Fatal(err)
	}
}

func (f *fixture) rootChange(
	t *testing.T,
	c objective.Change,
) {
	t.Helper()

	next, e, err := f.root.Prepare(
		f.root.Sequence(),
		c,
	)

	if err != nil {
		t.Fatal(err)
	}

	if err = f.objectives.Append(
		context.Background(),
		f.root.Sequence(),
		e,
	); err != nil {

		t.Fatal(err)
	}

	f.root = next
}

func (f *fixture) candidate(
	t *testing.T,
	c cognitive.HistoryChange,
) (
	cognitive.History,
	cognitive.HistoryEntry,
) {
	t.Helper()

	next, e, err := f.history.Prepare(
		f.root,
		f.history.Sequence(),
		c,
	)

	if err != nil {
		t.Fatal(err)
	}

	return next, e
}

func (f *fixture) append(
	t *testing.T,
	c cognitive.HistoryChange,
) {
	t.Helper()

	next, e := f.candidate(
		t,
		c,
	)

	if err := f.repo.Append(
		context.Background(),
		f.history.Sequence(),
		e,
	); err != nil {

		t.Fatal(err)
	}

	f.history = next
}

func (f *fixture) initialize(
	t *testing.T,
) {
	t.Helper()

	n, err := cognitive.NewNetwork(
		f.root,
		rootID,

		[]cognitive.Node{
			{
				ID:    rootID,
				Kind:  cognitive.Objective,
				Title: "Find a job",

				Reference: cognitive.Reference{
					Kind: cognitive.TaskReference,
					ID:   taskID,
				},
			},
			{
				ID:    nodeID,
				Kind:  cognitive.Preparation,
				Title: "Prepare resume",
			},
		},

		[]cognitive.Link{
			{
				From:     nodeID,
				To:       rootID,
				Relation: cognitive.PartOf,
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	s := n.Snapshot()

	f.append(
		t,
		cognitive.HistoryChange{
			Kind:    cognitive.RecordNetwork,
			At:      at,
			Network: &s,
		},
	)
}

func (f *fixture) openChange() cognitive.HistoryChange {
	return cognitive.HistoryChange{
		Kind: cognitive.OpenNodeScope,
		At:   at,

		Scope: &cognitive.ScopeChange{
			NodeID: nodeID,
		},
	}
}

func (f *fixture) scope(
	t *testing.T,
) cognitive.Scope {
	t.Helper()

	s, err := f.history.CurrentScope(
		f.root,
		nodeID,
	)

	if err != nil {
		t.Fatal(err)
	}

	return s
}

func (f *fixture) load(
	t *testing.T,
) (
	[]objective.JournalEntry,
	[]cognitive.HistoryEntry,
) {
	t.Helper()

	roots, entries, err := f.repo.Load(
		context.Background(),
		taskID,
	)

	if err != nil {
		t.Fatal(err)
	}

	return roots, entries
}

func (f *fixture) restore(
	t *testing.T,
) {
	t.Helper()

	roots, entries := f.load(t)

	var err error

	f.root, f.history, err = cognitive.RestoreHistory(
		taskID,
		roots,
		entries,
	)

	if err != nil {
		t.Fatal(err)
	}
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

func TestCognitiveRestartRecovery(
	t *testing.T,
) {
	f := newFixture(t)

	ctx := context.Background()

	if r, e, err := f.repo.Load(
		ctx,
		taskID,
	); !errors.Is(
		err,
		cognitive.ErrHistoryNotFound,
	) || r != nil || e != nil {

		t.Fatal(err)
	}

	f.initialize(t)

	f.append(
		t,
		f.openChange(),
	)

	method := "  Reuse my existing resume layout  "

	f.append(
		t,
		cognitive.HistoryChange{
			Kind: cognitive.RecordNodeMethod,
			At:   at,

			Scope: &cognitive.ScopeChange{
				NodeID:   nodeID,
				Expected: f.scope(t).Stamp(),
				Method:   &method,
			},
		},
	)

	s := f.scope(t)

	source, err := s.ReviewSource()

	if err != nil {
		t.Fatal(err)
	}

	review := objective.Review{
		Source: source,
	}

	for _, rule := range objective.Rubric() {
		v := objective.Finding{
			Criterion:   rule.Criterion,
			Coverage:    objective.Resolved,
			Reason:      "Reviewed fixture",
			EvidenceRef: objective.HowFactKey,
		}

		if rule.Criterion == objective.Method {
			v.Coverage = objective.Partial
			v.CriticalGap = true
		}

		review.Findings = append(
			review.Findings,
			v,
		)
	}

	scoped := cognitive.ScopedReview{
		Source: s.Stamp(),
		Review: review,

		Questions: []objective.QuestionSpec{
			{
				Key:       "format",
				Criterion: objective.Method,
				Prompt:    "Which format?",
				Reason:    "Missing format",

				Suggestions: []string{
					"PDF",
					"Text",
				},
			},
			{
				Key:       "layout",
				Criterion: objective.Method,
				Prompt:    "Which layout?",
				Reason:    "Missing layout",
			},
		},
	}

	f.append(
		t,
		cognitive.HistoryChange{
			Kind: cognitive.RecordNodeReview,
			At:   at,

			Scope: &cognitive.ScopeChange{
				NodeID:   nodeID,
				Expected: s.Stamp(),
				Review:   &scoped,
			},
		},
	)

	s = f.scope(t)

	q, ok := s.NextQuestion()

	if !ok {
		t.Fatal("missing question")
	}

	roots, entries := f.load(t)

	f.reopen(t)

	r, e := f.load(t)

	if !reflect.DeepEqual(
		roots,
		r,
	) || !reflect.DeepEqual(
		entries,
		e,
	) {
		t.Fatal("history changed")
	}

	f.restore(t)

	restored := f.scope(t)

	rq, ok := restored.NextQuestion()

	if !ok ||
		!reflect.DeepEqual(q, rq) ||
		restored.Stamp() != s.Stamp() {

		t.Fatal("pending question lost")
	}

	f.append(
		t,
		cognitive.HistoryChange{
			Kind: cognitive.RecordNodeResponse,
			At:   at,

			Scope: &cognitive.ScopeChange{
				NodeID:   nodeID,
				Expected: restored.Stamp(),

				Response: &objective.ResponseChange{
					QuestionID: rq.Question.ID,
					Kind:       objective.Deferred,
				},
			},
		},
	)

	s = f.scope(t)

	q, ok = s.NextQuestion()

	if !ok {
		t.Fatal("second question lost")
	}

	answer := "  My own custom document layout  "

	f.append(
		t,
		cognitive.HistoryChange{
			Kind: cognitive.RecordNodeResponse,
			At:   at,

			Scope: &cognitive.ScopeChange{
				NodeID:   nodeID,
				Expected: s.Stamp(),

				Response: &objective.ResponseChange{
					QuestionID: q.Question.ID,
					Kind:       objective.Answered,
					Text:       answer,
				},
			},
		},
	)

	f.reopen(t)

	f.restore(t)

	s = f.scope(t)

	responses := s.Responses()

	status, ok := s.Status()

	if !ok ||
		status != objective.NeedsAssessment ||
		len(responses) != 2 ||
		responses[0].Kind != objective.Deferred ||
		responses[1].Text != answer {

		t.Fatal(
			"responses lost",
			responses,
		)
	}

	if got, ok := s.Method(); !ok || got != method {
		t.Fatal("method lost")
	}
}

func TestCognitiveReadSnapshotAndStaleRoot(
	t *testing.T,
) {
	f := newFixture(t)

	f.initialize(t)

	ctx := context.Background()

	_, stale := f.candidate(
		t,
		f.openChange(),
	)

	tx, err := f.db.Reader().BeginTx(
		ctx,
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	defer tx.Rollback()

	oldRoots, err := readRoots(
		ctx,
		tx,
		taskID,
	)

	if err != nil {
		t.Fatal(err)
	}

	// The read transaction has already established
	// its snapshot. Advance the root using the
	// actual objective repository.

	f.rootChange(
		t,
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   at,

			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Use recruitment agency",
			},
		},
	)

	if err = f.repo.Append(
		ctx,
		f.history.Sequence(),
		stale,
	); !errors.Is(
		err,
		objective.ErrStaleRevision,
	) {
		t.Fatal(err)
	}

	// The old network is historical until
	// explicitly carried forward.

	f.restore(t)

	if _, err = f.history.Current(
		f.root,
	); !errors.Is(
		err,
		cognitive.ErrStaleNetwork,
	) {
		t.Fatal(err)
	}

	f.append(
		t,
		cognitive.HistoryChange{
			Kind: cognitive.CarryNetwork,
			At:   at,
		},
	)

	// Even though both streams have advanced,
	// the original transaction must still see
	// the original cognitive snapshot.

	oldEntries, err := readHistory(
		ctx,
		tx,
		taskID,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(oldRoots) != 4 ||
		len(oldEntries) != 1 {

		t.Fatal("mixed read snapshot")
	}

	if _, _, err = cognitive.RestoreHistory(
		taskID,
		oldRoots,
		oldEntries,
	); err != nil {

		t.Fatal(err)
	}

	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}

	roots, entries := f.load(t)

	if len(roots) != 5 ||
		len(entries) != 2 {

		t.Fatal("latest snapshot missing")
	}

	f.restore(t)

	if _, err = f.history.Current(
		f.root,
	); err != nil {

		t.Fatal(err)
	}
}

func TestCognitiveConcurrentAppend(
	t *testing.T,
) {
	f := newFixture(t)

	f.initialize(t)

	_, entry := f.candidate(
		t,
		f.openChange(),
	)

	expected := f.history.Sequence()

	start := make(chan struct{})

	results := make(chan error, 2)

	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			results <- f.repo.Append(
				context.Background(),
				expected,
				entry,
			)
		}()
	}

	close(start)

	wg.Wait()

	close(results)

	success, stale := 0, 0

	for err := range results {
		switch {
		case err == nil:
			success++

		case errors.Is(
			err,
			objective.ErrStaleRevision,
		):
			stale++

		default:
			t.Fatal(err)
		}
	}

	_, entries := f.load(t)

	if success != 1 ||
		stale != 1 ||
		len(entries) != 2 {

		t.Fatal(
			success,
			stale,
			len(entries),
		)
	}
}

func TestCognitiveRollbackAndCorruption(
	t *testing.T,
) {
	f := newFixture(t)

	f.initialize(t)

	ctx := context.Background()

	_, entry := f.candidate(
		t,
		f.openChange(),
	)

	_, before := f.load(t)

	bad := entry

	bad.EntryJSON += " "

	if err := f.repo.Append(
		ctx,
		f.history.Sequence(),
		bad,
	); !errors.Is(
		err,
		cognitive.ErrInvalidHistory,
	) {
		t.Fatal(err)
	}

	// Fault injection in the disposable test database.
	// This trigger is not a production migration.

	f.exec(
		t,
		`
		CREATE TRIGGER reject_cognitive_append
		AFTER INSERT ON cognitive_history_entries
		WHEN NEW.sequence = 2
		BEGIN
			SELECT RAISE(ABORT, 'injected failure');
		END
		`,
	)

	if err := f.repo.Append(
		ctx,
		f.history.Sequence(),
		entry,
	); err == nil {

		t.Fatal("expected rollback")
	}

	_, after := f.load(t)

	if !reflect.DeepEqual(
		before,
		after,
	) {
		t.Fatal("failed append changed history")
	}

	f.exec(
		t,
		`DROP TRIGGER reject_cognitive_append`,
	)

	if err := f.repo.Append(
		ctx,
		f.history.Sequence(),
		entry,
	); err != nil {

		t.Fatal(err)
	}

	f.restore(t)

	method := "My method"

	_, valid := f.candidate(
		t,
		cognitive.HistoryChange{
			Kind: cognitive.RecordNodeMethod,
			At:   at,

			Scope: &cognitive.ScopeChange{
				NodeID:   nodeID,
				Expected: f.scope(t).Stamp(),
				Method:   &method,
			},
		},
	)

	// Deliberately corrupt an existing record to
	// verify that neither loading nor appending
	// silently accepts broken history.

	f.exec(
		t,
		`
		UPDATE cognitive_history_entries
		SET entry_json = '{}'
		WHERE task_id = ?
		  AND sequence = 1
		`,
		taskID.Bytes(),
	)

	if r, e, err := f.repo.Load(
		ctx,
		taskID,
	); !errors.Is(
		err,
		cognitive.ErrInvalidHistory,
	) || r != nil || e != nil {

		t.Fatal(err)
	}

	if err := f.repo.Append(
		ctx,
		f.history.Sequence(),
		valid,
	); !errors.Is(
		err,
		cognitive.ErrInvalidHistory,
	) {
		t.Fatal(err)
	}
}

func TestCognitiveOwnershipAndCancellation(
	t *testing.T,
) {
	f := newFixture(t)

	f.initialize(t)

	ctx := context.Background()

	_, entry := f.candidate(
		t,
		f.openChange(),
	)

	missing := entry

	missing.TaskID = id.UUID{99}

	if err := f.repo.Append(
		ctx,
		0,
		missing,
	); !errors.Is(
		err,
		ErrTaskUnavailable,
	) {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(
		ctx,
	)

	cancel()

	if err := f.repo.Append(
		cancelled,
		f.history.Sequence(),
		entry,
	); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatal(err)
	}

	if r, e, err := f.repo.Load(
		cancelled,
		taskID,
	); !errors.Is(
		err,
		context.Canceled,
	) || r != nil || e != nil {

		t.Fatal(err)
	}

	// The composite foreign key must reject a
	// nonexistent objective journal revision.

	if _, err := f.db.Writer().ExecContext(
		ctx,
		`
		INSERT INTO cognitive_history_entries (
			task_id,
			sequence,
			objective_sequence,
			entry_format,
			entry_json
		)
		VALUES (?, ?, ?, ?, ?)
		`,
		taskID.Bytes(),
		2,
		999,
		1,
		"{}",
	); err == nil {

		t.Fatal(
			"nonexistent root revision accepted",
		)
	}

	// Referenced objective revisions cannot
	// be physically deleted.

	if _, err := f.db.Writer().ExecContext(
		ctx,
		`
		DELETE FROM objective_journal_entries
		WHERE task_id = ?
		  AND sequence = 4
		`,
		taskID.Bytes(),
	); err == nil {

		t.Fatal(
			"referenced root deleted",
		)
	}

	_, before := f.load(t)

	f.exec(
		t,
		`
		UPDATE tasks
		SET deleted_at_ms = ?,
		    updated_at_ms = ?,
		    revision = revision + 1
		WHERE id = ?
		`,
		at.UnixMilli(),
		at.UnixMilli(),
		taskID.Bytes(),
	)

	if err := f.repo.Append(
		ctx,
		f.history.Sequence(),
		entry,
	); !errors.Is(
		err,
		ErrTaskUnavailable,
	) {
		t.Fatal(err)
	}

	_, after := f.load(t)

	if !reflect.DeepEqual(
		before,
		after,
	) {
		t.Fatal("history changed")
	}
}
