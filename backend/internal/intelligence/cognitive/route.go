package cognitive

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const RouteFormat = 1

var (
	ErrInvalidRoute = errors.New(
		"invalid cognitive route selection",
	)

	ErrStaleRoute = errors.New(
		"cognitive route source is stale",
	)

	ErrAlternativeConflict = errors.New(
		"route selects both ends of an alternative relationship",
	)
)

// RouteDocument records explicit selection, not inferred execution order.
// The objective root is always visible as context; it is work only if selected
// via IncludeObjectiveTask. Selected contains only non-root Node IDs.
type RouteDocument struct {
	Format               int            `json:"format"`
	Source               ProposalSource `json:"source"`
	IncludeObjectiveTask bool           `json:"include_objective_task"`
	Selected             []id.UUID      `json:"selected"`
}

// Route is an immutable selection preview. Its digest binds reviewed content,
// not human authorization. Persistence and authorization are separate concerns.
type Route struct {
	raw string
}

func (r Route) JSON() string {
	return r.raw
}

func (r Route) Digest() [32]byte {
	return sha256.Sum256([]byte(r.raw))
}

func (r Route) Document() (RouteDocument, error) {
	var d RouteDocument

	if len(r.raw) == 0 || len(r.raw) > MaxHistoryEntryBytes {
		return d, ErrInvalidRoute
	}

	if err := json.Unmarshal([]byte(r.raw), &d); err != nil {
		return RouteDocument{}, ErrInvalidRoute
	}

	return d, nil
}

func routeSource(
	root objective.JournalState,
	h History,
) (ProposalSource, *Network, error) {
	n, err := h.Current(root)
	if err != nil {
		return ProposalSource{}, nil, err
	}

	source, err := proposalSource(root, h)
	if err != nil {
		return ProposalSource{}, nil, err
	}

	return source, n, nil
}

// SelectRoute never follows semantic links automatically or chooses an
// alternative on the user's behalf. Order of selected IDs is immaterial.
func SelectRoute(
	root objective.JournalState,
	h History,
	selected []id.UUID,
	includeObjectiveTask bool,
) (Route, error) {
	source, n, err := routeSource(root, h)
	if err != nil {
		return Route{}, err
	}

	if len(selected) > MaxNodes-1 ||
		(len(selected) == 0 && !includeObjectiveTask) {
		return Route{}, ErrInvalidRoute
	}

	ids := append([]id.UUID{}, selected...)
	seen := make(map[id.UUID]bool, len(ids)+1)

	if includeObjectiveTask {
		seen[n.snapshot.Root] = true
	}

	for _, k := range ids {
		if k == n.snapshot.Root || seen[k] {
			return Route{}, ErrInvalidRoute
		}

		if _, ok := n.Node(k); !ok {
			return Route{}, fmt.Errorf(
				"%w: %s",
				ErrUnknownNode,
				k,
			)
		}

		seen[k] = true
	}

	for _, l := range n.snapshot.Links {
		if l.Relation == AlternativeTo &&
			seen[l.From] &&
			seen[l.To] {
			return Route{}, ErrAlternativeConflict
		}
	}

	sort.Slice(ids, func(i, j int) bool {
		return lessID(ids[i], ids[j])
	})

	raw, err := json.Marshal(
		RouteDocument{
			Format:               RouteFormat,
			Source:               source,
			IncludeObjectiveTask: includeObjectiveTask,
			Selected:             ids,
		},
	)
	if err != nil {
		return Route{}, err
	}

	return Route{
		raw: string(raw),
	}, nil
}

// RestoreRoute validates the entire selection against the current journals.
// Historical selections need their matching historical states to be restored.
func RestoreRoute(
	root objective.JournalState,
	h History,
	raw string,
) (Route, error) {
	d, err := (Route{raw: raw}).Document()

	if err != nil || d.Format != RouteFormat {
		return Route{}, ErrInvalidRoute
	}

	source, _, err := routeSource(root, h)

	if errors.Is(err, ErrStaleNetwork) ||
		errors.Is(err, objective.ErrIncompleteObjective) {
		return Route{}, ErrStaleRoute
	}

	if err != nil {
		return Route{}, err
	}

	if d.Source != source {
		return Route{}, ErrStaleRoute
	}

	expected, err := SelectRoute(
		root,
		h,
		d.Selected,
		d.IncludeObjectiveTask,
	)
	if err != nil {
		return Route{}, err
	}

	if expected.JSON() != raw {
		return Route{}, ErrInvalidRoute
	}

	return expected, nil
}
