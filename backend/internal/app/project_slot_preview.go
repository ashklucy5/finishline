package app

import (
	"context"
	"fmt"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	readmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type SlotPreviewOptions struct {
	Horizon   scheduling.Interval
	TimeZone  string
	Readiness graph.AnalysisInput
	History   []estimation.CompletedEffort
	Signals   map[id.UUID]NextActionSignals
	Focus     scheduling.FocusPolicy
}

type ProjectSlotPreview struct {
	ProjectID     id.UUID
	GraphRevision int64
	Decisions     []scheduling.SlotDecision
	Feasibility   scheduling.FeasibilityReport
}

func (a *Application) PreviewProjectSlots(
	ctx context.Context,
	projectID id.UUID,
	options SlotPreviewOptions,
) (*ProjectSlotPreview, error) {
	return a.previewProjectSlots(
		ctx,
		projectID,
		options,
		nil,
	)
}

// scheduleSnapshotCapture is private to one preview invocation.
type scheduleSnapshotCapture struct {
	key      scheduling.SchedulePlanKey
	snapshot scheduling.ScheduleSnapshot
}

// PreviewProjectScheduleSnapshot calculates one daily historical preview.
// It does not persist or approve the plan.
func (a *Application) PreviewProjectScheduleSnapshot(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	options SlotPreviewOptions,
) (scheduling.ScheduleSnapshot, error) {
	if err := key.Validate(); err != nil {
		return scheduling.ScheduleSnapshot{}, err
	}

	if key.TimeZone != options.TimeZone {
		return scheduling.ScheduleSnapshot{}, fmt.Errorf(
			"%w: preview time zone differs from plan key",
			scheduling.ErrInvalidSchedulePlanKey,
		)
	}

	loc, err := time.LoadLocation(key.TimeZone)
	if err != nil {
		return scheduling.ScheduleSnapshot{}, err
	}

	h := options.Horizon

	if h.Start.IsZero() ||
		h.End.IsZero() ||
		!h.Start.Before(h.End) ||
		h.Start.In(loc).Format("2006-01-02") != key.PlanDate ||
		h.End.Add(-time.Nanosecond).In(loc).Format("2006-01-02") != key.PlanDate {
		return scheduling.ScheduleSnapshot{}, fmt.Errorf(
			"%w: horizon must lie within the plan's local date",
			scheduling.ErrInvalidScheduleSnapshot,
		)
	}

	capture := scheduleSnapshotCapture{
		key: key,
	}

	if _, err := a.previewProjectSlots(
		ctx,
		key.ProjectID,
		options,
		&capture,
	); err != nil {
		return scheduling.ScheduleSnapshot{}, err
	}

	return capture.snapshot, nil
}

func (a *Application) previewProjectSlots(
	ctx context.Context,
	projectID id.UUID,
	options SlotPreviewOptions,
	capture *scheduleSnapshotCapture,
) (*ProjectSlotPreview, error) {
	h := options.Horizon

	if ctx == nil ||
		h.Start.IsZero() ||
		h.End.IsZero() ||
		!h.Start.Before(h.End) {
		return nil, fmt.Errorf(
			"valid context and planning horizon required",
		)
	}

	if err := options.Focus.Validate(); err != nil {
		return nil, err
	}

	if options.TimeZone == "" || options.TimeZone == "Local" {
		return nil, fmt.Errorf(
			"explicit planning time zone required",
		)
	}

	loc, err := time.LoadLocation(options.TimeZone)
	if err != nil {
		return nil, err
	}

	options.History, err = a.executionHistory(ctx, options.History)
	if err != nil {
		return nil, err
	}
	snapshot, err := a.LoadProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if a.Tasks() == nil ||
		a.TaskRelationships() == nil ||
		a.Availability() == nil ||
		a.Calendar() == nil {
		return nil, fmt.Errorf(
			"slot preview requires Task, relationship, availability, and calendar services",
		)
	}

	const pageSize = 100

	var rules []*availability.AvailabilityRule

	for offset := 0; ; offset += pageSize {
		page, err := a.Availability().ListAvailabilityRules(
			ctx,
			availability.ListAvailabilityRulesQuery{
				Limit:  pageSize,
				Offset: offset,
			},
		)
		if err != nil {
			return nil, err
		}

		rules = append(rules, page...)

		if len(page) < pageSize {
			break
		}
	}

	var blocks []*calendar.Block

	for offset := 0; ; offset += pageSize {
		page, err := a.Calendar().ListCalendarBlocks(
			ctx,
			calendar.ListBlocksQuery{
				WindowStart: &h.Start,
				WindowEnd:   &h.End,
				Limit:       pageSize,
				Offset:      offset,
			},
		)
		if err != nil {
			return nil, err
		}

		blocks = append(blocks, page...)

		if len(page) < pageSize {
			break
		}
	}

	working, err := scheduling.FreeIntervals(
		h,
		rules,
		nil,
	)
	if err != nil {
		return nil, err
	}

	free := working

	if len(blocks) > 0 {
		free, err = scheduling.FreeIntervals(
			h,
			rules,
			blocks,
		)
		if err != nil {
			return nil, err
		}
	}

	free, committed, err := a.executionCapacity(ctx, h, free)
	if err != nil {
		return nil, err
	}
	analysis, err := snapshot.Graph.Analyze(options.Readiness)
	if err != nil {
		return nil, err
	}

	requirementsReady := make(
		map[id.UUID]bool,
		len(analysis.Nodes),
	)

	for _, node := range analysis.Nodes {
		requirementsReady[node.TaskID] = node.RequirementsReady
	}

	work := make(
		[]scheduling.SlotTask,
		0,
		len(snapshot.Tasks),
	)

	var edges []task.TaskDependency

	for _, node := range snapshot.Tasks {
		current, err := a.Tasks().GetTask(ctx, node.ID)
		if err != nil {
			return nil, err
		}

		if current == nil ||
			current.IsArchived() ||
			current.Revision() != node.Revision {
			return nil, readmodel.ErrGraphRevisionChanged
		}

		signals := options.Signals[node.ID]

		item := scheduling.SlotTask{
			Candidate: scheduling.PriorityCandidate{
				Task:          current,
				Importance:    signals.Importance,
				Urgency:       signals.Urgency,
				DeadlineSlack: signals.DeadlineSlack,
				DelayRisk:     signals.DelayRisk,
				EnergyFit:     signals.EnergyFit,
				ContextFit:    signals.ContextFit,
			},
		}

		switch current.Status() {
		case task.TaskStatusCompleted:
			item.Exclusion = "task_completed"

		case task.TaskStatusCancelled:
			item.Exclusion = "task_cancelled"

		case task.TaskStatusOnHold:
			item.Exclusion = "task_on_hold"

		case task.TaskStatusInProgress:
			item.Exclusion = "remaining_effort_unknown"

		default:
			if !requirementsReady[node.ID] {
				item.Exclusion = "required_preparation_pending"
			}
		}

		if committed[node.ID] && item.Exclusion == "" {
			item.Exclusion = "explicit_commitment"
		}
		if item.Exclusion == "" {
			baseline, err := estimation.Resolve(
				current,
				options.History,
			)
			if err != nil {
				return nil, err
			}

			item.Estimate = baseline.Estimate

			links, err := a.TaskRelationships().ListTaskGoals(
				ctx,
				node.ID,
			)
			if err != nil {
				return nil, err
			}

			if len(links) != 0 {
				item.Candidate.GoalContribution = &scheduling.LevelEvidence{
					Level: 1,
					Evidence: fmt.Sprintf(
						"This Task has %d direct Goal link(s).",
						len(links),
					),
				}
			}

			if deadline := current.Deadline(); deadline != nil {
				switch {
				case deadline.Kind == task.DeadlineFlexible &&
					deadline.FlexibleUntil != nil:

					item.Deadline = deadline.FlexibleUntil

				case deadline.DueAt != nil:
					item.Deadline = deadline.DueAt

				case deadline.DueDate != nil:
					end, err := slotDateBoundary(
						*deadline.DueDate,
						loc,
					)
					if err != nil {
						return nil, err
					}

					item.Deadline = &end
				}
			}

			deps, err := a.TaskRelationships().ListTaskDependencies(
				ctx,
				node.ID,
			)
			if err != nil {
				return nil, err
			}

			for _, link := range deps {
				if link != nil &&
					link.SuccessorTaskID() == node.ID {
					edges = append(edges, *link)
				}
			}
		}

		work = append(work, item)
	}

	decisions, err := scheduling.PlanSlotsWithPolicy(
		ctx,
		h,
		free,
		work,
		edges,
		options.Focus,
	)
	if err != nil {
		return nil, err
	}

	report, err := scheduling.BuildFeasibilityReport(
		working,
		free,
		work,
		edges,
		decisions,
		options.Focus,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"build Project feasibility report: %w",
			err,
		)
	}

	latest, err := a.LoadProjectGraph(
		ctx,
		projectID,
	)
	if err != nil {
		return nil, err
	}

	if latest.GraphRevision != snapshot.GraphRevision {
		return nil, readmodel.ErrGraphRevisionChanged
	}

	if capture != nil {
		captured, err := scheduling.BuildScheduleSnapshot(
			capture.key,
			snapshot.GraphRevision,
			h,
			options.Focus,
			working,
			free,
			work,
			decisions,
			report,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"capture Project schedule snapshot: %w",
				err,
			)
		}

		capture.snapshot = captured
	}

	return &ProjectSlotPreview{
		ProjectID:     projectID,
		GraphRevision: snapshot.GraphRevision,
		Decisions:     decisions,
		Feasibility:   report,
	}, nil
}

func slotDateBoundary(
	value string,
	loc *time.Location,
) (time.Time, error) {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, err
	}

	lo, hi := date.Add(-48*time.Hour).Unix(),
		date.Add(72*time.Hour).Unix()

	for hi-lo > 1 {
		mid := lo + (hi-lo)/2

		if time.Unix(mid, 0).In(loc).Format("2006-01-02") <= value {
			lo = mid
		} else {
			hi = mid
		}
	}

	if time.Unix(lo, 0).In(loc).Format("2006-01-02") != value {
		return time.Time{}, fmt.Errorf(
			"date %s does not occur in %s",
			value,
			loc,
		)
	}

	return time.Unix(hi, 0).UTC(), nil
}
