package app

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	availability "github.com/ashklucy5/finishline/backend/internal/features/availability"
	availabilitydomain "github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	calendar "github.com/ashklucy5/finishline/backend/internal/features/calendar"
	calendardomain "github.com/ashklucy5/finishline/backend/internal/features/calendar/domain"
	task "github.com/ashklucy5/finishline/backend/internal/features/tasks/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/estimation"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/scheduling"
)

type snapshotAvailability struct {
	availability.Service

	rules []*availability.AvailabilityRule
}

func (r snapshotAvailability) ListAvailabilityRules(
	context.Context,
	availability.ListAvailabilityRulesQuery,
) ([]*availability.AvailabilityRule, error) {
	return r.rules, nil
}

type snapshotCalendar struct {
	calendar.Service

	blocks []*calendar.Block
}

func (r snapshotCalendar) ListCalendarBlocks(
	context.Context,
	calendar.ListBlocksQuery,
) ([]*calendar.Block, error) {
	return r.blocks, nil
}

func TestPreviewProjectScheduleSnapshotUsesOriginalAllocationInputs(
	t *testing.T,
) {
	application, repo, _ := newApplicationWithGraphReadModel(t)
	defer application.Close()

	project := repo.snapshot.ProjectID

	key := scheduling.SchedulePlanKey{
		ProjectID: project,
		PlanDate:  "2026-12-09",
		TimeZone:  "Asia/Tokyo",
	}

	start := time.Date(
		2026,
		12,
		9,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	area := applicationGraphTestID(t, 10)
	dueDate := key.PlanDate

	current, err := task.NewTask(
		repo.snapshot.Tasks[0].ID,
		task.TaskCreateParams{
			ProjectID:  &project,
			LifeAreaID: &area,
			Title:      repo.snapshot.Tasks[0].Title,

			Deadline: &task.Deadline{
				Kind:    task.DeadlineHard,
				DueDate: &dueDate,
			},
		},
		start,
	)
	if err != nil {
		t.Fatal(err)
	}

	rule, err := availabilitydomain.NewAvailabilityRule(
		availability.AvailabilityRuleParams{
			Weekday:       time.Wednesday,
			StartTime:     "09:00",
			EndTime:       "12:00",
			TimeZone:      key.TimeZone,
			EffectiveFrom: key.PlanDate,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	block, err := calendardomain.NewCalendarBlock(
		applicationGraphTestID(t, 11),
		calendardomain.CreateParams{
			Title:     "Protected time",
			BlockType: calendardomain.CalendarBlockTypeProtectedTime,
			Source:    calendardomain.CalendarBlockSourceManual,
			StartAt:   start.Add(time.Hour),
			EndAt:     start.Add(2 * time.Hour),
			TimeZone:  key.TimeZone,
		},
		start,
	)
	if err != nil {
		t.Fatal(err)
	}

	application.taskService = nextActionTaskReader{
		task: current,
	}

	application.taskRelationships = nextActionRelationships{}

	application.availabilityService = snapshotAvailability{
		rules: []*availability.AvailabilityRule{
			rule,
		},
	}

	application.calendarService = snapshotCalendar{
		blocks: []*calendar.Block{
			block,
		},
	}

	options := SlotPreviewOptions{
		Horizon: scheduling.Interval{
			Start: start,
			End:   start.Add(3 * time.Hour),
		},

		TimeZone: key.TimeZone,

		Focus: scheduling.FocusPolicy{
			MaxFocusMinutes:     60,
			BufferBeforeMinutes: 5,
			BreakAfterMinutes:   10,
		},
	}

	// The Task has no explicit estimate.
	// Historical evidence should produce a 30-minute likely estimate.
	for i, minutes := range []int{20, 30, 40} {
		options.History = append(
			options.History,
			estimation.CompletedEffort{
				TaskID: applicationGraphTestID(
					t,
					20+i,
				),
				TaskType:      current.Type(),
				LifeAreaID:    area,
				ActiveMinutes: minutes,
			},
		)
	}

	ctx := context.Background()

	preview, err := application.PreviewProjectSlots(
		ctx,
		project,
		options,
	)
	if err != nil {
		t.Fatal(err)
	}

	got, err := application.PreviewProjectScheduleSnapshot(
		ctx,
		key,
		options,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.ProjectID != project ||
		got.GraphRevision != preview.GraphRevision ||
		len(got.Tasks) != 1 ||
		len(got.Working) != 1 ||
		len(got.Free) != 2 {
		t.Fatalf(
			"missing planning inputs: %+v",
			got,
		)
	}

	input := got.Tasks[0]

	// End of December 9 in Tokyo is December 9, 15:00 UTC.
	expectedDeadline := time.Date(
		2026,
		12,
		9,
		15,
		0,
		0,
		0,
		time.UTC,
	)

	if input.TaskID != current.ID() ||
		input.Revision != current.Revision() ||
		input.Title != current.Title() ||
		input.Deadline == nil ||
		input.Deadline.DueDate == nil ||
		*input.Deadline.DueDate != dueDate ||
		input.EffectiveDeadline == nil ||
		!input.EffectiveDeadline.Equal(expectedDeadline) ||
		input.Estimate == nil ||
		input.Estimate.LikelyMinutes == nil ||
		*input.Estimate.LikelyMinutes != 30 ||
		current.Estimate() != nil {
		t.Fatalf(
			"unexpected task input: %+v",
			input,
		)
	}

	if !reflect.DeepEqual(
		got.Decisions,
		preview.Decisions,
	) ||
		!reflect.DeepEqual(
			got.Feasibility,
			preview.Feasibility,
		) ||
		got.Feasibility.CalendarBusy != time.Hour ||
		got.Feasibility.Scheduled != 1 {
		t.Fatalf(
			"snapshot differs from preview: %+v",
			got,
		)
	}

	// The normal preview keeps its existing multi-day behavior.
	options.Horizon.End = start.Add(24 * time.Hour)

	if _, err := application.PreviewProjectSlots(
		ctx,
		project,
		options,
	); err != nil {
		t.Fatal(err)
	}

	// Daily version snapshots must reject cross-date horizons.
	if _, err := application.PreviewProjectScheduleSnapshot(
		ctx,
		key,
		options,
	); !errors.Is(
		err,
		scheduling.ErrInvalidScheduleSnapshot,
	) {
		t.Fatalf(
			"expected daily horizon rejection: %v",
			err,
		)
	}

	// The preview timezone must match the plan identity.
	options.TimeZone = "UTC"

	if _, err := application.PreviewProjectScheduleSnapshot(
		ctx,
		key,
		options,
	); !errors.Is(
		err,
		scheduling.ErrInvalidSchedulePlanKey,
	) {
		t.Fatalf(
			"expected time zone rejection: %v",
			err,
		)
	}
}
