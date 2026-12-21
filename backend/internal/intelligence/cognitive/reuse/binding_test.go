package reuse

import (
	"context"
	"errors"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/features/tasks"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestDiscoveryCandidateBinding(t *testing.T) {
	r, h := state(t)

	c := &catalog{
		tasks: map[id.UUID]*tasks.Task{
			uid(2): task(
				t,
				2,
				tasks.TaskStatusCompleted,
				tasks.TaskTypeTask,
			),
			uid(6): task(
				t,
				6,
				tasks.TaskStatusReady,
				tasks.TaskTypeTask,
			),
		},
	}

	s, err := NewService(c, c, c)
	if err != nil {
		t.Fatal(err)
	}

	for _, k := range []byte{2, 6} {
		candidate, err := s.Inspect(
			context.Background(),
			r,
			h,
			uid(11),
			cognitive.Reference{
				Kind: cognitive.TaskReference,
				ID:   uid(k),
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		p, err := ProposeBinding(
			r,
			h,
			candidate,
			"Reviewed reuse",
			at,
		)

		if k == 2 {
			if !errors.Is(
				err,
				cognitive.ErrResourceAlreadyLinked,
			) {
				t.Fatal(err)
			}

			continue
		}

		if err != nil {
			t.Fatal(err)
		}

		d, err := p.Document()

		if err != nil ||
			d.Binding == nil ||
			d.Binding.Resource.Revision != candidate.Revision ||
			d.Binding.Resource.Reference != candidate.Reference {
			t.Fatal(d, err)
		}

		candidate.HistorySequence++

		if _, err = ProposeBinding(
			r,
			h,
			candidate,
			"Reviewed reuse",
			at,
		); !errors.Is(err, ErrStaleCandidate) {
			t.Fatal(err)
		}
	}
}
