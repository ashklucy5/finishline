package rescheduling

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func replanFixture(
	t *testing.T,
) (
	scheduling.SchedulePlanVersion,
	ReplanInput,
) {
	t.Helper()

	v, source, o := missedFixture(t)

	at := func(m int) time.Time {
		return o.ObservedAt.Add(
			time.Duration(m) * time.Minute,
		)
	}

	window := func(a, b int) scheduling.Interval {
		return scheduling.Interval{
			Start: at(a),
			End:   at(b),
		}
	}

	current := &readmodel.Snapshot{
		ProjectID:     source.ProjectID,
		GraphRevision: source.Revision,
		Graph:         source.Graph,
	}

	in := ReplanInput{
		Current:     current,
		Observation: o,

		Horizon: window(0, 90),

		Working: []scheduling.Interval{
			window(0, 90),
		},

		Free: []scheduling.Interval{
			window(0, 40),
			window(70, 90),
		},
	}

	for _, n := range source.Graph.Nodes() {
		params := task.TaskCreateParams{
			ProjectID: &source.ProjectID,
			Title:     n.ID.String(),
			Priority:  task.TaskPriority3,
		}

		var minutes int

		switch n.ID {
		case id.UUID{2}:
			// Historical total must not replace
			// explicit remaining work.
			deadline := at(25)

			params.Deadline = &task.Deadline{
				Kind:  task.DeadlineHard,
				DueAt: &deadline,
			}

			minutes = 99

		case id.UUID{3}:
			minutes = 20

		case id.UUID{6}:
			minutes = 30

			params.Priority =
				task.TaskPriority1
		}

		entity, err := task.NewTask(
			n.ID,
			params,
			o.ObservedAt.Add(-time.Hour),
		)
		if err != nil {
			t.Fatal(err)
		}

		if n.State == graph.NodeCompleted {
			if err := entity.ChangeStatus(
				task.TaskStatusCompleted,
				o.ObservedAt,
			); err != nil {
				t.Fatal(err)
			}
		}

		item := scheduling.SlotTask{
			Candidate: scheduling.PriorityCandidate{
				Task: entity,
			},
		}

		if minutes > 0 {
			item.Estimate, err =
				task.NewLikelyDurationEstimate(
					minutes,
				)

			if err != nil {
				t.Fatal(err)
			}
		}

		if d := entity.Deadline(); d != nil {
			item.Deadline = d.DueAt
		}

		in.Work = append(
			in.Work,
			item,
		)

		current.Tasks = append(
			current.Tasks,
			readmodel.TaskNode{
				ID:         n.ID,
				Title:      entity.Title(),
				GraphState: n.State,
				Revision:   entity.Revision(),
			},
		)
	}

	return v, in
}

func TestBuildReplanAlternatives(t *testing.T) {
	v, in := replanFixture(t)

	raw := v.SnapshotJSON()

	got, err := BuildReplanAlternatives(
		context.Background(),
		v,
		in,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Alternatives) != 3 ||
		!got.Impact.GraphRevisionChanged {
		t.Fatalf(
			"wrong alternatives: %+v",
			got,
		)
	}

	normal := got.Alternatives[0]
	deadline := got.Alternatives[1]
	affected := got.Alternatives[2]

	if normal.Strategy != StrategyPriority ||
		normal.MissedTaskScheduled ||
		deadline.Strategy != StrategyDeadlineFirst ||
		!deadline.MissedTaskScheduled ||
		affected.Strategy != StrategyAffectedFirst ||
		!affected.MissedTaskScheduled {

		t.Fatalf(
			"strategies did not change outcome: %+v",
			got,
		)
	}

	for _, a := range got.Alternatives {
		if err := a.Snapshot.Validate(
			v.Key(),
		); err != nil {
			t.Fatal(err)
		}

		if a.KnownRemainingWork != 70*time.Minute ||
			a.UnknownRemainingTasks != 1 ||
			a.Snapshot.Feasibility.CalendarBusy != 30*time.Minute ||
			a.Snapshot.Feasibility.Excluded != 1 {

			t.Fatalf(
				"wrong workload or capacity: %+v",
				a,
			)
		}

		for _, d := range a.Snapshot.Decisions {
			if d.TaskID == in.Observation.TaskID &&
				d.Block != nil &&
				d.Block.End.Sub(d.Block.Start) !=
					20*time.Minute {

				t.Fatal(
					"incorrect remaining work",
				)
			}
		}
	}

	if deadline.KnownUnscheduledWork != 30*time.Minute ||
		deadline.Snapshot.Feasibility.Scheduled != 2 ||
		deadline.Snapshot.PriorityVersion ==
			normal.Snapshot.PriorityVersion {

		t.Fatal("wrong revised allocation")
	}

	found := false

	for _, r := range normal.Reviews {
		if r.TaskID == in.Observation.TaskID &&
			r.Kind == ReviewDeadline {

			found = true
		}
	}

	if !found {
		t.Fatal("missing deadline review")
	}

	if v.SnapshotJSON() != raw ||
		*in.Work[0].Estimate.LikelyMinutes != 99 {

		t.Fatal("mutated input")
	}

	again, err := BuildReplanAlternatives(
		context.Background(),
		v,
		in,
	)

	if err != nil ||
		!reflect.DeepEqual(got, again) {

		t.Fatal(
			"non-deterministic result",
			err,
		)
	}

	// Alternative snapshots must own their
	// capacity independently.
	deadline.Snapshot.Free[0].Start =
		time.Time{}

	if normal.Snapshot.Free[0].Start.IsZero() ||
		in.Free[0].Start.IsZero() {

		t.Fatal(
			"shared alternative capacity",
		)
	}
}

func TestReplanConstraintsAndInvalidEvidence(
	t *testing.T,
) {
	v, in := replanFixture(t)

	ctx := context.Background()

	edge, err := task.NewTaskDependency(
		id.UUID{99},
		in.Observation.TaskID,
		task.DependencyFinishToStart,
		0,
	)
	if err != nil {
		t.Fatal(err)
	}

	in.ExternalDependencies =
		[]task.TaskDependency{
			*edge,
		}

	got, err := BuildReplanAlternatives(
		ctx,
		v,
		in,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, a := range got.Alternatives {
		if a.MissedTaskScheduled {
			t.Fatal("external gate ignored")
		}

		for _, d := range a.Snapshot.Decisions {
			if d.TaskID == in.Observation.TaskID &&
				d.Reason != "external_dependency_unverified" {

				t.Fatal(d)
			}
		}
	}

	in.ExternalDependencies = nil

	in.Focus = scheduling.FocusPolicy{
		MaxFocusMinutes: 10,
	}

	got, err = BuildReplanAlternatives(
		ctx,
		v,
		in,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, a := range got.Alternatives {
		if a.MissedTaskScheduled ||
			a.Snapshot.Feasibility.Scheduled != 0 {

			t.Fatal("focus limit ignored")
		}
	}

	in.Focus = scheduling.FocusPolicy{}

	for _, change := range []func(*ReplanInput){
		func(x *ReplanInput) {
			x.Horizon.Start =
				x.Horizon.Start.Add(-time.Second)
		},

		func(x *ReplanInput) {
			x.Work =
				x.Work[:len(x.Work)-1]
		},

		func(x *ReplanInput) {
			x.Work[0].Deadline = nil
		},

		func(x *ReplanInput) {
			x.Current.Tasks[0].Revision++
		},

		func(x *ReplanInput) {
			x.Work[0].Exclusion =
				"task_completed"
		},
	} {
		v, bad := replanFixture(t)

		change(&bad)

		if _, err := BuildReplanAlternatives(
			ctx,
			v,
			bad,
		); !errors.Is(
			err,
			ErrInvalidReplanInput,
		) {
			t.Fatalf(
				"accepted invalid evidence: %v",
				err,
			)
		}
	}

	cancelled, cancel :=
		context.WithCancel(ctx)

	cancel()

	if _, err := BuildReplanAlternatives(
		cancelled,
		v,
		in,
	); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatal(err)
	}
}

func TestReplanDateOnlyDeadlineBoundary(
	t *testing.T,
) {
	loc, err := time.LoadLocation(
		"America/New_York",
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, date := range []string{
		"2026-03-08",
		"2026-11-01",
	} {
		start, err := time.ParseInLocation(
			"2006-01-02",
			date,
			loc,
		)
		if err != nil {
			t.Fatal(err)
		}

		end := start.AddDate(
			0,
			0,
			1,
		)

		d := &task.Deadline{
			Kind:    task.DeadlineHard,
			DueDate: &date,
		}

		if err := validateReplanDeadline(
			d,
			&end,
			loc,
			false,
		); err != nil {
			t.Fatal(err)
		}

		wrong := end.Add(time.Second)

		if !errors.Is(
			validateReplanDeadline(
				d,
				&wrong,
				loc,
				false,
			),
			ErrInvalidReplanInput,
		) {
			t.Fatal("late boundary accepted")
		}
	}
}
