package scheduling

import (
	"errors"
	"testing"
	"time"

	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestBuildScheduleSnapshotCapturesIndependentInputs(
	t *testing.T,
) {
	key, fixture := versionFixture(t)

	work := make(
		[]SlotTask,
		0,
		len(fixture.Tasks),
	)

	for _, input := range fixture.Tasks {
		current, err := task.NewTask(
			input.TaskID,
			task.TaskCreateParams{
				ProjectID: &key.ProjectID,
				Title:     input.Title,
				Deadline:  input.Deadline,
			},
			fixture.Horizon.Start,
		)
		if err != nil {
			t.Fatal(err)
		}

		work = append(
			work,
			SlotTask{
				Candidate: PriorityCandidate{
					Task: current,
				},
				Estimate: input.Estimate,
				Deadline: input.EffectiveDeadline,
			},
		)
	}

	capture := func() (ScheduleSnapshot, error) {
		return BuildScheduleSnapshot(
			key,
			fixture.GraphRevision,
			fixture.Horizon,
			fixture.Focus,
			fixture.Working,
			fixture.Free,
			work,
			fixture.Decisions,
			fixture.Feasibility,
		)
	}

	got, err := capture()
	if err != nil {
		t.Fatal(err)
	}

	if got.Tasks[0].Revision != work[0].Candidate.Task.Revision() ||
		work[0].Candidate.Task.Estimate() != nil ||
		*got.Tasks[0].Estimate.LikelyMinutes != 30 ||
		!got.Tasks[0].EffectiveDeadline.Equal(
			*fixture.Tasks[0].EffectiveDeadline,
		) {
		t.Fatal(
			"snapshot did not preserve actual planning inputs",
		)
	}

	// Mutate the original calculation inputs.
	*work[0].Estimate.LikelyMinutes = 99
	*work[0].Deadline = time.Time{}

	fixture.Working[0].Start = time.Time{}
	fixture.Free[0].Start = time.Time{}
	fixture.Decisions[0].Block.Start = time.Time{}
	fixture.Feasibility.Findings[0].Title = "changed"

	// The captured snapshot must remain valid.
	if err := got.Validate(key); err != nil {
		t.Fatalf(
			"source mutation leaked: %v",
			err,
		)
	}

	if *got.Tasks[0].Estimate.LikelyMinutes != 30 ||
		got.Feasibility.Findings[0].Title != "Review" {
		t.Fatal(
			"snapshot did not own nested values",
		)
	}
}

func TestBuildScheduleSnapshotRejectsForeignAndMissingTasks(
	t *testing.T,
) {
	key, fixture := versionFixture(t)

	foreign := id.UUID{9}

	current, err := task.NewTask(
		id.UUID{2},
		task.TaskCreateParams{
			ProjectID: &foreign,
			Title:     "Foreign task",
		},
		fixture.Horizon.Start,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, item := range []SlotTask{
		{},
		{
			Candidate: PriorityCandidate{
				Task: current,
			},
		},
	} {
		_, err := BuildScheduleSnapshot(
			key,
			fixture.GraphRevision,
			fixture.Horizon,
			fixture.Focus,
			fixture.Working,
			fixture.Free,
			[]SlotTask{item},
			nil,
			FeasibilityReport{},
		)

		if !errors.Is(
			err,
			ErrInvalidScheduleSnapshot,
		) {
			t.Fatalf(
				"expected invalid input: %v",
				err,
			)
		}
	}
}
