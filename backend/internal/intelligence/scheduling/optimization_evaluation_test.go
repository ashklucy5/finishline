package scheduling

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Evaluation is intentionally test-only. It neither changes the production
// priority policy nor introduces a solver or a new runtime dependency.
type evaluationSpec struct {
	minutes  int // -1 denotes unknown effort
	priority task.TaskPriority
	deadline int // hard deadline in minutes from start; 0 means none
}

type evaluationCase struct {
	key           SchedulePlanKey
	horizon       Interval
	working, free []Interval
	focus         FocusPolicy
	work          []SlotTask
	edges         []task.TaskDependency
}

func newEvaluationCase(
	t testing.TB,
	minutes int,
	specs []evaluationSpec,
) evaluationCase {
	t.Helper()

	start := time.Date(
		2026,
		12,
		14,
		9,
		0,
		0,
		0,
		time.UTC,
	)

	project := id.UUID{255}

	h := Interval{
		Start: start,
		End: start.Add(
			time.Duration(minutes) * time.Minute,
		),
	}

	c := evaluationCase{
		key: SchedulePlanKey{
			ProjectID: project,
			PlanDate:  "2026-12-14",
			TimeZone:  "UTC",
		},

		horizon: h,
		working: []Interval{h},
		free:    []Interval{h},
	}

	for i, spec := range specs {
		n := i + 1

		key := id.UUID{
			byte(n >> 8),
			byte(n),
		}

		p := task.TaskCreateParams{
			ProjectID: &project,
			Title:     fmt.Sprintf("Task %d", n),
			Priority:  spec.priority,
		}

		var deadline *time.Time

		if spec.deadline > 0 {
			d := start.Add(
				time.Duration(spec.deadline) *
					time.Minute,
			)

			deadline = &d

			p.Deadline = &task.Deadline{
				Kind:  task.DeadlineHard,
				DueAt: deadline,
			}
		}

		entity, err := task.NewTask(
			key,
			p,
			start,
		)
		if err != nil {
			t.Fatal(err)
		}

		var estimate *task.DurationEstimate

		if spec.minutes >= 0 {
			estimate, err =
				task.NewLikelyDurationEstimate(
					spec.minutes,
				)

			if err != nil {
				t.Fatal(err)
			}
		}

		c.work = append(
			c.work,
			SlotTask{
				Candidate: PriorityCandidate{
					Task: entity,
				},

				Estimate: estimate,
				Deadline: deadline,
			},
		)
	}

	return c
}

func (c *evaluationCase) dependency(
	t testing.TB,
	from, to int,
	kind task.DependencyType,
	lag int,
) {
	t.Helper()

	edge, err := task.NewTaskDependency(
		c.work[from].Candidate.Task.ID(),
		c.work[to].Candidate.Task.ID(),
		kind,
		lag,
	)
	if err != nil {
		t.Fatal(err)
	}

	c.edges = append(
		c.edges,
		*edge,
	)
}

func evaluationRank(
	t testing.TB,
	c evaluationCase,
	deadlineFirst bool,
) []id.UUID {
	t.Helper()

	candidates := make(
		[]PriorityCandidate,
		0,
		len(c.work),
	)

	deadlines := make(
		map[id.UUID]*time.Time,
		len(c.work),
	)

	for _, w := range c.work {
		candidates = append(
			candidates,
			w.Candidate,
		)

		deadlines[w.Candidate.Task.ID()] =
			w.Deadline
	}

	ranked, err := RankEligibleTasks(
		candidates,
	)
	if err != nil {
		t.Fatal(err)
	}

	order := make(
		[]id.UUID,
		0,
		len(ranked),
	)

	for _, r := range ranked {
		order = append(
			order,
			r.TaskID,
		)
	}

	if deadlineFirst {
		sort.SliceStable(
			order,
			func(i, j int) bool {
				a := deadlines[order[i]]
				b := deadlines[order[j]]

				return a != nil &&
					(b == nil || a.Before(*b))
			},
		)
	}

	return order
}

// Quality is a benchmark-specific objective, not a new user priority policy.
// HardDue counts eligible positive-work tasks with a hard deadline within the
// horizon. Unknown effort is reported separately; it is not zero work.
type evaluationQuality struct {
	HardDue, HardDuePlaced                          int
	Scheduled, Unscheduled, Unknown, Excluded, Zero int
	Work, Available, Overhead, Remaining            time.Duration
}

func (q evaluationQuality) betterThan(
	other evaluationQuality,
) bool {
	if q.HardDuePlaced != other.HardDuePlaced {
		return q.HardDuePlaced >
			other.HardDuePlaced
	}

	if q.Scheduled != other.Scheduled {
		return q.Scheduled >
			other.Scheduled
	}

	return q.Work > other.Work
}

func evaluateOrder(
	t testing.TB,
	c evaluationCase,
	order []id.UUID,
) evaluationQuality {
	t.Helper()

	ctx := context.Background()

	var ds []SlotDecision
	var err error

	if order == nil {
		ds, err = PlanSlotsWithPolicy(
			ctx,
			c.horizon,
			c.free,
			c.work,
			c.edges,
			c.focus,
		)
	} else {
		ds, err = PlanSlotsWithOrder(
			ctx,
			c.horizon,
			c.free,
			c.work,
			c.edges,
			c.focus,
			order,
		)
	}

	if err != nil {
		t.Fatal(err)
	}

	r, err := BuildFeasibilityReport(
		c.working,
		c.free,
		c.work,
		c.edges,
		ds,
		c.focus,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Existing snapshot validation checks capacity containment,
	// overlap, reservation duration, focus, effective deadlines
	// and report totals.
	if _, err := BuildScheduleSnapshot(
		c.key,
		1,
		c.horizon,
		c.focus,
		c.working,
		c.free,
		c.work,
		ds,
		r,
	); err != nil {
		t.Fatal(err)
	}

	byID := make(
		map[id.UUID]SlotDecision,
		len(ds),
	)

	for _, d := range ds {
		byID[d.TaskID] = d
	}

	// These fixtures deliberately use only positive-work
	// dependency endpoints.
	//
	// Independently check every allocated successor's
	// dependency gate.
	for _, e := range c.edges {
		a := byID[e.PredecessorTaskID()].Block
		b := byID[e.SuccessorTaskID()].Block

		if b == nil {
			continue
		}

		if a == nil {
			t.Fatal(
				"allocated successor without prerequisite",
				e,
			)
		}

		lag := time.Duration(
			e.LagMinutes(),
		) * time.Minute

		var predecessor, successor time.Time

		switch e.Type() {
		case task.DependencyFinishToStart:
			predecessor = a.End
			successor = b.Start

		case task.DependencyStartToStart:
			predecessor = a.Start
			successor = b.Start

		case task.DependencyFinishToFinish:
			predecessor = a.End
			successor = b.End

		case task.DependencyStartToFinish:
			predecessor = a.Start
			successor = b.End

		default:
			t.Fatal(
				"unknown dependency type",
				e.Type(),
			)
		}

		if successor.Before(
			predecessor.Add(lag),
		) {
			t.Fatal(
				"dependency timing violation",
				e,
			)
		}
	}

	q := evaluationQuality{
		Scheduled:   r.Scheduled,
		Unscheduled: r.Unscheduled,
		Excluded:    r.Excluded,
		Zero:        r.ZeroDuration,

		Work:      r.Work,
		Available: r.Available,
		Overhead:  r.Preparation + r.Recovery,
		Remaining: r.Remaining,
	}

	for _, w := range c.work {
		d := byID[w.Candidate.Task.ID()]

		switch d.Reason {
		case "task_completed",
			"task_cancelled",
			"task_on_hold":

			continue
		}

		if w.Estimate == nil ||
			w.Estimate.LikelyMinutes == nil {

			q.Unknown++

			continue
		}

		if *w.Estimate.LikelyMinutes == 0 {
			continue
		}

		deadline := w.Candidate.Task.Deadline()

		if deadline != nil &&
			deadline.Kind == task.DeadlineHard &&
			w.Deadline != nil &&
			!w.Deadline.After(c.horizon.End) {

			q.HardDue++

			if d.Block != nil &&
				!d.Block.End.After(*w.Deadline) {

				q.HardDuePlaced++
			}
		}
	}

	return q
}

// Exhaustive preference order enumeration, NOT exhaustive schedule search.
// The same greedy allocator still chooses every slot. Keep this bounded so
// ordinary regression tests cannot accidentally become factorial workloads.
func evaluationReference(
	t testing.TB,
	c evaluationCase,
) (evaluationQuality, int) {
	t.Helper()

	if len(c.work) > 6 {
		t.Fatal(
			"reference limited to six tasks",
		)
	}

	order := evaluationRank(
		t,
		c,
		false,
	)

	var best evaluationQuality

	count := 0

	var visit func(int)

	visit = func(i int) {
		if i == len(order) {
			q := evaluateOrder(
				t,
				c,
				order,
			)

			if count == 0 ||
				q.betterThan(best) {

				best = q
			}

			count++

			return
		}

		for j := i; j < len(order); j++ {
			order[i], order[j] =
				order[j], order[i]

			visit(i + 1)

			order[i], order[j] =
				order[j], order[i]
		}
	}

	visit(0)

	return best, count
}

func TestOptimizationQualityEvaluation(
	t *testing.T,
) {
	// --------------------------------------------------------
	// Case 1: priority ordering can consume the only opening
	// that satisfies a lower-priority Task's hard deadline.
	// --------------------------------------------------------

	deadline := newEvaluationCase(
		t,
		60,
		[]evaluationSpec{
			{30, 1, 0},
			{20, 3, 25},
			{10, 3, 0},
		},
	)

	deadline.dependency(
		t,
		1,
		2,
		task.DependencyFinishToStart,
		0,
	)

	// --------------------------------------------------------
	// Case 2: maximizing scheduled Task count may conflict
	// with stored priority and total work duration.
	// --------------------------------------------------------

	throughput := newEvaluationCase(
		t,
		60,
		[]evaluationSpec{
			{50, 1, 0},
			{15, 3, 0},
			{15, 3, 0},
			{15, 3, 0},
		},
	)

	// --------------------------------------------------------
	// Case 3: fragmented capacity, all dependency types,
	// focus constraints, unknown and zero-duration work.
	// --------------------------------------------------------

	fragmented := newEvaluationCase(
		t,
		120,
		[]evaluationSpec{
			{20, 2, 30},
			{15, 3, 0},
			{10, 3, 0},
			{10, 3, 0},
			{-1, 4, 0},
			{0, 5, 0},
		},
	)

	fragmented.free = []Interval{
		{
			Start: fragmented.horizon.Start,
			End: fragmented.horizon.Start.Add(
				45 * time.Minute,
			),
		},
		{
			Start: fragmented.horizon.Start.Add(
				75 * time.Minute,
			),
			End: fragmented.horizon.End,
		},
	}

	fragmented.focus = FocusPolicy{
		MaxFocusMinutes:     25,
		BufferBeforeMinutes: 2,
		BreakAfterMinutes:   3,
	}

	fragmented.dependency(
		t,
		0,
		1,
		task.DependencyFinishToStart,
		5,
	)

	fragmented.dependency(
		t,
		0,
		2,
		task.DependencyStartToStart,
		3,
	)

	fragmented.dependency(
		t,
		1,
		3,
		task.DependencyFinishToFinish,
		2,
	)

	fragmented.dependency(
		t,
		2,
		3,
		task.DependencyStartToFinish,
		2,
	)

	for _, tc := range []struct {
		name         string
		c            evaluationCase
		permutations int
	}{
		{
			"deadline_contention",
			deadline,
			6,
		},
		{
			"throughput_contention",
			throughput,
			24,
		},
		{
			"fragmented_capacity",
			fragmented,
			720,
		},
	} {
		t.Run(
			tc.name,
			func(t *testing.T) {
				normal := evaluateOrder(
					t,
					tc.c,
					nil,
				)

				edf := evaluateOrder(
					t,
					tc.c,
					evaluationRank(
						t,
						tc.c,
						true,
					),
				)

				reference, count :=
					evaluationReference(
						t,
						tc.c,
					)

				if count != tc.permutations ||
					normal.betterThan(reference) ||
					edf.betterThan(reference) {

					t.Fatal(
						"reference did not include heuristic results",
					)
				}

				for _, entry := range []struct {
					name string
					q    evaluationQuality
				}{
					{"priority", normal},
					{"deadline-first", edf},
					{"best-order", reference},
				} {
					q := entry.q

					t.Logf(
						"%s: hard_due_placed=%d/%d scheduled=%d unscheduled=%d unknown=%d excluded=%d zero=%d work=%s available=%s overhead=%s remaining=%s",
						entry.name,
						q.HardDuePlaced,
						q.HardDue,
						q.Scheduled,
						q.Unscheduled,
						q.Unknown,
						q.Excluded,
						q.Zero,
						q.Work,
						q.Available,
						q.Overhead,
						q.Remaining,
					)
				}

				t.Logf(
					"reference preference orders=%d",
					count,
				)

				switch tc.name {
				case "deadline_contention":
					if normal.HardDuePlaced != 0 ||
						edf.HardDuePlaced != 1 ||
						reference.Scheduled != 3 {

						t.Fatal(
							"deadline contention regression",
						)
					}

				case "throughput_contention":
					if normal.Scheduled != 1 ||
						reference.Scheduled != 3 {

						t.Fatal(
							"throughput contention regression",
						)
					}

				case "fragmented_capacity":
					if normal.Unknown != 1 ||
						normal.Zero != 1 ||
						normal.Available !=
							90*time.Minute {

						t.Fatal(
							"unknown effort or capacity accounting regression",
						)
					}
				}
			},
		)
	}
}

// The benchmark measures allocation only, not database reads, snapshot
// encoding, CLI startup, or exhaustive reference evaluation. Setup and
// sorting the explicit preference order are outside the timed region.
func BenchmarkGreedyAllocation(
	b *testing.B,
) {
	for _, n := range []int{
		16,
		64,
		128,
		256,
	} {
		specs := make(
			[]evaluationSpec,
			n,
		)

		for i := range specs {
			specs[i] = evaluationSpec{
				minutes: 10 + 5*(i%5),

				priority: task.TaskPriority(
					1 + i%5,
				),
			}

			if i%4 == 0 {
				specs[i].deadline =
					90 + 30*(i%9)
			}
		}

		c := newEvaluationCase(
			b,
			480,
			specs,
		)

		c.free = []Interval{
			{
				Start: c.horizon.Start,

				End: c.horizon.Start.Add(
					180 * time.Minute,
				),
			},
			{
				Start: c.horizon.Start.Add(
					240 * time.Minute,
				),

				End: c.horizon.End,
			},
		}

		c.focus = FocusPolicy{
			MaxFocusMinutes:     45,
			BufferBeforeMinutes: 2,
			BreakAfterMinutes:   3,
		}

		for i := 1; i < n; i++ {
			if i%4 == 1 {
				c.dependency(
					b,
					i-1,
					i,
					task.DependencyFinishToStart,
					5,
				)
			}
		}

		order := evaluationRank(
			b,
			c,
			true,
		)

		for _, strategy := range []struct {
			name  string
			order []id.UUID
		}{
			{"priority", nil},
			{"deadline-first", order},
		} {
			b.Run(
				fmt.Sprintf(
					"tasks_%d/%s",
					n,
					strategy.name,
				),
				func(b *testing.B) {
					q := evaluateOrder(
						b,
						c,
						strategy.order,
					)

					ctx := context.Background()

					b.ReportAllocs()
					b.ResetTimer()

					for i := 0; i < b.N; i++ {
						var ds []SlotDecision
						var err error

						if strategy.order == nil {
							ds, err =
								PlanSlotsWithPolicy(
									ctx,
									c.horizon,
									c.free,
									c.work,
									c.edges,
									c.focus,
								)
						} else {
							ds, err =
								PlanSlotsWithOrder(
									ctx,
									c.horizon,
									c.free,
									c.work,
									c.edges,
									c.focus,
									strategy.order,
								)
						}

						if err != nil ||
							len(ds) != n {

							b.Fatalf(
								"invalid allocation: %v",
								err,
							)
						}
					}

					b.StopTimer()

					b.ReportMetric(
						float64(q.Scheduled),
						"scheduled/plan",
					)

					b.ReportMetric(
						float64(q.HardDuePlaced),
						"hard-due-placed/plan",
					)
				},
			)
		}
	}
}
