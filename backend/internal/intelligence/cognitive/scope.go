package cognitive

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	MaxExpansionNodes = 32
	MaxExpansionLinks = 128
)

var (
	ErrInvalidScope = errors.New(
		"invalid cognitive node scope",
	)

	ErrStaleScope = errors.New(
		"stale cognitive node scope",
	)

	ErrMethodRequired = errors.New(
		"node method must be submitted first",
	)

	ErrInvalidExpansion = errors.New(
		"invalid cognitive expansion proposal",
	)
)

type ScopeStamp struct {
	Root          objective.JournalStamp
	NetworkDigest [32]byte
	NodeID        id.UUID
	Revision      int64
	StateDigest   [32]byte
}

type ScopeContext struct {
	Source           ScopeStamp
	Node             Node
	RootWhat         string
	RootWhy          string
	RootHow          string
	InheritedAnswers []objective.Response
	Neighborhood     Neighborhood
}

// Scope is an immutable, explicitly opened workspace for a non-root Node.
// Its private Draft reuses the objective policy; it is not a canonical Task
// draft, nor may it be persisted into the root Task's objective journal.
type Scope struct {
	stamp        ScopeStamp
	node         Node
	root         objective.Snapshot
	inherited    objective.InheritedContext
	neighborhood Neighborhood
	draft        objective.Draft
	session      *objective.Session
	updatedAt    time.Time
}

func networkDigest(
	n *Network,
) ([32]byte, error) {
	if n == nil {
		return [32]byte{}, ErrInvalidScope
	}

	raw, err := json.Marshal(
		n.Snapshot(),
	)
	if err != nil {
		return [32]byte{}, err
	}

	return sha256.Sum256(raw), nil
}

func NewScope(
	root objective.JournalState,
	n *Network,
	nodeID id.UUID,
	now time.Time,
) (Scope, error) {
	stamp, err := root.Stamp()
	if err != nil {
		return Scope{}, err
	}

	if n == nil ||
		n.snapshot.Source != stamp {

		return Scope{}, ErrStaleNetwork
	}

	node, ok := n.Node(nodeID)

	if !ok {
		return Scope{}, ErrUnknownNode
	}

	if nodeID == n.snapshot.Root {
		return Scope{}, ErrInvalidScope
	}

	inherited, err := objective.NewInheritedContext(
		root,
	)
	if err != nil {
		return Scope{}, err
	}

	if now.IsZero() ||
		now.Before(inherited.UpdatedAt()) {

		return Scope{}, ErrInvalidScope
	}

	now = now.UTC()

	digest, err := networkDigest(n)
	if err != nil {
		return Scope{}, err
	}

	neighborhood, err := n.Explore(
		nodeID,
		1,
	)
	if err != nil {
		return Scope{}, err
	}

	d, ok := root.Draft()

	if !ok {
		return Scope{}, ErrInvalidScope
	}

	original := d.Snapshot()

	// Inherit the human's actual statements,
	// not AI-generated Node titles.
	local, err := objective.NewDraft(
		original.TaskID,
		now,
	)
	if err != nil {
		return Scope{}, err
	}

	for _, a := range []objective.AnswerChange{
		{
			Question: objective.What,
			Text:     original.What,
		},
		{
			Question: objective.Why,
			Text:     original.Why,
		},
	} {
		local, err = local.Submit(
			local.Snapshot().Revision,
			a.Question,
			a.Text,
			now,
		)
		if err != nil {
			return Scope{}, err
		}
	}

	s := Scope{
		stamp: ScopeStamp{
			Root:          stamp,
			NetworkDigest: digest,
			NodeID:        nodeID,
		},

		node:         node,
		root:         original,
		inherited:    inherited,
		neighborhood: neighborhood,
		draft:        local,
		updatedAt:    now,
	}

	return s.advance(
		"open",
		now,
		nil,
	)
}

func (s Scope) Stamp() ScopeStamp {
	return s.stamp
}

func (s Scope) Context() ScopeContext {
	v := s.neighborhood

	v.Nodes = append(
		[]Node(nil),
		v.Nodes...,
	)

	v.Links = append(
		[]Link(nil),
		v.Links...,
	)

	return ScopeContext{
		Source:           s.stamp,
		Node:             s.node,
		RootWhat:         s.root.What,
		RootWhy:          s.root.Why,
		RootHow:          s.root.How,
		InheritedAnswers: s.inherited.Answers(),
		Neighborhood:     v,
	}
}

func (s Scope) Method() (string, bool) {
	return s.draft.Snapshot().How,
		s.session != nil
}

func (s Scope) ReviewSource() (
	objective.SourceStamp,
	error,
) {
	if s.session == nil {
		return objective.SourceStamp{},
			ErrMethodRequired
	}

	return s.session.Source(), nil
}

func (s Scope) Evidence() (
	rules.RuleInput,
	error,
) {
	if s.session == nil {
		return rules.RuleInput{},
			ErrMethodRequired
	}

	return s.session.ContextEvidence(
		s.inherited,
	)
}

func (s Scope) Status() (
	objective.AssistanceStatus,
	bool,
) {
	if s.session == nil {
		return "", false
	}

	return s.session.Status(), true
}

func (s Scope) Assessment() (
	objective.Assessment,
	bool,
) {
	if s.session == nil {
		return objective.Assessment{},
			false
	}

	return s.session.Assessment()
}

func (s Scope) NextQuestion() (
	objective.QuestionCard,
	bool,
) {
	if s.session == nil {
		return objective.QuestionCard{},
			false
	}

	return s.session.NextQuestion()
}

func (s Scope) Responses() []objective.Response {
	if s.session == nil {
		return nil
	}

	return s.session.Responses()
}

// check validates the supplied current state. The application must supply
// authoritative persisted state and perform its final compare-and-swap.
func (s Scope) check(
	root objective.JournalState,
	n *Network,
	expected ScopeStamp,
) error {
	if s.stamp.Revision < 1 {
		return ErrInvalidScope
	}

	if expected != s.stamp {
		return ErrStaleScope
	}

	stamp, err := root.Stamp()
	if err != nil {
		return err
	}

	if stamp != s.stamp.Root ||
		n == nil ||
		n.snapshot.Source != stamp {

		return ErrStaleScope
	}

	digest, err := networkDigest(n)
	if err != nil {
		return err
	}

	if digest != s.stamp.NetworkDigest {
		return ErrStaleScope
	}

	return nil
}

func (s Scope) advance(
	kind string,
	at time.Time,
	data any,
) (Scope, error) {
	if at.IsZero() ||
		at.Before(s.updatedAt) {

		return Scope{}, ErrInvalidScope
	}

	if s.stamp.Revision == math.MaxInt64 {
		return Scope{},
			objective.ErrRevisionExhausted
	}

	raw, err := json.Marshal(
		struct {
			Previous ScopeStamp
			Kind     string
			At       time.Time
			Data     any
		}{
			s.stamp,
			kind,
			at.UTC(),
			data,
		},
	)
	if err != nil {
		return Scope{}, err
	}

	s.stamp.StateDigest = sha256.Sum256(raw)

	s.stamp.Revision++

	s.updatedAt = at.UTC()

	return s, nil
}

func (s Scope) SubmitMethod(
	root objective.JournalState,
	n *Network,
	expected ScopeStamp,
	method string,
	now time.Time,
) (Scope, error) {
	if err := s.check(
		root,
		n,
		expected,
	); err != nil {
		return Scope{}, err
	}

	if now.IsZero() ||
		now.Before(s.updatedAt) {

		return Scope{}, ErrInvalidScope
	}

	d, err := s.draft.Submit(
		s.draft.Snapshot().Revision,
		objective.How,
		method,
		now,
	)
	if err != nil {
		return Scope{}, err
	}

	if d.Snapshot() == s.draft.Snapshot() {
		return s, nil
	}

	session, err := objective.NewSession(d)
	if err != nil {
		return Scope{}, err
	}

	if _, err := session.ContextEvidence(
		s.inherited,
	); err != nil {
		return Scope{}, err
	}

	s.draft = d
	s.session = &session

	return s.advance(
		"method",
		now,
		method,
	)
}

type ScopedReview struct {
	Source    ScopeStamp
	Review    objective.Review
	Questions []objective.QuestionSpec
}

func (s Scope) ApplyReview(
	root objective.JournalState,
	n *Network,
	review ScopedReview,
	now time.Time,
) (Scope, error) {
	if err := s.check(
		root,
		n,
		review.Source,
	); err != nil {
		return Scope{}, err
	}

	if s.session == nil {
		return Scope{}, ErrMethodRequired
	}

	next, err := s.session.ApplyContextReview(
		s.draft,
		s.session.Revision(),
		s.inherited,
		review.Review,
		review.Questions,
		now,
	)
	if err != nil {
		return Scope{}, err
	}

	s.session = &next

	return s.advance(
		"review",
		now,
		review,
	)
}

func (s Scope) Respond(
	root objective.JournalState,
	n *Network,
	expected ScopeStamp,
	response objective.ResponseChange,
	now time.Time,
) (Scope, error) {
	if err := s.check(
		root,
		n,
		expected,
	); err != nil {
		return Scope{}, err
	}

	if s.session == nil {
		return Scope{}, ErrMethodRequired
	}

	next, err := s.session.Respond(
		s.draft,
		s.session.Revision(),
		response.QuestionID,
		response.Kind,
		response.Text,
		now,
	)
	if err != nil {
		return Scope{}, err
	}

	if _, err := next.ContextEvidence(
		s.inherited,
	); err != nil {
		return Scope{}, err
	}

	s.session = &next

	return s.advance(
		"response",
		now,
		response,
	)
}

// Expansion is a proposal DTO, not an approval or canonical mutation.
// Candidate must be validated again against current state during approval.
type Expansion struct {
	Source    ScopeStamp
	Criterion objective.Criterion
	Reason    string
	Candidate Snapshot
}

// ProposeExpansion adds conceptual Nodes only. All new Nodes must be reachable
// from the selected Node through new Nodes; cross-links to other existing Nodes
// are allowed but cannot substitute for that anchor. Existing Nodes and links
// cannot be edited here. Resource/Task binding belongs to later approval.
func (s Scope) ProposeExpansion(
	root objective.JournalState,
	n *Network,
	expected ScopeStamp,
	criterion objective.Criterion,
	reason string,
	nodes []Node,
	links []Link,
) (Expansion, error) {
	if err := s.check(
		root,
		n,
		expected,
	); err != nil {
		return Expansion{}, err
	}

	a, ok := s.Assessment()

	if !ok ||
		a.Decision != objective.Clarify ||
		!validText(reason, 2048, true) ||
		len(nodes) == 0 ||
		len(nodes) > MaxExpansionNodes ||
		len(links) == 0 ||
		len(links) > MaxExpansionLinks {

		return Expansion{}, ErrInvalidExpansion
	}

	eligible := false

	for _, f := range a.Findings {
		if f.Criterion == criterion &&
			(f.Coverage == objective.Partial ||
				f.Coverage == objective.Unresolved) {

			eligible = true
		}
	}

	if !eligible {
		return Expansion{}, ErrInvalidExpansion
	}

	added := make(
		map[id.UUID]bool,
		len(nodes),
	)

	for _, node := range nodes {
		_, exists := n.Node(node.ID)

		if exists ||
			added[node.ID] ||
			node.ID.IsZero() ||
			node.Reference != (Reference{}) {

			return Expansion{},
				ErrInvalidExpansion
		}

		added[node.ID] = true
	}

	anchor := s.node.ID

	adjacent := make(
		map[id.UUID][]id.UUID,
	)

	inside := func(x id.UUID) bool {
		return x == anchor || added[x]
	}

	for _, l := range links {
		// No modification of relationships between
		// two pre-existing Nodes.
		if !added[l.From] &&
			!added[l.To] {

			return Expansion{},
				ErrInvalidExpansion
		}

		if inside(l.From) &&
			inside(l.To) {

			adjacent[l.From] = append(
				adjacent[l.From],
				l.To,
			)

			adjacent[l.To] = append(
				adjacent[l.To],
				l.From,
			)
		}
	}

	seen := map[id.UUID]bool{
		anchor: true,
	}

	queue := []id.UUID{
		anchor,
	}

	for i := 0; i < len(queue); i++ {
		for _, other := range adjacent[queue[i]] {
			if !seen[other] {
				seen[other] = true

				queue = append(
					queue,
					other,
				)
			}
		}
	}

	if len(seen) != len(nodes)+1 {
		return Expansion{}, ErrInvalidExpansion
	}

	snapshot := n.Snapshot()

	candidate, err := NewNetwork(
		root,
		snapshot.Root,

		append(
			snapshot.Nodes,
			nodes...,
		),

		append(
			snapshot.Links,
			links...,
		),
	)
	if err != nil {
		return Expansion{}, err
	}

	return Expansion{
		Source:    expected,
		Criterion: criterion,
		Reason:    reason,
		Candidate: candidate.Snapshot(),
	}, nil
}
