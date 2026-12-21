// Package reuse discovers canonical resources without binding or modifying them.
package reuse

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	knowledge "github.com/ashklucy5/finishline/backend/internal/features/knowledge"
	knowledgeports "github.com/ashklucy5/finishline/backend/internal/features/knowledge/ports"
	search "github.com/ashklucy5/finishline/backend/internal/features/search"
	tasks "github.com/ashklucy5/finishline/backend/internal/features/tasks"
	taskports "github.com/ashklucy5/finishline/backend/internal/features/tasks/ports"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/cognitive"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const MaxResults = 20

var (
	ErrInvalidRequest = errors.New("invalid resource discovery request")
	ErrUnavailable    = errors.New("canonical resource unavailable for reuse")
	ErrStaleCandidate = errors.New("resource candidate has changed")
)

type Searcher interface {
	Search(context.Context, search.SearchQuery) ([]search.SearchResult, error)
}

type TaskReader interface {
	GetTask(context.Context, id.UUID) (*tasks.Task, error)
}

type NoteReader interface {
	GetNote(context.Context, id.UUID) (*knowledge.Note, error)
}

type Service struct {
	search Searcher
	tasks  TaskReader
	notes  NoteReader
}

func NewService(s Searcher, t TaskReader, n NoteReader) (*Service, error) {
	if s == nil || t == nil || n == nil {
		return nil, ErrInvalidRequest
	}

	return &Service{
		search: s,
		tasks:  t,
		notes:  n,
	}, nil
}

// Candidate records an observed canonical record, not proof of suitability.
// ExistingNode identifies an existing binding to reuse rather than duplicate.
// The Task status is descriptive only, never a readiness calculation.
// Candidates are ephemeral and must not authorize a write.
type Candidate struct {
	Root            objective.JournalStamp
	HistorySequence int64
	NetworkDigest   [32]byte
	TargetNode      id.UUID
	Reference       cognitive.Reference
	Revision        int64
	Title           string
	TaskStatus      tasks.TaskStatus
	UpdatedAt       time.Time
	ExistingNode    id.UUID
}

type selection struct {
	base     Candidate
	kind     cognitive.ReferenceKind
	bindings map[cognitive.Reference]id.UUID
}

func selectNode(
	root objective.JournalState,
	h cognitive.History,
	nodeID id.UUID,
) (selection, error) {
	n, err := h.Current(root)
	if err != nil {
		return selection{}, err
	}

	snap := n.Snapshot()
	node, ok := n.Node(nodeID)

	if !ok ||
		nodeID == snap.Root ||
		node.Reference != (cognitive.Reference{}) {
		return selection{}, ErrInvalidRequest
	}

	var kind cognitive.ReferenceKind

	switch node.Kind {
	case cognitive.Execution, cognitive.Preparation:
		kind = cognitive.TaskReference

	case cognitive.Information,
		cognitive.Resource,
		cognitive.Skill,
		cognitive.Verification:

		kind = cognitive.NoteReference

	default:
		return selection{}, ErrInvalidRequest
	}

	raw, err := json.Marshal(snap)
	if err != nil {
		return selection{}, err
	}

	bindings := make(map[cognitive.Reference]id.UUID)

	for _, node := range snap.Nodes {
		if node.Reference != (cognitive.Reference{}) {
			bindings[node.Reference] = node.ID
		}
	}

	return selection{
		base: Candidate{
			Root:            snap.Source,
			HistorySequence: h.Sequence(),
			NetworkDigest:   sha256.Sum256(raw),
			TargetNode:      nodeID,
		},
		kind:     kind,
		bindings: bindings,
	}, nil
}

func checkContext(ctx context.Context) error {
	if ctx == nil {
		return ErrInvalidRequest
	}

	return ctx.Err()
}

// Find searches only the reference type compatible with the selected Node.
// The caller supplies a short search phrase. Search hits are re-read from the
// canonical modules; missing or archived hits are discarded, other errors
// propagate. Results preserve FTS order and may be fewer than limit.
func (s *Service) Find(
	ctx context.Context,
	root objective.JournalState,
	h cognitive.History,
	nodeID id.UUID,
	query string,
	limit int,
) ([]Candidate, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}

	if limit < 1 ||
		limit > MaxResults ||
		len(query) > 512 ||
		!utf8.ValidString(query) ||
		strings.TrimSpace(query) == "" ||
		strings.ContainsRune(query, 0) {

		return nil, ErrInvalidRequest
	}

	sel, err := selectNode(root, h, nodeID)
	if err != nil {
		return nil, err
	}

	entity := search.EntityTask

	if sel.kind == cognitive.NoteReference {
		entity = search.EntityNote
	}

	hits, err := s.search.Search(
		ctx,
		search.SearchQuery{
			Text:       query,
			EntityType: entity,
			Limit:      limit,
		},
	)
	if err != nil {
		return nil, err
	}

	if len(hits) > limit {
		return nil, ErrInvalidRequest
	}

	result := make([]Candidate, 0, len(hits))
	seen := make(map[id.UUID]bool)

	for _, hit := range hits {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if hit.EntityType != entity ||
			hit.EntityID.IsZero() {

			return nil, ErrInvalidRequest
		}

		if seen[hit.EntityID] {
			continue
		}

		seen[hit.EntityID] = true

		c, err := s.inspect(
			ctx,
			sel,
			cognitive.Reference{
				Kind: sel.kind,
				ID:   hit.EntityID,
			},
		)

		if errors.Is(err, ErrUnavailable) {
			continue
		}

		if err != nil {
			return nil, err
		}

		result = append(result, c)
	}

	return result, ctx.Err()
}

// Inspect allows an explicit canonical ID lookup without relying on FTS.
func (s *Service) Inspect(
	ctx context.Context,
	root objective.JournalState,
	h cognitive.History,
	nodeID id.UUID,
	ref cognitive.Reference,
) (Candidate, error) {
	if err := checkContext(ctx); err != nil {
		return Candidate{}, err
	}

	sel, err := selectNode(root, h, nodeID)
	if err != nil {
		return Candidate{}, err
	}

	return s.inspect(ctx, sel, ref)
}

func (s *Service) inspect(
	ctx context.Context,
	sel selection,
	ref cognitive.Reference,
) (Candidate, error) {
	if ref.Kind != sel.kind || ref.ID.IsZero() {
		return Candidate{}, ErrInvalidRequest
	}

	c := sel.base
	c.Reference = ref
	c.ExistingNode = sel.bindings[ref]

	switch ref.Kind {
	case cognitive.TaskReference:
		if ref.ID == c.Root.Source.TaskID {
			return Candidate{}, ErrUnavailable
		}

		t, err := s.tasks.GetTask(ctx, ref.ID)

		if errors.Is(err, taskports.ErrTaskNotFound) {
			return Candidate{}, ErrUnavailable
		}

		if err != nil {
			return Candidate{}, err
		}

		if t == nil {
			return Candidate{}, ErrUnavailable
		}

		if t.ID() != ref.ID || t.Revision() < 1 {
			return Candidate{}, ErrInvalidRequest
		}

		if t.IsArchived() ||
			t.Status() == tasks.TaskStatusCancelled ||
			t.Type() != tasks.TaskTypeTask {

			return Candidate{}, ErrUnavailable
		}

		c.Title = t.Title()
		c.Revision = t.Revision()
		c.UpdatedAt = t.UpdatedAt()
		c.TaskStatus = t.Status()

	case cognitive.NoteReference:
		n, err := s.notes.GetNote(ctx, ref.ID)

		if errors.Is(err, knowledgeports.ErrNoteNotFound) {
			return Candidate{}, ErrUnavailable
		}

		if err != nil {
			return Candidate{}, err
		}

		if n == nil {
			return Candidate{}, ErrUnavailable
		}

		if n.ID() != ref.ID || n.Revision() < 1 {
			return Candidate{}, ErrInvalidRequest
		}

		if n.IsArchived() {
			return Candidate{}, ErrUnavailable
		}

		c.Title = n.Title()
		c.Revision = n.Revision()
		c.UpdatedAt = n.UpdatedAt()

	default:
		return Candidate{}, ErrInvalidRequest
	}

	if err := ctx.Err(); err != nil {
		return Candidate{}, err
	}

	return c, nil
}

// Recheck detects changes since a candidate was displayed. It is advisory:
// separate service reads cannot guarantee freshness at a later commit.
func (s *Service) Recheck(
	ctx context.Context,
	root objective.JournalState,
	h cognitive.History,
	prior Candidate,
) error {
	current, err := s.Inspect(
		ctx,
		root,
		h,
		prior.TargetNode,
		prior.Reference,
	)
	if err != nil {
		return err
	}

	// Compare timestamps as instants, not Go's internal time location identity.
	if !current.UpdatedAt.Equal(prior.UpdatedAt) {
		return ErrStaleCandidate
	}

	current.UpdatedAt = prior.UpdatedAt

	if current != prior {
		return fmt.Errorf(
			"%w: review the current resource",
			ErrStaleCandidate,
		)
	}

	return nil
}
