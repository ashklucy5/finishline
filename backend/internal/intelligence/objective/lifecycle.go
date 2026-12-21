// Package objective contains the human-first planning lifecycle. It does not
// create Tasks, invoke a model, or change canonical execution state.
package objective

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const MaxAnswerBytes = 64 * 1024

var (
	ErrInvalidObjective    = errors.New("invalid objective draft")
	ErrInvalidAnswer       = errors.New("invalid objective answer")
	ErrAnswerOrder         = errors.New("objective answers must be submitted in WHAT, WHY, HOW order")
	ErrStaleRevision       = errors.New("stale objective revision")
	ErrRevisionExhausted   = errors.New("objective revision exhausted")
	ErrIncompleteObjective = errors.New("WHAT, WHY and HOW must be submitted first")
)

type Question string

const (
	What Question = "what"
	Why  Question = "why"
	How  Question = "how"
)

// Snapshot is the portable state of one revision of a Task's planning draft.
// It is not a second Task, Goal or Project. Keep prior revisions separately
// when persistence is introduced.
type Snapshot struct {
	TaskID    id.UUID
	Revision  int64
	What      string
	Why       string
	How       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Draft is a value: submitting an answer produces a new revision without
// changing the previous value. All timestamps are supplied by the caller.
type Draft struct{ state Snapshot }

func NewDraft(taskID id.UUID, now time.Time) (Draft, error) {
	return RestoreDraft(Snapshot{
		TaskID:    taskID,
		Revision:  1,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

func RestoreDraft(s Snapshot) (Draft, error) {
	if s.TaskID.IsZero() ||
		s.Revision < 1 ||
		s.CreatedAt.IsZero() ||
		s.UpdatedAt.IsZero() ||
		s.UpdatedAt.Before(s.CreatedAt) {

		return Draft{}, ErrInvalidObjective
	}

	answers := []string{
		s.What,
		s.Why,
		s.How,
	}

	var count int64
	missing := false

	for _, answer := range answers {
		if answer == "" {
			missing = true
			continue
		}

		if missing || !validAnswer(answer) {
			return Draft{}, ErrInvalidObjective
		}

		count++
	}

	if s.Revision < 1+count ||
		(count == 0 &&
			(s.Revision != 1 ||
				!s.CreatedAt.Equal(s.UpdatedAt))) {

		return Draft{}, ErrInvalidObjective
	}

	s.CreatedAt = s.CreatedAt.UTC()
	s.UpdatedAt = s.UpdatedAt.UTC()

	return Draft{state: s}, nil
}

func validAnswer(value string) bool {
	return len(value) <= MaxAnswerBytes &&
		utf8.ValidString(value) &&
		strings.TrimSpace(value) != "" &&
		!strings.ContainsRune(value, 0)
}

func (d Draft) Snapshot() Snapshot {
	return d.state
}

// NextQuestion returns false after all three human answers are present.
func (d Draft) NextQuestion() (Question, bool) {
	switch {
	case d.state.What == "":
		return What, true

	case d.state.Why == "":
		return Why, true

	case d.state.How == "":
		return How, true

	default:
		return "", false
	}
}

func (d Draft) Complete() bool {
	_, pending := d.NextQuestion()

	return !d.state.TaskID.IsZero() && !pending
}

// Submit also supports editing earlier answers. A changed WHAT invalidates
// WHY and HOW; a changed WHY invalidates HOW. Exact re-submissions are no-ops.
// The caller must retain previous revisions for historical review.
func (d Draft) Submit(
	expectedRevision int64,
	question Question,
	answer string,
	now time.Time,
) (Draft, error) {
	s := d.state

	if s.TaskID.IsZero() {
		return Draft{}, ErrInvalidObjective
	}

	if expectedRevision != s.Revision {
		return Draft{}, ErrStaleRevision
	}

	if !validAnswer(answer) {
		return Draft{}, ErrInvalidAnswer
	}

	if now.IsZero() || now.Before(s.UpdatedAt) {
		return Draft{}, ErrInvalidObjective
	}

	switch question {
	case What:
		if s.What == answer {
			return d, nil
		}

		s.What, s.Why, s.How = answer, "", ""

	case Why:
		if s.What == "" {
			return Draft{}, ErrAnswerOrder
		}

		if s.Why == answer {
			return d, nil
		}

		s.Why, s.How = answer, ""

	case How:
		if s.What == "" || s.Why == "" {
			return Draft{}, ErrAnswerOrder
		}

		if s.How == answer {
			return d, nil
		}

		s.How = answer

	default:
		return Draft{}, ErrInvalidAnswer
	}

	if s.Revision == math.MaxInt64 {
		return Draft{}, ErrRevisionExhausted
	}

	s.Revision++
	s.UpdatedAt = now

	return RestoreDraft(s)
}

// SourceStamp identifies the exact submitted path, not just its revision.
// The digest is a consistency check, not an authentication mechanism.
type SourceStamp struct {
	TaskID   id.UUID
	Revision int64
	Digest   [32]byte
}

func (d Draft) Source() (SourceStamp, error) {
	if !d.Complete() {
		return SourceStamp{}, ErrIncompleteObjective
	}

	s := d.state

	// Length-prefix each answer to prevent ambiguous concatenations.
	content := fmt.Sprintf(
		"%d:%s%d:%s%d:%s",
		len(s.What),
		s.What,
		len(s.Why),
		s.Why,
		len(s.How),
		s.How,
	)

	return SourceStamp{
		TaskID:   s.TaskID,
		Revision: s.Revision,
		Digest:   sha256.Sum256([]byte(content)),
	}, nil
}
