// Package memory builds explainable local guidance from canonical facts.
package memory

import (
	"context"
	"sort"

	"github.com/ashklucy5/finishline/backend/internal/features/search/domain"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const RulesVersion = 2

type EvidenceRef struct {
	Kind     string
	ID       id.UUID
	Revision int64
}

type Advice struct {
	RuleID                  string
	Priority                int
	Explanation, NextAction string
	Evidence                []EvidenceRef
}

type Report struct {
	RulesVersion     int
	Context          domain.ContextSnapshot
	StartGate        string
	FinishGate       string
	NoLexicalMatches bool
	Advice           []Advice
	Interpretation   []string
}

func Build(
	ctx context.Context,
	s domain.ContextSnapshot,
) (Report, error) {
	if ctx == nil || (s.Project == nil && s.Task == nil) {
		return Report{}, domain.ErrInvalidContext
	}

	if err := ctx.Err(); err != nil {
		return Report{}, err
	}

	out := Report{
		RulesVersion: RulesVersion,
		Context:      s,
		StartGate:    "not_applicable",
		FinishGate:   "not_applicable",
		NoLexicalMatches: s.Query.Text != "" &&
			len(s.Matches.Items) == 0 &&
			len(s.DocumentMatches.Items) == 0,
		Advice: []Advice{},
		Interpretation: []string{
			"Memory uses canonical current project/task membership; archived records and other projects' content are excluded.",
			"Task-focused project memory includes direct notes, related notes and other notes within the same project. Standalone task memory is isolated.",
			"Search matches are lexical evidence, not semantic answers or proof that a record is relevant to the intended question. More negative weighted BM25 values rank first.",
			"Recent memory and matching results are bounded. Excerpts are not substitutes for the complete source record.",
			"Linked goals and deliverables are explicit associations, not inferred causal relationships.",
			"Document matches use previously authenticated extracted text tied to current canonical metadata, not direct decryption during search. Document coverage exposes unprocessed, stale and non-searchable sources.",
			"Latest recorded execution feedback may be stale; remaining effort is the value recorded at review time, not a new estimate.",
			"Local dependency gates do not verify all requirements, other tasks' active sessions or elapsed lag. Guidance never starts, completes or changes work.",
		},
	}

	add := func(
		rule string,
		priority int,
		explanation, action string,
		refs ...EvidenceRef,
	) {
		out.Advice = append(out.Advice, Advice{
			RuleID:      rule,
			Priority:    priority,
			Explanation: explanation,
			NextAction:  action,
			Evidence:    refs,
		})
	}

	executable := true

	if s.Project != nil {
		switch s.Project.Status {
		case "on_hold", "completed", "cancelled":
			executable = false

			add(
				"memory.project_not_executable",
				5,
				"The project is held or closed.",
				"Review the project state before resuming execution.",
				EvidenceRef{
					Kind:     "project",
					ID:       s.Project.ID,
					Revision: s.Project.Revision,
				},
			)
		}
	}

	if s.Task != nil {
		taskRef := EvidenceRef{
			Kind:     "task",
			ID:       s.Task.ID,
			Revision: s.Task.Revision,
		}

		switch s.Task.Status {
		case "ready", "in_progress":
		default:
			executable = false

			add(
				"memory.task_not_executable",
				5,
				"The task is held or closed.",
				"Review the task's current state; do not start it automatically.",
				taskRef,
			)
		}

		var startRefs, finishRefs []EvidenceRef
		var err error

		out.StartGate,
			out.FinishGate,
			startRefs,
			finishRefs,
			err = dependencyGates(s)

		if err != nil {
			return Report{}, err
		}

		if out.StartGate != "local_gate_clear" {
			executable = false

			add(
				"memory.start_prerequisites",
				10,
				"The local start gate is blocked or not fully verified; dependency details may be truncated.",
				"Resolve or verify the recorded prerequisites and lag timing before starting work.",
				append([]EvidenceRef{taskRef}, startRefs...)...,
			)
		}

		if out.FinishGate != "local_gate_clear" {
			add(
				"memory.finish_prerequisites",
				15,
				"The local finish gate is blocked or not fully verified; dependency details may be truncated.",
				"Verify finish prerequisites before treating the task as complete.",
				append([]EvidenceRef{taskRef}, finishRefs...)...,
			)
		}

		if f := s.LatestFocus; f != nil {
			focusRef := EvidenceRef{
				Kind:     "focus_session",
				ID:       f.ID,
				Revision: f.Revision,
			}

			switch {
			case f.StartTimeAmbiguous:
				executable = false

				add(
					"memory.focus_order_ambiguous",
					12,
					"Multiple sessions share the latest recorded start time.",
					"Review the relevant sessions; do not infer the latest effort from their order.",
					focusRef,
				)

			case f.EndedAt == nil:
				executable = false

				add(
					"memory.active_focus",
					8,
					"This task still has an active recorded focus session.",
					"Review, continue or close the existing session before creating another.",
					focusRef,
				)

			case f.Review == nil:
				executable = false

				add(
					"memory.unreviewed_focus",
					20,
					"The latest ended session has no explicit review.",
					"Record actual progress, obstacles and remaining effort before planning more work.",
					focusRef,
				)

			default:
				reviewRef := EvidenceRef{
					Kind:     "focus_session_review",
					ID:       f.ID,
					Revision: f.Review.Version,
				}

				if f.Review.Outcome == "blocked" {
					executable = false

					add(
						"memory.last_reported_obstacle",
						22,
						"The latest reviewed session reported blocked work; current blockage is not established.",
						"Read the recorded obstacles and verify whether they still apply.",
						reviewRef,
					)
				}

				if f.Review.NextAction != "" {
					add(
						"memory.user_recorded_next_action",
						35,
						"A next action was explicitly recorded in the latest session review.",
						"Review the recorded next action and decide if it is still appropriate.",
						reviewRef,
					)
				}
			}
		}

		if c := s.LatestCommitment; c != nil &&
			c.Status == "committed" &&
			!c.End.After(s.AsOf) {

			executable = false

			add(
				"memory.unresolved_commitment",
				18,
				"The latest commitment's window elapsed without a recorded resolution.",
				"Inspect its status and any linked focus; reconcile only when eligible.",
				EvidenceRef{
					Kind:     "commitment",
					ID:       c.ID,
					Revision: c.Revision,
				},
			)
		}

		if a := s.LatestAccountability; a != nil &&
			a.NextAction != "" {

			add(
				"memory.accountability_next_action",
				36,
				"An accountability review contains a recorded next action.",
				"Check the review's reason and its next action before changing the plan.",
				EvidenceRef{
					Kind: "accountability_review",
					ID:   a.ID,
				},
			)
		}

		if s.OpenRequiredCriteria > 0 {
			for _, c := range s.Criteria {
				if !c.Required || c.Status != "open" {
					continue
				}

				action := "Review the open required criterion before considering the task complete."

				if executable {
					action = "Verify current prerequisites and focus state, then work toward this required criterion."
				}

				add(
					"memory.open_required_criterion",
					30,
					"The task has an explicitly required completion criterion that remains open.",
					action,
					taskRef,
					EvidenceRef{
						Kind:     "definition_item",
						ID:       c.ID,
						Revision: c.Revision,
					},
				)

				break
			}
		}

		if executable &&
			s.Task.Status == "ready" &&
			s.OpenRequiredCriteria == 0 {

			add(
				"memory.review_before_start",
				40,
				"No direct local start blocker or unreviewed latest session was detected in this bounded snapshot.",
				"Review current requirements, calendar and active focus before choosing to start this task.",
				taskRef,
			)
		}
	}

	for _, d := range s.Deliverables {
		if d.Status == "rejected" {
			add(
				"memory.rejected_deliverable",
				24,
				"A linked or project deliverable has a recorded rejected status.",
				"Read the acceptance criteria and identify corrective work.",
				EvidenceRef{
					Kind:     "deliverable",
					ID:       d.ID,
					Revision: d.Revision,
				},
			)

			break
		}
	}

	for _, g := range s.Goals {
		if g.SuccessCriteria != "" &&
			(g.Status == "active" || g.Status == "draft") {

			add(
				"memory.goal_alignment",
				50,
				"An explicitly linked goal has recorded success criteria.",
				"Compare the planned work with the goal's recorded intended outcome and success criteria.",
				EvidenceRef{
					Kind:     "goal",
					ID:       g.ID,
					Revision: g.Revision,
				},
			)

			break
		}
	}

	for _, m := range s.Matches.Items {
		if m.Kind == "project_decision" {
			add(
				"memory.matched_decision",
				28,
				"A recorded project decision lexically matches the supplied search terms.",
				"Read the decision and rationale in the source before making a related change.",
				EvidenceRef{
					Kind:     m.Kind,
					ID:       m.ID,
					Revision: m.Revision,
				},
			)

			break
		}
	}

	if len(s.DocumentMatches.Items) > 0 {
		m := s.DocumentMatches.Items[0]

		add(
			"memory.matched_document",
			29,
			"A current indexed document passage lexically matches the supplied search terms.",
			"Review the document passage and its source revision before using it as a requirement or decision.",
			EvidenceRef{
				Kind:     "document",
				ID:       m.AttachmentID,
				Revision: m.DocumentRevision,
			},
		)
	}

	if s.DocumentCoverage.Unprocessed+s.DocumentCoverage.Stale > 0 {
		add(
			"memory.document_index_pending",
			48,
			"Some active attachments have no current extraction for this scope.",
			"Index pending documents to make their supported text searchable.",
		)
	}

	if s.DocumentCoverage.Failed > 0 {
		add(
			"memory.document_index_failed",
			49,
			"One or more current document processing attempts failed.",
			"Inspect the document status and retry after resolving the recorded read or integrity problem.",
		)
	}

	if out.NoLexicalMatches {
		add(
			"memory.no_lexical_match",
			60,
			"No indexed current note or decision within the selected scope matched the search terms.",
			"Try a different phrase or inspect recent memory. Absence of matches is not evidence that a decision never existed.",
		)
	}

	sort.SliceStable(out.Advice, func(i, j int) bool {
		a, b := out.Advice[i], out.Advice[j]

		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}

		return a.RuleID < b.RuleID
	})

	return out, nil
}

// Reuse the existing graph engine for local dependency evaluation.
// Missing scope, truncated edges and positive lag remain unverified.
func dependencyGates(
	s domain.ContextSnapshot,
) (string, string, []EvidenceRef, []EvidenceRef, error) {
	state, err := nodeState(s.Task.Status)
	if err != nil {
		return "", "", nil, nil, err
	}

	nodes := []graph.Node{
		{
			ID:    s.Task.ID,
			State: state,
		},
	}

	edges := []taskdomain.TaskDependency{}

	unknownStart := s.DependenciesTruncated
	unknownFinish := s.DependenciesTruncated

	startRefs := []EvidenceRef{}
	finishRefs := []EvidenceRef{}

	versions := map[id.UUID]int64{}

	appendRef := func(refs []EvidenceRef, key id.UUID) []EvidenceRef {
		for _, ref := range refs {
			if ref.ID == key {
				return refs
			}
		}

		return append(refs, EvidenceRef{
			Kind:     "dependency_predecessor",
			ID:       key,
			Revision: versions[key],
		})
	}

	for _, d := range s.Dependencies {
		dep, err := taskdomain.NewTaskDependency(
			d.PredecessorID,
			s.Task.ID,
			taskdomain.DependencyType(d.Type),
			d.LagMinutes,
		)
		if err != nil {
			return "", "", nil, nil, err
		}

		versions[d.PredecessorID] = d.Revision

		if !d.InScope || d.LagMinutes > 0 {
			switch dep.Type() {
			case taskdomain.DependencyFinishToStart,
				taskdomain.DependencyStartToStart:

				unknownStart = true
				startRefs = appendRef(startRefs, d.PredecessorID)

			default:
				unknownFinish = true
				finishRefs = appendRef(finishRefs, d.PredecessorID)
			}
		}

		if !d.InScope {
			continue
		}

		predState, err := nodeState(d.Status)
		if err != nil {
			return "", "", nil, nil, err
		}

		nodes = append(nodes, graph.Node{
			ID:    d.PredecessorID,
			State: predState,
		})

		edges = append(edges, *dep)
	}

	g, err := graph.NewGraph(nodes, edges)
	if err != nil {
		return "", "", nil, nil, err
	}

	analysis, err := g.Analyze(graph.AnalysisInput{})
	if err != nil {
		return "", "", nil, nil, err
	}

	for _, e := range analysis.Nodes {
		if e.TaskID != s.Task.ID {
			continue
		}

		start := "local_gate_clear"
		finish := "local_gate_clear"

		if unknownStart {
			start = "unverified"
		}
		if unknownFinish {
			finish = "unverified"
		}
		if !e.DependencyStartPermitted {
			start = "blocked"
		}
		if !e.FinishPermitted {
			finish = "blocked"
		}

		for _, b := range e.BlockingStartDependencies {
			startRefs = appendRef(startRefs, b.PredecessorTaskID)
		}

		for _, b := range e.BlockingFinishDependencies {
			finishRefs = appendRef(finishRefs, b.PredecessorTaskID)
		}

		return start, finish, startRefs, finishRefs, nil
	}

	return "", "", nil, nil, domain.ErrInvalidContext
}

func nodeState(status string) (graph.NodeState, error) {
	switch status {
	case "ready":
		return graph.NodePending, nil
	case "in_progress":
		return graph.NodeInProgress, nil
	case "on_hold":
		return graph.NodeOnHold, nil
	case "completed":
		return graph.NodeCompleted, nil
	case "cancelled":
		return graph.NodeUnavailable, nil
	default:
		return "", domain.ErrInvalidContext
	}
}
