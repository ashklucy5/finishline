package scheduling

import (
	"errors"
	"sort"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrIncompatibleScheduleVersions = errors.New(
	"schedule versions must have the same project, date and timezone",
)

type ScheduleChangeKind string

const (
	ChangeTaskAdded         ScheduleChangeKind = "task_added"
	ChangeTaskRemoved       ScheduleChangeKind = "task_removed"
	ChangeState             ScheduleChangeKind = "state_changed"
	ChangeNewlyScheduled    ScheduleChangeKind = "newly_scheduled"
	ChangeNewlyUnscheduled  ScheduleChangeKind = "newly_unscheduled"
	ChangeStart             ScheduleChangeKind = "start_changed"
	ChangeFinish            ScheduleChangeKind = "finish_changed"
	ChangeWorkDuration      ScheduleChangeKind = "work_duration_changed"
	ChangePreparation       ScheduleChangeKind = "preparation_changed"
	ChangeRecovery          ScheduleChangeKind = "recovery_changed"
	ChangeEstimate          ScheduleChangeKind = "estimate_changed"
	ChangeDeadline          ScheduleChangeKind = "deadline_changed"
	ChangeEffectiveDeadline ScheduleChangeKind = "effective_deadline_changed"
	ChangeReason            ScheduleChangeKind = "reason_changed"
	ChangeFinding           ScheduleChangeKind = "finding_changed"
	ChangeTitle             ScheduleChangeKind = "title_changed"
	ChangeRevision          ScheduleChangeKind = "revision_changed"
)

type ScheduleTaskState string

const (
	ScheduleStateScheduled    ScheduleTaskState = "scheduled"
	ScheduleStateUnscheduled  ScheduleTaskState = "unscheduled"
	ScheduleStateExcluded     ScheduleTaskState = "excluded"
	ScheduleStateZeroDuration ScheduleTaskState = "zero_duration"
)

// ScheduleTaskRecord contains historical facts,
// never live Task entities.
type ScheduleTaskRecord struct {
	Input    ScheduleTaskInput
	Decision SlotDecision
	State    ScheduleTaskState
	Finding  *FeasibilityFinding
}

// Deltas are target minus baseline.
//
// Timing deltas are present only when both versions
// have a work block.
//
// Positive values mean later or longer.
type ScheduleTaskChange struct {
	TaskID id.UUID

	Before *ScheduleTaskRecord
	After  *ScheduleTaskRecord

	Kinds []ScheduleChangeKind

	StartDelta        *time.Duration
	FinishDelta       *time.Duration
	WorkDurationDelta *time.Duration
}

type ScheduleInputChanges struct {
	GraphRevision bool
	Algorithm     bool
	Priority      bool
	Horizon       bool
	Focus         bool
	Working       bool
	Free          bool
}

// ScheduleTotals excludes findings, which are
// compared individually per Task.
type ScheduleTotals struct {
	Working      time.Duration
	Available    time.Duration
	CalendarBusy time.Duration

	Work        time.Duration
	Preparation time.Duration
	Recovery    time.Duration
	Remaining   time.Duration

	Scheduled    int
	ZeroDuration int
	Excluded     int
	Unscheduled  int
}

type ScheduleComparison struct {
	Key SchedulePlanKey

	BaselineVersion int64
	TargetVersion   int64

	Inputs ScheduleInputChanges

	Before ScheduleTotals
	After  ScheduleTotals
	Delta  ScheduleTotals

	Tasks []ScheduleTaskChange

	// Counts overlap: a moved Task can also
	// have a changed estimate.
	Counts map[ScheduleChangeKind]int
}

// CompareScheduleVersions compares immutable
// historical previews.
//
// It does not infer causality, approve plans,
// or evaluate live scheduling freshness.
//
// Either direction is supported, including
// comparison with the same version.
func CompareScheduleVersions(
	baseline SchedulePlanVersion,
	target SchedulePlanVersion,
) (ScheduleComparison, error) {
	a, err := comparisonSnapshot(baseline)
	if err != nil {
		return ScheduleComparison{}, err
	}

	b, err := comparisonSnapshot(target)
	if err != nil {
		return ScheduleComparison{}, err
	}

	if baseline.Key() != target.Key() {
		return ScheduleComparison{},
			ErrIncompatibleScheduleVersions
	}

	before := scheduleTotals(a.Feasibility)
	after := scheduleTotals(b.Feasibility)

	result := ScheduleComparison{
		Key:             baseline.Key(),
		BaselineVersion: baseline.Version(),
		TargetVersion:   target.Version(),

		Inputs: ScheduleInputChanges{
			GraphRevision: a.GraphRevision != b.GraphRevision,
			Algorithm:     a.AlgorithmVersion != b.AlgorithmVersion,
			Priority:      a.PriorityVersion != b.PriorityVersion,

			Horizon: !sameScheduleInterval(
				&a.Horizon,
				&b.Horizon,
			),

			Focus: a.Focus != b.Focus,

			Working: !sameScheduleCapacity(
				a.Working,
				b.Working,
			),

			Free: !sameScheduleCapacity(
				a.Free,
				b.Free,
			),
		},

		Before: before,
		After:  after,
		Delta:  scheduleTotalsDelta(before, after),

		Tasks:  make([]ScheduleTaskChange, 0),
		Counts: make(map[ScheduleChangeKind]int),
	}

	old := scheduleTaskRecords(a)
	next := scheduleTaskRecords(b)

	ids := make(
		[]id.UUID,
		0,
		len(old)+len(next),
	)

	for key := range old {
		ids = append(ids, key)
	}

	for key := range next {
		if _, ok := old[key]; !ok {
			ids = append(ids, key)
		}
	}

	// Stable ordering makes comparison results
	// deterministic across invocations.
	sort.Slice(ids, func(i, j int) bool {
		return ids[i].String() < ids[j].String()
	})

	for _, key := range ids {
		change := compareScheduleTask(
			key,
			old[key],
			next[key],
		)

		if len(change.Kinds) == 0 {
			continue
		}

		result.Tasks = append(
			result.Tasks,
			change,
		)

		for _, kind := range change.Kinds {
			result.Counts[kind]++
		}
	}

	return result, nil
}

func comparisonSnapshot(
	v SchedulePlanVersion,
) (ScheduleSnapshot, error) {
	if err := v.Key().Validate(); err != nil {
		return ScheduleSnapshot{}, err
	}

	if v.Version() < 1 || v.CreatedAt().IsZero() {
		return ScheduleSnapshot{},
			ErrInvalidScheduleVersion
	}

	if v.SnapshotFormat() != ScheduleSnapshotFormat {
		return ScheduleSnapshot{},
			ErrUnsupportedScheduleFormat
	}

	s, err := v.Snapshot()
	if err != nil {
		return ScheduleSnapshot{}, err
	}

	if err := s.Validate(v.Key()); err != nil {
		return ScheduleSnapshot{}, err
	}

	return s, nil
}

func scheduleTaskRecords(
	s ScheduleSnapshot,
) map[id.UUID]*ScheduleTaskRecord {
	records := make(
		map[id.UUID]*ScheduleTaskRecord,
		len(s.Tasks),
	)

	for _, input := range s.Tasks {
		records[input.TaskID] = &ScheduleTaskRecord{
			Input: input,
		}
	}

	for _, d := range s.Decisions {
		record := records[d.TaskID]

		record.Decision = d

		switch {
		case d.Block != nil:
			record.State = ScheduleStateScheduled

		case d.Reason == string(PlacementZeroDuration):
			record.State = ScheduleStateZeroDuration

		case d.Reason == "task_completed" ||
			d.Reason == "task_cancelled" ||
			d.Reason == "task_on_hold":

			record.State = ScheduleStateExcluded

		default:
			record.State = ScheduleStateUnscheduled
		}
	}

	for _, finding := range s.Feasibility.Findings {
		value := finding
		records[finding.TaskID].Finding = &value
	}

	return records
}

func compareScheduleTask(
	key id.UUID,
	a *ScheduleTaskRecord,
	b *ScheduleTaskRecord,
) ScheduleTaskChange {
	c := ScheduleTaskChange{
		TaskID: key,
		Before: a,
		After:  b,
	}

	add := func(
		condition bool,
		kind ScheduleChangeKind,
	) {
		if condition {
			c.Kinds = append(c.Kinds, kind)
		}
	}

	if a == nil {
		add(true, ChangeTaskAdded)
		return c
	}

	if b == nil {
		add(true, ChangeTaskRemoved)
		return c
	}

	add(
		a.State != b.State,
		ChangeState,
	)

	add(
		a.State != ScheduleStateScheduled &&
			b.State == ScheduleStateScheduled,
		ChangeNewlyScheduled,
	)

	add(
		a.State != ScheduleStateUnscheduled &&
			b.State == ScheduleStateUnscheduled,
		ChangeNewlyUnscheduled,
	)

	// Timing differences are meaningful only when
	// both historical records contain work blocks.
	if x, y := a.Decision.Block, b.Decision.Block; x != nil && y != nil {
		start := y.Start.Sub(x.Start)
		finish := y.End.Sub(x.End)

		duration := y.End.Sub(y.Start) -
			x.End.Sub(x.Start)

		c.StartDelta = &start
		c.FinishDelta = &finish
		c.WorkDurationDelta = &duration

		add(start != 0, ChangeStart)
		add(finish != 0, ChangeFinish)
		add(duration != 0, ChangeWorkDuration)
	}

	add(
		!sameScheduleInterval(
			a.Decision.Preparation,
			b.Decision.Preparation,
		),
		ChangePreparation,
	)

	add(
		!sameScheduleInterval(
			a.Decision.Recovery,
			b.Decision.Recovery,
		),
		ChangeRecovery,
	)

	add(
		!sameScheduleEstimate(
			a.Input.Estimate,
			b.Input.Estimate,
		),
		ChangeEstimate,
	)

	add(
		!sameScheduleDeadline(
			a.Input.Deadline,
			b.Input.Deadline,
		),
		ChangeDeadline,
	)

	add(
		!sameScheduleTime(
			a.Input.EffectiveDeadline,
			b.Input.EffectiveDeadline,
		),
		ChangeEffectiveDeadline,
	)

	add(
		a.Decision.Reason != b.Decision.Reason,
		ChangeReason,
	)

	add(
		!sameScheduleValue(a.Finding, b.Finding),
		ChangeFinding,
	)

	add(
		a.Input.Title != b.Input.Title,
		ChangeTitle,
	)

	add(
		a.Input.Revision != b.Input.Revision,
		ChangeRevision,
	)

	return c
}

func sameScheduleValue[T comparable](
	a, b *T,
) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

func sameScheduleTime(
	a, b *time.Time,
) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	// Compare actual instants, not displayed
	// timezone offsets or location pointers.
	return a.Equal(*b)
}

func sameScheduleInterval(
	a, b *Interval,
) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return a.Start.Equal(b.Start) &&
		a.End.Equal(b.End)
}

func sameScheduleCapacity(
	a, b []Interval,
) bool {
	// Validation already checked ordering and overlap.
	//
	// Normalize adjacent intervals so different
	// representations of equal capacity compare equal.
	x, _ := copyFreeCapacity(a)
	y, _ := copyFreeCapacity(b)

	if len(x) != len(y) {
		return false
	}

	for i := range x {
		if !sameScheduleInterval(&x[i], &y[i]) {
			return false
		}
	}

	return true
}

func sameScheduleEstimate(
	a, b *task.DurationEstimate,
) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return sameScheduleValue(
		a.MinimumMinutes,
		b.MinimumMinutes,
	) && sameScheduleValue(
		a.LikelyMinutes,
		b.LikelyMinutes,
	) && sameScheduleValue(
		a.MaximumMinutes,
		b.MaximumMinutes,
	)
}

func sameScheduleDeadline(
	a, b *task.Deadline,
) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return a.Kind == b.Kind &&
		sameScheduleTime(
			a.DueAt,
			b.DueAt,
		) &&
		sameScheduleValue(
			a.DueDate,
			b.DueDate,
		) &&
		sameScheduleTime(
			a.FlexibleUntil,
			b.FlexibleUntil,
		)
}

func scheduleTotals(
	r FeasibilityReport,
) ScheduleTotals {
	return ScheduleTotals{
		Working:      r.Working,
		Available:    r.Available,
		CalendarBusy: r.CalendarBusy,

		Work:        r.Work,
		Preparation: r.Preparation,
		Recovery:    r.Recovery,
		Remaining:   r.Remaining,

		Scheduled:    r.Scheduled,
		ZeroDuration: r.ZeroDuration,
		Excluded:     r.Excluded,
		Unscheduled:  r.Unscheduled,
	}
}

func scheduleTotalsDelta(
	a, b ScheduleTotals,
) ScheduleTotals {
	return ScheduleTotals{
		Working:      b.Working - a.Working,
		Available:    b.Available - a.Available,
		CalendarBusy: b.CalendarBusy - a.CalendarBusy,

		Work:        b.Work - a.Work,
		Preparation: b.Preparation - a.Preparation,
		Recovery:    b.Recovery - a.Recovery,
		Remaining:   b.Remaining - a.Remaining,

		Scheduled:    b.Scheduled - a.Scheduled,
		ZeroDuration: b.ZeroDuration - a.ZeroDuration,
		Excluded:     b.Excluded - a.Excluded,
		Unscheduled:  b.Unscheduled - a.Unscheduled,
	}
}
