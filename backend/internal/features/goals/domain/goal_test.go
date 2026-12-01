package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func goalTestTime() time.Time {
	return time.Date(2026, time.December, 2, 10, 0, 0, 0, time.UTC)
}

func newTestGoal(t *testing.T) *Goal {
	t.Helper()
	now := goalTestTime()

	goalID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}
	areaID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	goal, err := NewGoal(
		goalID,
		CreateParams{
			AreaID:          areaID,
			Title:           "Complete degree",
			Outcome:         "Graduate successfully",
			SuccessCriteria: "Complete all required credits",
			Priority:        PriorityP2,
		},
		now,
	)
	if err != nil {
		t.Fatalf("create test goal: %v", err)
	}
	return goal
}

func TestNewGoalDefaultsAndNormalizes(t *testing.T) {
	now := goalTestTime()
	goalID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}
	areaID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	targetDate := time.Date(
		2027, time.January, 15, 23, 30, 0, 0,
		time.FixedZone("UTC+9", 9*60*60),
	)

	goal, err := NewGoal(goalID, CreateParams{
		AreaID:          areaID,
		Title:           "  Complete degree  ",
		Outcome:         "  Graduate successfully  ",
		SuccessCriteria: "  Complete all required credits  ",
		TargetDate:      &targetDate,
	}, now)
	if err != nil {
		t.Fatalf("create goal: %v", err)
	}

	if goal.Title() != "Complete degree" ||
		goal.Outcome() != "Graduate successfully" ||
		goal.SuccessCriteria() != "Complete all required credits" {
		t.Fatal("goal text fields were not normalized")
	}
	if goal.Status() != StatusDraft {
		t.Fatalf("status = %q, want draft", goal.Status())
	}
	if goal.Priority() != DefaultPriority {
		t.Fatalf("priority = %d, want %d", goal.Priority(), DefaultPriority)
	}
	if goal.Revision() != 1 || goal.IsArchived() {
		t.Fatal("new goal has incorrect initial state")
	}
	if got := goal.TargetDate().Format("2006-01-02"); got != "2027-01-15" {
		t.Fatalf("target date = %s, want 2027-01-15", got)
	}
}

func TestNewGoalRejectsInvalidInput(t *testing.T) {
	now := goalTestTime()
	goalID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}
	areaID, err := id.NewUUIDv7At(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	zeroDate := time.Time{}

	tests := []struct {
		name   string
		id     id.UUID
		params CreateParams
		now    time.Time
		want   error
	}{
		{"zero goal ID", id.UUID{}, CreateParams{AreaID: areaID, Title: "Goal"}, now, ErrInvalidGoalID},
		{"zero area ID", goalID, CreateParams{Title: "Goal"}, now, ErrInvalidGoalAreaID},
		{"blank title", goalID, CreateParams{AreaID: areaID, Title: "  "}, now, ErrGoalTitleRequired},
		{"invalid priority", goalID, CreateParams{AreaID: areaID, Title: "Goal", Priority: Priority(6)}, now, ErrInvalidGoalPriority},
		{"zero target date", goalID, CreateParams{AreaID: areaID, Title: "Goal", TargetDate: &zeroDate}, now, ErrInvalidGoalTargetDate},
		{"zero timestamp", goalID, CreateParams{AreaID: areaID, Title: "Goal"}, time.Time{}, ErrInvalidGoalTimestamp},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewGoal(test.id, test.params, test.now)
			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestGoalUpdateDetailsAndNoOp(t *testing.T) {
	goal := newTestGoal(t)
	now := goal.UpdatedAt().Add(time.Hour)
	newAreaID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	if err := goal.UpdateDetails(UpdateParams{
		AreaID:          newAreaID,
		Title:           "Build a software portfolio",
		Outcome:         "Obtain a software engineering role",
		SuccessCriteria: "Publish three complete projects",
		Priority:        PriorityP1,
	}, now); err != nil {
		t.Fatalf("update goal: %v", err)
	}
	if goal.AreaID() != newAreaID || goal.Priority() != PriorityP1 || goal.Revision() != 2 {
		t.Fatal("goal update did not persist expected state in aggregate")
	}

	before := goal.Revision()
	if err := goal.UpdateDetails(UpdateParams{
		AreaID:          goal.AreaID(),
		Title:           goal.Title(),
		Outcome:         goal.Outcome(),
		SuccessCriteria: goal.SuccessCriteria(),
		TargetDate:      goal.TargetDate(),
		Priority:        goal.Priority(),
	}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if goal.Revision() != before {
		t.Fatal("no-op update incremented revision")
	}
}

func TestGoalStatusTransitionRules(t *testing.T) {
	valid := [][2]Status{
		{StatusDraft, StatusActive},
		{StatusDraft, StatusCancelled},
		{StatusActive, StatusPaused},
		{StatusActive, StatusCompleted},
		{StatusActive, StatusCancelled},
		{StatusPaused, StatusActive},
		{StatusPaused, StatusCancelled},
		{StatusCompleted, StatusActive},
		{StatusCancelled, StatusDraft},
	}
	for _, pair := range valid {
		if !CanTransition(pair[0], pair[1]) {
			t.Errorf("expected %s -> %s to be allowed", pair[0], pair[1])
		}
	}

	invalid := [][2]Status{
		{StatusDraft, StatusPaused},
		{StatusDraft, StatusCompleted},
		{StatusActive, StatusDraft},
		{StatusPaused, StatusCompleted},
		{StatusCompleted, StatusCancelled},
		{StatusCancelled, StatusActive},
	}
	for _, pair := range invalid {
		if CanTransition(pair[0], pair[1]) {
			t.Errorf("expected %s -> %s to be rejected", pair[0], pair[1])
		}
	}
}

func TestGoalChangeStatusAndReopen(t *testing.T) {
	goal := newTestGoal(t)
	now := goal.UpdatedAt()

	for _, status := range []Status{StatusActive, StatusCompleted, StatusActive} {
		now = now.Add(time.Hour)
		if err := goal.ChangeStatus(status, now); err != nil {
			t.Fatalf("change status to %s: %v", status, err)
		}
	}
	if goal.Status() != StatusActive || goal.Revision() != 4 {
		t.Fatal("completed goal did not reopen correctly")
	}

	if err := goal.ChangeStatus(StatusCancelled, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := goal.ChangeStatus(StatusDraft, now.Add(2*time.Hour)); err != nil {
		t.Fatalf("cancelled goal did not return to draft: %v", err)
	}
}

func TestGoalRejectsInvalidStatusTransition(t *testing.T) {
	goal := newTestGoal(t)
	err := goal.ChangeStatus(StatusCompleted, goal.UpdatedAt().Add(time.Hour))
	if !errors.Is(err, ErrInvalidGoalTransition) {
		t.Fatalf("got %v, want ErrInvalidGoalTransition", err)
	}
}

func TestGoalArchiveRestoreAndArchivedRules(t *testing.T) {
	goal := newTestGoal(t)
	now := goal.UpdatedAt().Add(time.Hour)
	if err := goal.Archive(now); err != nil {
		t.Fatal(err)
	}
	if !goal.IsArchived() || goal.Revision() != 2 || goal.DeletedAt() == nil {
		t.Fatal("goal was not archived correctly")
	}

	if err := goal.UpdateDetails(UpdateParams{
		AreaID: goal.AreaID(), Title: "Changed", Priority: goal.Priority(),
	}, now.Add(time.Hour)); !errors.Is(err, ErrGoalArchived) {
		t.Fatalf("update archived goal error = %v", err)
	}
	if err := goal.ChangeStatus(StatusDraft, now.Add(time.Hour)); !errors.Is(err, ErrGoalArchived) {
		t.Fatalf("change archived goal status error = %v", err)
	}

	// Repeated archive is idempotent.
	if err := goal.Archive(now.Add(2 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	if goal.Revision() != 2 {
		t.Fatal("repeated archive changed revision")
	}

	if err := goal.Restore(now.Add(3 * time.Hour)); err != nil {
		t.Fatalf("restore goal: %v", err)
	}
	if goal.IsArchived() || goal.Revision() != 3 {
		t.Fatal("goal was not restored correctly")
	}
}

func TestGoalRestoreRejectsActiveGoal(t *testing.T) {
	goal := newTestGoal(t)
	if err := goal.Restore(goal.UpdatedAt().Add(time.Hour)); !errors.Is(err, ErrGoalNotArchived) {
		t.Fatalf("got %v, want ErrGoalNotArchived", err)
	}
}

func TestReconstituteGoalRejectsInvalidRevision(t *testing.T) {
	goal := newTestGoal(t)
	snapshot := goal.Snapshot()
	snapshot.Revision = 0
	if _, err := ReconstituteGoal(snapshot); !errors.Is(err, ErrInvalidGoalRevision) {
		t.Fatalf("got %v, want ErrInvalidGoalRevision", err)
	}
}

func TestGoalSnapshotCopiesTargetDate(t *testing.T) {
	goal := newTestGoal(t)
	date := time.Date(2027, time.March, 10, 0, 0, 0, 0, time.UTC)
	if err := goal.UpdateDetails(UpdateParams{
		AreaID: goal.AreaID(), Title: goal.Title(), Outcome: goal.Outcome(),
		SuccessCriteria: goal.SuccessCriteria(), TargetDate: &date, Priority: goal.Priority(),
	}, goal.UpdatedAt().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	snapshot := goal.Snapshot()
	original := *goal.TargetDate()
	*snapshot.TargetDate = original.Add(24 * time.Hour)
	if !goal.TargetDate().Equal(original) {
		t.Fatal("snapshot exposed mutable target date")
	}
}

func TestGoalTimestampDoesNotMoveBackwards(t *testing.T) {
	goal := newTestGoal(t)
	before := goal.UpdatedAt()
	if err := goal.ChangeStatus(StatusActive, before.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if !goal.UpdatedAt().Equal(before) {
		t.Fatal("updated timestamp moved backwards")
	}
}
