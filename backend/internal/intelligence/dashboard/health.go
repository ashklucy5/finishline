// Package dashboard derives advisory health and next actions from local evidence.
package dashboard

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const RulesVersion = 1
const FindingLimit = 12

type Capacity struct {
	Configured          bool
	CalendarFreeMinutes *int64
	UnreservedMinutes   *int64
}

type Finding struct {
	RuleID           string
	Priority         int
	TaskID           *id.UUID
	TaskTitle        string
	Count            int64
	DueAt            *time.Time
	EstimatedMinutes *int64
	AvailableMinutes *int64
	Explanation      string
	NextAction       string
}

type Health struct {
	ProjectID                    id.UUID
	Title                        string
	Status                       string
	State                        string
	ProjectRevision              int64
	GraphRevision                int64
	Priority                     int
	Outcomes                     readmodel.DashboardOutcomeCounts
	StartAt                      *time.Time
	TargetAt                     *time.Time
	TargetAssessment             string
	Open                         int
	Completed                    int
	Cancelled                    int
	OnHold                       int
	GraphEligible                int
	StartBlocked                 int
	FinishBlocked                int
	TimingUnverified             int
	ContainerTasks               int
	UnknownEffortTasks           int
	KnownLeafMinutes             int64
	WorkloadComplete             bool
	RemainingCriticalPathMinutes *int64
	CalendarFreeBeforeTarget     *int64
	UnreservedBeforeTarget       *int64
	NextAction                   *NextAction
	ActionState                  string
	Findings                     []Finding
	OmittedFindings              int
}

type NextAction struct {
	TaskID                    id.UUID
	Title                     string
	Instruction               string
	DirectlyBlockedDependents int
	DeadlineInfluence         *time.Time
	RemainingMinutes          *int64
}

type Report struct {
	RulesVersion          int
	Query                 readmodel.DashboardQuery
	AsOf                  time.Time
	LookbackStart         time.Time
	CapacityThrough       time.Time
	TotalProjects         int
	OmittedProjects       int
	Inbox                 int
	NonArchivedTaskCounts readmodel.DashboardTaskCounts
	ActiveFocus           *readmodel.DashboardFocus
	SharedCapacity        Capacity
	Projects              []Health
	Interpretation        []string
}

func Build(
	ctx context.Context,
	source readmodel.DashboardSource,
) (Report, error) {
	if ctx == nil || !source.CapacityThrough.After(source.AsOf) {
		return Report{}, readmodel.ErrInvalidDashboardQuery
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if source.TotalProjects < len(source.Projects) {
		return Report{}, readmodel.ErrInvalidReadModel
	}

	out := Report{
		RulesVersion:          RulesVersion,
		Query:                 source.Query,
		AsOf:                  source.AsOf,
		LookbackStart:         source.LookbackStart,
		CapacityThrough:       source.CapacityThrough,
		TotalProjects:         source.TotalProjects,
		OmittedProjects:       source.TotalProjects - len(source.Projects),
		Inbox:                 source.Inbox,
		NonArchivedTaskCounts: source.Tasks,
		ActiveFocus:           source.ActiveFocus,
		Projects:              []Health{},
		Interpretation: []string{
			"Portfolio includes non-archived planning, active and on-hold projects; selected by stored priority then UUID. Individual project detail can include closed projects.",
			"Task and capture counts are global, including tasks outside selected projects.",
			"Workload sums known leaf-task estimates only. Open parent work, unverified remaining effort and missing estimates make the total incomplete.",
			"Remaining effort comes from the latest trustworthy explicit focus review, or an untouched ready task's stored estimate. It is never inferred from elapsed time.",
			"Graph eligibility verifies stored local dependency states, not all external requirements. External predecessors and positive lag timing remain unverified.",
			"Deadline influence propagates backward through currently blocking local dependency chains. It is not an approved schedule.",
			"Calendar-free capacity is shared across projects; unreserved capacity also subtracts explicit commitments. Neither is a project allocation or a completion guarantee.",
			"Critical path is the optimistic dependency-only duration of remaining work, not a personal calendar forecast.",
			"Intervals use elapsed 24-hour lookback and horizon days; date-only deadlines end at next midnight in the project time zone.",
			"All recommendations are advisory. No AI models, automatic writes or invented productivity scores.",
		},
	}

	horizon := scheduling.Interval{
		Start: source.AsOf,
		End:   source.CapacityThrough,
	}

	var free, unreserved []scheduling.Interval

	configured := len(source.Rules) > 0
	out.SharedCapacity.Configured = configured

	if configured {
		var err error

		free, err = scheduling.FreeIntervals(
			horizon,
			source.Rules,
			source.Blocks,
		)
		if err != nil {
			return Report{}, err
		}

		unreserved = subtractReserved(free, source.Reserved)

		out.SharedCapacity.CalendarFreeMinutes = minutesBefore(
			free, horizon.End,
		)
		out.SharedCapacity.UnreservedMinutes = minutesBefore(
			unreserved, horizon.End,
		)
	}

	for _, project := range source.Projects {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}

		health, err := buildHealth(
			ctx,
			project,
			source.AsOf,
			source.CapacityThrough,
			configured,
			free,
			unreserved,
			source.ActiveFocus,
		)
		if err != nil {
			return Report{}, fmt.Errorf(
				"project %s health: %w",
				project.Project.ID,
				err,
			)
		}

		out.Projects = append(out.Projects, health)
	}

	sort.SliceStable(out.Projects, func(i, j int) bool {
		a, b := out.Projects[i], out.Projects[j]

		rank := func(state string) int {
			switch state {
			case "attention":
				return 0
			case "evidence_needed":
				return 1
			case "no_detected_risk":
				return 2
			default:
				return 3
			}
		}

		if rank(a.State) != rank(b.State) {
			return rank(a.State) < rank(b.State)
		}
		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}

		return a.ProjectID.String() < b.ProjectID.String()
	})

	return out, nil
}

func buildHealth(
	ctx context.Context,
	p readmodel.DashboardProject,
	now, horizon time.Time,
	configured bool,
	free, unreserved []scheduling.Interval,
	focus *readmodel.DashboardFocus,
) (Health, error) {
	h := Health{
		ProjectID:        p.Project.ID,
		Title:            p.Project.Title,
		Status:           p.Project.Status,
		Priority:         p.Project.Priority,
		ProjectRevision:  p.Project.Revision,
		GraphRevision:    p.GraphRevision,
		Outcomes:         p.Outcomes,
		Findings:         []Finding{},
		TargetAssessment: "not_set",
		WorkloadComplete: true,
	}

	loc, err := time.LoadLocation(p.Project.Timezone)
	if err != nil ||
		p.Project.Timezone == "Local" ||
		p.Project.Timezone == "" {
		return Health{}, readmodel.ErrInvalidReadModel
	}

	if p.Project.StartDate != nil {
		start, err := time.ParseInLocation(
			"2006-01-02",
			*p.Project.StartDate,
			loc,
		)
		if err != nil ||
			start.Format("2006-01-02 15:04:05") != *p.Project.StartDate+" 00:00:00" {
			return Health{}, readmodel.ErrInvalidReadModel
		}

		start = start.UTC()
		h.StartAt = &start

		if start.After(now) {
			free = after(free, start)
			unreserved = after(unreserved, start)
		}
	}

	if p.Project.TargetDate != nil {
		h.TargetAt, err = dateBoundary(*p.Project.TargetDate, loc)
		if err != nil {
			return Health{}, err
		}
	}

	byID := map[id.UUID]readmodel.DashboardTask{}
	durations := map[id.UUID]int64{}
	due := map[id.UUID]*time.Time{}
	nodes := []graph.Node{}

	for _, task := range p.Tasks {
		if err := ctx.Err(); err != nil {
			return Health{}, err
		}

		if _, exists := byID[task.ID]; exists {
			return Health{}, readmodel.ErrInvalidReadModel
		}

		byID[task.ID] = task

		nodes = append(nodes, graph.Node{
			ID:    task.ID,
			State: task.GraphState,
		})

		switch task.Status {
		case "completed":
			h.Completed++
			continue
		case "cancelled":
			h.Cancelled++
			continue
		case "on_hold":
			h.OnHold++
		case "ready", "in_progress":
		default:
			return Health{}, readmodel.ErrInvalidReadModel
		}

		h.Open++

		if task.DeadlineKind == "hard" {
			switch {
			case task.DueAtMillis != nil:
				at := time.UnixMilli(*task.DueAtMillis).UTC()
				due[task.ID] = &at

			case task.DueDate != nil:
				at, err := dateBoundary(*task.DueDate, loc)
				if err != nil {
					return Health{}, err
				}
				due[task.ID] = at
			}
		}

		// Exclude parent estimates to avoid double-counting child work.
		// Independent parent effort remains unverified.
		if task.HasChildren {
			h.ContainerTasks++
			h.WorkloadComplete = false
			continue
		}

		estimate := remaining(task)
		if estimate == nil {
			h.UnknownEffortTasks++
			h.WorkloadComplete = false
			continue
		}

		if *estimate < 0 ||
			h.KnownLeafMinutes > math.MaxInt64-*estimate {
			return Health{}, readmodel.ErrInvalidReadModel
		}

		h.KnownLeafMinutes += *estimate
		durations[task.ID] = *estimate
	}

	internal := []taskdomain.TaskDependency{}
	startUnverified := map[id.UUID]bool{}
	finishUnverified := map[id.UUID]bool{}

	for _, edge := range p.Dependencies {
		if _, ok := byID[edge.SuccessorTaskID]; !ok {
			return Health{}, readmodel.ErrInvalidReadModel
		}

		dependency, err := taskdomain.NewTaskDependency(
			edge.PredecessorTaskID,
			edge.SuccessorTaskID,
			taskdomain.DependencyType(edge.Type),
			edge.LagMinutes,
		)
		if err != nil {
			return Health{}, err
		}

		_, local := byID[edge.PredecessorTaskID]

		if local {
			internal = append(internal, *dependency)
		}

		if !local || edge.LagMinutes > 0 {
			switch dependency.Type() {
			case taskdomain.DependencyFinishToStart,
				taskdomain.DependencyStartToStart:
				startUnverified[edge.SuccessorTaskID] = true

			default:
				finishUnverified[edge.SuccessorTaskID] = true
			}
		}
	}

	g, err := graph.NewGraph(nodes, internal)
	if err != nil {
		return Health{}, err
	}

	analysis, err := g.Analyze(graph.AnalysisInput{})
	if err != nil {
		return Health{}, err
	}

	influence := map[id.UUID]int{}
	urgency := map[id.UUID]*time.Time{}
	eligible := map[id.UUID]bool{}

	blockingPredecessors := map[id.UUID][]id.UUID{}
	cancelledPrerequisites := map[id.UUID]int64{}

	for _, evaluation := range analysis.Nodes {
		task := byID[evaluation.TaskID]

		if !open(task) {
			continue
		}

		if !evaluation.StartPermitted || startUnverified[task.ID] {
			h.StartBlocked++
		}

		if !evaluation.FinishPermitted || finishUnverified[task.ID] {
			h.FinishBlocked++
		}

		if startUnverified[task.ID] || finishUnverified[task.ID] {
			h.TimingUnverified++
		}

		if (evaluation.ReadyToStart ||
			(evaluation.State == graph.NodeInProgress &&
				evaluation.StartPermitted)) &&
			!startUnverified[task.ID] &&
			!task.HasChildren {
			h.GraphEligible++
			eligible[task.ID] = true
		}

		blocking := append(
			evaluation.BlockingStartDependencies,
			evaluation.BlockingFinishDependencies...,
		)

		for _, dependency := range blocking {
			pred := byID[dependency.PredecessorTaskID]

			if pred.Status == "cancelled" {
				cancelledPrerequisites[task.ID]++
			}

			if open(pred) {
				influence[pred.ID]++

				blockingPredecessors[task.ID] = append(
					blockingPredecessors[task.ID],
					pred.ID,
				)
			}
		}
	}

	// Reverse topological traversal propagates urgent deadlines back
	// through entire blocking dependency chains.
	for i := len(analysis.TopologicalOrder) - 1; i >= 0; i-- {
		key := analysis.TopologicalOrder[i]

		for _, pred := range blockingPredecessors[key] {
			urgency[pred] = earlier(
				urgency[pred],
				earlier(due[key], urgency[key]),
			)
		}
	}

	add := func(
		rule string,
		priority int,
		task *readmodel.DashboardTask,
		count int64,
		deadline *time.Time,
		need, available *int64,
		explanation, action string,
	) {
		finding := Finding{
			RuleID:           rule,
			Priority:         priority,
			Count:            count,
			DueAt:            deadline,
			EstimatedMinutes: need,
			AvailableMinutes: available,
			Explanation:      explanation,
			NextAction:       action,
		}

		if task != nil {
			key := task.ID
			finding.TaskID = &key
			finding.TaskTitle = task.Title
		}

		h.Findings = append(h.Findings, finding)
	}

	closed := p.Project.Status == "completed" ||
		p.Project.Status == "cancelled"

	if !closed {
		if n := h.Outcomes.OverdueMilestones + h.Outcomes.MissedMilestones; n > 0 {
			add(
				"health.milestone_attention", 15,
				nil, int64(n), nil, nil, nil,
				"Milestones have elapsed targets or a recorded missed status.",
				"Review milestone evidence and the related unfinished work.",
			)
		}

		if n := h.Outcomes.RejectedDeliverables; n > 0 {
			add(
				"health.rejected_deliverables", 16,
				nil, int64(n), nil, nil, nil,
				"Deliverables have a recorded rejected status.",
				"Inspect their acceptance criteria and determine the required corrective work.",
			)
		}

		outstanding := h.Outcomes.OpenMilestones +
			h.Outcomes.PendingDeliverables

		if h.Open == 0 && outstanding > 0 {
			add(
				"health.outcome_verification_needed", 50,
				nil, int64(outstanding), nil, nil, nil,
				"No tasks remain open, but project outcomes still need verification.",
				"Review milestone completion and deliverable acceptance before completing the project.",
			)
		}

		if h.TargetAt != nil {
			switch {
			case h.Open == 0:
				h.TargetAssessment = "no_open_tasks"

			case !h.TargetAt.After(now):
				h.TargetAssessment = "elapsed_with_open_work"

				add(
					"health.project_target_elapsed", 10,
					nil, int64(h.Open), h.TargetAt, nil, nil,
					"The project target elapsed while tasks remain open.",
					"Review the outstanding work and explicitly revise or close the project.",
				)

			case h.TargetAt.After(horizon):
				h.TargetAssessment = "outside_capacity_horizon"

			case !configured:
				h.TargetAssessment = "availability_unknown"

			default:
				h.CalendarFreeBeforeTarget = minutesBefore(
					free, *h.TargetAt,
				)
				h.UnreservedBeforeTarget = minutesBefore(
					unreserved, *h.TargetAt,
				)

				h.TargetAssessment = "no_shortfall_detected"

				switch {
				case h.KnownLeafMinutes > *h.CalendarFreeBeforeTarget:
					h.TargetAssessment = "estimated_capacity_shortfall"
					need := h.KnownLeafMinutes

					add(
						"health.target_capacity_shortfall", 20,
						nil, int64(h.Open), h.TargetAt,
						&need, h.CalendarFreeBeforeTarget,
						"Known leaf estimates exceed all calendar-free time before the target, even before other projects compete for it.",
						"Review estimates, scope, working availability or the target date.",
					)

				case h.KnownLeafMinutes > *h.UnreservedBeforeTarget:
					h.TargetAssessment = "reservation_pressure"
					need := h.KnownLeafMinutes

					add(
						"health.target_reservation_pressure", 35,
						nil, 0, h.TargetAt,
						&need, h.UnreservedBeforeTarget,
						"Known leaf estimates exceed unreserved time, but existing commitments may cover some work.",
						"Inspect commitment allocations before adding or moving work.",
					)

				case !h.WorkloadComplete || h.TimingUnverified > 0:
					h.TargetAssessment = "evidence_incomplete"
				}
			}
		}

		if h.UnknownEffortTasks > 0 {
			add(
				"health.remaining_effort_unknown", 50,
				nil, int64(h.UnknownEffortTasks), nil, nil, nil,
				"Open leaf tasks lack a trustworthy current estimate.",
				"Confirm estimates for untouched work and explicit remaining effort for started work.",
			)
		}

		if h.ContainerTasks > 0 {
			add(
				"health.parent_effort_unresolved", 55,
				nil, int64(h.ContainerTasks), nil, nil, nil,
				"Open parent tasks may contain independent work; their estimates are excluded from the leaf total.",
				"Clarify which work belongs to children and which belongs to the parent.",
			)
		}

		if h.TimingUnverified > 0 {
			add(
				"health.prerequisite_timing_unknown", 45,
				nil, int64(h.TimingUnverified), nil, nil, nil,
				"External or positive-lag prerequisites cannot be verified from the local dependency state alone.",
				"Verify the prerequisite states and elapsed lag before starting or finishing dependent work.",
			)
		}

		if h.Open > 0 && h.GraphEligible == 0 {
			add(
				"health.no_graph_eligible_leaf", 25,
				nil, int64(h.Open), nil, nil, nil,
				"No open leaf is currently eligible under the verified start gates.",
				"Inspect blocked dependencies, held tasks or parent completion requirements.",
			)
		}

		if !configured && h.Open > 0 {
			add(
				"health.availability_unknown", 60,
				nil, 0, nil, nil, nil,
				"No active availability rules are recorded.",
				"Define working availability before judging calendar feasibility.",
			)
		}

		for _, task := range p.Tasks {
			if err := ctx.Err(); err != nil {
				return Health{}, err
			}

			if !open(task) {
				continue
			}

			deadline := due[task.ID]

			if n := cancelledPrerequisites[task.ID]; n > 0 {
				add(
					"health.cancelled_prerequisite", 25,
					&task, n, nil, nil, nil,
					"A cancelled predecessor still blocks this task.",
					"Review the dependency and revise it only after confirming the prerequisite is no longer required.",
				)
			}

			if task.FlexibleUntilMS != nil &&
				!time.UnixMilli(*task.FlexibleUntilMS).After(now) {
				boundary := time.UnixMilli(*task.FlexibleUntilMS).UTC()

				add(
					"health.flexible_boundary_elapsed", 30,
					&task, 1, &boundary, nil, nil,
					"The recorded flexible adjustment boundary elapsed with this task still open.",
					"Review the remaining work and explicitly renegotiate the boundary if needed.",
				)
			}

			if deadline != nil {
				if !deadline.After(now) {
					add(
						"health.hard_deadline_elapsed", 5,
						&task, 1, deadline, nil, nil,
						"A hard task deadline elapsed with the task still open.",
						"Review the task, actual remaining effort and blocking prerequisites.",
					)
				} else if configured && !deadline.After(horizon) {
					if n, ok := durations[task.ID]; ok {
						available := minutesBefore(free, *deadline)

						if n > *available {
							add(
								"health.task_capacity_shortfall", 15,
								&task, 1, deadline, &n, available,
								"The task estimate exceeds all calendar-free time before its hard deadline.",
								"Review scope, estimate and the deadline; inspect any prerequisite work.",
							)
						}
					}
				}
			}

			if task.OverdueCommitments > 0 {
				add(
					"health.overdue_commitments", 20,
					&task, task.OverdueCommitments, nil, nil, nil,
					"Due commitments remain unresolved.",
					"Inspect linked active focus; reconcile eligible expired commitments.",
				)
			}

			if task.Setbacks >= 2 {
				add(
					"health.repeated_setbacks", 35,
					&task, task.Setbacks, nil, nil, nil,
					"Repeated missed or postponed commitments occurred in the lookback window after the latest accountability review.",
					"Review constraints and confirm remaining effort before making another commitment.",
				)
			}

			if task.BlockedReviews >= 2 {
				add(
					"health.repeated_obstacles", 40,
					&task, task.BlockedReviews, nil, nil, nil,
					"Multiple recent session reviews reported blocked work.",
					"Inspect recorded obstacles; verify whether they still apply.",
				)
			}

			if task.UnreviewedSessions > 0 {
				add(
					"health.review_gap", 50,
					&task, task.UnreviewedSessions, nil, nil, nil,
					"Recent ended sessions have no explicit review.",
					"Record confirmed effort, outcome and remaining work.",
				)
			}
		}
	}

	// CPM is computed only for a complete known leaf workload
	// with verified internal timing.
	if h.Open > 0 &&
		h.WorkloadComplete &&
		h.TimingUnverified == 0 &&
		h.OnHold == 0 {

		remainingNodes := []graph.Node{}
		remainingEdges := []taskdomain.TaskDependency{}
		canCompute := true

		for _, task := range p.Tasks {
			if open(task) {
				remainingNodes = append(remainingNodes, graph.Node{
					ID:    task.ID,
					State: task.GraphState,
				})
			}
		}

		for _, edge := range internal {
			pred := byID[edge.PredecessorTaskID()]
			succ := byID[edge.SuccessorTaskID()]

			if open(succ) && pred.Status == "cancelled" {
				canCompute = false
			}

			if open(pred) && open(succ) {
				remainingEdges = append(remainingEdges, edge)
			}
		}

		if canCompute {
			remainingGraph, err := graph.NewGraph(
				remainingNodes,
				remainingEdges,
			)
			if err != nil {
				return Health{}, err
			}

			cpm, err := remainingGraph.AnalyzeCriticalPath(
				graph.CriticalPathInput{
					Durations: durations,
				},
			)
			if err != nil {
				return Health{}, err
			}

			n := cpm.ProjectDurationMinutes
			h.RemainingCriticalPathMinutes = &n

			earliestStart := now

			if h.StartAt != nil && h.StartAt.After(now) {
				earliestStart = *h.StartAt
			}

			if !closed &&
				h.TargetAt != nil &&
				h.TargetAt.After(now) &&
				n > int64(h.TargetAt.Sub(earliestStart)/time.Minute) {
				add(
					"health.critical_path_exceeds_target", 15,
					nil, 0, h.TargetAt, &n, nil,
					"The optimistic remaining dependency duration exceeds elapsed time before the target.",
					"Review dependency order, durations and target feasibility.",
				)
			}
		}
	}

	// Native next-action ranking:
	// 1. Respect an already active focus session.
	// 2. Own or inherited hard deadline.
	// 3. Number of directly blocked dependent tasks.
	// 4. Stored task priority.
	// 5. Stable UUID ordering.
	if !closed &&
		p.Project.Status != "on_hold" &&
		(h.StartAt == nil || !now.Before(*h.StartAt)) {

		candidates := []readmodel.DashboardTask{}

		for _, task := range p.Tasks {
			if eligible[task.ID] {
				candidates = append(candidates, task)
			}
		}

		sort.Slice(candidates, func(i, j int) bool {
			a, b := candidates[i], candidates[j]

			if focus != nil &&
				(a.ID == focus.TaskID) != (b.ID == focus.TaskID) {
				return a.ID == focus.TaskID
			}

			da := earlier(due[a.ID], urgency[a.ID])
			db := earlier(due[b.ID], urgency[b.ID])

			if da != nil && db == nil {
				return true
			}
			if da == nil && db != nil {
				return false
			}
			if da != nil && db != nil && !da.Equal(*db) {
				return da.Before(*db)
			}

			if influence[a.ID] != influence[b.ID] {
				return influence[a.ID] > influence[b.ID]
			}
			if a.Priority != b.Priority {
				return a.Priority < b.Priority
			}

			return a.ID.String() < b.ID.String()
		})

		if len(candidates) > 0 {
			task := candidates[0]

			action := "Verify current prerequisites, then start this task."

			if task.Status == "in_progress" {
				action = "Verify current prerequisites, then continue this task."
			}

			work := remaining(task)

			if work == nil {
				action = "Confirm current remaining effort and prerequisites before scheduling this task."
			}

			if work != nil && *work == 0 {
				action = "Review completion requirements; zero remaining effort is not automatic task completion."
			}

			if focus != nil {
				switch {
				case !focus.LeaseExpiresAt.After(now):
					action = "Recover the expired focus lease and review recorded effort before starting other work."

				case focus.TaskID == task.ID:
					action = "Review the active focus session; continue or close it based on actual progress."

				default:
					action = "Resolve the existing active focus session before switching to this task. " + action
				}
			}

			h.NextAction = &NextAction{
				TaskID:                    task.ID,
				Title:                     task.Title,
				Instruction:               action,
				DirectlyBlockedDependents: influence[task.ID],
				DeadlineInfluence:         earlier(due[task.ID], urgency[task.ID]),
				RemainingMinutes:          work,
			}
		}
	}

	switch {
	case closed:
		h.ActionState = "project_closed"
	case p.Project.Status == "on_hold":
		h.ActionState = "project_on_hold"
	case h.StartAt != nil && now.Before(*h.StartAt):
		h.ActionState = "before_planned_start"
	case h.NextAction != nil:
		h.ActionState = "suggestion"
	case h.Open == 0:
		h.ActionState = "no_open_tasks"
	default:
		h.ActionState = "no_verified_leaf"
	}

	sort.SliceStable(h.Findings, func(i, j int) bool {
		a, b := h.Findings[i], h.Findings[j]

		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}

		if a.DueAt != nil &&
			b.DueAt != nil &&
			!a.DueAt.Equal(*b.DueAt) {
			return a.DueAt.Before(*b.DueAt)
		}

		if (a.DueAt != nil) != (b.DueAt != nil) {
			return a.DueAt != nil
		}

		if a.RuleID != b.RuleID {
			return a.RuleID < b.RuleID
		}

		if a.TaskID == nil {
			return b.TaskID != nil
		}
		if b.TaskID == nil {
			return false
		}

		return a.TaskID.String() < b.TaskID.String()
	})

	switch {
	case closed:
		h.State = "closed"

	case p.Project.Status == "on_hold":
		h.State = "on_hold"

	case len(h.Findings) > 0 && h.Findings[0].Priority <= 40:
		h.State = "attention"

	case len(h.Findings) > 0 ||
		!h.WorkloadComplete ||
		h.TargetAssessment == "outside_capacity_horizon":
		h.State = "evidence_needed"

	default:
		h.State = "no_detected_risk"
	}

	if len(h.Findings) > FindingLimit {
		h.OmittedFindings = len(h.Findings) - FindingLimit
		h.Findings = h.Findings[:FindingLimit]
	}

	return h, nil
}

func open(task readmodel.DashboardTask) bool {
	return task.Status == "ready" ||
		task.Status == "in_progress" ||
		task.Status == "on_hold"
}

func remaining(task readmodel.DashboardTask) *int64 {
	if task.HasChildren || !open(task) {
		return nil
	}

	if task.RemainingMinutes != nil {
		return task.RemainingMinutes
	}

	if task.Status == "ready" && !task.HadExecution {
		return task.EstimateMinutes
	}

	return nil
}

func dateBoundary(
	value string,
	loc *time.Location,
) (*time.Time, error) {
	date, err := time.Parse("2006-01-02", value)
	if err != nil || date.Format("2006-01-02") != value {
		return nil, readmodel.ErrInvalidReadModel
	}

	next := date.AddDate(0, 0, 1).Format("2006-01-02")

	end, err := time.ParseInLocation("2006-01-02", next, loc)
	if err != nil ||
		end.Format("2006-01-02 15:04:05") != next+" 00:00:00" {
		return nil, readmodel.ErrInvalidReadModel
	}

	end = end.UTC()

	return &end, nil
}

func earlier(a, b *time.Time) *time.Time {
	if a == nil {
		return b
	}
	if b == nil || a.Before(*b) {
		return a
	}
	return b
}

func minutesBefore(
	intervals []scheduling.Interval,
	end time.Time,
) *int64 {
	var elapsed time.Duration

	for _, window := range intervals {
		right := window.End

		if right.After(end) {
			right = end
		}

		if window.Start.Before(right) {
			elapsed += right.Sub(window.Start)
		}
	}

	minutes := int64(elapsed / time.Minute)
	return &minutes
}

func after(
	intervals []scheduling.Interval,
	start time.Time,
) []scheduling.Interval {
	out := make([]scheduling.Interval, 0, len(intervals))

	for _, window := range intervals {
		if window.Start.Before(start) {
			window.Start = start
		}

		if window.Start.Before(window.End) {
			out = append(out, window)
		}
	}

	return out
}

func subtractReserved(
	free, reserved []scheduling.Interval,
) []scheduling.Interval {
	out := append([]scheduling.Interval(nil), free...)

	for _, busy := range reserved {
		next := make([]scheduling.Interval, 0, len(out)+1)

		for _, window := range out {
			if !window.Start.Before(busy.End) ||
				!busy.Start.Before(window.End) {
				next = append(next, window)
				continue
			}

			if window.Start.Before(busy.Start) {
				next = append(next, scheduling.Interval{
					Start: window.Start,
					End:   busy.Start,
				})
			}

			if busy.End.Before(window.End) {
				next = append(next, scheduling.Interval{
					Start: busy.End,
					End:   window.End,
				})
			}
		}

		out = next
	}

	return out
}
