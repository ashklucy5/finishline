package scheduling

import (
	"context"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestPlanSlotsWithOrderPreservesDependencyGates(
	t *testing.T,
) {
	at := time.Date(
		2026,
		time.December,
		14,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	horizon := Interval{
		Start: at,
		End:   at.Add(time.Hour),
	}

	a := id.UUID{1}
	b := id.UUID{2}

	estimate, err :=
		task.NewLikelyDurationEstimate(10)

	if err != nil {
		t.Fatal(err)
	}

	var work []SlotTask

	for _, key := range []id.UUID{
		a,
		b,
	} {
		entity, err := task.NewTask(
			key,
			task.TaskCreateParams{
				Title: key.String(),
			},
			at,
		)
		if err != nil {
			t.Fatal(err)
		}

		work = append(
			work,
			SlotTask{
				Candidate: PriorityCandidate{
					Task: entity,
				},

				Estimate: estimate,
			},
		)
	}

	edge, err := task.NewTaskDependency(
		a,
		b,
		task.DependencyFinishToStart,
		5,
	)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// Prefer B before A, despite B depending on A.
	//
	// The allocator must enforce the dependency
	// and its five-minute lag.
	decisions, err := PlanSlotsWithOrder(
		ctx,
		horizon,
		[]Interval{
			horizon,
		},
		work,
		[]task.TaskDependency{
			*edge,
		},
		FocusPolicy{},
		[]id.UUID{
			b,
			a,
		},
	)

	if err != nil ||
		len(decisions) != 2 ||
		decisions[0].TaskID != a ||
		decisions[1].TaskID != b ||
		decisions[1].Block == nil ||
		!decisions[1].Block.Start.Equal(
			at.Add(15*time.Minute),
		) {

		t.Fatalf(
			"dependency order lost: %+v %v",
			decisions,
			err,
		)
	}

	// Reject incomplete, duplicate and unknown
	// Task preference orders.
	for _, order := range [][]id.UUID{
		nil,
		{a},
		{a, a},
		{a, id.UUID{9}},
	} {
		if _, err := PlanSlotsWithOrder(
			ctx,
			horizon,
			[]Interval{
				horizon,
			},
			work,
			nil,
			FocusPolicy{},
			order,
		); err == nil {
			t.Fatal(
				"invalid order accepted",
				order,
			)
		}
	}
}
