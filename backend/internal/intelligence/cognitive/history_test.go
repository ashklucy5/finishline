package cognitive

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

func appendRoot(
	t *testing.T,
	root objective.JournalState,
	entries *[]objective.JournalEntry,
	c objective.Change,
) objective.JournalState {
	t.Helper()

	next, entry, err := root.Prepare(
		root.Sequence(),
		c,
	)

	if err != nil {
		t.Fatal(err)
	}

	*entries = append(
		*entries,
		entry,
	)

	return next
}

func historyFixture(
	t *testing.T,
) (
	objective.JournalState,
	[]objective.JournalEntry,
	*Network,
) {
	t.Helper()

	original, nodes, links := fixture(t)

	draft, _ := original.Draft()

	d := draft.Snapshot()

	root, err := objective.NewJournal(
		d.TaskID,
	)

	if err != nil {
		t.Fatal(err)
	}

	var roots []objective.JournalEntry

	root = appendRoot(
		t,
		root,
		&roots,
		objective.Change{
			Kind: objective.BeginObjective,
			At:   now,
		},
	)

	for _, a := range []objective.AnswerChange{
		{
			Question: objective.What,
			Text:     d.What,
		},
		{
			Question: objective.Why,
			Text:     d.Why,
		},
		{
			Question: objective.How,
			Text:     d.How,
		},
	} {
		root = appendRoot(
			t,
			root,
			&roots,
			objective.Change{
				Kind: objective.SubmitObjectiveAnswer,
				At:   now,

				Answer: &a,
			},
		)
	}

	n, err := NewNetwork(
		root,
		uid(10),
		nodes,
		links,
	)

	if err != nil {
		t.Fatal(err)
	}

	return root, roots, n
}

func appendHistory(
	t *testing.T,
	root objective.JournalState,
	h History,
	entries *[]HistoryEntry,
	c HistoryChange,
) History {
	t.Helper()

	next, entry, err := h.Prepare(
		root,
		h.Sequence(),
		c,
	)

	if err != nil {
		t.Fatal(err)
	}

	*entries = append(
		*entries,
		entry,
	)

	return next
}

func historyWithScope(
	t *testing.T,
) (
	objective.JournalState,
	[]objective.JournalEntry,
	History,
	[]HistoryEntry,
) {
	t.Helper()

	root, roots, n := historyFixture(t)

	h, err := NewHistory(
		uid(1),
	)

	if err != nil {
		t.Fatal(err)
	}

	var entries []HistoryEntry

	snapshot := n.Snapshot()

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind:    RecordNetwork,
			At:      now,
			Network: &snapshot,
		},
	)

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: OpenNodeScope,
			At:   now,

			Scope: &ScopeChange{
				NodeID: uid(11),
			},
		},
	)

	s, err := h.CurrentScope(
		root,
		uid(11),
	)

	if err != nil {
		t.Fatal(err)
	}

	method := "  Reuse my resume layout  "

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: RecordNodeMethod,
			At:   now,

			Scope: &ScopeChange{
				NodeID:   uid(11),
				Expected: s.Stamp(),
				Method:   &method,
			},
		},
	)

	return root, roots, h, entries
}

func TestHistoryReplayAndCarryForward(
	t *testing.T,
) {
	root, roots, h, entries :=
		historyWithScope(t)

	s, _ := h.CurrentScope(
		root,
		uid(11),
	)

	source, err := s.ReviewSource()
	if err != nil {
		t.Fatal(err)
	}

	review := ScopedReview{
		Source: s.Stamp(),

		Review: scopeReview(
			source,
			true,
		),

		Questions: []objective.QuestionSpec{
			{
				Key:       "format",
				Criterion: objective.Method,
				Prompt:    "Which format?",
				Reason:    "Unclear",

				Suggestions: []string{
					"PDF",
					"Text",
				},
			},
			{
				Key:       "layout",
				Criterion: objective.Method,
				Prompt:    "Which layout?",
				Reason:    "Unclear",
			},
		},
	}

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: RecordNodeReview,
			At:   now,

			Scope: &ScopeChange{
				NodeID:   uid(11),
				Expected: s.Stamp(),
				Review:   &review,
			},
		},
	)

	s, _ = h.CurrentScope(
		root,
		uid(11),
	)

	q, ok := s.NextQuestion()

	if !ok {
		t.Fatal("no question")
	}

	_, restored, err := RestoreHistory(
		uid(1),
		roots,
		entries,
	)

	if err != nil {
		t.Fatal(err)
	}

	rs, _ := restored.CurrentScope(
		root,
		uid(11),
	)

	rq, ok := rs.NextQuestion()

	if !ok ||
		!reflect.DeepEqual(q, rq) ||
		rs.Stamp() != s.Stamp() {

		t.Fatal("question not restored")
	}

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: RecordNodeResponse,
			At:   now,

			Scope: &ScopeChange{
				NodeID:   uid(11),
				Expected: s.Stamp(),

				Response: &objective.ResponseChange{
					QuestionID: q.Question.ID,
					Kind:       objective.Deferred,
				},
			},
		},
	)

	s, _ = h.CurrentScope(
		root,
		uid(11),
	)

	q, ok = s.NextQuestion()

	if !ok {
		t.Fatal("second question missing")
	}

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: RecordNodeResponse,
			At:   now,

			Scope: &ScopeChange{
				NodeID:   uid(11),
				Expected: s.Stamp(),

				Response: &objective.ResponseChange{
					QuestionID: q.Question.ID,
					Kind:       objective.Answered,
					Text:       "  My own layout  ",
				},
			},
		},
	)

	old := h

	oldEntries := append(
		[]HistoryEntry(nil),
		entries...,
	)

	// A newer incomplete root does not destroy
	// the historical network.

	root = appendRoot(
		t,
		root,
		&roots,
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   now,

			Answer: &objective.AnswerChange{
				Question: objective.Why,
				Text:     "Different purpose",
			},
		},
	)

	current, restored, err := RestoreHistory(
		uid(1),
		roots,
		entries,
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := restored.Current(
		current,
	); !errors.Is(
		err,
		objective.ErrIncompleteObjective,
	) {
		t.Fatal(err)
	}

	if _, ok := restored.LastNetwork(); !ok {
		t.Fatal("historical network lost")
	}

	root = appendRoot(
		t,
		root,
		&roots,
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   now,

			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Use my portfolio",
			},
		},
	)

	if _, err := h.Current(
		root,
	); !errors.Is(
		err,
		ErrStaleNetwork,
	) {
		t.Fatal(err)
	}

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: CarryNetwork,
			At:   now,
		},
	)

	current, restored, err = RestoreHistory(
		uid(1),
		roots,
		entries,
	)

	if err != nil {
		t.Fatal(err)
	}

	previous, _ := old.LastNetwork()

	carried, err := restored.Current(current)

	if err != nil {
		t.Fatal(err)
	}

	snapshot := carried.Snapshot()

	if !reflect.DeepEqual(
		previous.Nodes,
		snapshot.Nodes,
	) ||
		!reflect.DeepEqual(
			previous.Links,
			snapshot.Links,
		) ||
		previous.Source == snapshot.Source {

		t.Fatal("incorrect carry")
	}

	if _, err := restored.CurrentScope(
		current,
		uid(11),
	); !errors.Is(
		err,
		ErrUnknownNode,
	) {
		t.Fatal("old scope reused", err)
	}

	oldRoot, historical, err := RestoreHistory(
		uid(1),
		roots[:4],
		oldEntries,
	)

	if err != nil {
		t.Fatal(err)
	}

	rs, err = historical.CurrentScope(
		oldRoot,
		uid(11),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(rs.Responses()) != 2 ||
		rs.Responses()[0].Kind != objective.Deferred ||
		rs.Responses()[1].Text !=
			"  My own layout  " {

		t.Fatal(rs.Responses())
	}

	if method, ok := rs.Method(); !ok ||
		method != "  Reuse my resume layout  " {

		t.Fatal(method)
	}

	if !reflect.DeepEqual(
		oldEntries,
		entries[:len(oldEntries)],
	) {
		t.Fatal("history changed")
	}
}

func TestHistoryEditsAndStaleCommands(
	t *testing.T,
) {
	root, roots, h, entries :=
		historyWithScope(t)

	s, _ := h.CurrentScope(
		root,
		uid(11),
	)

	method, _ := s.Method()

	c := HistoryChange{
		Kind: RecordNodeMethod,
		At:   now,

		Scope: &ScopeChange{
			NodeID:   uid(11),
			Expected: s.Stamp(),
			Method:   &method,
		},
	}

	if _, _, err := h.Prepare(
		root,
		h.Sequence()-1,
		c,
	); !errors.Is(
		err,
		objective.ErrStaleRevision,
	) {
		t.Fatal(err)
	}

	if _, _, err := h.Prepare(
		root,
		h.Sequence(),
		c,
	); !errors.Is(
		err,
		ErrNoHistoryChange,
	) {
		t.Fatal(err)
	}

	method = "new method"

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		c,
	)

	if _, _, err := h.Prepare(
		root,
		h.Sequence(),
		c,
	); !errors.Is(
		err,
		ErrStaleScope,
	) {
		t.Fatal(err)
	}

	// Opening a second scope cannot mutate
	// the first scope or old history.

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind: OpenNodeScope,
			At:   now,

			Scope: &ScopeChange{
				NodeID: uid(12),
			},
		},
	)

	_, restored, err := RestoreHistory(
		uid(1),
		roots,
		entries,
	)

	if err != nil {
		t.Fatal(err)
	}

	rs, err := restored.CurrentScope(
		root,
		uid(11),
	)

	if err != nil {
		t.Fatal(err)
	}

	if got, _ := rs.Method(); got != method {
		t.Fatal(got)
	}

	n, _ := h.Current(root)

	snapshot := n.Snapshot()

	if _, _, err := h.Prepare(
		root,
		h.Sequence(),
		HistoryChange{
			Kind:    RecordNetwork,
			At:      now,
			Network: &snapshot,
		},
	); !errors.Is(
		err,
		ErrNoHistoryChange,
	) {
		t.Fatal(err)
	}

	if _, _, err := h.Prepare(
		root,
		h.Sequence(),
		HistoryChange{
			Kind: CarryNetwork,
			At:   now,
		},
	); !errors.Is(
		err,
		ErrInvalidHistory,
	) {
		t.Fatal(err)
	}

	snapshot.Nodes[1].Title =
		"Revised resume node"

	old := h

	h = appendHistory(
		t,
		root,
		h,
		&entries,
		HistoryChange{
			Kind:    RecordNetwork,
			At:      now,
			Network: &snapshot,
		},
	)

	if _, err := h.CurrentScope(
		root,
		uid(11),
	); !errors.Is(
		err,
		ErrUnknownNode,
	) {
		t.Fatal(err)
	}

	if _, err := old.CurrentScope(
		root,
		uid(11),
	); err != nil {
		t.Fatal(err)
	}

	if _, _, err := RestoreHistory(
		uid(1),
		roots,
		entries,
	); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryCorruptionAndDivergentRoots(
	t *testing.T,
) {
	root, roots, _, entries :=
		historyWithScope(t)

	for _, mutate := range []func([]HistoryEntry){
		func(e []HistoryEntry) {
			e[1].Sequence++
		},

		func(e []HistoryEntry) {
			e[1].ObjectiveSequence--
		},

		func(e []HistoryEntry) {
			e[1].TaskID = uid(9)
		},

		func(e []HistoryEntry) {
			e[1].Format++
		},

		func(e []HistoryEntry) {
			e[1].EntryJSON += " "
		},

		func(e []HistoryEntry) {
			e[1].EntryJSON = strings.Replace(
				e[1].EntryJSON,
				`"kind":"open_scope"`,
				`"kind":"open_scope","kind":"open_scope"`,
				1,
			)
		},

		func(e []HistoryEntry) {
			e[2].EntryJSON = strings.Replace(
				e[2].EntryJSON,
				"Reuse my resume layout",
				"Invented method",
				1,
			)
		},

		func(e []HistoryEntry) {
			e[1], e[2] = e[2], e[1]
		},
	} {
		bad := append(
			[]HistoryEntry(nil),
			entries...,
		)

		mutate(bad)

		if _, _, err := RestoreHistory(
			uid(1),
			roots,
			bad,
		); !errors.Is(
			err,
			ErrInvalidHistory,
		) {
			t.Fatal(
				"accepted corruption",
				err,
			)
		}
	}

	if _, _, err := RestoreHistory(
		uid(1),
		roots[:3],
		entries,
	); !errors.Is(
		err,
		ErrInvalidHistory,
	) {
		t.Fatal(err)
	}

	if _, _, err := RestoreHistory(
		uid(1),
		roots,
		nil,
	); !errors.Is(
		err,
		ErrHistoryNotFound,
	) {
		t.Fatal(err)
	}

	alt, err := objective.RestoreJournal(
		uid(1),
		roots[:3],
	)

	if err != nil {
		t.Fatal(err)
	}

	_, record, err := alt.Prepare(
		alt.Sequence(),
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   now,

			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Alternative method",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	divergent := append(
		append(
			[]objective.JournalEntry(nil),
			roots[:3]...,
		),
		record,
	)

	if _, _, err := RestoreHistory(
		uid(1),
		divergent,
		entries,
	); !errors.Is(
		err,
		ErrInvalidHistory,
	) {
		t.Fatal(err)
	}

	// Even an invalid root suffix after the last
	// cognitive record is rejected.

	_, suffix, err := root.Prepare(
		root.Sequence(),
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   now,

			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "New method",
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	suffix.EntryJSON += " "

	if _, _, err := RestoreHistory(
		uid(1),
		append(roots, suffix),
		entries,
	); !errors.Is(
		err,
		objective.ErrInvalidJournal,
	) {
		t.Fatal(err)
	}
}
