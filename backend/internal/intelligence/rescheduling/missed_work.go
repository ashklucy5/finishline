package rescheduling

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var (
	ErrInvalidMissedWork  = errors.New("invalid missed work observation")
	ErrInvalidImpactGraph = errors.New("invalid rescheduling graph source")
)

// MissedWork is an explicit observation, not an inference from the clock.
// RemainingWork is supplied by the caller; a missed block does not prove
// that its entire estimated duration remains unfinished.
type MissedWork struct {
	TaskID        id.UUID
	ObservedAt    time.Time
	RemainingWork time.Duration
}

// GraphSource identifies the dependency graph used for impact analysis.
// The caller must supply a coherent graph and its actual project/revision.
// A different revision from the baseline is allowed and reported explicitly.
type GraphSource struct {
	ProjectID id.UUID
	Revision  int64
	Graph     *graph.Graph
}

// DependentImpact records structural reachability, not a predicted delay.
// PlannedBlock is nil for tasks without historical work allocations.
type DependentImpact struct {
	TaskID                      id.UUID
	State                       graph.NodeState
	Direct                      bool
	InBaseline                  bool
	PlannedBlock                *scheduling.Interval
	HistoricalEffectiveDeadline *time.Time
}

type MissedWorkImpact struct {
	Key                         scheduling.SchedulePlanKey
	BaselineVersion             int64
	BaselineGraphRevision       int64
	SourceGraphRevision         int64
	GraphRevisionChanged        bool
	Observation                 MissedWork
	MissedBlock                 scheduling.Interval
	HistoricalEffectiveDeadline *time.Time

	// EarliestFinishIgnoringConstraints is a lower bound,
	// not a proposed slot.
	EarliestFinishIgnoringConstraints time.Time
	HistoricalDeadlineImpossible      bool

	// HistoricalFreeAfterObservation includes other scheduled work.
	// It is calendar-subtracted capacity from the saved version,
	// not live idle time.
	HistoricalFreeAfterObservation         time.Duration
	RemainingWorkExceedsHistoricalCapacity bool

	Dependents []DependentImpact
}

// AnalyzeMissedWork identifies the affected dependency closure using the
// supplied graph and explains bounds using the preserved daily preview.
//
// No scheduling, persistence, task mutation or commitment changes occur.
func AnalyzeMissedWork(
	baseline scheduling.SchedulePlanVersion,
	source GraphSource,
	observation MissedWork,
) (MissedWorkImpact, error) {
	if baseline.Version() < 1 ||
		baseline.CreatedAt().IsZero() {
		return MissedWorkImpact{},
			scheduling.ErrInvalidScheduleVersion
	}

	if baseline.SnapshotFormat() !=
		scheduling.ScheduleSnapshotFormat {
		return MissedWorkImpact{},
			scheduling.ErrUnsupportedScheduleFormat
	}

	snapshot, err := baseline.Snapshot()
	if err != nil {
		return MissedWorkImpact{}, err
	}

	key := baseline.Key()

	if err := snapshot.Validate(key); err != nil {
		return MissedWorkImpact{}, err
	}

	if source.ProjectID != key.ProjectID ||
		source.Revision < 1 ||
		source.Graph == nil {
		return MissedWorkImpact{}, ErrInvalidImpactGraph
	}

	observation.ObservedAt = observation.ObservedAt.UTC()

	if observation.TaskID.IsZero() ||
		observation.ObservedAt.IsZero() ||
		observation.ObservedAt.Year() < 1 ||
		observation.ObservedAt.Year() > 9999 ||
		observation.RemainingWork <= 0 ||
		observation.RemainingWork%time.Minute != 0 {
		return MissedWorkImpact{}, ErrInvalidMissedWork
	}

	node, ok := source.Graph.Node(
		observation.TaskID,
	)

	if !ok ||
		(node.State != graph.NodePending &&
			node.State != graph.NodeInProgress) {
		return MissedWorkImpact{}, fmt.Errorf(
			"%w: task must be pending or in progress in the source graph",
			ErrInvalidMissedWork,
		)
	}

	inputs := make(
		map[id.UUID]scheduling.ScheduleTaskInput,
		len(snapshot.Tasks),
	)

	decisions := make(
		map[id.UUID]scheduling.SlotDecision,
		len(snapshot.Decisions),
	)

	for _, input := range snapshot.Tasks {
		inputs[input.TaskID] = input
	}

	for _, decision := range snapshot.Decisions {
		decisions[decision.TaskID] = decision
	}

	missed, ok := decisions[observation.TaskID]

	if !ok ||
		missed.Block == nil ||
		observation.ObservedAt.Before(missed.Block.End) {
		return MissedWorkImpact{}, fmt.Errorf(
			"%w: expected a historical work block that has ended",
			ErrInvalidMissedWork,
		)
	}

	finish := observation.ObservedAt.Add(
		observation.RemainingWork,
	)

	if finish.Year() > 9999 {
		return MissedWorkImpact{}, ErrInvalidMissedWork
	}

	result := MissedWorkImpact{
		Key:                         key,
		BaselineVersion:             baseline.Version(),
		BaselineGraphRevision:       snapshot.GraphRevision,
		SourceGraphRevision:         source.Revision,
		GraphRevisionChanged:        source.Revision != snapshot.GraphRevision,
		Observation:                 observation,
		MissedBlock:                 *missed.Block,
		HistoricalEffectiveDeadline: inputs[observation.TaskID].EffectiveDeadline,

		EarliestFinishIgnoringConstraints: finish,

		Dependents: make(
			[]DependentImpact,
			0,
		),
	}

	if d := result.HistoricalEffectiveDeadline; d != nil {
		result.HistoricalDeadlineImpossible =
			finish.After(*d)
	}

	// Calculate the historical capacity remaining after
	// the observation time.
	//
	// The saved snapshot has already been validated,
	// including interval ordering and overlap.
	for _, window := range snapshot.Free {
		start := window.Start

		if start.Before(observation.ObservedAt) {
			start = observation.ObservedAt
		}

		if window.End.After(start) {
			result.HistoricalFreeAfterObservation +=
				window.End.Sub(start)
		}
	}

	result.RemainingWorkExceedsHistoricalCapacity =
		observation.RemainingWork >
			result.HistoricalFreeAfterObservation

	// Build an adjacency index from the existing dependency graph.
	outgoing := make(map[id.UUID][]id.UUID)

	for _, edge := range source.Graph.Dependencies() {
		from := edge.PredecessorTaskID()
		to := edge.SuccessorTaskID()

		outgoing[from] = append(
			outgoing[from],
			to,
		)
	}

	// Preserve direct dependency information even when a task
	// can also be reached through an indirect path.
	direct := make(map[id.UUID]bool)

	for _, successor := range outgoing[observation.TaskID] {
		direct[successor] = true
	}

	// Breadth-first traversal.
	//
	// Each dependent appears exactly once, even when
	// several dependency paths reach the same task.
	seen := map[id.UUID]bool{
		observation.TaskID: true,
	}

	queue := []id.UUID{
		observation.TaskID,
	}

	for head := 0; head < len(queue); head++ {
		for _, successor := range outgoing[queue[head]] {
			if seen[successor] {
				continue
			}

			seen[successor] = true

			queue = append(
				queue,
				successor,
			)

			n, _ := source.Graph.Node(successor)
			input, present := inputs[successor]

			result.Dependents = append(
				result.Dependents,
				DependentImpact{
					TaskID:                      successor,
					State:                       n.State,
					Direct:                      direct[successor],
					InBaseline:                  present,
					PlannedBlock:                decisions[successor].Block,
					HistoricalEffectiveDeadline: input.EffectiveDeadline,
				},
			)
		}
	}

	// Deterministic ordering for future proposal generation
	// and reproducible comparisons.
	sort.Slice(
		result.Dependents,
		func(i, j int) bool {
			return result.Dependents[i].TaskID.String() <
				result.Dependents[j].TaskID.String()
		},
	)

	return result, nil
}
