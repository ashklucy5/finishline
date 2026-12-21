package scheduling

import (
	"errors"
	"reflect"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func comparisonVersion(
	t *testing.T,
	key SchedulePlanKey,
	number int64,
	s ScheduleSnapshot,
) SchedulePlanVersion {
	t.Helper()

	v, err := NewSchedulePlanVersion(
		key,
		number,
		s.Horizon.Start,
		s,
	)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestScheduleComparisonTimingAndCapacity(
	t *testing.T,
) {
	key, a := versionFixture(t)

	baseline := comparisonVersion(
		t,
		key,
		1,
		a,
	)

	b, err := baseline.Snapshot()
	if err != nil {
		t.Fatal(err)
	}

	// Shift the work 10 minutes, extend it
	// 5 minutes, and shorten available capacity.
	d := &b.Decisions[0]

	d.Block.Start = d.Block.Start.Add(
		10 * time.Minute,
	)

	d.Block.End = d.Block.End.Add(
		15 * time.Minute,
	)

	d.Preparation.Start = d.Preparation.Start.Add(
		10 * time.Minute,
	)

	d.Preparation.End = d.Block.Start

	d.Recovery.Start = d.Block.End

	d.Recovery.End = d.Recovery.End.Add(
		15 * time.Minute,
	)

	b.Tasks[0].Estimate, err = task.NewDurationEstimate(
		25,
		35,
		45,
	)
	if err != nil {
		t.Fatal(err)
	}

	deadline := b.Horizon.Start.Add(
		75 * time.Minute,
	)

	b.Tasks[0].Deadline.DueAt = &deadline
	b.Tasks[0].EffectiveDeadline = &deadline

	b.Tasks[0].Revision++
	b.GraphRevision++

	b.Free[0].End = b.Free[0].End.Add(
		-10 * time.Minute,
	)

	b.Feasibility.Available -= 10 * time.Minute
	b.Feasibility.CalendarBusy += 10 * time.Minute
	b.Feasibility.Work += 5 * time.Minute
	b.Feasibility.Remaining -= 15 * time.Minute

	target := comparisonVersion(
		t,
		key,
		2,
		b,
	)

	got, err := CompareScheduleVersions(
		baseline,
		target,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.Key != key ||
		got.BaselineVersion != 1 ||
		got.TargetVersion != 2 ||
		len(got.Tasks) != 1 ||
		!got.Inputs.GraphRevision ||
		!got.Inputs.Free ||
		got.Inputs.Working {
		t.Fatalf(
			"wrong comparison: %+v",
			got,
		)
	}

	c := got.Tasks[0]

	if c.TaskID != a.Tasks[0].TaskID ||
		*c.StartDelta != 10*time.Minute ||
		*c.FinishDelta != 15*time.Minute ||
		*c.WorkDurationDelta != 5*time.Minute {
		t.Fatalf(
			"wrong task displacement: %+v",
			c,
		)
	}

	expected := []ScheduleChangeKind{
		ChangeStart,
		ChangeFinish,
		ChangeWorkDuration,
		ChangePreparation,
		ChangeRecovery,
		ChangeEstimate,
		ChangeDeadline,
		ChangeEffectiveDeadline,
		ChangeRevision,
	}

	if !reflect.DeepEqual(c.Kinds, expected) {
		t.Fatalf(
			"wrong changes: %v",
			c.Kinds,
		)
	}

	for _, kind := range expected {
		if got.Counts[kind] != 1 {
			t.Fatal(
				"wrong count",
				kind,
			)
		}
	}

	if got.Delta.Available != -10*time.Minute ||
		got.Delta.CalendarBusy != 10*time.Minute ||
		got.Delta.Work != 5*time.Minute ||
		got.Delta.Remaining != -15*time.Minute {
		t.Fatalf(
			"wrong totals: %+v",
			got.Delta,
		)
	}

	// Reverse comparison must reverse signed deltas.
	reverse, err := CompareScheduleVersions(
		target,
		baseline,
	)

	if err != nil ||
		*reverse.Tasks[0].StartDelta != -10*time.Minute ||
		reverse.Delta.Work != -5*time.Minute {
		t.Fatal(
			"reverse comparison failed",
			err,
		)
	}

	// Comparison results must not mutate
	// either saved version.
	c.Before.Decision.Block.Start = time.Time{}
	c.After.Input.Title = "changed"

	again, err := CompareScheduleVersions(
		baseline,
		target,
	)

	if err != nil ||
		again.Tasks[0].Before.Decision.Block.Start.IsZero() ||
		again.Tasks[0].After.Input.Title == "changed" {
		t.Fatal(
			"comparison leaked mutation",
			err,
		)
	}
}

func TestScheduleComparisonMembershipAndState(
	t *testing.T,
) {
	key, a := versionFixture(t)

	baseline := comparisonVersion(
		t,
		key,
		1,
		a,
	)

	b, err := baseline.Snapshot()
	if err != nil {
		t.Fatal(err)
	}

	// Transfer the slot from Draft to Review.
	draft := b.Tasks[0]
	review := b.Tasks[1]

	review.Estimate = draft.Estimate
	b.Tasks[1] = review

	d := b.Decisions[0]

	d.TaskID = review.TaskID
	d.Title = review.Title

	b.Decisions[1] = d

	b.Decisions[0] = SlotDecision{
		TaskID: draft.TaskID,
		Title:  draft.Title,
		Reason: string(PlacementNoCapacity),
	}

	b.Feasibility.Findings[0] = FeasibilityFinding{
		TaskID:     draft.TaskID,
		Title:      draft.Title,
		Reason:     string(PlacementNoCapacity),
		Detail:     "No slot",
		Suggestion: "Review capacity",
	}

	target := comparisonVersion(
		t,
		key,
		2,
		b,
	)

	got, err := CompareScheduleVersions(
		baseline,
		target,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Tasks) != 2 ||
		got.Counts[ChangeNewlyScheduled] != 1 ||
		got.Counts[ChangeNewlyUnscheduled] != 1 ||
		got.Tasks[0].After.State != ScheduleStateUnscheduled ||
		got.Tasks[1].After.State != ScheduleStateScheduled ||
		got.Tasks[0].StartDelta != nil ||
		got.Delta != (ScheduleTotals{}) {
		t.Fatalf(
			"wrong transitions: %+v",
			got,
		)
	}

	// Replace Draft with a different unscheduled
	// Task, keeping the same reason and totals.
	b.Tasks[0].TaskID = id.UUID{9}

	b.Decisions[0].TaskID = b.Tasks[0].TaskID

	b.Feasibility.Findings[0].TaskID =
		b.Tasks[0].TaskID

	third := comparisonVersion(
		t,
		key,
		3,
		b,
	)

	got, err = CompareScheduleVersions(
		target,
		third,
	)

	if err != nil ||
		len(got.Tasks) != 2 ||
		got.Counts[ChangeTaskRemoved] != 1 ||
		got.Counts[ChangeTaskAdded] != 1 ||
		got.Tasks[0].After != nil ||
		got.Tasks[1].Before != nil ||
		got.Counts[ChangeNewlyUnscheduled] != 0 {
		t.Fatalf(
			"wrong membership: %+v %v",
			got,
			err,
		)
	}
}

func TestScheduleComparisonEquivalentInputs(
	t *testing.T,
) {
	key, a := versionFixture(t)

	baseline := comparisonVersion(
		t,
		key,
		1,
		a,
	)

	b, err := baseline.Snapshot()
	if err != nil {
		t.Fatal(err)
	}

	// Same instant, different displayed offset.
	other := time.FixedZone(
		"Other",
		9*3600,
	)

	deadline := b.Tasks[0].EffectiveDeadline.In(
		other,
	)

	b.Tasks[0].EffectiveDeadline = &deadline
	b.Tasks[0].Deadline.DueAt = &deadline

	// Same union of free intervals.
	middle := b.Free[0].Start.Add(
		time.Minute,
	)

	b.Free = []Interval{
		{
			Start: b.Free[0].Start,
			End:   middle,
		},
		{
			Start: middle,
			End:   b.Free[0].End,
		},
	}

	// Different ordering must not produce
	// false task-level changes.
	b.Tasks[0], b.Tasks[1] =
		b.Tasks[1], b.Tasks[0]

	b.Decisions[0], b.Decisions[1] =
		b.Decisions[1], b.Decisions[0]

	target := comparisonVersion(
		t,
		key,
		2,
		b,
	)

	for _, v := range []SchedulePlanVersion{
		baseline,
		target,
	} {
		got, err := CompareScheduleVersions(
			baseline,
			v,
		)

		if err != nil ||
			len(got.Tasks) != 0 ||
			len(got.Counts) != 0 ||
			got.Inputs != (ScheduleInputChanges{}) ||
			got.Delta != (ScheduleTotals{}) {
			t.Fatalf(
				"false change: %+v %v",
				got,
				err,
			)
		}
	}
}

func TestScheduleComparisonReasonsAndPolicies(
	t *testing.T,
) {
	key, a := versionFixture(t)

	baseline := comparisonVersion(
		t,
		key,
		1,
		a,
	)

	b, err := baseline.Snapshot()
	if err != nil {
		t.Fatal(err)
	}

	b.AlgorithmVersion = "slots-v2"
	b.PriorityVersion = "priority-v2"

	b.Focus.MaxFocusMinutes++

	b.Horizon.End = b.Horizon.End.Add(
		time.Minute,
	)

	b.Tasks[1].Title = "Review again"

	b.Decisions[1].Title = b.Tasks[1].Title
	b.Decisions[1].Reason = string(
		PlacementNoCapacity,
	)

	b.Feasibility.Findings[0].Title =
		b.Tasks[1].Title

	b.Feasibility.Findings[0].Reason =
		b.Decisions[1].Reason

	b.Feasibility.Findings[0].Detail =
		"Capacity exhausted"

	target := comparisonVersion(
		t,
		key,
		2,
		b,
	)

	got, err := CompareScheduleVersions(
		baseline,
		target,
	)

	expected := []ScheduleChangeKind{
		ChangeReason,
		ChangeFinding,
		ChangeTitle,
	}

	if err != nil ||
		!got.Inputs.Algorithm ||
		!got.Inputs.Priority ||
		!got.Inputs.Focus ||
		!got.Inputs.Horizon ||
		len(got.Tasks) != 1 ||
		!reflect.DeepEqual(
			got.Tasks[0].Kinds,
			expected,
		) {
		t.Fatalf(
			"wrong evidence comparison: %+v %v",
			got,
			err,
		)
	}

	// Completed/excluded work must not count
	// as unscheduled work.
	b.Decisions[1].Reason = "task_completed"

	b.Feasibility.Unscheduled--
	b.Feasibility.Excluded++

	b.Feasibility.Findings = nil

	completed := comparisonVersion(
		t,
		key,
		3,
		b,
	)

	got, err = CompareScheduleVersions(
		target,
		completed,
	)

	if err != nil ||
		got.Tasks[0].After.State != ScheduleStateExcluded ||
		got.Counts[ChangeNewlyUnscheduled] != 0 ||
		got.Delta.Excluded != 1 ||
		got.Delta.Unscheduled != -1 {
		t.Fatalf(
			"wrong exclusion: %+v %v",
			got,
			err,
		)
	}
}

func TestScheduleComparisonRejectsInvalidAndDifferentKeys(
	t *testing.T,
) {
	key, a := versionFixture(t)

	baseline := comparisonVersion(
		t,
		key,
		1,
		a,
	)

	if _, err := CompareScheduleVersions(
		SchedulePlanVersion{},
		baseline,
	); !errors.Is(
		err,
		ErrInvalidSchedulePlanKey,
	) {
		t.Fatal(err)
	}

	otherKeys := []SchedulePlanKey{
		{
			ProjectID: id.UUID{9},
			PlanDate:  key.PlanDate,
			TimeZone:  key.TimeZone,
		},
		{
			ProjectID: key.ProjectID,
			PlanDate:  "2026-12-10",
			TimeZone:  key.TimeZone,
		},
		{
			ProjectID: key.ProjectID,
			PlanDate:  key.PlanDate,
			TimeZone:  "UTC",
		},
	}

	for _, other := range otherKeys {
		loc, err := time.LoadLocation(
			other.TimeZone,
		)
		if err != nil {
			t.Fatal(err)
		}

		start, err := time.ParseInLocation(
			"2006-01-02",
			other.PlanDate,
			loc,
		)
		if err != nil {
			t.Fatal(err)
		}

		s := ScheduleSnapshot{
			ProjectID:        other.ProjectID,
			GraphRevision:    1,
			AlgorithmVersion: ScheduleAlgorithmVersion,
			PriorityVersion:  PriorityPolicyVersion,

			Horizon: Interval{
				Start: start,
				End:   start.AddDate(0, 0, 1),
			},
		}

		v := comparisonVersion(
			t,
			other,
			1,
			s,
		)

		if _, err := CompareScheduleVersions(
			baseline,
			v,
		); !errors.Is(
			err,
			ErrIncompatibleScheduleVersions,
		) {
			t.Fatal(err)
		}
	}

	// Reject corrupted historical data.
	invalid := baseline
	invalid.snapshotJSON = "{}"

	if _, err := CompareScheduleVersions(
		baseline,
		invalid,
	); !errors.Is(
		err,
		ErrInvalidScheduleSnapshot,
	) {
		t.Fatal(err)
	}
}
