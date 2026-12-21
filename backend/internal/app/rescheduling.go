package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	taskdomain "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	readmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rescheduling"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrReschedulingUnavailable = errors.New(
	"rescheduling proposal service is unavailable",
)

// SetReschedulingRepository installs the proposal repository after
// schedule-version persistence has been configured.
func (a *Application) SetReschedulingRepository(
	repository rescheduling.ProposalRepository,
) error {
	if a == nil {
		return errors.New("application is required")
	}
	if repository == nil {
		return errors.New("rescheduling proposal repository is required")
	}
	if a.scheduleVersions == nil {
		return errors.New(
			"schedule versions must be configured before rescheduling",
		)
	}
	if a.scheduleVersions.proposals != nil {
		return errors.New(
			"rescheduling proposal repository is already configured",
		)
	}

	a.scheduleVersions.proposals = repository
	return nil
}

func (a *Application) reschedulingDependencies(
	ctx context.Context,
) (*scheduleVersionService, error) {
	if ctx == nil {
		return nil, errors.New(
			"rescheduling context cannot be nil",
		)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if a == nil ||
		a.scheduleVersions == nil ||
		a.scheduleVersions.proposals == nil {
		return nil, ErrReschedulingUnavailable
	}

	return a.scheduleVersions, nil
}

// CreateProjectReschedulingProposal captures the latest saved schedule,
// assembles a revision-consistent current planning view, and stores an
// immutable proposal. It does not approve or mutate Tasks or commitments.
func (a *Application) CreateProjectReschedulingProposal(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	observation rescheduling.MissedWork,
	options SlotPreviewOptions,
) (rescheduling.Proposal, error) {
	service, err := a.scheduleVersionDependencies(ctx, key)
	if err != nil {
		return rescheduling.Proposal{}, err
	}
	if service.proposals == nil {
		return rescheduling.Proposal{}, ErrReschedulingUnavailable
	}

	if options.TimeZone != key.TimeZone {
		return rescheduling.Proposal{}, fmt.Errorf(
			"%w: preview timezone differs from schedule identity",
			scheduling.ErrInvalidSchedulePlanKey,
		)
	}

	remainingMinutes := int64(observation.RemainingWork / time.Minute)
	if observation.RemainingWork <= 0 ||
		observation.RemainingWork%time.Minute != 0 ||
		int64(int(remainingMinutes)) != remainingMinutes {
		return rescheduling.Proposal{}, rescheduling.ErrInvalidMissedWork
	}
	createdAt := service.clock.Now().UTC()
	if createdAt.IsZero() ||
		!options.Horizon.Start.After(createdAt) ||
		!options.Horizon.End.After(options.Horizon.Start) {
		return rescheduling.Proposal{}, rescheduling.ErrExpiredPlan
	}

	source, err := service.proposals.CaptureSource(ctx, key)
	if err != nil {
		return rescheduling.Proposal{}, fmt.Errorf(
			"capture rescheduling source: %w",
			err,
		)
	}

	baseline, err := service.repository.FindByVersion(
		ctx,
		key,
		source.LatestVersion,
	)
	if err != nil {
		return rescheduling.Proposal{}, fmt.Errorf(
			"load rescheduling baseline version: %w",
			err,
		)
	}

	input, err := a.buildProjectReplanInput(
		ctx,
		key,
		observation,
		options,
		source,
	)
	if err != nil {
		return rescheduling.Proposal{}, err
	}

	proposal, err := rescheduling.BuildProposal(
		ctx,
		baseline,
		source,
		input,
		createdAt,
	)
	if err != nil {
		return rescheduling.Proposal{}, fmt.Errorf(
			"build rescheduling proposal: %w",
			err,
		)
	}

	if err := service.proposals.SaveProposal(ctx, proposal); err != nil {
		return rescheduling.Proposal{}, fmt.Errorf(
			"preserve rescheduling proposal: %w",
			err,
		)
	}

	return proposal, nil
}

// GetProjectReschedulingProposal returns the exact immutable proposal
// previously saved for review.
func (a *Application) GetProjectReschedulingProposal(
	ctx context.Context,
	proposalID id.UUID,
) (rescheduling.Proposal, error) {
	service, err := a.reschedulingDependencies(ctx)
	if err != nil {
		return rescheduling.Proposal{}, err
	}
	if proposalID.IsZero() {
		return rescheduling.Proposal{}, rescheduling.ErrInvalidProposal
	}

	return service.proposals.GetProposal(ctx, proposalID)
}

// ApproveProjectReschedulingProposal uses the application clock rather
// than trusting a caller-supplied approval timestamp.
func (a *Application) ApproveProjectReschedulingProposal(
	ctx context.Context,
	command rescheduling.ApprovalCommand,
) (rescheduling.ApprovalResult, error) {
	service, err := a.reschedulingDependencies(ctx)
	if err != nil {
		return rescheduling.ApprovalResult{}, err
	}

	command.ApprovedAt = service.clock.Now().UTC()
	if command.ApprovedAt.IsZero() {
		return rescheduling.ApprovalResult{},
			rescheduling.ErrInvalidProposal
	}

	return service.proposals.Approve(ctx, command)
}

func (a *Application) buildProjectReplanInput(
	ctx context.Context,
	key scheduling.SchedulePlanKey,
	observation rescheduling.MissedWork,
	options SlotPreviewOptions,
	source rescheduling.SourceStamp,
) (rescheduling.ReplanInput, error) {
	var zero rescheduling.ReplanInput

	if ctx == nil {
		return zero, errors.New("rescheduling context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if err := key.Validate(); err != nil {
		return zero, err
	}
	if options.TimeZone != key.TimeZone {
		return zero, scheduling.ErrInvalidSchedulePlanKey
	}
	if err := options.Focus.Validate(); err != nil {
		return zero, err
	}
	if a.Tasks() == nil ||
		a.TaskRelationships() == nil ||
		a.Availability() == nil ||
		a.Calendar() == nil {
		return zero, errors.New(
			"rescheduling requires Task, relationship, availability and calendar services",
		)
	}

	loc, err := time.LoadLocation(key.TimeZone)
	if err != nil {
		return zero, err
	}

	horizon := options.Horizon
	if horizon.Start.IsZero() ||
		horizon.End.IsZero() ||
		!horizon.Start.Before(horizon.End) ||
		horizon.Start.Before(observation.ObservedAt) ||
		horizon.Start.In(loc).Format("2006-01-02") != key.PlanDate ||
		horizon.End.Add(-time.Nanosecond).In(loc).Format("2006-01-02") != key.PlanDate {
		return zero, fmt.Errorf(
			"%w: remaining horizon must follow the observation and stay within the plan date",
			rescheduling.ErrInvalidReplanInput,
		)
	}

	options.History, err = a.executionHistory(ctx, options.History)
	if err != nil {
		return zero, err
	}
	current, err := a.LoadProjectGraph(ctx, key.ProjectID)
	if err != nil {
		return zero, err
	}
	if current == nil ||
		current.ProjectID != key.ProjectID ||
		current.Project.ID != key.ProjectID ||
		current.Project.Revision != source.ProjectRevision ||
		current.ReadModelVersion != readmodel.ReadModelVersion ||
		current.Graph == nil ||
		current.GraphRevision != source.GraphRevision ||
		source.Key != key {
		return zero, readmodel.ErrGraphRevisionChanged
	}
	if len(current.Tasks) != len(current.Graph.Nodes()) {
		return zero, rescheduling.ErrInvalidReplanInput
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
			return zero, fmt.Errorf(
				"load availability rules: %w",
				err,
			)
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
				WindowStart: &horizon.Start,
				WindowEnd:   &horizon.End,
				Limit:       pageSize,
				Offset:      offset,
			},
		)
		if err != nil {
			return zero, fmt.Errorf(
				"load calendar commitments: %w",
				err,
			)
		}
		blocks = append(blocks, page...)
		if len(page) < pageSize {
			break
		}
	}

	working, err := scheduling.FreeIntervals(
		horizon,
		rules,
		nil,
	)
	if err != nil {
		return zero, fmt.Errorf(
			"calculate working capacity: %w",
			err,
		)
	}

	free := working
	if len(blocks) > 0 {
		free, err = scheduling.FreeIntervals(
			horizon,
			rules,
			blocks,
		)
		if err != nil {
			return zero, fmt.Errorf(
				"subtract calendar commitments: %w",
				err,
			)
		}
	}

	free, committed, err := a.executionCapacity(ctx, horizon, free)
	if err != nil {
		return zero, err
	}
	analysis, err := current.Graph.Analyze(options.Readiness)
	if err != nil {
		return zero, err
	}

	requirementsReady := make(
		map[id.UUID]bool,
		len(analysis.Nodes),
	)
	for _, node := range analysis.Nodes {
		requirementsReady[node.TaskID] = node.RequirementsReady
	}

	graphIDs := make(
		map[id.UUID]struct{},
		len(current.Tasks),
	)
	for _, node := range current.Graph.Nodes() {
		graphIDs[node.ID] = struct{}{}
	}

	work := make(
		[]scheduling.SlotTask,
		0,
		len(current.Tasks),
	)
	external := make(
		[]taskdomain.TaskDependency,
		0,
	)
	externalSeen := make(
		map[[2]id.UUID]struct{},
	)

	for _, node := range current.Tasks {
		if _, exists := graphIDs[node.ID]; !exists {
			return zero, rescheduling.ErrInvalidReplanInput
		}
		if err := ctx.Err(); err != nil {
			return zero, err
		}

		entity, err := a.Tasks().GetTask(ctx, node.ID)
		if err != nil {
			return zero, fmt.Errorf(
				"load current Task %s: %w",
				node.ID,
				err,
			)
		}
		if entity == nil ||
			entity.IsArchived() ||
			entity.Revision() != node.Revision ||
			entity.Title() != node.Title ||
			string(entity.Status()) != node.Status ||
			int(entity.Priority()) != node.Priority ||
			string(entity.Type()) != node.TaskType ||
			replanGraphState(entity.Status()) != node.GraphState {
			return zero, readmodel.ErrGraphRevisionChanged
		}

		signals := options.Signals[node.ID]
		item := scheduling.SlotTask{
			Candidate: scheduling.PriorityCandidate{
				Task:          entity,
				Importance:    signals.Importance,
				Urgency:       signals.Urgency,
				DeadlineSlack: signals.DeadlineSlack,
				DelayRisk:     signals.DelayRisk,
				EnergyFit:     signals.EnergyFit,
				ContextFit:    signals.ContextFit,
			},
		}

		// The missed Task's remaining work is explicit evidence.
		// For other pending Tasks, use the current explicit estimate
		// or caller-supplied comparable measured history. An
		// in-progress Task without remaining-effort evidence stays
		// unknown rather than reusing its original total estimate.
		if node.ID != observation.TaskID &&
			entity.Status() == taskdomain.TaskStatusReady {
			baseline, err := estimation.Resolve(
				entity,
				options.History,
			)
			if err != nil {
				return zero, fmt.Errorf(
					"resolve remaining estimate for Task %s: %w",
					node.ID,
					err,
				)
			}
			item.Estimate = baseline.Estimate
		}

		if node.ID != observation.TaskID &&
			entity.Status() == taskdomain.TaskStatusInProgress {
			item.Exclusion = "remaining_effort_unknown"
		}

		if (entity.Status() == taskdomain.TaskStatusReady ||
			entity.Status() == taskdomain.TaskStatusInProgress) &&
			!requirementsReady[node.ID] &&
			item.Exclusion == "" {
			item.Exclusion = "required_preparation_pending"
		}

		if committed[node.ID] {
			item.Exclusion = "explicit_commitment"
		}
		if deadline := entity.Deadline(); deadline != nil {
			switch {
			case deadline.Kind == taskdomain.DeadlineFlexible &&
				deadline.FlexibleUntil != nil:
				item.Deadline = deadline.FlexibleUntil

			case deadline.DueAt != nil:
				item.Deadline = deadline.DueAt

			case deadline.DueDate != nil:
				boundary, err := slotDateBoundary(
					*deadline.DueDate,
					loc,
				)
				if err != nil {
					return zero, fmt.Errorf(
						"resolve deadline for Task %s: %w",
						node.ID,
						err,
					)
				}
				item.Deadline = &boundary
			}
		}

		goalLinks, err := a.TaskRelationships().ListTaskGoals(
			ctx,
			node.ID,
		)
		if err != nil {
			return zero, fmt.Errorf(
				"load Goal links for Task %s: %w",
				node.ID,
				err,
			)
		}
		if len(goalLinks) > 0 {
			item.Candidate.GoalContribution = &scheduling.LevelEvidence{
				Level: 1,
				Evidence: fmt.Sprintf(
					"This Task has %d direct Goal link(s).",
					len(goalLinks),
				),
			}
		}

		dependencies, err := a.TaskRelationships().ListTaskDependencies(
			ctx,
			node.ID,
		)
		if err != nil {
			return zero, fmt.Errorf(
				"load dependencies for Task %s: %w",
				node.ID,
				err,
			)
		}
		for _, dependency := range dependencies {
			if dependency == nil || !dependency.IsValid() {
				return zero, rescheduling.ErrInvalidReplanInput
			}
			if dependency.SuccessorTaskID() != node.ID {
				continue
			}
			if _, internal := graphIDs[dependency.PredecessorTaskID()]; internal {
				continue
			}

			pair := [2]id.UUID{
				dependency.PredecessorTaskID(),
				dependency.SuccessorTaskID(),
			}
			if _, duplicate := externalSeen[pair]; duplicate {
				continue
			}
			externalSeen[pair] = struct{}{}
			external = append(external, *dependency)
		}

		work = append(work, item)
	}

	sort.Slice(external, func(i, j int) bool {
		a := external[i].PredecessorTaskID().String()
		b := external[j].PredecessorTaskID().String()
		if a != b {
			return a < b
		}
		return external[i].SuccessorTaskID().String() <
			external[j].SuccessorTaskID().String()
	})

	// Detect a graph change during the individual Task and relationship
	// reads. The proposal repository performs a second full source
	// fingerprint check when the immutable proposal is saved.
	latest, err := a.LoadProjectGraph(ctx, key.ProjectID)
	if err != nil {
		return zero, err
	}
	if latest.GraphRevision != current.GraphRevision {
		return zero, readmodel.ErrGraphRevisionChanged
	}

	return rescheduling.ReplanInput{
		Current:              current,
		Observation:          observation,
		Horizon:              horizon,
		Working:              working,
		Free:                 free,
		Focus:                options.Focus,
		Work:                 work,
		ExternalDependencies: external,
		Readiness:            options.Readiness,
	}, nil
}

func replanGraphState(
	status taskdomain.TaskStatus,
) graph.NodeState {
	switch status {
	case taskdomain.TaskStatusReady:
		return graph.NodePending
	case taskdomain.TaskStatusInProgress:
		return graph.NodeInProgress
	case taskdomain.TaskStatusCompleted:
		return graph.NodeCompleted
	case taskdomain.TaskStatusCancelled:
		return graph.NodeUnavailable
	case taskdomain.TaskStatusOnHold:
		return graph.NodeOnHold
	default:
		return ""
	}
}
