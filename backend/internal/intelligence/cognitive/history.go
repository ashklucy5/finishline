package cognitive

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	HistoryFormat        = 1
	MaxHistoryEntryBytes = 32 * 1024 * 1024
)

var (
	ErrInvalidHistory = errors.New(
		"invalid cognitive history",
	)

	ErrHistoryNotFound = errors.New(
		"cognitive history not found",
	)

	ErrNoHistoryChange = errors.New(
		"cognitive state unchanged",
	)
)

type HistoryKind string

const (
	RecordNetwork HistoryKind = "record_network"
	CarryNetwork  HistoryKind = "carry_network"

	OpenNodeScope HistoryKind = "open_scope"

	RecordNodeMethod HistoryKind = "record_method"

	RecordNodeReview HistoryKind = "record_review"

	RecordNodeResponse HistoryKind = "record_response"
)

type ScopeChange struct {
	NodeID id.UUID `json:"node_id"`

	Expected ScopeStamp `json:"expected"`

	Method *string `json:"method,omitempty"`

	Review *ScopedReview `json:"review,omitempty"`

	Response *objective.ResponseChange `json:"response,omitempty"`
}

// Network changes must already be authorized by the upstream application.
// This history records structure and human input, not authorization decisions.
// In particular a proposed Expansion is not permission to record a network.
type HistoryChange struct {
	Kind HistoryKind `json:"kind"`

	At time.Time `json:"at"`

	Network *Snapshot `json:"network,omitempty"`

	Scope *ScopeChange `json:"scope,omitempty"`
}

type HistoryEntry struct {
	TaskID            id.UUID
	Sequence          int64
	ObjectiveSequence int64
	Format            int
	EntryJSON         string
}

type historyDocument struct {
	Source objective.JournalStamp `json:"source"`

	Change HistoryChange `json:"change"`

	PreviousDigest [32]byte `json:"previous_digest"`

	ResultDigest [32]byte `json:"result_digest"`
}

// History is an immutable projection of one ordered cognitive journal.
// The last network can be historical, even when the current root is incomplete.
// Current and CurrentScope require the exact current root state.
type History struct {
	taskID    id.UUID
	sequence  int64
	updatedAt time.Time

	source objective.JournalStamp

	network *Network

	scopes map[id.UUID]Scope

	lastDigest [32]byte
}

func NewHistory(
	taskID id.UUID,
) (History, error) {
	if taskID.IsZero() {
		return History{}, ErrInvalidHistory
	}

	return History{
		taskID: taskID,
	}, nil
}

func (h History) Sequence() int64 {
	return h.sequence
}

func (h History) LastNetwork() (Snapshot, bool) {
	if h.network == nil {
		return Snapshot{}, false
	}

	return h.network.Snapshot(), true
}

func (h History) Current(
	root objective.JournalState,
) (*Network, error) {
	if h.network == nil {
		return nil, ErrHistoryNotFound
	}

	stamp, err := root.Stamp()
	if err != nil {
		return nil, err
	}

	if stamp != h.source {
		return nil, ErrStaleNetwork
	}

	return h.network, nil
}

func (h History) CurrentScope(
	root objective.JournalState,
	nodeID id.UUID,
) (Scope, error) {
	if _, err := h.Current(root); err != nil {
		return Scope{}, err
	}

	s, ok := h.scopes[nodeID]

	if !ok {
		return Scope{}, ErrUnknownNode
	}

	return s, nil
}

// Prepare returns an append candidate. Only publish next after persistence
// succeeds. The caller must pass the authoritative root and history revision.
func (h History) Prepare(
	root objective.JournalState,
	expected int64,
	c HistoryChange,
) (History, HistoryEntry, error) {
	if expected != h.sequence {
		return History{},
			HistoryEntry{},
			objective.ErrStaleRevision
	}

	if h.taskID.IsZero() ||
		h.sequence == math.MaxInt64 ||
		c.At.IsZero() ||
		c.At.Before(h.updatedAt) ||
		c.At.Before(root.UpdatedAt()) {

		return History{},
			HistoryEntry{},
			ErrInvalidHistory
	}

	source, err := root.Stamp()
	if err != nil {
		return History{}, HistoryEntry{}, err
	}

	if source.Source.TaskID != h.taskID ||
		source.Sequence < h.source.Sequence ||
		(source.Sequence == h.source.Sequence &&
			source != h.source) {

		return History{},
			HistoryEntry{},
			ErrStaleNetwork
	}

	c.At = c.At.UTC()

	next, err := h.transition(
		root,
		source,
		c,
	)
	if err != nil {
		return History{}, HistoryEntry{}, err
	}

	next.sequence++

	next.updatedAt = c.At
	next.source = source

	result, err := next.digest()

	if err != nil {
		return History{}, HistoryEntry{}, err
	}

	raw, err := json.Marshal(
		historyDocument{
			Source:         source,
			Change:         c,
			PreviousDigest: h.lastDigest,
			ResultDigest:   result,
		},
	)

	if err != nil {
		return History{}, HistoryEntry{}, err
	}

	if len(raw) > MaxHistoryEntryBytes {
		return History{},
			HistoryEntry{},
			ErrInvalidHistory
	}

	next.lastDigest = sha256.Sum256(raw)

	return next, HistoryEntry{
		TaskID:            h.taskID,
		Sequence:          next.sequence,
		ObjectiveSequence: source.Sequence,
		Format:            HistoryFormat,
		EntryJSON:         string(raw),
	}, nil
}

func (h History) transition(
	root objective.JournalState,
	source objective.JournalStamp,
	c HistoryChange,
) (History, error) {
	switch c.Kind {

	case RecordNetwork:
		if c.Network == nil ||
			c.Scope != nil {

			return History{}, ErrInvalidHistory
		}

		if h.network != nil &&
			(h.source != source ||
				h.network.snapshot.Root != c.Network.Root) {

			return History{}, ErrStaleNetwork
		}

		n, err := RestoreNetwork(
			root,
			*c.Network,
		)
		if err != nil {
			return History{}, err
		}

		if h.network != nil {
			a, err := networkDigest(
				h.network,
			)
			if err != nil {
				return History{}, err
			}

			b, err := networkDigest(n)
			if err != nil {
				return History{}, err
			}

			if a == b {
				return History{}, ErrNoHistoryChange
			}
		}

		h.network = n
		h.scopes = nil

	case CarryNetwork:
		// Explicit carry-forward only. Preserve Node IDs,
		// references and links; do not silently reuse old
		// local assessments against a new root.

		if h.network == nil ||
			c.Network != nil ||
			c.Scope != nil ||
			source.Sequence <= h.source.Sequence {

			return History{}, ErrInvalidHistory
		}

		old := h.network.Snapshot()

		n, err := NewNetwork(
			root,
			old.Root,
			old.Nodes,
			old.Links,
		)

		if err != nil {
			return History{}, err
		}

		h.network = n
		h.scopes = nil

	case OpenNodeScope,
		RecordNodeMethod,
		RecordNodeReview,
		RecordNodeResponse:

		if c.Network != nil ||
			c.Scope == nil ||
			c.Scope.NodeID.IsZero() {

			return History{}, ErrInvalidHistory
		}

		n, err := h.Current(root)
		if err != nil {
			return History{}, err
		}

		v := c.Scope

		s, exists := h.scopes[v.NodeID]

		if c.Kind == OpenNodeScope {
			if exists ||
				v.Expected != (ScopeStamp{}) ||
				v.Method != nil ||
				v.Review != nil ||
				v.Response != nil {

				return History{}, ErrInvalidHistory
			}

			s, err = NewScope(
				root,
				n,
				v.NodeID,
				c.At,
			)
		} else {
			if !exists ||
				s.Stamp() != v.Expected {

				return History{}, ErrStaleScope
			}

			switch c.Kind {

			case RecordNodeMethod:
				if v.Method == nil ||
					v.Review != nil ||
					v.Response != nil {

					return History{}, ErrInvalidHistory
				}

				s, err = s.SubmitMethod(
					root,
					n,
					v.Expected,
					*v.Method,
					c.At,
				)

			case RecordNodeReview:
				if v.Review == nil ||
					v.Method != nil ||
					v.Response != nil ||
					v.Review.Source != v.Expected {

					return History{}, ErrInvalidHistory
				}

				s, err = s.ApplyReview(
					root,
					n,
					*v.Review,
					c.At,
				)

			case RecordNodeResponse:
				if v.Response == nil ||
					v.Method != nil ||
					v.Review != nil {

					return History{}, ErrInvalidHistory
				}

				s, err = s.Respond(
					root,
					n,
					v.Expected,
					*v.Response,
					c.At,
				)
			}

			if err == nil &&
				s.Stamp() == v.Expected {

				return History{}, ErrNoHistoryChange
			}
		}

		if err != nil {
			return History{}, err
		}

		scopes := make(
			map[id.UUID]Scope,
			len(h.scopes)+1,
		)

		for key, value := range h.scopes {
			scopes[key] = value
		}

		scopes[v.NodeID] = s

		h.scopes = scopes

	default:
		return History{}, ErrInvalidHistory
	}

	return h, nil
}

// Include the full generated question queue via Session.ReplayDigest, not just
// the input command hash. Freeze V1 replay behavior or introduce a new format.
func (h History) digest() ([32]byte, error) {
	type scopeState struct {
		Stamp         ScopeStamp
		Draft         objective.Snapshot
		SessionDigest *[32]byte
	}

	scopes := make(
		[]scopeState,
		0,
		len(h.scopes),
	)

	for _, s := range h.scopes {
		v := scopeState{
			Stamp: s.Stamp(),
			Draft: s.draft.Snapshot(),
		}

		if s.session != nil {
			digest, err := s.session.ReplayDigest()

			if err != nil {
				return [32]byte{}, err
			}

			v.SessionDigest = &digest
		}

		scopes = append(
			scopes,
			v,
		)
	}

	sort.Slice(
		scopes,
		func(i, j int) bool {
			return lessID(
				scopes[i].Stamp.NodeID,
				scopes[j].Stamp.NodeID,
			)
		},
	)

	raw, err := json.Marshal(
		struct {
			Sequence  int64
			UpdatedAt time.Time
			Source    objective.JournalStamp
			Network   Snapshot
			Scopes    []scopeState
		}{
			h.sequence,
			h.updatedAt,
			h.source,
			h.network.Snapshot(),
			scopes,
		},
	)

	if err != nil {
		return [32]byte{}, err
	}

	return sha256.Sum256(raw), nil
}

func (h History) Apply(
	root objective.JournalState,
	entry HistoryEntry,
) (History, error) {
	if entry.TaskID != h.taskID ||
		h.sequence == math.MaxInt64 ||
		entry.Sequence != h.sequence+1 ||
		entry.ObjectiveSequence != root.Sequence() ||
		entry.Format != HistoryFormat ||
		len(entry.EntryJSON) == 0 ||
		len(entry.EntryJSON) > MaxHistoryEntryBytes ||
		!utf8.ValidString(entry.EntryJSON) {

		return History{}, ErrInvalidHistory
	}

	var doc historyDocument

	if err := json.Unmarshal(
		[]byte(entry.EntryJSON),
		&doc,
	); err != nil {

		return History{}, fmt.Errorf(
			"%w: %v",
			ErrInvalidHistory,
			err,
		)
	}

	next, canonical, err := h.Prepare(
		root,
		h.sequence,
		doc.Change,
	)

	if err != nil {
		return History{}, fmt.Errorf(
			"%w: %w",
			ErrInvalidHistory,
			err,
		)
	}

	if canonical != entry {
		return History{}, ErrInvalidHistory
	}

	return next, nil
}

// RestoreHistory replays both streams in order, resolving each cognitive
// record against its exact historical root state. It also validates the root
// suffix. The returned current root can be newer or incomplete; do not treat
// the last historical network as current without Current(root).
func RestoreHistory(
	taskID id.UUID,
	roots []objective.JournalEntry,
	entries []HistoryEntry,
) (
	objective.JournalState,
	History,
	error,
) {
	fail := func(
		err error,
	) (
		objective.JournalState,
		History,
		error,
	) {
		return objective.JournalState{},
			History{},
			err
	}

	root, err := objective.NewJournal(taskID)

	if err != nil {
		return fail(err)
	}

	h, err := NewHistory(taskID)

	if err != nil {
		return fail(err)
	}

	if len(entries) == 0 {
		return fail(ErrHistoryNotFound)
	}

	cursor := 0

	for i, entry := range entries {
		if entry.ObjectiveSequence < root.Sequence() ||
			entry.ObjectiveSequence < 1 ||
			entry.ObjectiveSequence > int64(len(roots)) {

			return fail(ErrInvalidHistory)
		}

		for root.Sequence() < entry.ObjectiveSequence {
			root, err = root.Apply(
				roots[cursor],
			)

			if err != nil {
				return fail(err)
			}

			cursor++
		}

		h, err = h.Apply(
			root,
			entry,
		)

		if err != nil {
			return fail(
				fmt.Errorf(
					"cognitive record %d: %w",
					i+1,
					err,
				),
			)
		}
	}

	for ; cursor < len(roots); cursor++ {
		root, err = root.Apply(
			roots[cursor],
		)

		if err != nil {
			return fail(err)
		}
	}

	return root, h, nil
}

// HistoryRepository must read both journals in the same database snapshot.
// Append must replay the stored streams, require a live Task, compare the
// expected cognitive sequence and latest root sequence, and validate the new
// record inside one write transaction. It does not authorize proposals.
type HistoryRepository interface {
	Load(
		ctx context.Context,
		taskID id.UUID,
	) (
		[]objective.JournalEntry,
		[]HistoryEntry,
		error,
	)

	Append(
		ctx context.Context,
		expected int64,
		entry HistoryEntry,
	) error
}
