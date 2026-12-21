package cognitive

import (
	"errors"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrInvalidRouteProjection = errors.New(
	"invalid route projection input",
)

type WorkObservation string

const (
	WorkUnbound     WorkObservation = "unbound"
	WorkNotObserved WorkObservation = "not_observed"
	WorkObserved    WorkObservation = "observed"
)

// ProjectedWork retains missing bindings instead of silently dropping work.
// Evaluation is the full canonical graph's evaluation, not a readiness
// assessment of the semantic route or a calendar feasibility calculation.
type ProjectedWork struct {
	Node        Node
	Observation WorkObservation
	Evaluation  *graph.NodeEvaluation
}

type RouteProjection struct {
	RouteDigest [32]byte
	Source      ProposalSource
	Objective   Node

	Context []Node
	Work    []ProjectedWork

	SelectedLinks []Link
	BoundaryLinks []Link

	InternalDependencies []task.TaskDependencySnapshot
	ExternalDependencies []task.TaskDependencySnapshot

	ObservedOrder []id.UUID
}

// ProjectRoute observes a selected route against a caller-supplied complete
// canonical graph and its requirement evidence. The application must load
// those inputs from a consistent authoritative snapshot before using results.
//
// It never creates Tasks, converts semantic edges to constraints, assigns
// durations, or authorizes scheduling. Graph evaluation does not check lag
// elapsed time, Note suitability, or overall feasibility.
func ProjectRoute(
	root objective.JournalState,
	h History,
	r Route,
	g *graph.Graph,
	input graph.AnalysisInput,
) (RouteProjection, error) {
	r, err := RestoreRoute(root, h, r.JSON())
	if err != nil {
		return RouteProjection{}, err
	}

	if g == nil {
		return RouteProjection{}, ErrInvalidRouteProjection
	}

	d, err := r.Document()
	if err != nil {
		return RouteProjection{}, err
	}

	n, err := h.Current(root)
	if err != nil {
		return RouteProjection{}, err
	}

	// Analyze the full graph, not an induced subgraph. External dependency
	// and requirement states must not disappear merely due to selection.
	analysis, err := g.Analyze(input)
	if err != nil {
		return RouteProjection{}, err
	}

	evaluations := make(
		map[id.UUID]graph.NodeEvaluation,
		len(analysis.Nodes),
	)

	for _, e := range analysis.Nodes {
		evaluations[e.TaskID] = e
	}

	result := RouteProjection{
		RouteDigest: r.Digest(),
		Source:      d.Source,
		Objective:   n.nodes[n.snapshot.Root],
	}

	visible := map[id.UUID]bool{
		n.snapshot.Root: true,
	}

	selectedTasks := make(map[id.UUID]bool)

	addWork := func(node Node) error {
		w := ProjectedWork{
			Node:        node,
			Observation: WorkUnbound,
		}

		if node.Reference != (Reference{}) {
			if node.Reference.Kind != TaskReference ||
				selectedTasks[node.Reference.ID] {
				return ErrInvalidRouteProjection
			}

			selectedTasks[node.Reference.ID] = true
			w.Observation = WorkNotObserved

			if e, ok := evaluations[node.Reference.ID]; ok {
				w.Observation = WorkObserved
				w.Evaluation = &e
			}
		}

		result.Work = append(result.Work, w)

		return nil
	}

	if d.IncludeObjectiveTask {
		if err := addWork(result.Objective); err != nil {
			return RouteProjection{}, err
		}
	}

	for _, k := range d.Selected {
		node := n.nodes[k]

		visible[k] = true

		switch node.Kind {
		case Execution, Preparation:
			if err := addWork(node); err != nil {
				return RouteProjection{}, err
			}

		default:
			result.Context = append(
				result.Context,
				node,
			)
		}
	}

	for _, l := range n.snapshot.Links {
		a := visible[l.From]
		b := visible[l.To]

		if a && b {
			result.SelectedLinks = append(
				result.SelectedLinks,
				l,
			)
		} else if a || b {
			result.BoundaryLinks = append(
				result.BoundaryLinks,
				l,
			)
		}
	}

	for _, dep := range g.Dependencies() {
		a := selectedTasks[dep.PredecessorTaskID()]
		b := selectedTasks[dep.SuccessorTaskID()]

		if a && b {
			result.InternalDependencies = append(
				result.InternalDependencies,
				dep.Snapshot(),
			)
		} else if a || b {
			result.ExternalDependencies = append(
				result.ExternalDependencies,
				dep.Snapshot(),
			)
		}
	}

	for _, k := range analysis.TopologicalOrder {
		if selectedTasks[k] {
			result.ObservedOrder = append(
				result.ObservedOrder,
				k,
			)
		}
	}

	return result, nil
}
