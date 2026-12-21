package app

import (
	"context"
	"errors"
	"fmt"
	"sort"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// NextActionSignals carries contextual evidence already known to the caller.
// A nil field remains unknown in the scorer's explanation.
type NextActionSignals struct {
	Importance    *scheduling.LevelEvidence
	Urgency       *scheduling.LevelEvidence
	DeadlineSlack *scheduling.SlackEvidence
	DelayRisk     *scheduling.LevelEvidence
	EnergyFit     *scheduling.FitEvidence
	ContextFit    *scheduling.FitEvidence
}

type NextActionOptions struct {
	Readiness graph.AnalysisInput
	Signals   map[id.UUID]NextActionSignals
}

type NextActionExclusion struct {
	TaskID id.UUID  `json:"task_id"`
	Title  string   `json:"title"`
	Codes  []string `json:"codes"`
}

type SuggestedAction struct {
	FirstStep     *FirstStepTip `json:"first_step,omitempty"`
	TaskID        id.UUID       `json:"task_id"`
	Title         string        `json:"title"`
	Instruction   string        `json:"instruction"`
	CriterionID   *id.UUID      `json:"criterion_id,omitempty"`
	Reasons       []string      `json:"reasons"`
	FinishPending bool          `json:"finish_pending"`
}

type ProjectNextAction struct {
	ProjectID     id.UUID                 `json:"project_id"`
	GraphRevision int64                   `json:"graph_revision"`
	Suggestion    *SuggestedAction        `json:"suggestion,omitempty"`
	Ranked        []scheduling.RankedTask `json:"ranked"`
	Excluded      []NextActionExclusion   `json:"excluded"`
}

// SuggestProjectNextAction evaluates current Project work and returns advice.
// Requirement sets and external facts, when applicable, enter through Readiness.
func (a *Application) SuggestProjectNextAction(
	ctx context.Context,
	projectID id.UUID,
	options NextActionOptions,
) (*ProjectNextAction, error) {
	snapshot, err := a.LoadProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if a.Tasks() == nil || a.TaskRelationships() == nil || a.TaskDefinitionOfDone() == nil {
		return nil, errors.New("next-action suggestion requires Task, relationship, and definition services")
	}

	analysis, err := snapshot.Graph.Analyze(options.Readiness)
	if err != nil {
		return nil, fmt.Errorf("evaluate next-action prerequisites: %w", err)
	}

	nodes := make(map[id.UUID]graphreadmodel.TaskNode, len(snapshot.Tasks))
	for _, node := range snapshot.Tasks {
		nodes[node.ID] = node
	}

	result := &ProjectNextAction{
		ProjectID:     projectID,
		GraphRevision: snapshot.GraphRevision,
		Excluded:      make([]NextActionExclusion, 0),
	}
	evaluations := make(map[id.UUID]graph.NodeEvaluation, len(analysis.Nodes))
	candidates := make([]scheduling.PriorityCandidate, 0, len(analysis.Nodes))

	for _, evaluation := range analysis.Nodes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		node, exists := nodes[evaluation.TaskID]
		if !exists {
			return nil, graphreadmodel.ErrInvalidReadModel
		}
		evaluations[node.ID] = evaluation

		if codes := nextActionExclusionCodes(evaluation); len(codes) > 0 {
			result.Excluded = append(result.Excluded, NextActionExclusion{
				TaskID: node.ID, Title: node.Title, Codes: codes,
			})
			continue
		}

		task, err := a.Tasks().GetTask(ctx, node.ID)
		if err != nil {
			return nil, err
		}
		if task == nil || task.ID() != node.ID || task.IsArchived() ||
			task.Revision() != node.Revision || string(task.Status()) != node.Status {
			return nil, graphreadmodel.ErrGraphRevisionChanged
		}

		if evaluation.ReadyToStart {
			dependencies, err := a.TaskRelationships().ListTaskDependencies(ctx, node.ID)
			if err != nil {
				return nil, err
			}
			code := unresolvedStartTiming(node.ID, dependencies, nodes)
			if code != "" {
				result.Excluded = append(result.Excluded, NextActionExclusion{
					TaskID: node.ID, Title: node.Title, Codes: []string{code},
				})
				continue
			}
		}

		links, err := a.TaskRelationships().ListTaskGoals(ctx, node.ID)
		if err != nil {
			return nil, err
		}
		signals := options.Signals[node.ID]
		candidate := scheduling.PriorityCandidate{
			Task:          task,
			Importance:    signals.Importance,
			Urgency:       signals.Urgency,
			DeadlineSlack: signals.DeadlineSlack,
			DelayRisk:     signals.DelayRisk,
			EnergyFit:     signals.EnergyFit,
			ContextFit:    signals.ContextFit,
		}
		if len(links) > 0 {
			candidate.GoalContribution = &scheduling.LevelEvidence{
				Level:    1,
				Evidence: fmt.Sprintf("This Task has %d direct Goal link(s).", len(links)),
			}
		}
		candidates = append(candidates, candidate)
	}

	result.Ranked, err = scheduling.RankEligibleTasks(candidates)
	if err != nil {
		return nil, err
	}
	if len(result.Ranked) > 0 {
		best := result.Ranked[0]
		items, err := a.TaskDefinitionOfDone().ListItems(ctx, best.TaskID)
		if err != nil {
			return nil, err
		}
		result.Suggestion = describeNextAction(
			nodes[best.TaskID], evaluations[best.TaskID], best, items,
		)
	}

	// A dependency or Task may have changed during the individual reads.
	latest, err := a.LoadProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if latest.GraphRevision != snapshot.GraphRevision {
		return nil, graphreadmodel.ErrGraphRevisionChanged
	}
	return result, nil
}

func nextActionExclusionCodes(e graph.NodeEvaluation) []string {
	switch e.State {
	case graph.NodePending:
		if e.ReadyToStart {
			return nil
		}
	case graph.NodeInProgress:
		if e.StartPermitted {
			return nil
		}
	case graph.NodeCompleted:
		return []string{"task_completed"}
	}

	if len(e.ReasonCodes) > 0 {
		return append([]string(nil), e.ReasonCodes...)
	}
	return []string{"task_not_ready"}
}

func unresolvedStartTiming(
	taskID id.UUID,
	dependencies []*taskdomain.TaskDependency,
	nodes map[id.UUID]graphreadmodel.TaskNode,
) string {
	positiveLag := false
	for _, dependency := range dependencies {
		if dependency == nil || dependency.SuccessorTaskID() != taskID {
			continue
		}
		switch dependency.Type() {
		case taskdomain.DependencyFinishToStart, taskdomain.DependencyStartToStart:
			if _, inProject := nodes[dependency.PredecessorTaskID()]; !inProject {
				return "external_start_prerequisite_unverified"
			}
			if dependency.LagMinutes() > 0 {
				positiveLag = true
			}
		}
	}
	if positiveLag {
		return "start_lag_timing_unverified"
	}
	return ""
}

func describeNextAction(
	node graphreadmodel.TaskNode,
	evaluation graph.NodeEvaluation,
	ranked scheduling.RankedTask,
	items []*taskdomain.DefinitionOfDoneItem,
) *SuggestedAction {
	verb := "Start"
	if evaluation.State == graph.NodeInProgress {
		verb = "Continue"
	}
	action := &SuggestedAction{
		TaskID:        node.ID,
		Title:         node.Title,
		Instruction:   fmt.Sprintf("%s %q.", verb, node.Title),
		FinishPending: !evaluation.FinishPermitted,
		Reasons:       make([]string, 0, 2),
	}

	// Pick the first open required criterion in the user's defined order.
	// Stable ID order resolves equal positions.
	var first *taskdomain.DefinitionOfDoneItem
	for _, item := range items {
		if item == nil || item.TaskID() != node.ID ||
			!item.Required() || item.Status() != taskdomain.DefinitionItemOpen {
			continue
		}
		if first == nil || item.Position() < first.Position() ||
			(item.Position() == first.Position() && item.ID().String() < first.ID().String()) {
			first = item
		}
	}
	if first != nil {
		criterionID := first.ID()
		action.CriterionID = &criterionID
		action.Instruction += fmt.Sprintf(" Work toward %q.", first.Title())
	}

	reasons := append([]scheduling.PriorityReason(nil), ranked.Reasons...)
	sort.SliceStable(reasons, func(i, j int) bool {
		return reasons[i].Points > reasons[j].Points
	})
	for _, reason := range reasons {
		if reason.Known && reason.Points > 0 {
			action.Reasons = append(action.Reasons, reason.Evidence)
			if len(action.Reasons) == 2 {
				break
			}
		}
	}

	if len(action.Reasons) == 0 {
		action.Reasons = append(action.Reasons,
			fmt.Sprintf("Eligible work, ranked using stored priority P%d and the stable Task order.", ranked.TaskPriority))
	}
	attachFirstStep(action, evaluation.State, len(items))
	return action
}
