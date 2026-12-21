package reuse

import (
	"context"
	"errors"
	"testing"
	"time"

	knowledge "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	notedomain "github.com/ashklucy5/finishline/backend/internal/features/knowledge/domain"
	knowledgeports "github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	search "github.com/ashklucy5/finishline/backend/internal/features/search"
	tasks "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var at = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

func uid(v byte) id.UUID {
	return id.UUID{v}
}

type catalog struct {
	hits    []search.SearchResult
	query   search.SearchQuery
	tasks   map[id.UUID]*tasks.Task
	notes   map[id.UUID]*knowledge.Note
	failure error
}

func (c *catalog) Search(
	_ context.Context,
	q search.SearchQuery,
) ([]search.SearchResult, error) {
	c.query = q
	return c.hits, c.failure
}

func (c *catalog) GetTask(
	_ context.Context,
	k id.UUID,
) (*tasks.Task, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	if v := c.tasks[k]; v != nil {
		return v, nil
	}

	return nil, taskports.ErrTaskNotFound
}

func (c *catalog) GetNote(
	_ context.Context,
	k id.UUID,
) (*knowledge.Note, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	if v := c.notes[k]; v != nil {
		return v, nil
	}

	return nil, knowledgeports.ErrNoteNotFound
}

func state(
	t *testing.T,
) (objective.JournalState, cognitive.History) {
	t.Helper()

	r, err := objective.NewJournal(uid(1))
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []objective.Change{
		{
			Kind: objective.BeginObjective,
			At:   at,
		},
		{
			Kind: objective.SubmitObjectiveAnswer,
			At:   at,
			Answer: &objective.AnswerChange{
				Question: objective.What,
				Text:     "Find a job",
			},
		},
		{
			Kind: objective.SubmitObjectiveAnswer,
			At:   at,
			Answer: &objective.AnswerChange{
				Question: objective.Why,
				Text:     "Earn income",
			},
		},
		{
			Kind: objective.SubmitObjectiveAnswer,
			At:   at,
			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Prepare applications",
			},
		},
	} {
		r, _, err = r.Prepare(r.Sequence(), c)
		if err != nil {
			t.Fatal(err)
		}
	}

	n, err := cognitive.NewNetwork(
		r,
		uid(10),
		[]cognitive.Node{
			{
				ID:    uid(10),
				Kind:  cognitive.Objective,
				Title: "Find a job",
				Reference: cognitive.Reference{
					Kind: cognitive.TaskReference,
					ID:   uid(1),
				},
			},
			{
				ID:    uid(11),
				Kind:  cognitive.Preparation,
				Title: "Prepare resume",
			},
			{
				ID:    uid(12),
				Kind:  cognitive.Resource,
				Title: "Resume reference",
			},
			{
				ID:    uid(13),
				Kind:  cognitive.Preparation,
				Title: "Existing preparation",
				Reference: cognitive.Reference{
					Kind: cognitive.TaskReference,
					ID:   uid(2),
				},
			},
		},
		[]cognitive.Link{
			{
				From:     uid(11),
				To:       uid(10),
				Relation: cognitive.PartOf,
			},
			{
				From:     uid(12),
				To:       uid(11),
				Relation: cognitive.Supports,
			},
			{
				From:     uid(13),
				To:       uid(10),
				Relation: cognitive.PartOf,
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	h, err := cognitive.NewHistory(uid(1))
	if err != nil {
		t.Fatal(err)
	}

	snap := n.Snapshot()

	h, _, err = h.Prepare(
		r,
		0,
		cognitive.HistoryChange{
			Kind:    cognitive.RecordNetwork,
			At:      at,
			Network: &snap,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return r, h
}

func task(
	t *testing.T,
	k byte,
	status tasks.TaskStatus,
	kind tasks.TaskType,
) *tasks.Task {
	t.Helper()

	v, err := taskdomain.NewTask(
		uid(k),
		taskdomain.TaskCreateParams{
			Title: "Canonical resume",
			Type:  kind,
		},
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	snap := v.Snapshot()
	snap.Status = status

	v, err = taskdomain.ReconstituteTask(snap)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestFindCanonicalTasks(t *testing.T) {
	r, h := state(t)

	archived := task(
		t,
		4,
		tasks.TaskStatusReady,
		tasks.TaskTypeTask,
	)

	if err := archived.Archive(
		at.Add(time.Second),
	); err != nil {
		t.Fatal(err)
	}

	c := &catalog{
		tasks: map[id.UUID]*tasks.Task{
			uid(2): task(
				t,
				2,
				tasks.TaskStatusCompleted,
				tasks.TaskTypeTask,
			),
			uid(3): task(
				t,
				3,
				tasks.TaskStatusCancelled,
				tasks.TaskTypeTask,
			),
			uid(4): archived,
			uid(5): task(
				t,
				5,
				tasks.TaskStatusReady,
				tasks.TaskTypeHabit,
			),
			uid(6): task(
				t,
				6,
				tasks.TaskStatusOnHold,
				tasks.TaskTypeTask,
			),
		},
	}

	for _, k := range []byte{1, 2, 2, 3, 4, 5, 7, 6} {
		c.hits = append(
			c.hits,
			search.SearchResult{
				EntityType: search.EntityTask,
				EntityID:   uid(k),
				Title:      "Stale indexed title",
			},
		)
	}

	s, err := NewService(c, c, c)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.Find(
		context.Background(),
		r,
		h,
		uid(11),
		"resume",
		10,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 ||
		got[0].Reference.ID != uid(2) ||
		got[0].ExistingNode != uid(13) ||
		got[0].TaskStatus != tasks.TaskStatusCompleted ||
		got[0].Title != "Canonical resume" ||
		got[1].Reference.ID != uid(6) ||
		got[1].TaskStatus != tasks.TaskStatusOnHold {

		t.Fatalf("unexpected candidates: %+v", got)
	}

	if c.query.EntityType != search.EntityTask ||
		c.query.Limit != 10 {

		t.Fatal(c.query)
	}

	n, err := h.Current(r)
	if err != nil {
		t.Fatal(err)
	}

	node, _ := n.Node(uid(11))

	if node.Reference != (cognitive.Reference{}) ||
		h.Sequence() != 1 {

		t.Fatal("discovery changed history")
	}
}

func TestInspectNoteAndRecheck(t *testing.T) {
	r, h := state(t)

	ctx := context.Background()
	owner := uid(1)

	note, err := notedomain.NewNote(
		uid(20),
		notedomain.NoteCreateParams{
			TaskID: &owner,
			Title:  "Resume layout",
			Body:   "Existing evidence",
		},
		at,
	)
	if err != nil {
		t.Fatal(err)
	}

	c := &catalog{
		notes: map[id.UUID]*knowledge.Note{
			note.ID(): note,
		},
		hits: []search.SearchResult{
			{
				EntityType: search.EntityNote,
				EntityID:   note.ID(),
			},
		},
	}

	s, err := NewService(c, c, c)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.Find(
		ctx,
		r,
		h,
		uid(12),
		"resume",
		5,
	)
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}

	prior := got[0]

	if prior.Revision != 1 ||
		prior.TaskStatus != "" ||
		c.query.EntityType != search.EntityNote {

		t.Fatal(prior)
	}

	if err := s.Recheck(
		ctx,
		r,
		h,
		prior,
	); err != nil {
		t.Fatal(err)
	}

	if err := note.Update(
		notedomain.NoteUpdateParams{
			Title: "Updated layout",
			Body:  "Changed evidence",
		},
		at.Add(time.Second),
	); err != nil {
		t.Fatal(err)
	}

	if err := s.Recheck(
		ctx,
		r,
		h,
		prior,
	); !errors.Is(err, ErrStaleCandidate) {
		t.Fatal(err)
	}

	if err := note.Archive(
		at.Add(2 * time.Second),
	); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Inspect(
		ctx,
		r,
		h,
		uid(12),
		prior.Reference,
	); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestDiscoveryBoundaries(t *testing.T) {
	r, h := state(t)

	ctx := context.Background()

	c := &catalog{}

	s, err := NewService(c, c, c)
	if err != nil {
		t.Fatal(err)
	}

	// Reject the root Node, an already bound Node,
	// and an unknown Node.
	for _, k := range []byte{10, 13, 99} {
		if _, err := s.Find(
			ctx,
			r,
			h,
			uid(k),
			"resume",
			5,
		); !errors.Is(err, ErrInvalidRequest) {
			t.Fatal(err)
		}
	}

	// Preparation Nodes cannot bind Note references.
	if _, err := s.Inspect(
		ctx,
		r,
		h,
		uid(11),
		cognitive.Reference{
			Kind: cognitive.NoteReference,
			ID:   uid(20),
		},
	); !errors.Is(err, ErrInvalidRequest) {
		t.Fatal(err)
	}

	if _, err := s.Find(
		ctx,
		r,
		h,
		uid(11),
		"resume",
		MaxResults+1,
	); !errors.Is(err, ErrInvalidRequest) {
		t.Fatal(err)
	}

	// Database failures must not look like an empty
	// result that might cause duplicate preparation.
	c.failure = errors.New("database failure")

	if _, err := s.Find(
		ctx,
		r,
		h,
		uid(11),
		"resume",
		5,
	); !errors.Is(err, c.failure) {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := s.Find(
		cancelled,
		r,
		h,
		uid(11),
		"resume",
		5,
	); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	changed, _, err := r.Prepare(
		r.Sequence(),
		objective.Change{
			Kind: objective.SubmitObjectiveAnswer,
			At:   at.Add(time.Second),
			Answer: &objective.AnswerChange{
				Question: objective.How,
				Text:     "Recruitment agency",
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.Find(
		ctx,
		changed,
		h,
		uid(11),
		"resume",
		5,
	); !errors.Is(err, cognitive.ErrStaleNetwork) {
		t.Fatal(err)
	}
}
