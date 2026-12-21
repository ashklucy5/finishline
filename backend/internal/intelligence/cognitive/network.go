// Package cognitive models objective-specific semantic networks. It does not
// create Tasks, approve proposals or define executable dependency constraints.
package cognitive

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const (
	NetworkFormat   = 1
	MaxNodes        = 2048
	MaxLinks        = 16384
	MaxExploreDepth = 16
)

var (
	ErrInvalidNetwork   = errors.New("invalid cognitive network")
	ErrInvalidNode      = errors.New("invalid cognitive node")
	ErrInvalidLink      = errors.New("invalid cognitive link")
	ErrDisconnected     = errors.New("cognitive node disconnected from objective")
	ErrContainmentCycle = errors.New("cyclic part_of relationship")
	ErrStaleNetwork     = errors.New("cognitive network source is stale")
	ErrUnknownNode      = errors.New("unknown cognitive node")
	ErrInvalidDepth     = errors.New("invalid cognitive exploration depth")
)

type NodeKind string

const (
	Objective    NodeKind = "objective"
	Execution    NodeKind = "execution"
	Preparation  NodeKind = "preparation"
	Decision     NodeKind = "decision"
	Information  NodeKind = "information"
	Resource     NodeKind = "resource"
	Skill        NodeKind = "skill"
	Alternative  NodeKind = "alternative"
	Constraint   NodeKind = "constraint"
	Verification NodeKind = "verification"
	Obstacle     NodeKind = "obstacle"
)

type ReferenceKind string

const (
	TaskReference ReferenceKind = "task"
	NoteReference ReferenceKind = "note"
)

// Reference is an identity link, not proof of existence, suitability,
// readiness or completion. The application must verify canonical records.
// A zero Reference denotes a conceptual node without a canonical binding.
type Reference struct {
	Kind ReferenceKind `json:"kind"`
	ID   id.UUID       `json:"id"`
}

type Node struct {
	ID        id.UUID   `json:"id"`
	Kind      NodeKind  `json:"kind"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
	Reference Reference `json:"reference"`
}

type Relation string

const (
	Requires      Relation = "requires"       // From needs To.
	Supports      Relation = "supports"       // From contributes to To.
	Provides      Relation = "provides"       // From supplies To.
	AlternativeTo Relation = "alternative_to" // Symmetric.
	Blocks        Relation = "blocks"         // From may obstruct To.
	PartOf        Relation = "part_of"        // From is contained in To.
	Verifies      Relation = "verifies"       // From may verify To.
	RelatedTo     Relation = "related_to"     // Symmetric.
)

// Even Requires and Blocks are semantic descriptions. Only canonical Task
// dependencies and requirement sets may affect readiness or scheduling.
type Link struct {
	From     id.UUID  `json:"from"`
	To       id.UUID  `json:"to"`
	Relation Relation `json:"relation"`
}

type Snapshot struct {
	Format int                    `json:"format"`
	Source objective.JournalStamp `json:"source"`
	Root   id.UUID                `json:"root"`
	Nodes  []Node                 `json:"nodes"`
	Links  []Link                 `json:"links"`
}

// Network is an immutable, validated view of one objective revision. It is
// not an approval record. Constructing it has no database side effects.
type Network struct {
	snapshot  Snapshot
	nodes     map[id.UUID]Node
	neighbors map[id.UUID][]id.UUID
}

func NewNetwork(
	state objective.JournalState,
	root id.UUID,
	nodes []Node,
	links []Link,
) (*Network, error) {
	stamp, err := state.Stamp()
	if err != nil {
		return nil, err
	}

	return build(Snapshot{
		Format: NetworkFormat,
		Source: stamp,
		Root:   root,
		Nodes:  nodes,
		Links:  links,
	})
}

// RestoreNetwork rejects stale snapshots. Historical snapshots can be restored
// against the matching historical journal state, not silently rebased.
func RestoreNetwork(
	state objective.JournalState,
	snapshot Snapshot,
) (*Network, error) {
	stamp, err := state.Stamp()
	if err != nil {
		return nil, err
	}

	if snapshot.Source != stamp {
		return nil, ErrStaleNetwork
	}

	return build(snapshot)
}

func lessID(a, b id.UUID) bool {
	return bytes.Compare(a[:], b[:]) < 0
}

func validText(
	s string,
	limit int,
	required bool,
) bool {
	return len(s) <= limit &&
		utf8.ValidString(s) &&
		!strings.ContainsRune(s, 0) &&
		(!required || strings.TrimSpace(s) != "")
}

func validNode(
	n Node,
	root, taskID id.UUID,
) bool {
	if n.ID.IsZero() ||
		!validText(n.Title, 512, true) ||
		!validText(n.Detail, 8192, false) {

		return false
	}

	if n.ID == root {
		return n.Kind == Objective &&
			n.Reference == (Reference{
				Kind: TaskReference,
				ID:   taskID,
			})
	}

	switch n.Kind {
	case Execution,
		Preparation,
		Decision,
		Information,
		Resource,
		Skill,
		Alternative,
		Constraint,
		Verification,
		Obstacle:

	default:
		return false
	}

	if n.Reference == (Reference{}) {
		return true
	}

	if n.Reference.ID.IsZero() {
		return false
	}

	switch n.Reference.Kind {
	case TaskReference:
		return n.Kind == Execution ||
			n.Kind == Preparation

	case NoteReference:
		return n.Kind == Information ||
			n.Kind == Resource ||
			n.Kind == Skill ||
			n.Kind == Verification

	default:
		return false
	}
}

func canonicalLink(
	l Link,
) (Link, error) {
	if l.From.IsZero() ||
		l.To.IsZero() ||
		l.From == l.To {

		return Link{}, ErrInvalidLink
	}

	switch l.Relation {
	case AlternativeTo, RelatedTo:
		if lessID(l.To, l.From) {
			l.From, l.To = l.To, l.From
		}

	case Requires,
		Supports,
		Provides,
		Blocks,
		PartOf,
		Verifies:

	default:
		return Link{}, ErrInvalidLink
	}

	return l, nil
}

func build(
	s Snapshot,
) (*Network, error) {
	if s.Format != NetworkFormat ||
		s.Root.IsZero() ||
		len(s.Nodes) == 0 ||
		len(s.Nodes) > MaxNodes ||
		len(s.Links) > MaxLinks {

		return nil, ErrInvalidNetwork
	}

	s.Nodes = append([]Node(nil), s.Nodes...)
	s.Links = append([]Link(nil), s.Links...)

	n := &Network{
		snapshot: s,

		nodes: make(
			map[id.UUID]Node,
			len(s.Nodes),
		),

		neighbors: make(
			map[id.UUID][]id.UUID,
			len(s.Nodes),
		),
	}

	refs := make(map[Reference]bool)

	for _, node := range s.Nodes {
		if !validNode(
			node,
			s.Root,
			s.Source.Source.TaskID,
		) {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrInvalidNode,
				node.ID,
			)
		}

		if _, exists := n.nodes[node.ID]; exists {
			return nil, fmt.Errorf(
				"%w: duplicate identity %s",
				ErrInvalidNode,
				node.ID,
			)
		}

		if node.Reference != (Reference{}) {
			if refs[node.Reference] {
				return nil, fmt.Errorf(
					"%w: duplicate canonical reference %s",
					ErrInvalidNode,
					node.Reference.ID,
				)
			}

			refs[node.Reference] = true
		}

		n.nodes[node.ID] = node
	}

	if _, ok := n.nodes[s.Root]; !ok {
		return nil, ErrInvalidNetwork
	}

	seen := make(
		map[Link]bool,
		len(s.Links),
	)

	containment := make(
		map[id.UUID][]id.UUID,
	)

	indegree := make(
		map[id.UUID]int,
	)

	for i, original := range s.Links {
		l, err := canonicalLink(original)
		if err != nil {
			return nil, err
		}

		if _, ok := n.nodes[l.From]; !ok {
			return nil, ErrInvalidLink
		}

		if _, ok := n.nodes[l.To]; !ok || seen[l] {
			return nil, ErrInvalidLink
		}

		seen[l] = true

		n.snapshot.Links[i] = l

		n.neighbors[l.From] = append(
			n.neighbors[l.From],
			l.To,
		)

		n.neighbors[l.To] = append(
			n.neighbors[l.To],
			l.From,
		)

		if l.Relation == PartOf {
			if l.From == s.Root {
				return nil, ErrInvalidLink
			}

			containment[l.From] = append(
				containment[l.From],
				l.To,
			)

			indegree[l.To]++
		}
	}

	// Only logical containment must be acyclic. Semantic connections may
	// form cycles and are never passed to the execution dependency engine.
	queue := make(
		[]id.UUID,
		0,
		len(n.nodes),
	)

	for nodeID := range n.nodes {
		if indegree[nodeID] == 0 {
			queue = append(queue, nodeID)
		}
	}

	for i := 0; i < len(queue); i++ {
		for _, target := range containment[queue[i]] {
			indegree[target]--

			if indegree[target] == 0 {
				queue = append(
					queue,
					target,
				)
			}
		}
	}

	if len(queue) != len(n.nodes) {
		return nil, ErrContainmentCycle
	}

	if len(
		n.reachable(
			s.Root,
			len(n.nodes),
		),
	) != len(n.nodes) {

		return nil, ErrDisconnected
	}

	sort.Slice(
		n.snapshot.Nodes,
		func(i, j int) bool {
			return lessID(
				n.snapshot.Nodes[i].ID,
				n.snapshot.Nodes[j].ID,
			)
		},
	)

	sort.Slice(
		n.snapshot.Links,
		func(i, j int) bool {
			a, b := n.snapshot.Links[i],
				n.snapshot.Links[j]

			if a.From != b.From {
				return lessID(a.From, b.From)
			}

			if a.To != b.To {
				return lessID(a.To, b.To)
			}

			return a.Relation < b.Relation
		},
	)

	return n, nil
}

func (n *Network) Snapshot() Snapshot {
	s := n.snapshot

	s.Nodes = append(
		[]Node(nil),
		s.Nodes...,
	)

	s.Links = append(
		[]Link(nil),
		s.Links...,
	)

	return s
}

func (n *Network) Node(
	nodeID id.UUID,
) (Node, bool) {
	node, ok := n.nodes[nodeID]

	return node, ok
}

// reachable traverses both link directions for visual navigation, not
// execution order. A visited set bounds traversal even through cycles.
func (n *Network) reachable(
	center id.UUID,
	depth int,
) map[id.UUID]int {
	visited := map[id.UUID]int{
		center: 0,
	}

	queue := []id.UUID{
		center,
	}

	for i := 0; i < len(queue); i++ {
		current := queue[i]

		if visited[current] == depth {
			continue
		}

		for _, other := range n.neighbors[current] {
			if _, ok := visited[other]; ok {
				continue
			}

			visited[other] = visited[current] + 1

			queue = append(
				queue,
				other,
			)
		}
	}

	return visited
}

type Neighborhood struct {
	Source  objective.JournalStamp `json:"source"`
	Center  id.UUID                `json:"center"`
	Depth   int                    `json:"depth"`
	Nodes   []Node                 `json:"nodes"`
	Links   []Link                 `json:"links"`
	HasMore bool                   `json:"has_more"`
}

// Explore returns the induced subnetwork within depth hops. It does not
// generate new Nodes. A caller may recenter on any returned Node to navigate
// deeper without recursive unbounded traversal or accidental duplication.
func (n *Network) Explore(
	center id.UUID,
	depth int,
) (Neighborhood, error) {
	if _, ok := n.nodes[center]; !ok {
		return Neighborhood{}, ErrUnknownNode
	}

	if depth < 0 || depth > MaxExploreDepth {
		return Neighborhood{}, ErrInvalidDepth
	}

	visited := n.reachable(
		center,
		depth,
	)

	view := Neighborhood{
		Source:  n.snapshot.Source,
		Center:  center,
		Depth:   depth,
		HasMore: len(visited) < len(n.nodes),
	}

	for _, node := range n.snapshot.Nodes {
		if _, ok := visited[node.ID]; ok {
			view.Nodes = append(
				view.Nodes,
				node,
			)
		}
	}

	for _, l := range n.snapshot.Links {
		_, from := visited[l.From]
		_, to := visited[l.To]

		if from && to {
			view.Links = append(
				view.Links,
				l,
			)
		}
	}

	return view, nil
}
