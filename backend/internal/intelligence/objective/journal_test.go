package objective

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func appendJournal(
	t *testing.T,
	state JournalState,
	history *[]JournalEntry,
	change Change,
) JournalState {
	t.Helper()

	next, entry, err := state.Prepare(
		state.Sequence(),
		change,
	)

	if err != nil {
		t.Fatal(err)
	}

	*history = append(
		*history,
		entry,
	)

	restored, err := RestoreJournal(
		entry.TaskID,
		*history,
	)

	if err != nil {
		t.Fatal(err)
	}

	a, err := next.digest()

	if err != nil {
		t.Fatal(err)
	}

	b, err := restored.digest()

	if err != nil {
		t.Fatal(err)
	}

	if a != b {
		t.Fatal("restored state differs")
	}

	return next
}

func journalFixture(
	t *testing.T,
) (JournalState, []JournalEntry) {
	t.Helper()

	d, _, _, _ := websiteSession(t)

	state, err := NewJournal(
		d.Snapshot().TaskID,
	)

	if err != nil {
		t.Fatal(err)
	}

	var history []JournalEntry

	state = appendJournal(
		t,
		state,
		&history,
		Change{
			Kind: BeginObjective,
			At:   testTime,
		},
	)

	for _, answer := range []AnswerChange{
		{What, d.Snapshot().What},
		{Why, d.Snapshot().Why},
		{How, d.Snapshot().How},
	} {
		a := answer

		state = appendJournal(
			t,
			state,
			&history,
			Change{
				Kind:   SubmitObjectiveAnswer,
				At:     testTime,
				Answer: &a,
			},
		)
	}

	return state, history
}

func TestJournalRestoresClarificationAndPreservesHistory(
	t *testing.T,
) {
	state, history := journalFixture(t)

	_, _, review, specs := websiteSession(t)

	state = appendJournal(
		t,
		state,
		&history,
		Change{
			Kind: RecordObjectiveReview,
			At:   testTime,

			Review: &ReviewChange{
				RubricV1,
				review,
				specs,
			},
		},
	)

	session, _ := state.Session()

	q, ok := session.NextQuestion()

	if !ok {
		t.Fatal("missing question")
	}

	before := state

	state = appendJournal(
		t,
		state,
		&history,
		Change{
			Kind: RecordObjectiveResponse,
			At:   testTime,

			Response: &ResponseChange{
				q.Question.ID,
				Deferred,
				"",
			},
		},
	)

	session, _ = state.Session()

	q, ok = session.NextQuestion()

	if !ok ||
		q.Question.FactKey !=
			AnswerFactPrefix+"storage" {

		t.Fatal(q)
	}

	state = appendJournal(
		t,
		state,
		&history,
		Change{
			Kind: RecordObjectiveResponse,
			At:   testTime,

			Response: &ResponseChange{
				q.Question.ID,
				Answered,
				"  my own storage design  ",
			},
		},
	)

	session, _ = state.Session()

	if session.Status() != NeedsAssessment ||
		len(session.Responses()) != 2 ||
		session.Responses()[1].Text !=
			"  my own storage design  " {

		t.Fatal(session.Responses())
	}

	review.Findings[1].Coverage = Resolved

	review.Findings[1].EvidenceRef =
		q.Question.FactKey

	state = appendJournal(
		t,
		state,
		&history,
		Change{
			Kind: RecordObjectiveReview,
			At:   testTime,

			Review: &ReviewChange{
				RubricV1,
				review,
				nil,
			},
		},
	)

	session, _ = state.Session()

	if session.Status() != NoFurtherQuestion {
		t.Fatal(session.Status())
	}

	old := append(
		[]JournalEntry(nil),
		history...,
	)

	state = appendJournal(
		t,
		state,
		&history,
		Change{
			Kind: SubmitObjectiveAnswer,
			At:   testTime,

			Answer: &AnswerChange{
				How,
				"my new route",
			},
		},
	)

	session, _ = state.Session()

	if session.Status() != NeedsAssessment ||
		len(session.Responses()) != 0 {

		t.Fatal(
			"old assessment carried into changed HOW",
		)
	}

	oldState, err := RestoreJournal(
		history[0].TaskID,
		old,
	)

	if err != nil {
		t.Fatal(err)
	}

	oldSession, _ := oldState.Session()

	if len(oldSession.Responses()) != 2 ||
		oldSession.Status() != NoFurtherQuestion ||
		!reflect.DeepEqual(
			history[:len(old)],
			old,
		) {

		t.Fatal("history lost")
	}

	original, _ := before.Session()

	if len(original.Responses()) != 0 {
		t.Fatal("prior state mutated")
	}

	state = appendJournal(
		t,
		state,
		&history,
		Change{
			Kind: SubmitObjectiveAnswer,
			At:   testTime,

			Answer: &AnswerChange{
				Why,
				"different purpose",
			},
		},
	)

	if _, ok := state.Session(); ok {
		t.Fatal("session before HOW")
	}

	draft, _ := state.Draft()

	if draft.Complete() ||
		draft.Snapshot().How != "" {

		t.Fatal("old HOW not invalidated")
	}
}

func TestJournalRejectsInvalidTransitions(
	t *testing.T,
) {
	state, err := NewJournal(
		id.UUID{1},
	)

	if err != nil {
		t.Fatal(err)
	}

	_, _, err = state.Prepare(
		0,
		Change{
			Kind: RecordObjectiveReview,
			At:   testTime,

			Review: &ReviewChange{
				Policy: RubricV1,
			},
		},
	)

	if !errors.Is(
		err,
		ErrIncompleteObjective,
	) {
		t.Fatal(err)
	}

	state, history := journalFixture(t)

	d, _ := state.Draft()

	for _, tc := range []struct {
		expected int64
		change   Change
		want     error
	}{
		{
			state.Sequence() - 1,

			Change{
				Kind: SubmitObjectiveAnswer,
				At:   testTime,

				Answer: &AnswerChange{
					How,
					"new",
				},
			},

			ErrStaleRevision,
		},
		{
			state.Sequence(),

			Change{
				Kind: BeginObjective,
				At:   testTime,
			},

			ErrInvalidJournal,
		},
		{
			state.Sequence(),

			Change{
				Kind: SubmitObjectiveAnswer,
				At:   testTime,

				Answer: &AnswerChange{
					How,
					d.Snapshot().How,
				},
			},

			ErrNoJournalChange,
		},
		{
			state.Sequence(),

			Change{
				Kind: SubmitObjectiveAnswer,

				At: testTime.Add(
					-time.Second,
				),

				Answer: &AnswerChange{
					How,
					"new",
				},
			},

			ErrInvalidJournal,
		},
		{
			state.Sequence(),

			Change{
				Kind: SubmitObjectiveAnswer,
				At:   testTime,

				Answer: &AnswerChange{
					How,
					"new",
				},

				Response: &ResponseChange{},
			},

			ErrInvalidJournal,
		},
		{
			state.Sequence(),

			Change{
				Kind: RecordObjectiveResponse,
				At:   testTime,

				Response: &ResponseChange{
					"unknown",
					Answered,
					"answer",
				},
			},

			ErrNoActiveQuestion,
		},
		{
			state.Sequence(),

			Change{
				Kind: RecordObjectiveReview,
				At:   testTime,

				Review: &ReviewChange{
					Policy: "future",
				},
			},

			ErrInvalidJournal,
		},
	} {
		if _, _, err := state.Prepare(
			tc.expected,
			tc.change,
		); !errors.Is(err, tc.want) {

			t.Fatalf(
				"%s: %v",
				tc.change.Kind,
				err,
			)
		}
	}

	if state.Sequence() != int64(len(history)) {
		t.Fatal(
			"failed command advanced revision",
		)
	}
}

func TestJournalRejectsCorruption(
	t *testing.T,
) {
	_, history := journalFixture(t)

	taskID := history[0].TaskID

	if _, err := RestoreJournal(
		taskID,
		nil,
	); !errors.Is(err, ErrJournalNotFound) {

		t.Fatal(err)
	}

	for _, mutate := range []func([]JournalEntry){
		func(h []JournalEntry) {
			h[1].Sequence++
		},

		func(h []JournalEntry) {
			h[1].TaskID = id.UUID{9}
		},

		func(h []JournalEntry) {
			h[1].Format++
		},

		func(h []JournalEntry) {
			h[1].EntryJSON += " "
		},

		func(h []JournalEntry) {
			h[1].EntryJSON = strings.Replace(
				h[1].EntryJSON,
				`"kind":"submit_answer"`,
				`"kind":"submit_answer","extra":1`,
				1,
			)
		},

		func(h []JournalEntry) {
			h[1].EntryJSON = strings.Replace(
				h[1].EntryJSON,
				`"kind":"submit_answer"`,
				`"kind":"submit_answer","kind":"submit_answer"`,
				1,
			)
		},

		func(h []JournalEntry) {
			h[1].EntryJSON = strings.Replace(
				h[1].EntryJSON,
				"Finish a website tomorrow at noon",
				"different goal",
				1,
			)
		},

		func(h []JournalEntry) {
			h[1].EntryJSON = strings.Repeat(
				"x",
				MaxJournalEntryBytes+1,
			)
		},

		func(h []JournalEntry) {
			h[0], h[1] = h[1], h[0]
		},
	} {
		changed := append(
			[]JournalEntry(nil),
			history...,
		)

		mutate(changed)

		if _, err := RestoreJournal(
			taskID,
			changed,
		); !errors.Is(err, ErrInvalidJournal) {

			t.Fatal(
				"corruption accepted",
				err,
			)
		}
	}
}
