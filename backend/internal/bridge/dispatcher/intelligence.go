package dispatcher

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/features/search"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/intake"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals/approval"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

type object = map[string]any

type captureAnalysisInput struct {
	ID       string `json:"id"`
	TimeZone string `json:"timezone"`
}

type captureReviewInput struct {
	captureAnalysisInput
	Input intake.ReviewInput `json:"input"`
}

type captureApprovalInput struct {
	captureReviewInput
	ProposalID string `json:"proposal_id"`
	Revision   int64  `json:"revision"`
	Digest     string `json:"digest"`
	Confirmed  bool   `json:"confirmed"`
}

type projectIntelligenceInput struct {
	ProjectID string `json:"project_id"`
}

type dashboardInput struct {
	ProjectID    *string `json:"project_id"`
	Limit        int     `json:"limit"`
	HorizonDays  int     `json:"horizon_days"`
	LookbackDays int     `json:"lookback_days"`
}

type searchInput struct {
	Text       string `json:"text"`
	EntityType string `json:"entity_type"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

type duplicateInput struct {
	Text            string `json:"text"`
	Limit           int    `json:"limit"`
	IncludeProjects bool   `json:"include_projects"`
}

type slotInput struct {
	ProjectID           string    `json:"project_id"`
	TimeZone            string    `json:"timezone"`
	Start               time.Time `json:"start"`
	End                 time.Time `json:"end"`
	MaxFocusMinutes     int       `json:"max_focus_minutes"`
	BufferBeforeMinutes int       `json:"buffer_before_minutes"`
	BreakAfterMinutes   int       `json:"break_after_minutes"`
}

func validTimeZone(value string) bool {
	if value == "" ||
		value == "Local" ||
		len(value) > 100 ||
		strings.TrimSpace(value) != value {
		return false
	}

	_, err := time.LoadLocation(value)

	return err == nil
}

func intervalOutput(value *scheduling.Interval) any {
	if value == nil {
		return nil
	}

	return object{
		"start": value.Start,
		"end":   value.End,
	}
}

func registerIntelligence(
	handlers map[string]Handler,
	a *app.Application,
) {
	handlers["capture.analyze"] = typed(
		func(ctx context.Context, input captureAnalysisInput) (app.CaptureIntelligenceReport, error) {
			key, err := parseID(input.ID)

			if err != nil || !validTimeZone(input.TimeZone) {
				return app.CaptureIntelligenceReport{},
					errInvalidArgument
			}

			return a.AnalyzeCapture(
				ctx,
				key,
				input.TimeZone,
			)
		},
	)

	handlers["capture.review"] = typed(
		func(ctx context.Context, input captureReviewInput) (object, error) {
			key, err := parseID(input.ID)

			if err != nil || !validTimeZone(input.TimeZone) {
				return nil, errInvalidArgument
			}

			report, err := a.ReviewCapture(
				ctx,
				key,
				input.TimeZone,
				input.Input,
			)

			if err != nil {
				return nil, err
			}

			var schedule any

			if report.Schedule != nil {
				s := report.Schedule

				placements := make(
					[]object,
					0,
					len(s.Placements),
				)

				for _, p := range s.Placements {
					placements = append(
						placements,
						object{
							"task_id":     p.TaskID,
							"title":       p.Title,
							"reason":      p.Reason,
							"block":       intervalOutput(p.Block),
							"preparation": intervalOutput(p.Preparation),
							"recovery":    intervalOutput(p.Recovery),
						},
					)
				}

				schedule = object{
					"read_only":            s.ReadOnly,
					"state":                s.State,
					"review_digest":        s.ReviewDigest,
					"as_of":                s.AsOf,
					"through":              s.Through,
					"complete_horizon":     s.CompleteHorizon,
					"capacity":             s.Capacity,
					"placed_tasks":         s.PlacedTasks,
					"unplaced_tasks":       s.UnplacedTasks,
					"candidate_completion": s.CandidateCompletion,
					"placements":           placements,
					"forecasts":            s.Forecasts,
					"recommendations":      s.Recommendations,
				}
			}

			return object{
				"plan":                 report.Plan,
				"capacity_state":       report.CapacityState,
				"schedule":             schedule,
				"estimate_suggestions": report.EstimateSuggestions,
				"estimate_evidence_at": report.EstimateEvidenceAt,
			}, nil
		},
	)

	handlers["capture.approve"] = typed(
		func(ctx context.Context, input captureApprovalInput) (approval.CommitResult, error) {
			var zero approval.CommitResult

			if !input.Confirmed {
				return zero, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			captureID, err := parseID(input.ID)
			if err != nil {
				return zero, err
			}

			proposalID, err := parseID(input.ProposalID)
			if err != nil {
				return zero, err
			}

			command, err := approval.NormalizeCaptureApprovalCommand(
				approval.CaptureApprovalCommand{
					CaptureID:        captureID,
					ProposalID:       proposalID,
					ExpectedRevision: input.Revision,
					ReviewDigest:     input.Digest,
					TimeZone:         input.TimeZone,
					Input:            input.Input,
					Actor:            "local_user",
					OccurredAt:       time.Now().UTC(),
					Confirmed:        input.Confirmed,
				},
			)

			if err != nil {
				return zero, err
			}

			return a.ApproveCaptureReview(ctx, command)
		},
	)

	handlers["project.next_action"] = typed(
		func(ctx context.Context, input projectIntelligenceInput) (object, error) {
			key, err := parseID(input.ProjectID)
			if err != nil {
				return nil, err
			}

			report, err := a.SuggestProjectNextAction(
				ctx,
				key,
				app.NextActionOptions{},
			)

			if err != nil {
				return nil, err
			}

			ranked := make(
				[]object,
				0,
				len(report.Ranked),
			)

			for _, r := range report.Ranked {
				ranked = append(ranked, object{
					"task_id":        r.TaskID.String(),
					"task_priority":  r.TaskPriority,
					"policy_version": r.PolicyVersion,
					"score":          r.Score,
					"reasons":        r.Reasons,
				})
			}

			excluded := make(
				[]object,
				0,
				len(report.Excluded),
			)

			for _, r := range report.Excluded {
				excluded = append(excluded, object{
					"task_id": r.TaskID.String(),
					"title":   r.Title,
					"codes":   r.Codes,
				})
			}

			var suggestion any

			if report.Suggestion != nil {
				s := report.Suggestion

				suggestion = object{
					"task_id":        s.TaskID.String(),
					"title":          s.Title,
					"instruction":    s.Instruction,
					"criterion_id":   stringID(s.CriterionID),
					"reasons":        s.Reasons,
					"finish_pending": s.FinishPending,
					"first_step":     s.FirstStep,
				}
			}

			return object{
				"project_id":     report.ProjectID.String(),
				"graph_revision": report.GraphRevision,
				"suggestion":     suggestion,
				"ranked":         ranked,
				"excluded":       excluded,
				"read_only":      true,
			}, nil
		},
	)

	handlers["graph.get"] = typed(
		func(ctx context.Context, input projectIntelligenceInput) (object, error) {
			key, err := parseID(input.ProjectID)
			if err != nil {
				return nil, err
			}

			report, err := a.LoadProjectGraph(ctx, key)
			if err != nil {
				return nil, err
			}

			project := report.Project

			milestones := make(
				[]object,
				0,
				len(report.Milestones),
			)

			for _, m := range report.Milestones {
				milestones = append(milestones, object{
					"id":           m.ID.String(),
					"title":        m.Title,
					"description":  m.Description,
					"target_at_ms": m.TargetAtMS,
					"sequence":     m.Sequence,
					"status":       m.Status,
					"revision":     m.Revision,
				})
			}

			tasks := make(
				[]object,
				0,
				len(report.Tasks),
			)

			for _, t := range report.Tasks {
				tasks = append(tasks, object{
					"id":                   t.ID.String(),
					"title":                t.Title,
					"description":          t.Description,
					"status":               t.Status,
					"graph_state":          t.GraphState,
					"task_type":            t.TaskType,
					"priority":             t.Priority,
					"milestone_id":         stringID(t.MilestoneID),
					"parent_task_id":       stringID(t.ParentTaskID),
					"estimate_minutes":     t.EstimateMinutes,
					"estimate_min_minutes": t.EstimateMinMinutes,
					"estimate_max_minutes": t.EstimateMaxMinutes,
					"deadline_kind":        t.DeadlineKind,
					"due_at_ms":            t.DueAtMillis,
					"due_date":             t.DueDate,
					"flexible_until_ms":    t.FlexibleUntilMS,
					"revision":             t.Revision,
				})
			}

			dependencies := make(
				[]object,
				0,
				len(report.Dependencies),
			)

			for _, d := range report.Dependencies {
				dependencies = append(dependencies, object{
					"predecessor_task_id": d.PredecessorTaskID.String(),
					"successor_task_id":   d.SuccessorTaskID.String(),
					"type":                d.Type,
					"lag_minutes":         d.LagMinutes,
				})
			}

			hierarchy := make(
				[]object,
				0,
				len(report.Hierarchy),
			)

			for _, h := range report.Hierarchy {
				hierarchy = append(hierarchy, object{
					"parent_task_id": h.ParentTaskID.String(),
					"child_task_id":  h.ChildTaskID.String(),
				})
			}

			return object{
				"read_model_version": report.ReadModelVersion,
				"project_id":         report.ProjectID.String(),
				"graph_revision":     report.GraphRevision,
				"loaded_at":          report.LoadedAt,
				"project": object{
					"id":          project.ID.String(),
					"title":       project.Title,
					"description": project.Description,
					"status":      project.Status,
					"priority":    project.Priority,
					"start_date":  project.StartDate,
					"target_date": project.TargetDate,
					"timezone":    project.Timezone,
					"revision":    project.Revision,
				},
				"milestones":   milestones,
				"tasks":        tasks,
				"dependencies": dependencies,
				"hierarchy":    hierarchy,
			}, nil
		},
	)

	handlers["dashboard.get"] = typed(
		func(ctx context.Context, input dashboardInput) (object, error) {
			key, err := optionalID(input.ProjectID)
			if err != nil {
				return nil, err
			}

			if input.Limit < 0 ||
				input.Limit > 50 ||
				input.HorizonDays < 0 ||
				input.HorizonDays > 30 ||
				input.LookbackDays < 0 ||
				input.LookbackDays > 90 {
				return nil, errInvalidArgument
			}

			report, err := a.Dashboard(
				ctx,
				readmodel.DashboardQuery{
					ProjectID:    key,
					Limit:        input.Limit,
					HorizonDays:  input.HorizonDays,
					LookbackDays: input.LookbackDays,
				},
			)

			if err != nil {
				return nil, err
			}

			projects := make(
				[]object,
				0,
				len(report.Projects),
			)

			for _, p := range report.Projects {
				findings := make(
					[]object,
					0,
					len(p.Findings),
				)

				for _, f := range p.Findings {
					findings = append(findings, object{
						"rule_id":           f.RuleID,
						"priority":          f.Priority,
						"task_id":           stringID(f.TaskID),
						"task_title":        f.TaskTitle,
						"count":             f.Count,
						"due_at":            f.DueAt,
						"estimated_minutes": f.EstimatedMinutes,
						"available_minutes": f.AvailableMinutes,
						"explanation":       f.Explanation,
						"next_action":       f.NextAction,
					})
				}

				var next any

				if p.NextAction != nil {
					n := p.NextAction

					next = object{
						"task_id":                     n.TaskID.String(),
						"title":                       n.Title,
						"instruction":                 n.Instruction,
						"directly_blocked_dependents": n.DirectlyBlockedDependents,
						"deadline_influence":          n.DeadlineInfluence,
						"remaining_minutes":           n.RemainingMinutes,
					}
				}

				projects = append(projects, object{
					"project_id":                      p.ProjectID.String(),
					"title":                           p.Title,
					"status":                          p.Status,
					"state":                           p.State,
					"priority":                        p.Priority,
					"project_revision":                p.ProjectRevision,
					"graph_revision":                  p.GraphRevision,
					"start_at":                        p.StartAt,
					"target_at":                       p.TargetAt,
					"target_assessment":               p.TargetAssessment,
					"open":                            p.Open,
					"completed":                       p.Completed,
					"cancelled":                       p.Cancelled,
					"on_hold":                         p.OnHold,
					"graph_eligible":                  p.GraphEligible,
					"start_blocked":                   p.StartBlocked,
					"finish_blocked":                  p.FinishBlocked,
					"timing_unverified":               p.TimingUnverified,
					"container_tasks":                 p.ContainerTasks,
					"unknown_effort_tasks":            p.UnknownEffortTasks,
					"known_leaf_minutes":              p.KnownLeafMinutes,
					"workload_complete":               p.WorkloadComplete,
					"remaining_critical_path_minutes": p.RemainingCriticalPathMinutes,
					"calendar_free_before_target":     p.CalendarFreeBeforeTarget,
					"unreserved_before_target":        p.UnreservedBeforeTarget,
					"next_action":                     next,
					"action_state":                    p.ActionState,
					"findings":                        findings,
					"omitted_findings":                p.OmittedFindings,
					"outcomes": object{
						"open_milestones":       p.Outcomes.OpenMilestones,
						"overdue_milestones":    p.Outcomes.OverdueMilestones,
						"missed_milestones":     p.Outcomes.MissedMilestones,
						"pending_deliverables":  p.Outcomes.PendingDeliverables,
						"rejected_deliverables": p.Outcomes.RejectedDeliverables,
					},
				})
			}

			var activeFocus any

			if report.ActiveFocus != nil {
				f := report.ActiveFocus

				activeFocus = object{
					"session_id":       f.SessionID.String(),
					"task_id":          f.TaskID.String(),
					"status":           f.Status,
					"lease_expires_at": f.LeaseExpiresAt,
				}
			}

			return object{
				"rules_version":    report.RulesVersion,
				"as_of":            report.AsOf,
				"lookback_start":   report.LookbackStart,
				"capacity_through": report.CapacityThrough,
				"total_projects":   report.TotalProjects,
				"omitted_projects": report.OmittedProjects,
				"inbox":            report.Inbox,
				"active_focus":     activeFocus,
				"projects":         projects,
				"interpretation":   report.Interpretation,
				"query": object{
					"project_id":    stringID(report.Query.ProjectID),
					"limit":         report.Query.Limit,
					"horizon_days":  report.Query.HorizonDays,
					"lookback_days": report.Query.LookbackDays,
				},
				"shared_capacity": object{
					"configured":            report.SharedCapacity.Configured,
					"calendar_free_minutes": report.SharedCapacity.CalendarFreeMinutes,
					"unreserved_minutes":    report.SharedCapacity.UnreservedMinutes,
				},
				"non_archived_task_counts": object{
					"ready":           report.NonArchivedTaskCounts.Ready,
					"in_progress":     report.NonArchivedTaskCounts.InProgress,
					"on_hold":         report.NonArchivedTaskCounts.OnHold,
					"completed":       report.NonArchivedTaskCounts.Completed,
					"cancelled":       report.NonArchivedTaskCounts.Cancelled,
					"standalone_open": report.NonArchivedTaskCounts.StandaloneOpen,
				},
			}, nil
		},
	)

	handlers["schedule.preview"] = typed(
		func(ctx context.Context, input slotInput) (object, error) {
			key, err := parseID(input.ProjectID)

			if err != nil ||
				!validTimeZone(input.TimeZone) ||
				input.Start.IsZero() ||
				!input.End.After(input.Start) ||
				input.End.Sub(input.Start) > 31*24*time.Hour {
				return nil, errInvalidArgument
			}

			policy := scheduling.FocusPolicy{
				MaxFocusMinutes:     input.MaxFocusMinutes,
				BufferBeforeMinutes: input.BufferBeforeMinutes,
				BreakAfterMinutes:   input.BreakAfterMinutes,
			}

			if err := policy.Validate(); err != nil {
				return nil, errInvalidArgument
			}

			preview, err := a.PreviewProjectSlots(
				ctx,
				key,
				app.SlotPreviewOptions{
					Horizon: scheduling.Interval{
						Start: input.Start,
						End:   input.End,
					},
					TimeZone: input.TimeZone,
					Focus:    policy,
				},
			)

			if err != nil {
				return nil, err
			}

			decisions := make(
				[]object,
				0,
				len(preview.Decisions),
			)

			for _, d := range preview.Decisions {
				decisions = append(decisions, object{
					"task_id":     d.TaskID.String(),
					"title":       d.Title,
					"reason":      d.Reason,
					"block":       intervalOutput(d.Block),
					"preparation": intervalOutput(d.Preparation),
					"recovery":    intervalOutput(d.Recovery),
				})
			}

			f := preview.Feasibility

			findings := make(
				[]object,
				0,
				len(f.Findings),
			)

			for _, finding := range f.Findings {
				findings = append(findings, object{
					"task_id":    finding.TaskID.String(),
					"title":      finding.Title,
					"reason":     finding.Reason,
					"detail":     finding.Detail,
					"suggestion": finding.Suggestion,
				})
			}

			return object{
				"project_id":     preview.ProjectID.String(),
				"graph_revision": preview.GraphRevision,
				"read_only":      true,
				"decisions":      decisions,
				"feasibility": object{
					"working_ms":       f.Working.Milliseconds(),
					"available_ms":     f.Available.Milliseconds(),
					"calendar_busy_ms": f.CalendarBusy.Milliseconds(),
					"work_ms":          f.Work.Milliseconds(),
					"preparation_ms":   f.Preparation.Milliseconds(),
					"recovery_ms":      f.Recovery.Milliseconds(),
					"remaining_ms":     f.Remaining.Milliseconds(),
					"scheduled":        f.Scheduled,
					"zero_duration":    f.ZeroDuration,
					"excluded":         f.Excluded,
					"unscheduled":      f.Unscheduled,
					"findings":         findings,
				},
			}, nil
		},
	)

	registerSearch(handlers, a)
}

func validSearchText(value string) bool {
	if len([]rune(value)) > 200 {
		return false
	}

	return strings.ContainsFunc(value, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsNumber(r)
	})
}

func searchOutput(value search.SearchResult) object {
	return object{
		"entity_type": value.EntityType,
		"entity_id":   value.EntityID.String(),
		"owner_id":    stringID(value.OwnerID),
		"title":       value.Title,
		"preview":     value.Preview,
		"rank":        value.Rank,
	}
}

func registerSearch(
	handlers map[string]Handler,
	a *app.Application,
) {
	handlers["search.query"] = typed(
		func(ctx context.Context, input searchInput) ([]object, error) {
			service := a.Search()

			if service == nil {
				return nil, bridgeFailure(protocol.CodeUnavailable)
			}

			if !validSearchText(input.Text) ||
				input.Limit < 0 ||
				input.Limit > 100 ||
				input.Offset < 0 ||
				input.Offset > MaxPageOffset {
				return nil, errInvalidArgument
			}

			switch input.EntityType {
			case "", "project", "task", "note", "project_decision":
			default:
				return nil, errInvalidArgument
			}

			items, err := service.Search(
				ctx,
				search.SearchQuery{
					Text:       input.Text,
					EntityType: search.EntityType(input.EntityType),
					Limit:      input.Limit,
					Offset:     input.Offset,
				},
			)

			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(items))

			for _, item := range items {
				result = append(result, searchOutput(item))
			}

			return result, nil
		},
	)

	handlers["search.duplicates"] = typed(
		func(ctx context.Context, input duplicateInput) ([]object, error) {
			service := a.Search()

			if service == nil {
				return nil, bridgeFailure(protocol.CodeUnavailable)
			}

			if !validSearchText(input.Text) ||
				input.Limit < 0 ||
				input.Limit > 50 {
				return nil, errInvalidArgument
			}

			items, err := service.SuggestDuplicates(
				ctx,
				search.DuplicateQuery{
					Text:            input.Text,
					Limit:           input.Limit,
					IncludeProjects: input.IncludeProjects,
				},
			)

			if err != nil {
				return nil, err
			}

			result := make([]object, 0, len(items))

			for _, item := range items {
				entry := searchOutput(item.Result)
				entry["similarity"] = item.Similarity

				result = append(result, entry)
			}

			return result, nil
		},
	)
}
