package objective

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	JournalFormat        = 1
	MaxJournalEntryBytes = 4 * 1024 * 1024
)

var (
	ErrInvalidJournal = errors.New(
		"invalid objective journal",
	)

	ErrJournalNotFound = errors.New(
		"objective journal not found",
	)

	ErrNoJournalChange = errors.New(
		"objective answer unchanged",
	)
)

type ChangeKind string

const (
	BeginObjective ChangeKind = "begin"

	SubmitObjectiveAnswer ChangeKind = "submit_answer"

	RecordObjectiveReview ChangeKind = "record_review"

	RecordObjectiveResponse ChangeKind = "record_response"
)

type AnswerChange struct {
	Question Question `json:"question"`
	Text     string   `json:"text"`
}

type ReviewChange struct {
	Policy    string         `json:"policy"`
	Review    Review         `json:"review"`
	Questions []QuestionSpec `json:"questions"`
}

type ResponseChange struct {
	QuestionID string       `json:"question_id"`
	Kind       ResponseKind `json:"kind"`
	Text       string       `json:"text"`
}

// Change contains exactly the payload appropriate to its kind.
// A review is already reviewed evidence, not an instruction
// received directly from AI.
type Change struct {
	Kind     ChangeKind      `json:"kind"`
	At       time.Time       `json:"at"`
	Answer   *AnswerChange   `json:"answer,omitempty"`
	Review   *ReviewChange   `json:"review,omitempty"`
	Response *ResponseChange `json:"response,omitempty"`
}

// JournalEntry is an immutable value.
//
// Sequence starts at one for each Task.
// EntryJSON includes the change and a digest of the resulting state.
type JournalEntry struct {
	TaskID    id.UUID
	Sequence  int64
	Format    int
	EntryJSON string
}

type journalDocument struct {
	Change       Change   `json:"change"`
	ResultDigest [32]byte `json:"result_digest"`
}

// JournalState is a projection of an ordered journal,
// not another Task.
//
// Its revision is independent of both the Task
// and the current Session.
type JournalState struct {
	taskID    id.UUID
	sequence  int64
	updatedAt time.Time
	draft     Draft
	session   *Session
}

func NewJournal(
	taskID id.UUID,
) (JournalState, error) {
	if taskID.IsZero() {
		return JournalState{}, ErrInvalidJournal
	}

	return JournalState{
		taskID: taskID,
	}, nil
}

func (s JournalState) Sequence() int64 {
	return s.sequence
}

func (s JournalState) Draft() (Draft, bool) {
	return s.draft, s.sequence > 0
}

func (s JournalState) Session() (Session, bool) {
	if s.session == nil {
		return Session{}, false
	}

	return *s.session, true
}

// Prepare validates a change against the exact current
// journal revision.
//
// It returns a new state and a record to append,
// without mutating the old state.
//
// The caller must append successfully before publishing
// the returned state.
func (s JournalState) Prepare(
	expected int64,
	change Change,
) (JournalState, JournalEntry, error) {
	if expected != s.sequence {
		return JournalState{},
			JournalEntry{},
			ErrStaleRevision
	}

	change.At = change.At.UTC()

	next, err := s.transition(change)

	if err != nil {
		return JournalState{},
			JournalEntry{},
			err
	}

	digest, err := next.digest()

	if err != nil {
		return JournalState{},
			JournalEntry{},
			err
	}

	raw, err := json.Marshal(
		journalDocument{
			Change:       change,
			ResultDigest: digest,
		},
	)

	if err != nil {
		return JournalState{},
			JournalEntry{},
			err
	}

	if len(raw) > MaxJournalEntryBytes {
		return JournalState{},
			JournalEntry{},
			ErrInvalidJournal
	}

	return next, JournalEntry{
		TaskID:    s.taskID,
		Sequence:  next.sequence,
		Format:    JournalFormat,
		EntryJSON: string(raw),
	}, nil
}

func (s JournalState) transition(
	c Change,
) (JournalState, error) {
	if s.taskID.IsZero() ||
		c.At.IsZero() ||
		c.At.Before(s.updatedAt) {

		return JournalState{}, ErrInvalidJournal
	}

	if s.sequence == math.MaxInt64 {
		return JournalState{}, ErrRevisionExhausted
	}

	switch c.Kind {
	case BeginObjective:
		if s.sequence != 0 ||
			c.Answer != nil ||
			c.Review != nil ||
			c.Response != nil {

			return JournalState{}, ErrInvalidJournal
		}

		d, err := NewDraft(
			s.taskID,
			c.At,
		)

		if err != nil {
			return JournalState{}, err
		}

		s.draft = d

	case SubmitObjectiveAnswer:
		if s.sequence == 0 ||
			c.Answer == nil ||
			c.Review != nil ||
			c.Response != nil {

			return JournalState{}, ErrInvalidJournal
		}

		d, err := s.draft.Submit(
			s.draft.Snapshot().Revision,
			c.Answer.Question,
			c.Answer.Text,
			c.At,
		)

		if err != nil {
			return JournalState{}, err
		}

		if d.Snapshot() == s.draft.Snapshot() {
			return JournalState{}, ErrNoJournalChange
		}

		s.draft = d

		s.session = nil

		if d.Complete() {
			session, err := NewSession(d)

			if err != nil {
				return JournalState{}, err
			}

			// Reject a completed draft that cannot
			// produce its initial facts.
			if _, err := session.Evidence(); err != nil {
				return JournalState{}, err
			}

			s.session = &session
		}

	case RecordObjectiveReview:
		if c.Review == nil ||
			c.Answer != nil ||
			c.Response != nil ||
			c.Review.Policy != RubricV1 {

			return JournalState{}, ErrInvalidJournal
		}

		if s.session == nil {
			return JournalState{}, ErrIncompleteObjective
		}

		session, err := s.session.ApplyReview(
			s.draft,
			s.session.Revision(),
			c.Review.Review,
			c.Review.Questions,
			c.At,
		)

		if err != nil {
			return JournalState{}, err
		}

		s.session = &session

	case RecordObjectiveResponse:
		if c.Response == nil ||
			c.Answer != nil ||
			c.Review != nil {

			return JournalState{}, ErrInvalidJournal
		}

		if s.session == nil {
			return JournalState{}, ErrIncompleteObjective
		}

		session, err := s.session.Respond(
			s.draft,
			s.session.Revision(),
			c.Response.QuestionID,
			c.Response.Kind,
			c.Response.Text,
			c.At,
		)

		if err != nil {
			return JournalState{}, err
		}

		if _, err := session.Evidence(); err != nil {
			return JournalState{}, err
		}

		s.session = &session

	default:
		return JournalState{}, ErrInvalidJournal
	}

	s.sequence++

	s.updatedAt = c.At

	return s, nil
}

// V1 replay must retain the V1 policy and generator behavior.
//
// Future changes require explicit format/version handling;
// never silently re-score history.
func (s JournalState) digest() ([32]byte, error) {
	type sessionProjection struct {
		Source     SourceStamp
		Revision   int64
		UpdatedAt  time.Time
		Assessment *Assessment
		Pending    []QuestionCard
		Responses  []Response
	}

	var session *sessionProjection

	if x := s.session; x != nil {
		session = &sessionProjection{
			x.source,
			x.revision,
			x.updatedAt,
			x.assessment,
			x.pending,
			x.responses,
		}
	}

	raw, err := json.Marshal(
		struct {
			Sequence  int64
			UpdatedAt time.Time
			Draft     Snapshot
			Session   *sessionProjection
		}{
			s.sequence,
			s.updatedAt,
			s.draft.Snapshot(),
			session,
		},
	)

	if err != nil {
		return [32]byte{}, err
	}

	return sha256.Sum256(raw), nil
}

// Apply replays one record.
//
// Re-encoding and exact comparison reject unknown fields,
// duplicate keys, trailing data and a mismatched result digest.
//
// This is a consistency check, not protection against an
// authorized writer rewriting the entire journal.
func (s JournalState) Apply(
	entry JournalEntry,
) (JournalState, error) {
	if entry.TaskID != s.taskID ||
		s.sequence == math.MaxInt64 ||
		entry.Sequence != s.sequence+1 ||
		entry.Format != JournalFormat ||
		len(entry.EntryJSON) == 0 ||
		len(entry.EntryJSON) > MaxJournalEntryBytes ||
		!utf8.ValidString(entry.EntryJSON) {

		return JournalState{}, ErrInvalidJournal
	}

	var doc journalDocument

	if err := json.Unmarshal(
		[]byte(entry.EntryJSON),
		&doc,
	); err != nil {

		return JournalState{}, fmt.Errorf(
			"%w: decode: %v",
			ErrInvalidJournal,
			err,
		)
	}

	next, canonical, err := s.Prepare(
		s.sequence,
		doc.Change,
	)

	if err != nil {
		return JournalState{}, fmt.Errorf(
			"%w: %w",
			ErrInvalidJournal,
			err,
		)
	}

	if canonical != entry {
		return JournalState{}, ErrInvalidJournal
	}

	return next, nil
}

// RestoreJournal expects the complete ordered history,
// including its begin record.
//
// The caller must not sort, skip or repair corrupt
// records silently.
func RestoreJournal(
	taskID id.UUID,
	entries []JournalEntry,
) (JournalState, error) {
	s, err := NewJournal(taskID)

	if err != nil {
		return JournalState{}, err
	}

	if len(entries) == 0 {
		return JournalState{}, ErrJournalNotFound
	}

	for i, entry := range entries {
		next, err := s.Apply(entry)

		if err != nil {
			return JournalState{}, fmt.Errorf(
				"journal record %d: %w",
				i+1,
				err,
			)
		}

		s = next
	}

	return s, nil
}

// JournalRepository is the persistence boundary.
//
// Append must validate the complete existing stream
// and the new record under a single write transaction,
// require a live Task, and compare the persisted sequence
// with expected (zero for begin).
//
// A failed append must leave all history intact.
//
// Load returns a consistent ordered snapshot;
// it never returns partial history.
type JournalRepository interface {
	Load(
		ctx context.Context,
		taskID id.UUID,
	) ([]JournalEntry, error)

	Append(
		ctx context.Context,
		expected int64,
		entry JournalEntry,
	) error
}
