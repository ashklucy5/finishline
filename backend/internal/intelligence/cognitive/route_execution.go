package cognitive

import (
	"context"
	"errors"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrNoApprovedRoute = errors.New(
		"no human-approved route",
	)

	ErrIncompleteRouteWork = errors.New(
		"route has missing or ineligible executable work",
	)

	ErrOverlappingRouteWork = errors.New(
		"route contains potentially overlapping Task effort",
	)
)

const RouteExecutionEvidenceScope = "canonical_dependencies_only"

// RouteExecution is a point-in-time canonical dependency observation,
// not a scheduling authorization. Semantic requirements and Note
// suitability have not been evaluated.
type RouteExecution struct {
	EvidenceScope    string
	Approval         RouteDecisionReceipt
	Projection       RouteProjection
	Tasks            []task.TaskSnapshot
	HierarchyOverlap bool
}

type RouteExecutionRepository interface {
	LoadRouteExecution(
		context.Context,
		id.UUID,
	) (RouteExecution, error)
}

// SelectedRouteTaskIDs extracts only bound canonical references from
// selected Nodes, not every Node visible in the cognitive network.
func SelectedRouteTaskIDs(
	root objective.JournalState,
	h History,
	r Route,
) ([]id.UUID, error) {
	r, err := RestoreRoute(root, h, r.JSON())
	if err != nil {
		return nil, err
	}

	d, err := r.Document()
	if err != nil {
		return nil, err
	}

	n, err := h.Current(root)
	if err != nil {
		return nil, err
	}

	ids := make([]id.UUID, 0, len(d.Selected)+1)

	if d.IncludeObjectiveTask {
		ids = append(ids, n.snapshot.Source.Source.TaskID)
	}

	for _, key := range d.Selected {
		node, _ := n.Node(key)

		if (node.Kind == Execution ||
			node.Kind == Preparation) &&
			node.Reference.Kind == TaskReference {
			ids = append(ids, node.Reference.ID)
		}
	}

	return ids, nil
}

func canonicalGraphState(t *task.Task) graph.NodeState {
	if t.IsArchived() || t.Type() != task.TaskTypeTask {
		return graph.NodeUnavailable
	}

	switch t.Status() {
	case task.TaskStatusReady:
		return graph.NodePending

	case task.TaskStatusInProgress:
		return graph.NodeInProgress

	case task.TaskStatusCompleted:
		return graph.NodeCompleted

	case task.TaskStatusOnHold:
		return graph.NodeOnHold

	default:
		return graph.NodeUnavailable
	}
}

// BuildRouteExecution projects the validated latest approval using
// canonical Task records obtained from one repository snapshot.
// No unpersisted requirement evidence is treated as confirmed.
func BuildRouteExecution(
	root objective.JournalState,
	h History,
	rec RouteRecord,
	tasks []*task.Task,
	deps []task.TaskDependency,
	overlap bool,
) (RouteExecution, error) {
	if rec.Receipt == nil ||
		rec.Receipt.Action != ApproveProposal ||
		rec.Receipt.ApprovalSequence < 1 ||
		rec.Superseded {
		return RouteExecution{}, ErrNoApprovedRoute
	}

	if rec.Stale {
		return RouteExecution{}, ErrStaleRoute
	}

	d, err := rec.Proposal.Document()
	if err != nil {
		return RouteExecution{}, err
	}

	if rec.Receipt.ProposalDigest != rec.Proposal.Digest() ||
		rec.Receipt.Source != d.Selection.Source ||
		rec.Receipt.BaseApprovalSequence != d.BaseApprovalSequence ||
		rec.Receipt.ApprovalSequence-1 != d.BaseApprovalSequence {
		return RouteExecution{}, ErrRouteLedgerCorrupt
	}

	r, err := rec.Proposal.Route(root, h)
	if err != nil {
		return RouteExecution{}, err
	}

	nodes := make([]graph.Node, 0, len(tasks))
	byID := make(map[id.UUID]*task.Task, len(tasks))

	for _, t := range tasks {
		if t == nil || byID[t.ID()] != nil {
			return RouteExecution{}, ErrInvalidRouteProjection
		}

		byID[t.ID()] = t

		nodes = append(nodes, graph.Node{
			ID:    t.ID(),
			State: canonicalGraphState(t),
		})
	}

	g, err := graph.NewGraph(nodes, deps)
	if err != nil {
		return RouteExecution{}, err
	}

	p, err := ProjectRoute(
		root,
		h,
		r,
		g,
		graph.AnalysisInput{},
	)
	if err != nil {
		return RouteExecution{}, err
	}

	result := RouteExecution{
		EvidenceScope:    RouteExecutionEvidenceScope,
		Approval:         *rec.Receipt,
		Projection:       p,
		HierarchyOverlap: overlap,
	}

	for _, w := range p.Work {
		if t := byID[w.Node.Reference.ID]; t != nil {
			result.Tasks = append(result.Tasks, t.Snapshot())
		}
	}

	return result, nil
}

// PreviewSlots is a conditional allocation using caller-supplied capacity.
// It does not check the real calendar, semantic gaps, Note suitability
// or changes since the snapshot was read. It must never be committed directly.
// Date-only deadlines are excluded until their authoritative timezone is known.
func (v RouteExecution) PreviewSlots(
	ctx context.Context,
	horizon scheduling.Interval,
	free []scheduling.Interval,
	focus scheduling.FocusPolicy,
) ([]scheduling.SlotDecision, error) {
	if v.EvidenceScope != RouteExecutionEvidenceScope {
		return nil, ErrInvalidRouteProjection
	}

	if len(v.Projection.Work) == 0 ||
		len(v.Tasks) != len(v.Projection.Work) {
		return nil, ErrIncompleteRouteWork
	}

	if v.HierarchyOverlap {
		return nil, ErrOverlappingRouteWork
	}

	byID := make(map[id.UUID]task.TaskSnapshot, len(v.Tasks))

	for _, s := range v.Tasks {
		if _, ok := byID[s.ID]; ok {
			return nil, ErrInvalidRouteProjection
		}

		byID[s.ID] = s
	}

	work := make([]scheduling.SlotTask, 0, len(v.Tasks))

	for _, w := range v.Projection.Work {
		if w.Node.ID == v.Projection.Objective.ID &&
			len(v.Projection.Work) > 1 {
			return nil, ErrOverlappingRouteWork
		}

		if w.Observation != WorkObserved {
			return nil, ErrIncompleteRouteWork
		}

		s, ok := byID[w.Node.Reference.ID]
		if !ok {
			return nil, ErrIncompleteRouteWork
		}

		t, err := task.ReconstituteTask(s)
		if err != nil {
			return nil, err
		}

		if t.IsArchived() || t.Type() != task.TaskTypeTask {
			return nil, ErrIncompleteRouteWork
		}

		item := scheduling.SlotTask{
			Candidate: scheduling.PriorityCandidate{
				Task: t,
			},
			Estimate: t.Estimate(),
		}

		switch t.Status() {
		case task.TaskStatusCompleted:
			item.Exclusion = "task_completed"

		case task.TaskStatusCancelled:
			item.Exclusion = "task_cancelled"

		case task.TaskStatusOnHold:
			item.Exclusion = "task_on_hold"

		case task.TaskStatusInProgress:
			item.Exclusion = "remaining_effort_unknown"
		}

		if item.Exclusion == "" {
			if d := t.Deadline(); d != nil {
				switch {
				case d.FlexibleUntil != nil:
					item.Deadline = d.FlexibleUntil

				case d.DueAt != nil:
					item.Deadline = d.DueAt

				default:
					item.Exclusion = "date_deadline_timezone_unverified"
				}
			}
		}

		work = append(work, item)
	}

	deps := make(
		[]task.TaskDependency,
		0,
		len(v.Projection.InternalDependencies)+
			len(v.Projection.ExternalDependencies),
	)

	for _, group := range [][]task.TaskDependencySnapshot{
		v.Projection.InternalDependencies,
		v.Projection.ExternalDependencies,
	} {
		for _, s := range group {
			d, err := task.ReconstituteTaskDependency(s)
			if err != nil {
				return nil, err
			}

			deps = append(deps, *d)
		}
	}

	return scheduling.PlanSlotsWithPolicy(
		ctx,
		horizon,
		free,
		work,
		deps,
		focus,
	)
}
